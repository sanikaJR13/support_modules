-- Enable UUID generation extension if available
CREATE EXTENSION IF NOT EXISTS "uuid-ossp";

-- Table: users
CREATE TABLE IF NOT EXISTS users (
    id BIGSERIAL PRIMARY KEY,
    uuid UUID NOT NULL UNIQUE DEFAULT gen_random_uuid(),
    full_name VARCHAR(100) NOT NULL,
    phone_number VARCHAR(15) NOT NULL UNIQUE,
    email VARCHAR(255) NOT NULL UNIQUE,
    password_hash VARCHAR(255) NOT NULL,
    status VARCHAR(20) NOT NULL DEFAULT 'active' CONSTRAINT chk_user_status CHECK (status IN ('active', 'inactive')),
    created_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP,
    last_login TIMESTAMPTZ
);

-- Table: otp_verifications
CREATE TABLE IF NOT EXISTS otp_verifications (
    id BIGSERIAL PRIMARY KEY,
    phone_number VARCHAR(15) NOT NULL,
    otp_hash VARCHAR(255) NOT NULL,
    purpose VARCHAR(50) NOT NULL DEFAULT 'forgot_password',
    expires_at TIMESTAMPTZ NOT NULL,
    attempt_count INT NOT NULL DEFAULT 0,
    is_verified BOOLEAN NOT NULL DEFAULT FALSE,
    created_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP
);

-- Table: refresh_tokens
CREATE TABLE IF NOT EXISTS refresh_tokens (
    id BIGSERIAL PRIMARY KEY,
    user_id BIGINT NOT NULL CONSTRAINT fk_refresh_tokens_user_id REFERENCES users(id) ON DELETE CASCADE,
    token_hash VARCHAR(255) NOT NULL UNIQUE,
    expires_at TIMESTAMPTZ NOT NULL,
    revoked BOOLEAN NOT NULL DEFAULT FALSE,
    created_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP
);

-- Indexes
CREATE INDEX IF NOT EXISTS idx_users_phone_number ON users(phone_number);
CREATE INDEX IF NOT EXISTS idx_users_email ON users(email);
CREATE INDEX IF NOT EXISTS idx_otp_verifications_phone_number_expires ON otp_verifications(phone_number, expires_at);
CREATE INDEX IF NOT EXISTS idx_refresh_tokens_token_hash ON refresh_tokens(token_hash);

-- PL/pgSQL Function: Rate Limiting
-- Returns TRUE if a phone number has requested more than or equal to 5 OTPs within the last hour.
CREATE OR REPLACE FUNCTION fn_check_otp_rate_limit(phone_number_val VARCHAR)
RETURNS BOOLEAN AS $$
DECLARE
    otp_count INT;
BEGIN
    SELECT COUNT(*) INTO otp_count
    FROM otp_verifications
    WHERE phone_number = phone_number_val
      AND created_at >= NOW() - INTERVAL '1 hour';
    
    IF otp_count >= 5 THEN
        RETURN TRUE;
    ELSE
        RETURN FALSE;
    END IF;
END;
$$ LANGUAGE plpgsql;

-- PL/pgSQL Procedure: Cleanup Expired OTPs
-- Deletes all expired OTP records.
CREATE OR REPLACE PROCEDURE proc_cleanup_expired_otps()
AS $$
BEGIN
    DELETE FROM otp_verifications
    WHERE expires_at < NOW();
END;
$$ LANGUAGE plpgsql;

-- PL/pgSQL Function: Verify & Increment OTP
-- Atomically checks latest OTP verification and manages attempts.
-- Returns 'SUCCESS', 'NOT_FOUND', 'EXPIRED', 'BLOCKED', or 'INVALID'.
CREATE OR REPLACE FUNCTION fn_verify_and_increment_otp(
    phone_number_val VARCHAR,
    otp_hash_val VARCHAR
)
RETURNS VARCHAR AS $$
DECLARE
    v_id BIGINT;
    v_otp_hash VARCHAR;
    v_expires_at TIMESTAMPTZ;
    v_attempt_count INT;
    v_is_verified BOOLEAN;
BEGIN
    -- Get the latest OTP request for this phone number
    SELECT id, otp_hash, expires_at, attempt_count, is_verified
    INTO v_id, v_otp_hash, v_expires_at, v_attempt_count, v_is_verified
    FROM otp_verifications
    WHERE phone_number = phone_number_val
    ORDER BY created_at DESC
    LIMIT 1;

    -- If no OTP requests exist or the latest is already verified
    IF v_id IS NULL OR v_is_verified = TRUE THEN
        RETURN 'NOT_FOUND';
    END IF;

    -- Check if it is expired
    IF v_expires_at < NOW() THEN
        RETURN 'EXPIRED';
    END IF;

    -- Check if it is already blocked (max 3 verification attempts)
    IF v_attempt_count >= 3 THEN
        RETURN 'BLOCKED';
    END IF;

    -- Validate hash
    IF v_otp_hash = otp_hash_val THEN
        UPDATE otp_verifications
        SET is_verified = TRUE,
            attempt_count = attempt_count + 1
        WHERE id = v_id;
        RETURN 'SUCCESS';
    ELSE
        UPDATE otp_verifications
        SET attempt_count = attempt_count + 1
        WHERE id = v_id;

        -- Recheck attempt count after incrementing
        IF v_attempt_count + 1 >= 3 THEN
            RETURN 'BLOCKED';
        END IF;

        RETURN 'INVALID';
    END IF;
END;
$$ LANGUAGE plpgsql;

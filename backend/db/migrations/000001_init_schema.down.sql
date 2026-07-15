DROP FUNCTION IF EXISTS fn_verify_and_increment_otp(VARCHAR, VARCHAR);
DROP PROCEDURE IF EXISTS proc_cleanup_expired_otps();
DROP FUNCTION IF EXISTS fn_check_otp_rate_limit(VARCHAR);

DROP INDEX IF EXISTS idx_refresh_tokens_token_hash;
DROP INDEX IF EXISTS idx_otp_verifications_phone_number_expires;
DROP INDEX IF EXISTS idx_users_email;
DROP INDEX IF EXISTS idx_users_phone_number;

DROP TABLE IF EXISTS refresh_tokens;
DROP TABLE IF EXISTS otp_verifications;
DROP TABLE IF EXISTS users;

DROP EXTENSION IF EXISTS "uuid-ossp";

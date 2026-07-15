# Antigravity - Premium SaaS Authentication & User Management Module

A production-ready, highly secure, and responsive Authentication & User Management module built using **Clean Architecture** on the backend and **Vue 3 Composition API** on the frontend. The module relies entirely on the user's mobile number as the primary identity key, features full OTP-based password recovery, and implements strict security rules like JWT rotation and reuse detection.

---

## 🏗️ Folder Structure

```
├── backend/                     # Go/Gin Clean Architecture Backend
│   ├── cmd/
│   │   └── api/
│   │       └── main.go          # Application Entrypoint & background workers
│   ├── db/
│   │   └── migrations/          # PostgreSQL PL/pgSQL & DDL Schema Migrations
│   │       ├── 000001_init_schema.up.sql
│   │       └── 000001_init_schema.down.sql
│   ├── internal/
│   │   ├── api/
│   │   │   ├── handlers/        # Gin controllers (JSON inputs, error mapping)
│   │   │   ├── middleware/      # JWT, CORS, sliding-window Rate Limiter
│   │   │   └── routes/          # API endpoint router mappings
│   │   ├── config/              # Env variable configurations
│   │   ├── database/            # DSN manager & automated raw migration runner
│   │   ├── dto/                 # Request/Response Data Transfer Objects
│   │   ├── models/              # GORM database schema models
│   │   ├── notifications/       # Extensible Notification Providers (Mock console)
│   │   ├── repository/          # PostgreSQL database access operations
│   │   ├── services/            # Core business workflows & transactional logic
│   │   └── utils/               # Hashing, Cryptography, and Format Validators
│   ├── .env                     # Local environment settings
│   ├── go.mod
│   └── go.sum
│
└── frontend/                    # Vue 3 Composition API Client
    ├── src/
    │   ├── assets/
    │   │   └── styles.css       # Premium SaaS vanilla CSS with HSL variables
    │   ├── components/
    │   │   └── Toast.vue        # Global animated Toast alert manager
    │   ├── router/
    │   │   └── index.js         # Navigation guards & GuestOnly/Auth routing
    │   ├── store/
    │   │   ├── auth.js          # Pinia Auth session & auto-refresh interceptors
    │   │   └── toast.js         # Transient messaging state manager
    │   ├── views/
    │   │   ├── Login.vue        # Mobile/Password Login page
    │   │   ├── Register.vue     # Registration form (Indian mobile, email validations)
    │   │   ├── ForgotPassword.vue # Forgot password OTP request
    │   │   ├── VerifyOtp.vue    # Splitted 6-digit box code verification
    │   │   ├── ResetPassword.vue # New Password input & strength checks
    │   │   └── Profile.vue      # Secured Member Dashboard
    │   ├── App.vue              # App template & Theme toggler
    │   └── main.js              # Scaffolder script
    ├── package.json
    └── vite.config.js
```

---

## 🗄️ Database Design (ER Diagram)

The PostgreSQL database relies on raw constraints, indexes for rapid query lookups, and specialized PL/pgSQL routines for transactional isolation.

```mermaid
erDiagram
    users ||--o{ refresh_tokens : has
    users {
        bigint id PK
        uuid uuid UK
        varchar full_name
        varchar phone_number UK
        varchar email UK
        varchar password_hash
        varchar status
        timestamp created_at
        timestamp updated_at
        timestamp last_login
    }
    otp_verifications {
        bigint id PK
        varchar phone_number
        varchar otp_hash
        varchar purpose
        timestamp expires_at
        int attempt_count
        boolean is_verified
        timestamp created_at
    }
    refresh_tokens {
        bigint id PK
        bigint user_id FK
        varchar token_hash UK
        timestamp expires_at
        boolean revoked
        timestamp created_at
    }
```

### PL/pgSQL Routines & Triggers
1. **`fn_check_otp_rate_limit(phone_number_val VARCHAR)`**: Restricts a single mobile number to a maximum of 5 OTP requests per hour.
2. **`fn_verify_and_increment_otp(phone_number_val VARCHAR, otp_hash_val VARCHAR)`**: Atomically checks the latest OTP, increments verification attempts, locks the OTP if attempts exceed 3, checks expiration, and updates `is_verified` to `TRUE`.
3. **`proc_cleanup_expired_otps()`**: Purges expired database OTPs, triggered every 1 minute by the backend background ticker.

---

## 🔐 Authentication Sequences

### 1. Account Login Flow
```mermaid
sequenceDiagram
    autonumber
    actor User
    participant Frontend as Vue 3 Client
    participant Backend as Go API Server
    participant DB as PostgreSQL

    User->>Frontend: Input credentials (Phone & Pass)
    Frontend->>Backend: POST /api/auth/login
    Backend->>DB: Query user by phone_number
    DB-->>Backend: User details
    alt User Not Found
        Backend-->>Frontend: 404 {"success": false, "message": "User not found."}
        Frontend-->>User: Toast: "User not found."
    else Invalid Password
        Backend-->>Frontend: 401 {"success": false, "message": "Invalid credentials."}
        Frontend-->>User: Toast: "Invalid credentials."
    else Account Inactive
        Backend-->>Frontend: 403 {"success": false, "message": "Account disabled."}
        Frontend-->>User: Toast: "Account disabled."
    else Credentials Valid
        Backend->>DB: Update last_login, Insert Refresh Token
        Backend-->>Frontend: 200 Success + AccessToken + RefreshToken + Profile
        Frontend->>Frontend: Save tokens & profile to Pinia/LocalStorage
        Frontend-->>User: Redirect to Profile Dashboard
    end
```

### 2. Forgot Password Recovery Flow (OTP Based)
```mermaid
sequenceDiagram
    autonumber
    actor User
    participant Frontend as Vue 3 Client
    participant Backend as Go API Server
    participant Notify as Mock SMS Service
    participant DB as PostgreSQL

    User->>Frontend: Enter Phone Number
    Frontend->>Backend: POST /api/auth/forgot-password
    Backend->>DB: Check if user exists & Check rate limits
    alt Validation Fails
        Backend-->>Frontend: Error Response (e.g. 404, 429)
        Frontend-->>User: Show error toast
    else Validation Succeeds
        Backend->>DB: Save hashed OTP (SHA-256) & set 5 min expiration
        Backend->>Notify: Send 6-digit OTP (prints to console log)
        Backend-->>Frontend: 200 Success ("OTP sent successfully")
        Frontend-->>User: Transition to Verify OTP screen (starts 60s cooldown)
    end

    User->>Frontend: Enter 6-digit OTP
    Frontend->>Backend: POST /api/auth/verify-otp
    Backend->>DB: Call PL/pgSQL fn_verify_and_increment_otp
    alt OTP matches & not expired/blocked
        DB-->>Backend: Returns 'SUCCESS'
        Backend-->>Frontend: 200 Success ("OTP verified")
        Frontend-->>User: Transition to Reset Password screen
    else Attempt count exceeds 3
        DB-->>Backend: Returns 'BLOCKED'
        Backend-->>Frontend: 403 Forbidden ("OTP blocked")
        Frontend-->>User: Show blocked toast
    end

    User->>Frontend: Input new password + OTP
    Frontend->>Backend: POST /api/auth/reset-password
    Backend->>DB: Verify verified OTP exists, Update password_hash, Consume OTP
    DB-->>Backend: Commit Transaction
    Backend-->>Frontend: 200 Success ("Password reset successfully")
    Frontend-->>User: Redirect to Login with success toast
```

---

## 📡 REST API Specifications

All endpoints use a unified JSON response format:
* **Error**: `{"success": false, "message": "Reason", "errors": ["Details"]}`
* **Success**: `{"success": true, "message": "Success message", "data": { ... }}`

| Method | Endpoint | Description | Headers |
|---|---|---|---|
| **POST** | `/api/auth/register` | Register new user. | None |
| **POST** | `/api/auth/login` | Login user, issues JWTs. | None |
| **POST** | `/api/auth/forgot-password` | Initiates OTP recovery. | None |
| **POST** | `/api/auth/verify-otp` | Validates recovery OTP. | None |
| **POST** | `/api/auth/reset-password` | Resets account password. | None |
| **POST** | `/api/auth/refresh-token` | Rotate expired Access Token. | None |
| **POST** | `/api/auth/logout` | Revokes the refresh token. | None |
| **GET** | `/api/auth/profile` | Fetches active user details. | `Authorization: Bearer <Access_Token>` |

---

## ⚙️ Environment Variables (`.env`)

Create a `.env` file under the `/backend` directory:
```env
PORT=8080
DB_HOST=localhost
DB_PORT=5432
DB_USER=postgres
DB_PASSWORD=postgres
DB_NAME=s_auth_db
DB_SSLMODE=disable
JWT_ACCESS_SECRET=your_jwt_access_token_secret_key_change_me_in_production
JWT_REFRESH_SECRET=your_jwt_refresh_token_secret_key_change_me_in_production
```

---

## 🚀 Setup & Execution Guide

### Database Setup
1. Create a PostgreSQL database called `s_auth_db`:
   ```sql
   CREATE DATABASE s_auth_db;
   ```
2. Enable UUID generation if using PostgreSQL < 13:
   ```sql
   CREATE EXTENSION IF NOT EXISTS "uuid-ossp";
   ```

### Running the Backend
1. Navigate to the backend directory:
   ```bash
   cd backend
   ```
2. Setup your `.env` variables.
3. Run the Go server (migrations will auto-apply):
   ```bash
   go run cmd/api/main.go
   ```
4. Check standard logs. The background worker will run every 1 minute to purge expired OTPs.

### Running the Frontend
1. Navigate to the frontend directory:
   ```bash
   cd frontend
   ```
2. Install npm dependencies:
   ```bash
   npm install
   ```
3. Run Vite dev server:
   ```bash
   npm run dev
   ```
4. Access the premium dark/light mode SaaS auth pages at `http://localhost:5173`.

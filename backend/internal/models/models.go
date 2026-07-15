package models

import (
	"time"
)

type User struct {
	ID           uint64     `gorm:"primaryKey;column:id" json:"id"`
	UUID         string     `gorm:"column:uuid;unique;default:gen_random_uuid()" json:"uuid"`
	FullName     string     `gorm:"column:full_name;not null" json:"full_name"`
	PhoneNumber  string     `gorm:"column:phone_number;unique;not null" json:"phone_number"`
	Email        string     `gorm:"column:email;unique;not null" json:"email"`
	PasswordHash string     `gorm:"column:password_hash;not null" json:"-"`
	Status       string     `gorm:"column:status;default:active;not null" json:"status"`
	CreatedAt    time.Time  `gorm:"column:created_at;default:CURRENT_TIMESTAMP" json:"created_at"`
	UpdatedAt    time.Time  `gorm:"column:updated_at;default:CURRENT_TIMESTAMP" json:"updated_at"`
	LastLogin    *time.Time `gorm:"column:last_login" json:"last_login"`
}

type OTPVerification struct {
	ID           uint64    `gorm:"primaryKey;column:id" json:"id"`
	PhoneNumber  string    `gorm:"column:phone_number;not null" json:"phone_number"`
	OTPHash      string    `gorm:"column:otp_hash;not null" json:"-"`
	Purpose      string    `gorm:"column:purpose;default:forgot_password;not null" json:"purpose"`
	ExpiresAt    time.Time `gorm:"column:expires_at;not null" json:"expires_at"`
	AttemptCount int       `gorm:"column:attempt_count;default:0;not null" json:"attempt_count"`
	IsVerified   bool      `gorm:"column:is_verified;default:false;not null" json:"is_verified"`
	CreatedAt    time.Time `gorm:"column:created_at;default:CURRENT_TIMESTAMP" json:"created_at"`
}

type RefreshToken struct {
	ID        uint64    `gorm:"primaryKey;column:id" json:"id"`
	UserID    uint64    `gorm:"column:user_id;not null" json:"user_id"`
	TokenHash string    `gorm:"column:token_hash;unique;not null" json:"token_hash"`
	ExpiresAt time.Time `gorm:"column:expires_at;not null" json:"expires_at"`
	Revoked   bool      `gorm:"column:revoked;default:false;not null" json:"revoked"`
	CreatedAt time.Time `gorm:"column:created_at;default:CURRENT_TIMESTAMP" json:"created_at"`
}

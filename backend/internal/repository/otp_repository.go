package repository

import (
	"backend/internal/models"

	"gorm.io/gorm"
)

type OTPRepository interface {
	Create(otp *models.OTPVerification) error
	CheckRateLimit(phone string) (bool, error)
	VerifyOTP(phone string, otpHash string) (string, error)
	DeleteExpiredOTPs() error
}

type otpRepository struct {
	db *gorm.DB
}

func NewOTPRepository(db *gorm.DB) OTPRepository {
	return &otpRepository{db: db}
}

func (r *otpRepository) Create(otp *models.OTPVerification) error {
	return r.db.Create(otp).Error
}

func (r *otpRepository) CheckRateLimit(phone string) (bool, error) {
	var exceeded bool
	err := r.db.Raw("SELECT fn_check_otp_rate_limit(?)", phone).Scan(&exceeded).Error
	if err != nil {
		return false, err
	}
	return exceeded, nil
}

func (r *otpRepository) VerifyOTP(phone string, otpHash string) (string, error) {
	var status string
	err := r.db.Raw("SELECT fn_verify_and_increment_otp(?, ?)", phone, otpHash).Scan(&status).Error
	if err != nil {
		return "", err
	}
	return status, nil
}

func (r *otpRepository) DeleteExpiredOTPs() error {
	return r.db.Exec("CALL proc_cleanup_expired_otps()").Error
}

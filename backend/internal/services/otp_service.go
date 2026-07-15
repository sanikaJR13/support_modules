package services

import (
	"errors"
	"log"
	"time"

	"backend/internal/models"
	"backend/internal/notifications"
	"backend/internal/repository"
	"backend/internal/utils"

	"gorm.io/gorm"
)

type OTPService interface {
	SendOTP(phone string) error
	VerifyOTP(phone, otp string) error
	ResetPassword(phone, otp, newPassword string) error
}

type otpService struct {
	userRepo     repository.UserRepository
	otpRepo      repository.OTPRepository
	db           *gorm.DB
	notifier     notifications.NotificationProvider
}

func NewOTPService(userRepo repository.UserRepository, otpRepo repository.OTPRepository, db *gorm.DB, notifier notifications.NotificationProvider) OTPService {
	return &otpService{
		userRepo: userRepo,
		otpRepo:  otpRepo,
		db:       db,
		notifier: notifier,
	}
}

func (s *otpService) SendOTP(phone string) error {
	phone = utils.NormalizePhoneNumber(phone)

	// 1. Verify user exists
	user, err := s.userRepo.FindByPhoneNumber(phone)
	if err != nil {
		return err
	}
	if user == nil {
		return errors.New("User not found.")
	}

	// 2. Check maximum OTP requests per hour (PL/pgSQL rate limit check)
	exceeded, err := s.otpRepo.CheckRateLimit(phone)
	if err != nil {
		return err
	}
	if exceeded {
		return errors.New("Maximum OTP requests per hour reached (limit: 5). Please try again later.")
	}

	// 3. Cool-down check: Resend after 60 seconds
	var recentOTP models.OTPVerification
	err = s.db.Where("phone_number = ? AND created_at > ?", phone, time.Now().Add(-60*time.Second)).
		Order("created_at DESC").First(&recentOTP).Error
	if err == nil && recentOTP.ID > 0 {
		return errors.New("Please wait 60 seconds before requesting another OTP.")
	}

	// 4. Generate 6-digit OTP
	otpCode, err := utils.GenerateRandomOTP()
	if err != nil {
		return err
	}

	// 5. Store OTP securely (SHA-256 hash)
	otpHash := utils.GenerateSHA256Hash(otpCode)
	expiresAt := time.Now().Add(5 * time.Minute)

	otpRecord := &models.OTPVerification{
		PhoneNumber: phone,
		OTPHash:     otpHash,
		Purpose:     "forgot_password",
		ExpiresAt:   expiresAt,
		AttemptCount: 0,
		IsVerified:   false,
	}

	if err := s.otpRepo.Create(otpRecord); err != nil {
		return err
	}

	// 6. Send OTP (Mock/Twilio/Fast2SMS notification)
	if err := s.notifier.SendOTP(phone, otpCode); err != nil {
		log.Printf("[OTP_SERVICE ERROR] Failed to send OTP to %s: %v", phone, err)
		return err
	}
	return nil
}

func (s *otpService) VerifyOTP(phone, otp string) error {
	phone = utils.NormalizePhoneNumber(phone)
	otpHash := utils.GenerateSHA256Hash(otp)

	// Call PL/pgSQL function to verify OTP and handle attempts
	status, err := s.otpRepo.VerifyOTP(phone, otpHash)
	if err != nil {
		return err
	}

	switch status {
	case "SUCCESS":
		return nil
	case "NOT_FOUND":
		return errors.New("OTP not found or already verified.")
	case "EXPIRED":
		return errors.New("OTP has expired.")
	case "BLOCKED":
		return errors.New("Too many verification attempts. OTP is blocked.")
	case "INVALID":
		return errors.New("Invalid OTP code.")
	default:
		return errors.New("OTP verification failed.")
	}
}

func (s *otpService) ResetPassword(phone, otp, newPassword string) error {
	phone = utils.NormalizePhoneNumber(phone)

	// 1. Password complexity check
	if !utils.ValidatePassword(newPassword) {
		return errors.New("Password must be at least 8 characters long and contain uppercase, lowercase, number, and special character.")
	}

	// 2. Locate the verified OTP for this phone number that hasn't expired yet
	var otpRecord models.OTPVerification
	err := s.db.Where("phone_number = ? AND is_verified = ? AND expires_at > ?", phone, true, time.Now()).
		Order("created_at DESC").First(&otpRecord).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return errors.New("OTP verification required before password reset.")
		}
		return err
	}

	// Verify that the OTP hash matches the one provided (additional security check)
	providedHash := utils.GenerateSHA256Hash(otp)
	if otpRecord.OTPHash != providedHash {
		return errors.New("Invalid OTP reference.")
	}

	// 3. Hash new password
	hashedPassword, err := utils.HashPassword(newPassword)
	if err != nil {
		return err
	}

	// Start a transaction to ensure atomic update & OTP consumption
	tx := s.db.Begin()
	if tx.Error != nil {
		return tx.Error
	}

	// 4. Update user's password
	if err := tx.Model(&models.User{}).
		Where("phone_number = ?", phone).
		Updates(map[string]interface{}{
			"password_hash": hashedPassword,
			"updated_at":    time.Now(),
		}).Error; err != nil {
		tx.Rollback()
		return err
	}

	// 5. Invalidate the OTP (delete it or mark it unverified/expired - deleting is safest for one-time use)
	if err := tx.Delete(&otpRecord).Error; err != nil {
		tx.Rollback()
		return err
	}

	return tx.Commit().Error
}

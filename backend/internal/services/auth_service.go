package services

import (
	"errors"
	"time"

	"backend/internal/config"
	"backend/internal/dto"
	"backend/internal/models"
	"backend/internal/repository"
	"backend/internal/utils"

	"gorm.io/gorm"
)

type AuthService interface {
	Register(req *dto.RegisterRequest) error
	Login(req *dto.LoginRequest) (*dto.LoginResponseData, error)
	RefreshToken(oldRefreshToken string) (*dto.LoginResponseData, error)
	Logout(refreshToken string) error
	GetProfile(userUUID string) (*dto.UserDTO, error)
}

type authService struct {
	userRepo  repository.UserRepository
	tokenRepo repository.RefreshTokenRepository
	db        *gorm.DB
	cfg       *config.Config
}

func NewAuthService(userRepo repository.UserRepository, tokenRepo repository.RefreshTokenRepository, db *gorm.DB, cfg *config.Config) AuthService {
	return &authService{
		userRepo:  userRepo,
		tokenRepo: tokenRepo,
		db:        db,
		cfg:       cfg,
	}
}

func (s *authService) Register(req *dto.RegisterRequest) error {
	// Normalize phone number
	phone := utils.NormalizePhoneNumber(req.PhoneNumber)

	// Validate inputs
	if !utils.ValidatePhoneNumber(phone) {
		return errors.New("Invalid phone number. Must be a valid 10-digit Indian mobile number.")
	}
	if !utils.ValidateEmail(req.Email) {
		return errors.New("Invalid email address format.")
	}
	if !utils.ValidatePassword(req.Password) {
		return errors.New("Password does not meet requirements. Minimum 8 characters, containing uppercase, lowercase, number, and special character.")
	}
	if req.Password != req.ConfirmPassword {
		return errors.New("Passwords do not match.")
	}

	// Check if phone number is unique
	existingUser, err := s.userRepo.FindByPhoneNumber(phone)
	if err != nil {
		return err
	}
	if existingUser != nil {
		return errors.New("Phone number already registered.")
	}

	// Check if email is unique
	existingEmail, err := s.userRepo.FindByEmail(req.Email)
	if err != nil {
		return err
	}
	if existingEmail != nil {
		return errors.New("Email address already registered.")
	}

	// Hash password
	hashedPassword, err := utils.HashPassword(req.Password)
	if err != nil {
		return err
	}

	// Create user
	user := &models.User{
		FullName:     req.FullName,
		PhoneNumber:  phone,
		Email:        req.Email,
		PasswordHash: hashedPassword,
		Status:       "active",
	}

	return s.userRepo.Create(user)
}

func (s *authService) Login(req *dto.LoginRequest) (*dto.LoginResponseData, error) {
	phone := utils.NormalizePhoneNumber(req.PhoneNumber)

	// Find user
	user, err := s.userRepo.FindByPhoneNumber(phone)
	if err != nil {
		return nil, err
	}
	if user == nil {
		return nil, errors.New("User not found.")
	}

	// Check password
	if !utils.CheckPasswordHash(req.Password, user.PasswordHash) {
		return nil, errors.New("Invalid credentials.")
	}

	// Check status
	if user.Status != "active" {
		return nil, errors.New("Account disabled.")
	}

	// Update last login
	if err := s.userRepo.UpdateLastLogin(user.ID); err != nil {
		return nil, err
	}

	// Generate Access Token (15 mins)
	accessToken, err := utils.GenerateJWT(user.UUID, user.FullName, user.PhoneNumber, user.Email, s.cfg.JWTAccessSecret, 15*time.Minute)
	if err != nil {
		return nil, err
	}

	// Generate Refresh Token (7 days)
	rawRefreshToken, err := utils.GenerateRandomToken()
	if err != nil {
		return nil, err
	}
	hashedRefreshToken := utils.GenerateSHA256Hash(rawRefreshToken)

	refreshTokenRecord := &models.RefreshToken{
		UserID:    user.ID,
		TokenHash: hashedRefreshToken,
		ExpiresAt: time.Now().Add(7 * 24 * time.Hour),
		Revoked:   false,
	}

	if err := s.tokenRepo.Create(refreshTokenRecord); err != nil {
		return nil, err
	}

	return &dto.LoginResponseData{
		User: dto.UserDTO{
			UUID:        user.UUID,
			FullName:    user.FullName,
			PhoneNumber: user.PhoneNumber,
			Email:       user.Email,
			Status:      user.Status,
		},
		AccessToken:  accessToken,
		RefreshToken: rawRefreshToken,
	}, nil
}

func (s *authService) RefreshToken(oldRefreshToken string) (*dto.LoginResponseData, error) {
	hashedToken := utils.GenerateSHA256Hash(oldRefreshToken)

	// Find token in db
	tokenRecord, err := s.tokenRepo.FindByHash(hashedToken)
	if err != nil {
		return nil, err
	}
	if tokenRecord == nil {
		return nil, errors.New("Invalid or expired session. Please log in again.")
	}

	// Reuse detection: If token is revoked, someone is attempting to reuse a token.
	// Revoke ALL tokens for this user.
	if tokenRecord.Revoked {
		s.tokenRepo.RevokeAllForUser(tokenRecord.UserID)
		return nil, errors.New("Session compromised. Security warning triggered, please log in again.")
	}

	// Check expiration
	if tokenRecord.ExpiresAt.Before(time.Now()) {
		return nil, errors.New("Session expired. Please log in again.")
	}

	// Get User info
	var user models.User
	if err := s.db.First(&user, tokenRecord.UserID).Error; err != nil {
		return nil, errors.New("User not found.")
	}

	if user.Status != "active" {
		return nil, errors.New("Account disabled.")
	}

	// Revoke old token (Rotation)
	if err := s.tokenRepo.Revoke(hashedToken); err != nil {
		return nil, err
	}

	// Generate new access token
	newAccessToken, err := utils.GenerateJWT(user.UUID, user.FullName, user.PhoneNumber, user.Email, s.cfg.JWTAccessSecret, 15*time.Minute)
	if err != nil {
		return nil, err
	}

	// Generate new refresh token
	newRawRefreshToken, err := utils.GenerateRandomToken()
	if err != nil {
		return nil, err
	}
	newHashedRefreshToken := utils.GenerateSHA256Hash(newRawRefreshToken)

	newRefreshTokenRecord := &models.RefreshToken{
		UserID:    user.ID,
		TokenHash: newHashedRefreshToken,
		ExpiresAt: time.Now().Add(7 * 24 * time.Hour),
		Revoked:   false,
	}

	if err := s.tokenRepo.Create(newRefreshTokenRecord); err != nil {
		return nil, err
	}

	return &dto.LoginResponseData{
		User: dto.UserDTO{
			UUID:        user.UUID,
			FullName:    user.FullName,
			PhoneNumber: user.PhoneNumber,
			Email:       user.Email,
			Status:      user.Status,
		},
		AccessToken:  newAccessToken,
		RefreshToken: newRawRefreshToken,
	}, nil
}

func (s *authService) Logout(refreshToken string) error {
	hashedToken := utils.GenerateSHA256Hash(refreshToken)
	return s.tokenRepo.Revoke(hashedToken)
}

func (s *authService) GetProfile(userUUID string) (*dto.UserDTO, error) {
	var user models.User
	err := s.db.Where("uuid = ?", userUUID).First(&user).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, errors.New("User not found.")
		}
		return nil, err
	}

	return &dto.UserDTO{
		UUID:        user.UUID,
		FullName:    user.FullName,
		PhoneNumber: user.PhoneNumber,
		Email:       user.Email,
		Status:      user.Status,
	}, nil
}

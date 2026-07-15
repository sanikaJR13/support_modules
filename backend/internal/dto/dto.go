package dto

// Standard JSON Response Format
type APIResponse struct {
	Success bool        `json:"success"`
	Message string      `json:"message"`
	Errors  []string    `json:"errors,omitempty"`
	Data    interface{} `json:"data,omitempty"`
}

// User Registration Request DTO
type RegisterRequest struct {
	FullName        string `json:"full_name" binding:"required"`
	PhoneNumber     string `json:"phone_number" binding:"required"`
	Email           string `json:"email" binding:"required,email"`
	Password        string `json:"password" binding:"required,min=8"`
	ConfirmPassword string `json:"confirm_password" binding:"required"`
}

// User Login Request DTO
type LoginRequest struct {
	PhoneNumber string `json:"phone_number" binding:"required"`
	Password    string `json:"password" binding:"required"`
}

// Login Response Data DTO
type LoginResponseData struct {
	User         UserDTO `json:"user"`
	AccessToken  string  `json:"access_token"`
	RefreshToken string  `json:"refresh_token"`
}

// User Profile Information DTO
type UserDTO struct {
	UUID        string `json:"uuid"`
	FullName    string `json:"full_name"`
	PhoneNumber string `json:"phone_number"`
	Email       string `json:"email"`
	Status      string `json:"status"`
}

// Forgot Password Request DTO
type ForgotPasswordRequest struct {
	PhoneNumber string `json:"phone_number" binding:"required"`
}

// Verify OTP Request DTO
type VerifyOTPRequest struct {
	PhoneNumber string `json:"phone_number" binding:"required"`
	OTP         string `json:"otp" binding:"required,len=6"`
}

// Reset Password Request DTO
type ResetPasswordRequest struct {
	PhoneNumber     string `json:"phone_number" binding:"required"`
	OTP             string `json:"otp" binding:"required,len=6"`
	NewPassword     string `json:"new_password" binding:"required,min=8"`
	ConfirmPassword string `json:"confirm_password" binding:"required"`
}

// Refresh Token Request DTO
type RefreshTokenRequest struct {
	RefreshToken string `json:"refresh_token" binding:"required"`
}

// Logout Request DTO
type LogoutRequest struct {
	RefreshToken string `json:"refresh_token" binding:"required"`
}

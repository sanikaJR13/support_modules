package handlers

import (
	"net/http"

	"backend/internal/dto"
	"backend/internal/services"

	"github.com/gin-gonic/gin"
)

type AuthHandler struct {
	authService services.AuthService
	otpService  services.OTPService
}

func NewAuthHandler(authService services.AuthService, otpService services.OTPService) *AuthHandler {
	return &AuthHandler{
		authService: authService,
		otpService:  otpService,
	}
}

// Helper to send error response
func sendError(c *gin.Context, status int, message string, errs ...string) {
	c.JSON(status, dto.APIResponse{
		Success: false,
		Message: message,
		Errors:  errs,
	})
}

// Helper to send success response
func sendSuccess(c *gin.Context, status int, message string, data interface{}) {
	c.JSON(status, dto.APIResponse{
		Success: true,
		Message: message,
		Data:    data,
	})
}

func (h *AuthHandler) Register(c *gin.Context) {
	var req dto.RegisterRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		sendError(c, http.StatusBadRequest, "Invalid request body.", err.Error())
		return
	}

	if err := h.authService.Register(&req); err != nil {
		sendError(c, http.StatusBadRequest, err.Error())
		return
	}

	sendSuccess(c, http.StatusCreated, "Registration successful. You can now login.", nil)
}

func (h *AuthHandler) Login(c *gin.Context) {
	var req dto.LoginRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		sendError(c, http.StatusBadRequest, "Invalid request body.", err.Error())
		return
	}

	res, err := h.authService.Login(&req)
	if err != nil {
		// Map specific business logic messages to keep frontend handling simple
		if err.Error() == "User not found." {
			sendError(c, http.StatusNotFound, err.Error())
			return
		}
		if err.Error() == "Invalid credentials." {
			sendError(c, http.StatusUnauthorized, err.Error())
			return
		}
		if err.Error() == "Account disabled." {
			sendError(c, http.StatusForbidden, err.Error())
			return
		}
		sendError(c, http.StatusBadRequest, err.Error())
		return
	}

	sendSuccess(c, http.StatusOK, "Login successful.", res)
}

func (h *AuthHandler) ForgotPassword(c *gin.Context) {
	var req dto.ForgotPasswordRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		sendError(c, http.StatusBadRequest, "Invalid request body.", err.Error())
		return
	}

	if err := h.otpService.SendOTP(req.PhoneNumber); err != nil {
		if err.Error() == "User not found." {
			sendError(c, http.StatusNotFound, err.Error())
			return
		}
		sendError(c, http.StatusBadRequest, err.Error())
		return
	}

	sendSuccess(c, http.StatusOK, "OTP sent successfully to your mobile number.", nil)
}

func (h *AuthHandler) VerifyOTP(c *gin.Context) {
	var req dto.VerifyOTPRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		sendError(c, http.StatusBadRequest, "Invalid request body.", err.Error())
		return
	}

	if err := h.otpService.VerifyOTP(req.PhoneNumber, req.OTP); err != nil {
		if err.Error() == "Too many verification attempts. OTP is blocked." {
			sendError(c, http.StatusForbidden, err.Error())
			return
		}
		sendError(c, http.StatusBadRequest, err.Error())
		return
	}

	sendSuccess(c, http.StatusOK, "OTP verified successfully. You can now reset your password.", nil)
}

func (h *AuthHandler) ResetPassword(c *gin.Context) {
	var req dto.ResetPasswordRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		sendError(c, http.StatusBadRequest, "Invalid request body.", err.Error())
		return
	}

	if req.NewPassword != req.ConfirmPassword {
		sendError(c, http.StatusBadRequest, "Passwords do not match.")
		return
	}

	if err := h.otpService.ResetPassword(req.PhoneNumber, req.OTP, req.NewPassword); err != nil {
		sendError(c, http.StatusBadRequest, err.Error())
		return
	}

	sendSuccess(c, http.StatusOK, "Password reset successfully. You can now login with your new password.", nil)
}

func (h *AuthHandler) RefreshToken(c *gin.Context) {
	var req dto.RefreshTokenRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		sendError(c, http.StatusBadRequest, "Invalid request body.", err.Error())
		return
	}

	res, err := h.authService.RefreshToken(req.RefreshToken)
	if err != nil {
		sendError(c, http.StatusUnauthorized, err.Error())
		return
	}

	sendSuccess(c, http.StatusOK, "Token refreshed successfully.", res)
}

func (h *AuthHandler) Logout(c *gin.Context) {
	var req dto.LogoutRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		sendError(c, http.StatusBadRequest, "Invalid request body.", err.Error())
		return
	}

	if err := h.authService.Logout(req.RefreshToken); err != nil {
		sendError(c, http.StatusBadRequest, err.Error())
		return
	}

	sendSuccess(c, http.StatusOK, "Logged out successfully.", nil)
}

func (h *AuthHandler) GetProfile(c *gin.Context) {
	userUUID, exists := c.Get("user_uuid")
	if !exists {
		sendError(c, http.StatusUnauthorized, "User session not found.")
		return
	}

	res, err := h.authService.GetProfile(userUUID.(string))
	if err != nil {
		sendError(c, http.StatusNotFound, err.Error())
		return
	}

	sendSuccess(c, http.StatusOK, "Profile fetched successfully.", res)
}

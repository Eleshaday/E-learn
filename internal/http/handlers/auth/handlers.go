package auth

import (
	"context"
	"errors"
	"net/http"
	"time"

	"github.com/example/elearning-go/internal/config"
	"github.com/example/elearning-go/internal/di"
	"github.com/example/elearning-go/internal/domain/user"
	"github.com/example/elearning-go/internal/http/middleware"
	"github.com/example/elearning-go/internal/logger"
	authservice "github.com/example/elearning-go/internal/service/auth"
	"github.com/gin-gonic/gin"
	"go.mongodb.org/mongo-driver/bson/primitive"
)

// Handler bundles dependencies required by auth handlers.
type Handler struct {
	cfg  *config.Config
	log  logger.Logger
	auth *authservice.Service
}

// RegisterRoutes wires auth endpoints preserving Node parity.
func RegisterRoutes(router *gin.RouterGroup, c *di.Container) {
	h := &Handler{
		cfg:  c.Config,
		log:  c.Logger,
		auth: c.AuthService,
	}

	// Public routes
	router.POST("/sendotp", h.sendOTP)
	router.POST("/signup", h.signup)
	router.POST("/login", h.login)
	router.POST("/reset-password-token", h.resetPasswordToken)
	router.POST("/reset-password", h.resetPassword)

	// Protected routes (require authentication)
	router.POST("/changepassword", middleware.AuthMiddleware(c.Config.JWT.Secret), h.changePassword)
}

type sendOTPRequest struct {
	Email string `json:"email" binding:"required,email"`
}

func (h *Handler) sendOTP(c *gin.Context) {
	var req sendOTPRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"success": false, "message": "invalid payload"})
		return
	}

	ctx, cancel := context.WithTimeout(c.Request.Context(), 5*time.Second)
	defer cancel()

	if err := h.auth.SendOTP(ctx, req.Email); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"success": false, "message": "could not send otp"})
		return
	}

	// TODO: integrate Resend email client to deliver the OTP to the user.

	c.JSON(http.StatusOK, gin.H{"success": true, "message": "OTP sent successfully"})
}

type signupRequest struct {
	FirstName   string           `json:"firstName" binding:"required"`
	LastName    string           `json:"lastName" binding:"required"`
	Email       string           `json:"email" binding:"required,email"`
	Password    string           `json:"password" binding:"required"`
	AccountType user.AccountType `json:"accountType" binding:"required"`
}

func (h *Handler) signup(c *gin.Context) {
	var req signupRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"success": false, "message": "invalid payload"})
		return
	}

	ctx, cancel := context.WithTimeout(c.Request.Context(), 5*time.Second)
	defer cancel()

	in := authservice.SignupInput{
		FirstName:   req.FirstName,
		LastName:    req.LastName,
		Email:       req.Email,
		Password:    req.Password,
		AccountType: req.AccountType,
	}

	if err := h.auth.Signup(ctx, in); err != nil {
		if errors.Is(err, authservice.ErrUserExists) {
			c.JSON(http.StatusBadRequest, gin.H{"success": false, "message": "user already exists"})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"success": false, "message": "could not create user"})
		return
	}

	c.JSON(http.StatusCreated, gin.H{"success": true, "message": "user created successfully"})
}

type loginRequest struct {
	Email    string `json:"email" binding:"required,email"`
	Password string `json:"password" binding:"required"`
}

func (h *Handler) login(c *gin.Context) {
	var req loginRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"success": false, "message": "invalid payload"})
		return
	}

	ctx, cancel := context.WithTimeout(c.Request.Context(), 5*time.Second)
	defer cancel()

	token, err := h.auth.Login(ctx, req.Email, req.Password)
	if err != nil {
		if errors.Is(err, authservice.ErrInvalidCredentials) {
			c.JSON(http.StatusUnauthorized, gin.H{"success": false, "message": "invalid credentials"})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"success": false, "message": "could not login"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"success": true, "token": token})
}

type changePasswordRequest struct {
	OldPassword string `json:"oldPassword" binding:"required"`
	NewPassword string `json:"newPassword" binding:"required"`
}

func (h *Handler) changePassword(c *gin.Context) {
	var req changePasswordRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"success": false, "message": "invalid payload"})
		return
	}

	userIDVal, exists := c.Get("userId")
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{"success": false, "message": "unauthorized"})
		return
	}

	userID, err := primitive.ObjectIDFromHex(userIDVal.(string))
	if err != nil {
		c.JSON(http.StatusUnauthorized, gin.H{"success": false, "message": "unauthorized"})
		return
	}

	ctx, cancel := context.WithTimeout(c.Request.Context(), 5*time.Second)
	defer cancel()

	if err := h.auth.ChangePassword(ctx, userID, req.OldPassword, req.NewPassword); err != nil {
		switch {
		case errors.Is(err, authservice.ErrUnauthorized):
			c.JSON(http.StatusUnauthorized, gin.H{"success": false, "message": "unauthorized"})
		case errors.Is(err, authservice.ErrInvalidCredentials):
			c.JSON(http.StatusBadRequest, gin.H{"success": false, "message": "old password is incorrect"})
		default:
			c.JSON(http.StatusInternalServerError, gin.H{"success": false, "message": "could not change password"})
		}
		return
	}

	c.JSON(http.StatusOK, gin.H{"success": true, "message": "password changed successfully"})
}

type resetPasswordTokenRequest struct {
	Email string `json:"email" binding:"required,email"`
}

func (h *Handler) resetPasswordToken(c *gin.Context) {
	var req resetPasswordTokenRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"success": false, "message": "invalid payload"})
		return
	}

	ctx, cancel := context.WithTimeout(c.Request.Context(), 5*time.Second)
	defer cancel()

	if err := h.auth.RequestPasswordReset(ctx, req.Email); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"success": false, "message": "could not process request"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"success": true, "message": "if the email exists, a reset link has been sent"})
}

type resetPasswordRequest struct {
	Token       string `json:"token" binding:"required"`
	NewPassword string `json:"password" binding:"required"`
}

func (h *Handler) resetPassword(c *gin.Context) {
	var req resetPasswordRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"success": false, "message": "invalid payload"})
		return
	}

	ctx, cancel := context.WithTimeout(c.Request.Context(), 5*time.Second)
	defer cancel()

	if err := h.auth.ResetPassword(ctx, req.Token, req.NewPassword); err != nil {
		if errors.Is(err, authservice.ErrInvalidOrExpiredTok) {
			c.JSON(http.StatusBadRequest, gin.H{"success": false, "message": "invalid or expired token"})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"success": false, "message": "could not reset password"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"success": true, "message": "password reset successfully"})
}

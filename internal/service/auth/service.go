package auth

import (
	"context"
	"errors"
	"time"

	"github.com/example/elearning-go/internal/config"
	"github.com/example/elearning-go/internal/domain/otp"
	"github.com/example/elearning-go/internal/domain/user"
	"github.com/example/elearning-go/internal/logger"
	"github.com/example/elearning-go/internal/utils/password"
	"github.com/golang-jwt/jwt/v5"
	"go.mongodb.org/mongo-driver/bson/primitive"
)

var (
	ErrUserExists          = errors.New("user already exists")
	ErrInvalidCredentials  = errors.New("invalid credentials")
	ErrUnauthorized        = errors.New("unauthorized")
	ErrInvalidOrExpiredTok = errors.New("invalid or expired token")
)

// Service encapsulates auth-related business logic.
type Service struct {
	cfg        *config.Config
	log        logger.Logger
	users      user.Repository
	otpService *otp.Service
}

// NewService constructs an auth Service.
func NewService(cfg *config.Config, log logger.Logger, users user.Repository, otpService *otp.Service) *Service {
	return &Service{
		cfg:        cfg,
		log:        log,
		users:      users,
		otpService: otpService,
	}
}

func (s *Service) SendOTP(ctx context.Context, email string) error {
	_, err := s.otpService.Create(ctx, email)
	if err != nil {
		s.log.Error("failed to create otp", logger.FieldError(err))
		return err
	}
	return nil
}

type SignupInput struct {
	FirstName   string
	LastName    string
	Email       string
	Password    string
	AccountType user.AccountType
}

func (s *Service) Signup(ctx context.Context, in SignupInput) error {
	count, err := s.users.CountByEmail(ctx, in.Email)
	if err != nil {
		s.log.Error("failed to check existing user", logger.FieldError(err))
		return err
	}
	if count > 0 {
		return ErrUserExists
	}

	hash, err := password.Hash(in.Password)
	if err != nil {
		s.log.Error("failed to hash password", logger.FieldError(err))
		return err
	}

	now := time.Now().UTC()
	u := &user.User{
		ID:           primitive.NewObjectID(),
		FirstName:    in.FirstName,
		LastName:     in.LastName,
		Email:        in.Email,
		PasswordHash: hash,
		AccountType:  in.AccountType,
		Active:       true,
		Approved:     true,
		CreatedAt:    now,
		UpdatedAt:    now,
	}

	if err := s.users.Create(ctx, u); err != nil {
		s.log.Error("failed to insert user", logger.FieldError(err))
		return err
	}
	return nil
}

func (s *Service) Login(ctx context.Context, email, plainPassword string) (string, error) {
	u, err := s.users.FindByEmail(ctx, email)
	if err != nil {
		s.log.Error("failed to find user", logger.FieldError(err))
		return "", ErrInvalidCredentials
	}

	if err := password.Compare(u.PasswordHash, plainPassword); err != nil {
		return "", ErrInvalidCredentials
	}

	token, err := s.generateJWT(u)
	if err != nil {
		s.log.Error("failed to generate jwt", logger.FieldError(err))
		return "", err
	}
	return token, nil
}

func (s *Service) ChangePassword(ctx context.Context, userID primitive.ObjectID, oldPassword, newPassword string) error {
	u, err := s.users.FindByID(ctx, userID)
	if err != nil {
		return ErrUnauthorized
	}

	if err := password.Compare(u.PasswordHash, oldPassword); err != nil {
		return ErrInvalidCredentials
	}

	newHash, err := password.Hash(newPassword)
	if err != nil {
		s.log.Error("failed to hash new password", logger.FieldError(err))
		return err
	}

	if err := s.users.UpdatePasswordAndClearTokens(ctx, u.ID, newHash); err != nil {
		s.log.Error("failed to update password", logger.FieldError(err))
		return err
	}
	return nil
}

func (s *Service) RequestPasswordReset(ctx context.Context, email string) error {
	u, err := s.users.FindByEmail(ctx, email)
	if err != nil {
		// Do not leak existence; treat as success to caller.
		return nil
	}

	resetToken := primitive.NewObjectID().Hex()
	expires := time.Now().Add(1 * time.Hour).UTC()

	if err := s.users.SetResetToken(ctx, u.ID, resetToken, expires); err != nil {
		s.log.Error("failed to set reset token", logger.FieldError(err))
		return err
	}

	// TODO: send reset email via Resend using resetToken.
	return nil
}

func (s *Service) ResetPassword(ctx context.Context, token, newPassword string) error {
	now := time.Now().UTC()
	u, err := s.users.FindByResetToken(ctx, token, now)
	if err != nil {
		return ErrInvalidOrExpiredTok
	}

	newHash, err := password.Hash(newPassword)
	if err != nil {
		s.log.Error("failed to hash reset password", logger.FieldError(err))
		return err
	}

	if err := s.users.UpdatePasswordAndClearTokens(ctx, u.ID, newHash); err != nil {
		s.log.Error("failed to update password on reset", logger.FieldError(err))
		return err
	}

	return nil
}

func (s *Service) generateJWT(u *user.User) (string, error) {
	now := time.Now().UTC()
	exp := now.Add(time.Duration(s.cfg.JWT.Expiration) * time.Hour)

	claims := jwt.MapClaims{
		"sub":         u.ID.Hex(),
		"email":       u.Email,
		"accountType": string(u.AccountType),
		"exp":         exp.Unix(),
		"iat":         now.Unix(),
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	return token.SignedString([]byte(s.cfg.JWT.Secret))
}

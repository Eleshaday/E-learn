package di

import (
	"github.com/Eleshaday/E-learn/internal/config"
	"github.com/Eleshaday/E-learn/internal/domain/otp"
	"github.com/Eleshaday/E-learn/internal/domain/user"
	"github.com/Eleshaday/E-learn/internal/logger"
	mongorepo "github.com/Eleshaday/E-learn/internal/repository/mongo"
	authservice "github.com/Eleshaday/E-learn/internal/service/auth"
	"go.mongodb.org/mongo-driver/mongo"
)

// Container aggregates shared dependencies for handlers/services.
type Container struct {
	Config      *config.Config
	Logger      logger.Logger
	Mongo       *mongo.Client
	UserRepo    user.Repository
	OTPService  *otp.Service
	AuthService *authservice.Service
}

// New constructs a Container from the core application dependencies.
func New(cfg *config.Config, log logger.Logger, mongoClient *mongo.Client) *Container {
	db := mongoClient.Database(cfg.Mongo.DBName)

	userRepo := mongorepo.NewUserRepository(db)
	otpSvc := otp.NewService(db)
	authSvc := authservice.NewService(cfg, log, userRepo, otpSvc)

	return &Container{
		Config:      cfg,
		Logger:      log,
		Mongo:       mongoClient,
		UserRepo:    userRepo,
		OTPService:  otpSvc,
		AuthService: authSvc,
	}
}

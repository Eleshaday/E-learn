package config

import (
	"fmt"
	"strings"

	"github.com/spf13/viper"
)

// Config captures application level configuration values mapped from env.
type Config struct {
	Name string
	Host string
	Port int
	Env  string

	Mongo struct {
		URI      string
		DBName   string
		TimeoutS int
	}

	JWT struct {
		Secret     string
		Expiration int // hours
	}

	Cloudinary struct {
		CloudName string
		APIKey    string
		APISecret string
		Folder    string
	}

	Stripe struct {
		SecretKey string
		Currency  string
	}

	Resend struct {
		APIKey string
		From   string
	}

	Frontend struct {
		URL string
	}
}

// Load reads configuration from .env (optional) and environment variables.
func Load() (*Config, error) {
	v := viper.New()
	v.SetConfigName(".env")
	v.SetConfigType("env")
	v.AddConfigPath(".")
	v.AddConfigPath("..")
	v.AddConfigPath("../../")
	v.AddConfigPath("../../..")
	v.SetEnvKeyReplacer(strings.NewReplacer(".", "_"))
	v.AutomaticEnv()

	_ = v.ReadInConfig()

	cfg := &Config{}
	cfg.Name = v.GetString("APP_NAME")
	if cfg.Name == "" {
		cfg.Name = "elearning-api"
	}
	cfg.Host = v.GetString("HOST")
	if cfg.Host == "" {
		cfg.Host = "0.0.0.0"
	}
	cfg.Port = v.GetInt("PORT")
	if cfg.Port == 0 {
		cfg.Port = 8080
	}
	cfg.Env = strings.ToLower(v.GetString("NODE_ENV"))
	if cfg.Env == "" {
		cfg.Env = "development"
	}

	cfg.Mongo.URI = firstNonEmpty(
		v.GetString("MONGODB_URL"),
		v.GetString("DATABASE_URL"),
		v.GetString("MONGO_URI"),
	)
	if cfg.Mongo.URI == "" {
		cfg.Mongo.URI = "mongodb://127.0.0.1:27017/elearn-dev"
	}
	cfg.Mongo.DBName = v.GetString("MONGODB_DB")
	if cfg.Mongo.DBName == "" {
		cfg.Mongo.DBName = "elearn"
	}
	cfg.Mongo.TimeoutS = v.GetInt("MONGO_TIMEOUT_SECONDS")
	if cfg.Mongo.TimeoutS == 0 {
		// Default aligns with database.Connect default timeout.
		cfg.Mongo.TimeoutS = 15
	}

	cfg.JWT.Secret = v.GetString("JWT_SECRET")
	cfg.JWT.Expiration = v.GetInt("JWT_EXPIRATION_HOURS")
	if cfg.JWT.Expiration == 0 {
		cfg.JWT.Expiration = 24
	}

	cfg.Cloudinary.CloudName = firstNonEmpty(
		v.GetString("CLOUDINARY_CLOUD_NAME"),
		v.GetString("CLOUD_NAME"),
	)
	cfg.Cloudinary.APIKey = firstNonEmpty(
		v.GetString("CLOUDINARY_API_KEY"),
		v.GetString("API_KEY"),
	)
	cfg.Cloudinary.APISecret = firstNonEmpty(
		v.GetString("CLOUDINARY_API_SECRET"),
		v.GetString("API_SECRET"),
	)
	cfg.Cloudinary.Folder = firstNonEmpty(
		v.GetString("CLOUDINARY_FOLDER"),
		v.GetString("FOLDER_NAME"),
		"elearn",
	)

	cfg.Stripe.SecretKey = v.GetString("STRIPE_SECRET_KEY")
	cfg.Stripe.Currency = firstNonEmpty(
		v.GetString("PAYMENT_CURRENCY"),
		"usd",
	)

	cfg.Resend.APIKey = v.GetString("RESEND_API_KEY")
	cfg.Resend.From = v.GetString("RESEND_FROM_EMAIL")

	cfg.Frontend.URL = firstNonEmpty(
		v.GetString("FRONTEND_URL"),
		"http://localhost:5173",
	)

	if cfg.JWT.Secret == "" {
		return nil, fmt.Errorf("JWT_SECRET must be set")
	}

	return cfg, nil
}

func firstNonEmpty(values ...string) string {
	for _, v := range values {
		if strings.TrimSpace(v) != "" {
			return v
		}
	}
	return ""
}

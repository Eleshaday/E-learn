package otp

import (
	"context"
	"fmt"
	"time"

	"github.com/Eleshaday/E-learn/internal/utils/random"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo"
)

const otpLength = 6

// Service encapsulates OTP creation and validation.
type Service struct {
	Collection *mongo.Collection
}

// NewService constructs a Service bound to the given Mongo collection.
func NewService(db *mongo.Database) *Service {
	return &Service{
		Collection: db.Collection("otps"),
	}
}

// Create stores a new OTP document enforcing uniqueness of the code.
func (s *Service) Create(ctx context.Context, email string) (*OTP, error) {
	code, err := s.generateUniqueCode(ctx)
	if err != nil {
		return nil, err
	}

	doc := OTP{
		ID:        primitive.NewObjectID(),
		Email:     email,
		Code:      code,
		CreatedAt: time.Now().UTC(),
	}

	if _, err := s.Collection.InsertOne(ctx, doc); err != nil {
		return nil, err
	}

	return &doc, nil
}

// Validate checks whether the provided code is valid for the email.
func (s *Service) Validate(ctx context.Context, email, code string) (bool, error) {
	filter := bson.M{"email": email, "otp": code}
	count, err := s.Collection.CountDocuments(ctx, filter)
	if err != nil {
		return false, err
	}
	return count > 0, nil
}

// Consume deletes OTP documents for the provided email.
func (s *Service) Consume(ctx context.Context, email string) error {
	_, err := s.Collection.DeleteMany(ctx, bson.M{"email": email})
	return err
}

func (s *Service) generateUniqueCode(ctx context.Context) (string, error) {
	for attempts := 0; attempts < 5; attempts++ {
		code, err := random.NumericOTP(otpLength)
		if err != nil {
			return "", err
		}

		count, err := s.Collection.CountDocuments(ctx, bson.M{"otp": code})
		if err != nil {
			return "", err
		}

		if count == 0 {
			return code, nil
		}
	}
	return "", fmt.Errorf("unable to generate unique otp after 5 attempts")
}

package otp

import (
	"time"

	"go.mongodb.org/mongo-driver/bson/primitive"
)

// OTP represents an email verification code with TTL.
type OTP struct {
	ID        primitive.ObjectID `bson:"_id,omitempty" json:"id"`
	Email     string             `bson:"email" json:"email"`
	Code      string             `bson:"otp" json:"otp"`
	CreatedAt time.Time          `bson:"createdAt" json:"createdAt"`
}

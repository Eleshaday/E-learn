package user

import (
	"context"
	"time"

	"go.mongodb.org/mongo-driver/bson/primitive"
)

// AccountType enumerates supported roles.
type AccountType string

const (
	AccountTypeAdmin      AccountType = "Admin"
	AccountTypeInstructor AccountType = "Instructor"
	AccountTypeStudent    AccountType = "Student"
)

// User maps to the Mongo user document.
type User struct {
	ID                       primitive.ObjectID   `bson:"_id,omitempty" json:"id"`
	FirstName                string               `bson:"firstName" json:"firstName"`
	LastName                 string               `bson:"lastName" json:"lastName"`
	Email                    string               `bson:"email" json:"email"`
	PasswordHash             string               `bson:"password" json:"-"`
	AccountType              AccountType          `bson:"accountType" json:"accountType"`
	Active                   bool                 `bson:"active" json:"active"`
	Approved                 bool                 `bson:"approved" json:"approved"`
	AdditionalDetailsID      primitive.ObjectID   `bson:"additionalDetails" json:"profileId"`
	Courses                  []primitive.ObjectID `bson:"courses" json:"courses"`
	Image                    string               `bson:"image" json:"image"`
	Token                    string               `bson:"token,omitempty" json:"-"`
	ResetPasswordTokenExpiry *time.Time           `bson:"resetPasswordTokenExpires,omitempty" json:"-"`
	CourseProgress           []primitive.ObjectID `bson:"courseProgress" json:"courseProgress"`
	CreatedAt                time.Time            `bson:"createdAt" json:"createdAt"`
	UpdatedAt                time.Time            `bson:"updatedAt" json:"updatedAt"`
}

// Repository defines the persistence operations needed by auth and user flows.
type Repository interface {
	Create(ctx context.Context, u *User) error
	CountByEmail(ctx context.Context, email string) (int64, error)
	FindByEmail(ctx context.Context, email string) (*User, error)
	FindByID(ctx context.Context, id primitive.ObjectID) (*User, error)
	UpdatePasswordAndClearTokens(ctx context.Context, id primitive.ObjectID, newHash string) error
	SetResetToken(ctx context.Context, id primitive.ObjectID, token string, expires time.Time) error
	FindByResetToken(ctx context.Context, token string, now time.Time) (*User, error)
}

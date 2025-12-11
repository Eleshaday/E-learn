package purchase

import (
	"time"

	"go.mongodb.org/mongo-driver/bson/primitive"
)

// Status enumerates payment states.
type Status string

const (
	StatusPending   Status = "pending"
	StatusCompleted Status = "completed"
	StatusFailed    Status = "failed"
	StatusRefunded  Status = "refunded"
)

// Provider enumerates payment providers.
type Provider string

const (
	ProviderStripe Provider = "stripe"
	ProviderRazor  Provider = "razorpay"
	ProviderDev    Provider = "dev"
)

// History stores payment metadata.
type History struct {
	ID              primitive.ObjectID   `bson:"_id,omitempty" json:"id"`
	UserID          primitive.ObjectID   `bson:"user" json:"userId"`
	CourseIDs       []primitive.ObjectID `bson:"courses" json:"courses"`
	Amount          float64              `bson:"amount" json:"amount"`
	Currency        string               `bson:"currency" json:"currency"`
	PaymentProvider Provider             `bson:"paymentProvider" json:"paymentProvider"`
	SessionID       string               `bson:"sessionId" json:"sessionId"`
	PaymentIntentID string               `bson:"paymentIntentId" json:"paymentIntentId"`
	Status          Status               `bson:"paymentStatus" json:"paymentStatus"`
	PurchaseDate    time.Time            `bson:"purchaseDate" json:"purchaseDate"`
	Metadata        any                  `bson:"metadata,omitempty" json:"metadata,omitempty"`
	CreatedAt       time.Time            `bson:"createdAt" json:"createdAt"`
	UpdatedAt       time.Time            `bson:"updatedAt" json:"updatedAt"`
}

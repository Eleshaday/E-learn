package stripe

import "context"

// CheckoutSession represents the minimal data needed to redirect users.
type CheckoutSession struct {
	URL string
	ID  string
}

// Client abstracts Stripe operations used by capture/verify flows.
type Client interface {
	CreateCheckoutSession(ctx context.Context, params CheckoutParams) (*CheckoutSession, error)
	RetrieveSession(ctx context.Context, sessionID string) (*SessionDetails, error)
}

// CheckoutParams mirrors the Node flow metadata.
type CheckoutParams struct {
	UserID     string
	CourseIDs  []string
	Currency   string
	LineItems  []LineItem
	SuccessURL string
	CancelURL  string
}

// LineItem describes a single course purchase entry.
type LineItem struct {
	Name     string
	Amount   int64
	Currency string
}

// SessionDetails returns metadata required for enrollment.
type SessionDetails struct {
	ID            string
	PaymentStatus string
	Currency      string
	AmountTotal   int64
	Metadata      map[string]string
	PaymentIntent string
	CustomerEmail string
	CustomerName  string
}

// TODO: Implement using stripe-go and wire into payment handlers.

package profile

import "go.mongodb.org/mongo-driver/bson/primitive"

// Profile stores additional user details.
type Profile struct {
	ID            primitive.ObjectID `bson:"_id,omitempty" json:"id"`
	Gender        string             `bson:"gender" json:"gender"`
	DateOfBirth   string             `bson:"dateOfBirth" json:"dateOfBirth"`
	About         string             `bson:"about" json:"about"`
	ContactNumber string             `bson:"contactNumber" json:"contactNumber"`
}

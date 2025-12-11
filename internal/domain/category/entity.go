package category

import "go.mongodb.org/mongo-driver/bson/primitive"

// Category represents a course grouping.
type Category struct {
	ID          primitive.ObjectID   `bson:"_id,omitempty" json:"id"`
	Name        string               `bson:"name" json:"name"`
	Description string               `bson:"description" json:"description"`
	Courses     []primitive.ObjectID `bson:"courses" json:"courses"`
}

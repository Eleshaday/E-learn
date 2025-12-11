package ratingreview

import "go.mongodb.org/mongo-driver/bson/primitive"

// RatingReview captures user feedback on a course.
type RatingReview struct {
	ID       primitive.ObjectID `bson:"_id,omitempty" json:"id"`
	UserID   primitive.ObjectID `bson:"user" json:"userId"`
	Rating   string             `bson:"rating" json:"rating"`
	Review   string             `bson:"review" json:"review"`
	CourseID primitive.ObjectID `bson:"course" json:"courseId"`
}

package courseprogress

import "go.mongodb.org/mongo-driver/bson/primitive"

// Progress tracks which subsections a user has completed in a course.
type Progress struct {
	ID              primitive.ObjectID   `bson:"_id,omitempty" json:"id"`
	CourseID        primitive.ObjectID   `bson:"courseID" json:"courseId"`
	UserID          primitive.ObjectID   `bson:"userId" json:"userId"`
	CompletedVideos []primitive.ObjectID `bson:"completedVideos" json:"completedVideos"`
}

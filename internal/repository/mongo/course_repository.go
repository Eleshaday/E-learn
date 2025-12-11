package mongo

import (
	"context"

	"github.com/example/elearning-go/internal/domain/course"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo"
)

// CourseRepository provides Mongo-backed operations for courses.
type CourseRepository struct {
	collection *mongo.Collection
}

// NewCourseRepository constructs a CourseRepository for the given database.
func NewCourseRepository(db *mongo.Database) *CourseRepository {
	return &CourseRepository{
		collection: db.Collection("courses"),
	}
}

func (r *CourseRepository) FindByID(ctx context.Context, id primitive.ObjectID) (*course.Course, error) {
	var c course.Course
	if err := r.collection.FindOne(ctx, bson.M{"_id": id}).Decode(&c); err != nil {
		return nil, err
	}
	return &c, nil
}

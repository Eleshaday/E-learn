package course

import (
	"context"
	"time"

	"go.mongodb.org/mongo-driver/bson/primitive"
)

// Status enumerates course publishing states.
type Status string

const (
	StatusDraft     Status = "Draft"
	StatusPublished Status = "Published"
)

// Course mirrors the MongoDB course schema.
type Course struct {
	ID               primitive.ObjectID   `bson:"_id,omitempty" json:"id"`
	Name             string               `bson:"courseName" json:"courseName"`
	Description      string               `bson:"courseDescription" json:"courseDescription"`
	InstructorID     primitive.ObjectID   `bson:"instructor" json:"instructorId"`
	WhatYouWillLearn string               `bson:"whatYouWillLearn" json:"whatYouWillLearn"`
	Content          []primitive.ObjectID `bson:"courseContent" json:"courseContent"`
	RatingReviewIDs  []primitive.ObjectID `bson:"ratingAndReviews" json:"ratingAndReviews"`
	Price            float64              `bson:"price" json:"price"`
	Thumbnail        string               `bson:"thumbnail" json:"thumbnail"`
	CategoryID       primitive.ObjectID   `bson:"category,omitempty" json:"categoryId"`
	Tags             []string             `bson:"tag" json:"tag"`
	StudentsEnrolled []primitive.ObjectID `bson:"studentsEnrolled" json:"studentsEnrolled"`
	Instructions     []string             `bson:"instructions" json:"instructions"`
	Status           Status               `bson:"status" json:"status"`
	CreatedAt        time.Time            `bson:"createdAt" json:"createdAt"`
	UpdatedAt        time.Time            `bson:"updatedAt" json:"updatedAt"`
}

// Repository defines the minimal operations for course access.
type Repository interface {
	FindByID(ctx context.Context, id primitive.ObjectID) (*Course, error)
}

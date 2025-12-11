package section

import "go.mongodb.org/mongo-driver/bson/primitive"

// Section groups subsections within a course.
type Section struct {
	ID         primitive.ObjectID   `bson:"_id,omitempty" json:"id"`
	Name       string               `bson:"sectionName" json:"sectionName"`
	Subsection []primitive.ObjectID `bson:"subSection" json:"subSection"`
}

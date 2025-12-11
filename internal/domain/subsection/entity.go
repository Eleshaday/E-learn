package subsection

import "go.mongodb.org/mongo-driver/bson/primitive"

// Subsection represents a single lecture/video within a section.
type Subsection struct {
	ID           primitive.ObjectID `bson:"_id,omitempty" json:"id"`
	Title        string             `bson:"title" json:"title"`
	TimeDuration string             `bson:"timeDuration" json:"timeDuration"`
	Description  string             `bson:"description" json:"description"`
	VideoURL     string             `bson:"videoUrl" json:"videoUrl"`
}

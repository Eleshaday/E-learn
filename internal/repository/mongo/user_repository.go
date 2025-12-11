package mongo

import (
	"context"
	"time"

	"github.com/example/elearning-go/internal/domain/user"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo"
)

// UserRepository implements user.Repository backed by MongoDB.
type UserRepository struct {
	collection *mongo.Collection
}

// NewUserRepository constructs a UserRepository for the given database.
func NewUserRepository(db *mongo.Database) *UserRepository {
	return &UserRepository{
		collection: db.Collection("users"),
	}
}

func (r *UserRepository) Create(ctx context.Context, u *user.User) error {
	if u.ID.IsZero() {
		u.ID = primitive.NewObjectID()
	}
	now := time.Now().UTC()
	if u.CreatedAt.IsZero() {
		u.CreatedAt = now
	}
	u.UpdatedAt = now

	_, err := r.collection.InsertOne(ctx, u)
	return err
}

func (r *UserRepository) FindByEmail(ctx context.Context, email string) (*user.User, error) {
	var u user.User
	if err := r.collection.FindOne(ctx, bson.M{"email": email}).Decode(&u); err != nil {
		return nil, err
	}
	return &u, nil
}

func (r *UserRepository) CountByEmail(ctx context.Context, email string) (int64, error) {
	return r.collection.CountDocuments(ctx, bson.M{"email": email})
}

func (r *UserRepository) FindByID(ctx context.Context, id primitive.ObjectID) (*user.User, error) {
	var u user.User
	if err := r.collection.FindOne(ctx, bson.M{"_id": id}).Decode(&u); err != nil {
		return nil, err
	}
	return &u, nil
}

func (r *UserRepository) UpdatePasswordAndClearTokens(ctx context.Context, id primitive.ObjectID, newHash string) error {
	_, err := r.collection.UpdateByID(ctx, id, bson.M{
		"$set": bson.M{
			"password":                  newHash,
			"updatedAt":                 time.Now().UTC(),
			"token":                     "",
			"resetPasswordTokenExpires": nil,
		},
	})
	return err
}

func (r *UserRepository) SetResetToken(ctx context.Context, id primitive.ObjectID, token string, expires time.Time) error {
	_, err := r.collection.UpdateByID(ctx, id, bson.M{
		"$set": bson.M{
			"token":                     token,
			"resetPasswordTokenExpires": expires,
			"updatedAt":                 time.Now().UTC(),
		},
	})
	return err
}

func (r *UserRepository) FindByResetToken(ctx context.Context, token string, now time.Time) (*user.User, error) {
	var u user.User
	if err := r.collection.FindOne(ctx, bson.M{
		"token":                     token,
		"resetPasswordTokenExpires": bson.M{"$gt": now},
	}).Decode(&u); err != nil {
		return nil, err
	}
	return &u, nil
}

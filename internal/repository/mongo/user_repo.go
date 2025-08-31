package mongo

import (
	"context"

	"github.com/teambee/player-sv/cmd/config"
	"github.com/teambee/player-sv/internal/repository"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
)

type UserRepo struct{ col *mongo.Collection }

func NewUserRepo(db *mongo.Database) *UserRepo {
	ur := &UserRepo{col: db.Collection("users")}
	idx := mongo.IndexModel{Keys: bson.D{{Key: "email", Value: 1}}, Options: options.Index().SetUnique(true)}
	_, _ = ur.col.Indexes().CreateOne(context.Background(), idx)
	return ur
}

func (r *UserRepo) Create(ctx context.Context, u repository.Profile) error {
	ctx, cancel := context.WithTimeout(ctx, config.DefaultDBTimeout)
	defer cancel()
	_, err := r.col.InsertOne(ctx, u)
	return err
}

func (r *UserRepo) GetByEmail(ctx context.Context, email string) (*repository.Profile, error) {
	ctx, cancel := context.WithTimeout(ctx, config.DefaultDBTimeout)
	defer cancel()
	var out repository.Profile
	if err := r.col.FindOne(ctx, bson.M{"email": email}).Decode(&out); err != nil {
		return nil, err
	}
	return &out, nil
}

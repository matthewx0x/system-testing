package store

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"system-demo/user-svc/internal/model"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
)

var ErrNotFound = errors.New("user not found")

type UserStore struct {
	collection *mongo.Collection
}

func NewUserStore(ctx context.Context, mongoURI string) (*UserStore, error) {
	client, err := mongo.Connect(ctx, options.Client().ApplyURI(mongoURI))
	if err != nil {
		return nil, fmt.Errorf("connect mongo: %w", err)
	}

	if err := client.Ping(ctx, nil); err != nil {
		return nil, fmt.Errorf("ping mongo: %w", err)
	}

	return &UserStore{
		collection: client.Database("demo").Collection("users"),
	}, nil
}

func (s *UserStore) FindByEmail(ctx context.Context, email string) (model.UserDocument, error) {
	var doc model.UserDocument
	err := s.collection.FindOne(ctx, bson.M{"email": strings.ToLower(email)}).Decode(&doc)
	if errors.Is(err, mongo.ErrNoDocuments) {
		return model.UserDocument{}, ErrNotFound
	}
	if err != nil {
		return model.UserDocument{}, err
	}

	return doc, nil
}

func (s *UserStore) FindByID(ctx context.Context, id string) (model.UserDocument, error) {
	objectID, err := primitive.ObjectIDFromHex(id)
	if err != nil {
		return model.UserDocument{}, ErrNotFound
	}

	var doc model.UserDocument
	err = s.collection.FindOne(ctx, bson.M{"_id": objectID}).Decode(&doc)
	if errors.Is(err, mongo.ErrNoDocuments) {
		return model.UserDocument{}, ErrNotFound
	}
	if err != nil {
		return model.UserDocument{}, err
	}

	return doc, nil
}

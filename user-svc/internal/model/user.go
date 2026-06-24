package model

import (
	"time"

	"go.mongodb.org/mongo-driver/bson/primitive"
)

type User struct {
	ID    string `json:"id"`
	Email string `json:"email"`
	Name  string `json:"name,omitempty"`
	Role  string `json:"role"`
}

type UserDocument struct {
	ID             primitive.ObjectID `bson:"_id,omitempty"`
	Email          string             `bson:"email"`
	Name           string             `bson:"name,omitempty"`
	HashedPassword string             `bson:"hashedPassword"`
	Role           string             `bson:"role"`
	CreatedAt      time.Time          `bson:"createdAt"`
	UpdatedAt      time.Time          `bson:"updatedAt"`
}

func (d UserDocument) ToPublic() User {
	return User{
		ID:    d.ID.Hex(),
		Email: d.Email,
		Name:  d.Name,
		Role:  d.Role,
	}
}

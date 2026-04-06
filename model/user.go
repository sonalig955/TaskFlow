package models

import (
	"time"

	"go.mongodb.org/mongo-driver/v2/bson"
)

type Role string
const (
	AdminRole Role = "admin"
	MemberRole Role = "user"
)

type User struct {
	Id        bson.ObjectID `json:"id" bson:"_id,omitempty"`
	Name      string        `json:"name" bson:"name"`
	Email     string        `json:"email" bson:"email"`
	Password  string        `json:"-" bson:"password"`
	CreatedAt time.Time     `json:"created_at" bson:"created_at"`
	Role Role  `json:"role" bson:"role"`
}

type UserRequest struct {
	Name     string `json:"name" bson:"name"`
	Email    string `json:"email" bson:"email"`
	Password string `json:"password" bson:"password"`   // reads from request
}
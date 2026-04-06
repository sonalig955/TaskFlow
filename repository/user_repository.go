package repository

import (
	"context"
	"errors"
	models "taskflow/model"

	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo"
)

type UserRepository struct {
	collection *mongo.Collection
}

func NewUserRepository(db *mongo.Database) *UserRepository {
	return &UserRepository{
		collection: db.Collection("users"),
	}
}

// save user to MongoDB
func (r *UserRepository) Create(user models.User) error {
	user.Id = bson.NewObjectID()
	_, err := r.collection.InsertOne(context.Background(), user)
	return err
}

// find user by email
func (r *UserRepository) FindByEmail(email string) (models.User, error) {
	var user models.User
	err := r.collection.FindOne(context.Background(), bson.M{"email": email}).Decode(&user)
	if err != nil {
		return user, errors.New("user not found")
	}
	return user, nil
}

// check if email already exists
func (r *UserRepository) ExistsByEmail(email string) (bool, error) {
	var user models.User
	err := r.collection.FindOne(context.Background(), bson.M{"email": email}).Decode(&user)
	if err != nil {
		if err == mongo.ErrNoDocuments {
			return false, nil
		}
		return false, err
	}
	return true, nil
}

func (r *UserRepository) GetAllUsers() ([]models.User, error){
	var users []models.User
	cursor, err:= r.collection.Find(context.Background(), bson.D{})
	if err!=nil{
		return nil,err
	}
	defer cursor.Close(context.Background())
	err= cursor.All(context.Background(), &users)
	return users, nil

}
package repository

import (
	"context"
	"errors"
	models "taskflow/model"

	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo"
	"go.mongodb.org/mongo-driver/v2/mongo/options"
)

type TaskRepository struct {
	collection *mongo.Collection
}

func NewTaskRepository(db *mongo.Database) *TaskRepository {
	return &TaskRepository{
		collection: db.Collection("tasks"),
	}
}


func (r *TaskRepository) Create(task models.Task) error {
	task.Id = bson.NewObjectID()
	_, err := r.collection.InsertOne(context.Background(), task)
	return err
}


func (r *TaskRepository) ExistsByTitle(title string) (bool, error) {
	var task models.Task
	err := r.collection.FindOne(context.Background(), bson.M{"title": title}).Decode(&task)
	if err != nil {
		if err == mongo.ErrNoDocuments {
			return false, nil
		}
		return false, err
	}
	return true, nil
}

func (r *TaskRepository) GetAll(page, limit int, priority, sort string,userID string, isAdmin bool) ([]models.Task, int64, error) {
	var tasks []models.Task

	// filter
	filter := bson.M{}
	if !isAdmin {
        _, err := bson.ObjectIDFromHex(userID)
        if err != nil {
            return nil, 0, errors.New("invalid user id")
        }
        filter["assigned_to"] = userID
    }
	if priority != "" {
		filter["priority"] = priority
	}

	// count total matching filter
	total, err := r.collection.CountDocuments(context.Background(), filter)
	if err != nil {
		return nil, 0, err
	}

	// pagination
	skip := (page - 1) * limit

	// sorting
	sortOrder := -1
	if sort == "asc" {
		sortOrder = 1
	}

	opts := options.Find().
		SetSkip(int64(skip)).
		SetLimit(int64(limit)).
		SetSort(bson.D{{Key: "due_date", Value: sortOrder}})

	cursor, err := r.collection.Find(context.Background(), filter, opts)
	if err != nil {
		return nil, 0, err
	}
	defer cursor.Close(context.Background())

	if err := cursor.All(context.Background(), &tasks); err != nil {
		return nil, 0, err
	}

	return tasks, total, nil
}

func (r *TaskRepository) GetByID(id string) (models.Task, error) {
	var task models.Task

	taskID, err := bson.ObjectIDFromHex(id)
	if err != nil {
		return task, errors.New("invalid id format")
	}

	err = r.collection.FindOne(context.Background(), bson.M{"_id": taskID}).Decode(&task)
	if err != nil {
		return task, errors.New("task not found")
	}

	return task, nil
}

func (r *TaskRepository) UpdateByID(id string, task models.Task) error {
	taskID, err := bson.ObjectIDFromHex(id)
	if err != nil {
		return errors.New("invalid id format")
	}

	filter := bson.M{"_id": taskID}
	update := bson.M{"$set": task}

	_, err = r.collection.UpdateOne(context.Background(), filter, update)
	return err
}

func (r *TaskRepository) Delete(id string) ([]models.Task, error) {
	taskID, err := bson.ObjectIDFromHex(id)
	if err != nil {
		return nil, errors.New("invalid id format")
	}

	_, err = r.collection.DeleteOne(context.Background(), bson.M{"_id": taskID})
	if err != nil {
		return nil, err
	}

	// return first page after delete
	tasks, _, err := r.GetAll(1, 10, "", "desc", "", true)
	return tasks, err
}
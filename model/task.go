package models

import (
	"time"

	"go.mongodb.org/mongo-driver/v2/bson"
)
type Priority string

const(
	Low Priority = "low"
	Medium Priority = "medium"
	High Priority = "high"
)

type Status string

const(
	Pending Status = "pending"
	InProgress Status = "in_progress"
	Done Status = "done"
)

type Task struct{
	Id    bson.ObjectID `bson:"_id,omitempty" json:"id"`
	Title string `json:"title" bson:"title"`
	Priority Priority `json:"priority" bson:"priority"`
	Status Status `json:"status" bson:"status"`
	DueDate time.Time `json:"due_date" bson:"due_date"`
	CreatedAt time.Time `json:"created_at" bson:"created_at"`
	AssignedTo string `bson:"assigned_to,omitempty" json:"assigned_to"`
	
}


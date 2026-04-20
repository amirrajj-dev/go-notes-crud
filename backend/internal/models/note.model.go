package models

import (
	"time"

	"go.mongodb.org/mongo-driver/bson/primitive"
)

type Note struct {
	ID primitive.ObjectID `json:"id" bson:"_id,omitempty"`
	UserID primitive.ObjectID `json:"user_id" bson:"user_id"`
	Title string `json:"title" bson:"title" binding:"required,min=2,max=100"`
	Content string `json:"content" bson:"content"`
	Pinned bool   `json:"pinned" bson:"pinned"`
	CreatedAt time.Time `json:"created_At" bson:"created_at"`
	UpdatedAt time.Time `json:"updated_At" bson:"updated_at"`
}

type CreateNoteRequest struct {
	Title string `json:"title" binding:"required" example:"workout"`
	Content string `json:"content" binding:"required" example:"chest + shoulders + triceps"`
	Pinned bool   `json:"pinned" example:"true"`
}

type UpdateNoteRequest struct {
	Title string `json:"title" example:"workout updated"`
	Content string `json:"content" example:"back + biceps"`
	Pinned *bool   `json:"pinned" example:"false"`
}
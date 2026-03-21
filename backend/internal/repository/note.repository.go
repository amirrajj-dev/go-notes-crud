package repository

import (
	"context"
	"fmt"
	"time"

	"github.com/amirrajj-dev/go-notes-crud/internal/db"
	"github.com/amirrajj-dev/go-notes-crud/internal/models"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
	"go.mongodb.org/mongo-driver/v2/bson"
)

type NoteRepository interface {
	Create(ctx context.Context, note models.Note) (*models.Note, error)
	FindAll(ctx context.Context) ([]models.Note, int64, error)
	FindOne(ctx context.Context, id primitive.ObjectID) (*models.Note , error)
	FindUserNotes(ctx context.Context , userId primitive.ObjectID)  ([]models.Note , int64 , error)
	Delete(ctx context.Context , id primitive.ObjectID) error
	Update(ctx context.Context , id primitive.ObjectID , note models.Note) (*models.Note , error)
}

type noteRepository struct {
	BaseRepository
}

func NewNoteRepository() *noteRepository {
	return &noteRepository{
		BaseRepository: BaseRepository{
			Collection: db.MI.Database.Collection("notes"),
		},
	}
}

func (r *noteRepository) Create(ctx context.Context, note models.Note) (*models.Note, error) {
	opCtx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()
	_, err := r.Collection.InsertOne(opCtx, note, options.InsertOne())
	if err != nil {
		return nil, fmt.Errorf("failed to insert note 📝")
	}
	return &note, nil
}

func (r *noteRepository) FindAll(ctx context.Context) ([]models.Note, int64, error) {
	opCtx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()
	var notes []models.Note
	findOptions := options.Find()
	findOptions.SetSort(bson.M{"created_at": -1})
	cursor, err := r.Collection.Find(opCtx, bson.M{}, findOptions)
	if err != nil {
		return nil, 0, fmt.Errorf("failed to fetch notes")
	}
	defer cursor.Close(opCtx)
	for cursor.Next(opCtx) {
		var note models.Note
		if err := cursor.Decode(&note); err != nil {
			return nil, 0, err
		}
		notes = append(notes, note)
	}
	total, countDocErr := r.Collection.CountDocuments(opCtx, bson.M{})
	if countDocErr != nil {
		return nil, 0, countDocErr
	}
	return notes, total, nil
}

func (r *noteRepository) FindOne(ctx context.Context, id primitive.ObjectID) (*models.Note , error) {
	opCtx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()
	var note models.Note
	err := r.Collection.FindOne(opCtx, bson.M{"_id": id} , options.FindOne()).Decode(&note)
	if err != nil {
		if err == mongo.ErrNoDocuments {
			return nil , fmt.Errorf("note not found 📝")
		}
		return nil , err
	}
	return &note , nil 
}

func (r *noteRepository) FindUserNotes(ctx context.Context , userId primitive.ObjectID)  ([]models.Note , int64 , error) {
	opCtx , cancel := context.WithTimeout(ctx , 5 * time.Second)
	defer cancel()
	findOptions := options.Find()
	findOptions.SetSort(bson.M{"created_at": -1})
	cursor , err := r.Collection.Find(opCtx , bson.M{"user_id" : userId} , findOptions)
	if err != nil {
		return nil, 0 , fmt.Errorf("failed to fetch notes")
	}
	defer cursor.Close(opCtx)
	var notes []models.Note
	if err := cursor.All(opCtx , &notes);err != nil {
		return  nil ,0, fmt.Errorf("failed to decode note : %v" , err)
	}

	total  ,countDocErr := r.Collection.CountDocuments(opCtx , bson.M{"user_id" : userId})

	if countDocErr != nil {
		return nil, 0, countDocErr
	}
	
	return notes , total , nil
}

func (r *noteRepository) Delete(ctx context.Context , id primitive.ObjectID) error{
	opCtx , cancel := context.WithTimeout(ctx , 5 * time.Second)
	defer cancel()
	result , err := r.Collection.DeleteOne(opCtx , bson.M{"_id" : id} , options.Delete())
	if err != nil {
		return err
	}

	if result.DeletedCount == 0 {
		return fmt.Errorf("note not found")
	}

	return nil
}

func (r *noteRepository) Update(ctx context.Context , id primitive.ObjectID , note models.Note) (*models.Note , error){
	opCtx , cancel := context.WithTimeout(ctx , 5 * time.Second)
	defer cancel()
	updatedBson := bson.M{
		"$set" : bson.M{
			"title" : note.Title,
			"content" : note.Content,
			"pinned" : note.Pinned,
			"updated_at" : note.UpdatedAt,
		},
	}

	result , err := r.Collection.UpdateOne(opCtx , bson.M{"_id" : id} , updatedBson)
	
	if err != nil {
		return  nil , err
	}
	
	if result.MatchedCount == 0 {
		return nil , fmt.Errorf("note not found 📝")
	}
	return &note , nil
}
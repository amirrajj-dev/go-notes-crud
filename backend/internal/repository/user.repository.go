package repository

import (
	"context"
	"fmt"
	"slices"
	"time"

	"github.com/amirrajj-dev/go-notes-crud/internal/db"
	"github.com/amirrajj-dev/go-notes-crud/internal/models"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
	"go.mongodb.org/mongo-driver/v2/bson"
)

type AuthRepository interface {
	Create(ctx context.Context, user models.User) (*models.User, error)
	FindById(ctx context.Context, id primitive.ObjectID) (*models.User, error)
	FindByEmail(ctx context.Context, email string) (*models.User, error)
	UpdateUserNotes(ctx context.Context, userId primitive.ObjectID, noteId primitive.ObjectID) error
	IncludeNote(ctx context.Context , noteId primitive.ObjectID , userId primitive.ObjectID) error
	DeleteFromUserNotes(ctx context.Context , noteId primitive.ObjectID , userId primitive.ObjectID) error
}

type authRepository struct {
	BaseRepository
}

func NewAuthRepository() *authRepository {
	return &authRepository{
		BaseRepository: BaseRepository{
			Collection: db.MI.Database.Collection("users"),
		},
	}
}

func (r *authRepository) Create(ctx context.Context, user models.User) (*models.User, error) {
	opCtx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()
	_, err := r.Collection.InsertOne(opCtx, user)
	if err != nil {
		return nil, fmt.Errorf("failed to register user")
	}
	return &user, nil
}

func (r *authRepository) FindById(ctx context.Context, id primitive.ObjectID) (*models.User, error) {
	opCtx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()
	var user models.User
	err := r.Collection.FindOne(opCtx, bson.M{"_id": id}, options.FindOne()).Decode(&user)
	if err != nil {
		if err == mongo.ErrNoDocuments {
			return nil, fmt.Errorf("user not found")
		}
		return nil, err
	}
	return &user, nil
}

func (r *authRepository) FindByEmail(ctx context.Context, email string) (*models.User, error) {
	opCtx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()
	var user models.User
	err := r.Collection.FindOne(opCtx, bson.M{"email": email}, options.FindOne()).Decode(&user)
	if err != nil {
		if err == mongo.ErrNoDocuments {
			return nil, fmt.Errorf("user not found")
		}
		return nil, err
	}
	return &user, nil
}

func (r *authRepository) UpdateUserNotes(ctx context.Context, userId primitive.ObjectID, noteId primitive.ObjectID) error {
	opCtx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()
	updatedBson := bson.M{
		"$push": bson.M{"note_ids": noteId},
	}

	result , err := r.Collection.UpdateOne(opCtx, bson.M{"_id": userId}, updatedBson)
	if err != nil {
		return err
	}
	if result.MatchedCount == 0 {
		return fmt.Errorf("note not found 📝")
	}
	return nil
}

func (r * authRepository) IncludeNote(ctx context.Context , noteId primitive.ObjectID , userId primitive.ObjectID) error {
	opCtx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()
	user , err := r.FindById(opCtx , userId)
	if err != nil {
		return fmt.Errorf("user not found : %v" , err)
	}
	if includes := slices.Contains(user.NoteIDs , noteId);!includes {
		return fmt.Errorf("you dont own this note")
	}
	return nil
}

func (r *authRepository) DeleteFromUserNotes(ctx context.Context , noteId primitive.ObjectID , userId primitive.ObjectID) error {
	opCtx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()
	err := r.IncludeNote(ctx , noteId , userId)
	if err != nil {
		return  err
	}
	updatedBson := bson.M{
		"$pull": bson.M{"note_ids": noteId},
	}
	result , updateErr := r.Collection.UpdateOne(opCtx , bson.M{"_id" : userId} , updatedBson)
	if updateErr != nil {
		return err
	}
	if result.MatchedCount == 0 {
		return fmt.Errorf("note not found 📝")
	}

	return nil
}
package services

import (
	"context"
	"fmt"
	"time"

	"github.com/amirrajj-dev/go-notes-crud/internal/models"
	"github.com/amirrajj-dev/go-notes-crud/internal/repository"
	"go.mongodb.org/mongo-driver/bson/primitive"
)

type NoteService interface {
	Create(ctx context.Context, note *models.CreateNoteRequest, userID string) (*models.Note, error)
	FindAll(ctx context.Context, userId string) ([]models.Note, int64, error)
	FindOne(ctx context.Context, noteId string, userId string) (*models.Note, error)
	Delete(ctx context.Context, noteId string, userID string) error
	Update(ctx context.Context, noteId string, userID string, note *models.UpdateNoteRequest) (*models.Note, error)
}

type noteService struct {
	noteRepo repository.NoteRepository
	userRepo repository.AuthRepository
}

func NewNoteService(noteRepo repository.NoteRepository, userRepo repository.AuthRepository) *noteService {
	return &noteService{
		noteRepo: noteRepo,
		userRepo: userRepo,
	}
}

func (s *noteService) Create(ctx context.Context, note *models.CreateNoteRequest, userID string) (*models.Note, error) {
	objeUserID, objeUserIdErr := primitive.ObjectIDFromHex(userID)
	if objeUserIdErr != nil {
		return nil, fmt.Errorf("invalid object id 📝")
	}
	now := time.Now().UTC()
	newNote := models.Note{
		ID:        primitive.NewObjectID(),
		Title:     note.Title,
		UserID:    objeUserID,
		Content:   note.Content,
		Pinned:    note.Pinned,
		CreatedAt: now,
		UpdatedAt: now,
	}
	createdNote, err := s.noteRepo.Create(ctx, newNote)

	if err != nil {
		return nil, fmt.Errorf("failed to create note")
	}

	errUpdate := s.userRepo.UpdateUserNotes(ctx, objeUserID, newNote.ID)

	if errUpdate != nil {
		return nil, errUpdate
	}

	return createdNote, nil
}

func (s *noteService) FindAll(ctx context.Context, userId string) ([]models.Note, int64, error) {
	objUserID, err := primitive.ObjectIDFromHex(userId)
	if err != nil {
		return nil, 0, fmt.Errorf("invalid object id 📝")
	}
	notes, total, err := s.noteRepo.FindUserNotes(ctx, objUserID)
	if err != nil {
		return nil, 0, err
	}

	return notes, total, nil
}

func (s *noteService) FindOne(ctx context.Context, noteId string, userId string) (*models.Note, error) {
	objNoteID, err := primitive.ObjectIDFromHex(noteId)
	if err != nil {
		return nil, fmt.Errorf("invalid object id 📝")
	}
	objUserID, objUserIdErr := primitive.ObjectIDFromHex(userId)
	if objUserIdErr != nil {
		return nil, fmt.Errorf("invalid object id 📝")
	}

	note, findNoteErr := s.noteRepo.FindOne(ctx, objNoteID)

	if note.UserID != objUserID {
		return nil, fmt.Errorf("not owner")
	}

	if findNoteErr != nil {
		return nil, findNoteErr
	}
	return note, nil
}

func (s *noteService) Delete(ctx context.Context, noteId string, userID string) error {
	objeUserID, objeUserIdErr := primitive.ObjectIDFromHex(userID)
	if objeUserIdErr != nil {
		return fmt.Errorf("invalid object id 📝")
	}

	objID, err := primitive.ObjectIDFromHex(noteId)
	if err != nil {
		return fmt.Errorf("invalid object id 📝")
	}
	if err := s.userRepo.IncludeNote(ctx, objID, objeUserID); err != nil {
		return err
	}
	existingNote, err := s.noteRepo.FindOne(ctx, objID)
	if existingNote == nil {
		return err
	}
	if err := s.noteRepo.Delete(ctx, objID); err != nil {
		return err
	}
	if err := s.userRepo.DeleteFromUserNotes(ctx, objID, objeUserID); err != nil {
		return err
	}
	return nil
}

func (s *noteService) Update(ctx context.Context, noteId string, userID string, note *models.UpdateNoteRequest) (*models.Note, error) {
	objNoteID, err := primitive.ObjectIDFromHex(noteId)
	if err != nil {
		return nil, fmt.Errorf("invalid object id 📝")
	}
	objUserID, objUserIdErr := primitive.ObjectIDFromHex(userID)
	if objUserIdErr != nil {
		return nil, fmt.Errorf("invalid object id 📝")
	}
	existingNote, err := s.noteRepo.FindOne(ctx, objNoteID)
	if existingNote == nil {
		return nil, err
	}
	if existingNote.UserID != objUserID {
		return nil , fmt.Errorf("not owner")
	}
	var updates models.Note
	updates.ID = existingNote.ID
	updates.UpdatedAt = time.Now().UTC()
	updates.UserID = existingNote.UserID
	if note.Title == "" {
		updates.Title = existingNote.Title
	} else {
		updates.Title = note.Title
	}

	if note.Content == "" {
		updates.Content = existingNote.Content
	} else {
		updates.Content = note.Content
	}

	if note.Pinned == nil {
		updates.Pinned = existingNote.Pinned
	} else {
		updates.Pinned = *note.Pinned
	}

	updatedNote, err := s.noteRepo.Update(ctx, objNoteID, updates)
	if err != nil {
		return nil, err
	}
	return updatedNote, nil
}

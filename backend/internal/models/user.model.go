package models

import (
	"time"

	"github.com/amirrajj-dev/go-notes-crud/internal/utils"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"golang.org/x/crypto/bcrypt"
)

type User struct {
	ID        primitive.ObjectID   `json:"id" bson:"_id,omitempty"`
	Name      string               `json:"name" bson:"name" binding:"required,min=2,max=100"`
	Email     string               `json:"email" bson:"email" binding:"required,email"`
	Password  string               `json:"password" bson:"password" binding:"required,min=6,max=10"`
	NoteIDs   []primitive.ObjectID `json:"note_ids,omitempty" bson:"note_ids,omitempty"`
	CreatedAt time.Time            `json:"created_At" bson:"created_at"`
	UpdatedAt time.Time            `json:"updated_At" bson:"updated_at"`
}

type RegisterRequest struct {
	Name     string `json:"name" bson:"name" binding:"required,min=2,max=100" example:"john doe"`
	Email    string `json:"email" binding:"required,email" example:"johnDoe.example.com"`
	Password string `json:"password" binding:"required" example:"johnpass123"`
}

type LoginRequest struct {
	Email    string `json:"email" binding:"required,email" example:"johnDoe.example.com"`
	Password string `json:"password" binding:"required" example:"johnpass123"`
}

func (u *User) ToResponse() *utils.UserResponse {
	return &utils.UserResponse{
		ID:        u.ID,
		Name:      u.Name,
		Email:     u.Email,
		CreatedAt: u.CreatedAt,
		UpdatedAt: u.UpdatedAt,
	}
}

func (u *User) HashPassword() error {
	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(u.Password), bcrypt.DefaultCost)
	if err != nil {
		return err
	}
	u.Password = string(hashedPassword)
	return nil
}

func (u *RegisterRequest) HashPassword() error {
	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(u.Password), bcrypt.DefaultCost)
	if err != nil {
		return err
	}
	u.Password = string(hashedPassword)
	return nil
}

func (u *User) CheckPassword(password string) bool {
	err := bcrypt.CompareHashAndPassword([]byte(u.Password), []byte(password))
	if err != nil {
		return false
	}
	return true
}

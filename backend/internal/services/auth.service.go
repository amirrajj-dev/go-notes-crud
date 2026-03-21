package services

import (
	"context"
	"fmt"
	"time"

	"github.com/amirrajj-dev/go-notes-crud/internal/configs"
	"github.com/amirrajj-dev/go-notes-crud/internal/models"
	"github.com/amirrajj-dev/go-notes-crud/internal/repository"
	"github.com/amirrajj-dev/go-notes-crud/internal/utils"
	"github.com/golang-jwt/jwt/v5"
	"go.mongodb.org/mongo-driver/bson/primitive"
)

type AuthService interface {
	Register(ctx context.Context, user models.RegisterRequest) (*utils.UserResponse, *string , error)
	Login(ctx context.Context, req models.LoginRequest) (*utils.UserResponse, *string , error)
	GetMe(ctx context.Context , userId string) (*utils.UserResponse , error)
}

type authService struct {
	authRepo repository.AuthRepository 
}

func NewAuthService(authRepo repository.AuthRepository) *authService{
	return &authService{
		authRepo: authRepo,
	}
}

func (s *authService) Register(ctx context.Context, user models.RegisterRequest) (*utils.UserResponse, *string , error) {
	now := time.Now().UTC()
	exisitngUser , _ := s.authRepo.FindByEmail(ctx , user.Email)
	if exisitngUser != nil {
		return nil , nil , fmt.Errorf("user already exists 📝")
	}
	if err := user.HashPassword();err != nil {
		return  nil , nil , fmt.Errorf("failed to hash user password : %v" , err)
	}
	newUser := models.User{
		ID: primitive.NewObjectID(),
		Name: user.Name,
		Email: user.Email,
		Password: user.Password,
		CreatedAt: now,
		UpdatedAt: now,
	}
	createdUser , createUserErr := s.authRepo.Create(ctx , newUser)
	if createUserErr != nil {
		return  nil , nil , fmt.Errorf("failed to create user : %v"  , createUserErr)
	}

	token , err := s.GenerateToken(createdUser , configs.Configs.JWT_EXPIRY_HOURS_REGISTER)
	if err != nil {
		return nil, nil , fmt.Errorf("failed to generate token: %v", err)
	}
	return createdUser.ToResponse() , &token , nil
}

func (s *authService) Login(ctx context.Context, req models.LoginRequest) (*utils.UserResponse, *string , error) {
	exisitngUser , _ := s.authRepo.FindByEmail(ctx , req.Email)
	if exisitngUser == nil {
		return nil , nil , fmt.Errorf("user not found 📝")
	}
	if isValidPassword := exisitngUser.CheckPassword(req.Password);!isValidPassword {
		return nil , nil , fmt.Errorf("invalid password")
	}
	token , err := s.GenerateToken(exisitngUser , configs.Configs.JWT_EXPIRY_HOURS_LOGIN)
	if err != nil {
		return nil, nil , fmt.Errorf("failed to generate token: %v", err)
	}
	return exisitngUser.ToResponse() , &token , nil
}


func (s *authService) GenerateToken(user *models.User , jwtExipry time.Duration) (string , error) {
	claimes := jwt.MapClaims{
		"id" : user.ID,
		"email" : user.Email,
		"exp" : time.Now().Add(jwtExipry).Unix(),
		"iat" : time.Now().Unix(),
	}
	token := jwt.NewWithClaims(jwt.SigningMethodHS256 , claimes)
	return token.SignedString([]byte(configs.Configs.JWT_SECRET))
}

func (s *authService) GetMe(ctx context.Context , userId string) (*utils.UserResponse , error) {
	objUserID , err := primitive.ObjectIDFromHex(userId)
	if err != nil {
		return  nil , fmt.Errorf("invalid object id 📝")
	}
	user , err := s.authRepo.FindById(ctx , objUserID)
	if err != nil {
		return nil , fmt.Errorf("failed to fetch user : %v" , err)
	}
	return user.ToResponse() , nil
}
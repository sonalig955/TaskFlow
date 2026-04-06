package service

import (
	"errors"
	"os"
	"time"

	models "taskflow/model"
	"taskflow/repository"

	"github.com/golang-jwt/jwt/v5"
	"golang.org/x/crypto/bcrypt"
)

type UserService struct {
	repo *repository.UserRepository
}

func NewUserService(repo *repository.UserRepository) *UserService {
	return &UserService{repo: repo}
}

func (s *UserService) Register(user models.User) error {
	
	// 1. validate fields
	if user.Name == "" {
		return errors.New("name is required")
	}
	if user.Email == "" {
		return errors.New("email is required")
	}
	if user.Password == "" {
		return errors.New("password is required")
	}

	// 2. check duplicate email
	exists, err := s.repo.ExistsByEmail(user.Email)
	if err != nil {
		return err
	}
	if exists {
		return errors.New("email already exists")
	}
	user.Role = models.MemberRole
	// 3. hash password
	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(user.Password), bcrypt.DefaultCost)
	if err != nil {
		return errors.New("error hashing password")
	}
	user.Password  = string(hashedPassword)
	user.CreatedAt = time.Now()

	// 4. save to MongoDB
	return s.repo.Create(user)
}

func (s *UserService) Login(email, password string) (string, error) {
	// 1. validate fields
	if email == "" {
		return "", errors.New("email is required")
	}
	if password == "" {
		return "", errors.New("password is required")
	}

	// 2. find user by email
	user, err := s.repo.FindByEmail(email)
	if err != nil {
		return "", errors.New("invalid email or password")
	}

	// 3. compare password
	err = bcrypt.CompareHashAndPassword([]byte(user.Password), []byte(password))
	if err != nil {
		return "", errors.New("invalid email or password")
	}

	// 4. generate JWT token
	secret := os.Getenv("JWT_SECRET")
	token  := jwt.NewWithClaims(jwt.SigningMethodHS256, jwt.MapClaims{
		"user_id": user.Id,
		"email":   user.Email,
		"role": user.Role,
		"exp":     time.Now().Add(time.Hour * 24).Unix(),
	})

	// 5. sign and return token
	tokenString, err := token.SignedString([]byte(secret))
	if err != nil {
		return "", errors.New("error generating token")
	}

	return tokenString, nil
}

func (s *UserService) GetAllUsers() ([]models.User, error) {
    return s.repo.GetAllUsers()
}
package service

import (
	"errors"
	"time"

	"golang.org/x/crypto/bcrypt"

	"example.com/jcdservice/internal/models"
	"example.com/jcdservice/internal/repository"
)

// UserService provides user-related business logic.
// Assumptions:
//   - repository.Postgres exposes methods:
//     CreateUser(u *models.User) error
//     GetUserByEmail(email string) (*models.User, error)
//     SeedUsers(users []models.User) error   (optional)
//   - models.User has fields: ID (int64 or string), Email string, Password string, CreatedAt time.Time
type UserService struct {
	Repo *repository.Postgres
}

func NewUserService(repo *repository.Postgres) *UserService {
	return &UserService{Repo: repo}
}

// Register creates a new user with a hashed password and returns the created user.
func (s *UserService) Register(email, password string) (*models.User, error) {
	if s == nil || s.Repo == nil {
		return nil, errors.New("repository not initialized")
	}
	if email == "" || password == "" {
		return nil, errors.New("email and password required")
	}

	// check existence
	existing, err := s.Repo.GetUserByEmail(email)
	if err != nil {
		return nil, err
	}
	if existing != nil {
		return nil, errors.New("email already registered")
	}

	// hash password
	hashed, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return nil, err
	}

	u := &models.User{
		Email:     email,
		Password:  string(hashed),
		CreatedAt: time.Now().UTC(),
	}

	if err := s.Repo.CreateUser(u); err != nil {
		return nil, err
	}

	// Depending on how repository sets ID, u.ID should be populated.
	return u, nil
}

// GetUserByEmail retrieves a user by email.
func (s *UserService) GetUserByEmail(email string) (*models.User, error) {
	if s == nil || s.Repo == nil {
		return nil, errors.New("repository not initialized")
	}
	return s.Repo.GetUserByEmail(email)
}

// SeedDefaultUsers creates one or several default users if they don't exist.
// Adjust the default credentials as needed for your environment.
func (s *UserService) SeedDefaultUsers() error {
	if s == nil || s.Repo == nil {
		return errors.New("repository not initialized")
	}

	// Example default admin user. Change email/password for production.
	const adminEmail = "admin@example.com"
	const adminPassword = "admin123"

	u, err := s.Repo.GetUserByEmail(adminEmail)
	if err != nil {
		return err
	}
	if u != nil {
		// already exists
		return nil
	}

	// create admin
	hashed, err := bcrypt.GenerateFromPassword([]byte(adminPassword), bcrypt.DefaultCost)
	if err != nil {
		return err
	}

	admin := &models.User{
		Email:     adminEmail,
		Password:  string(hashed),
		CreatedAt: time.Now().UTC(),
	}

	return s.Repo.CreateUser(admin)
}

// ListUsers returns all users from repository.
func (s *UserService) ListUsers() ([]models.User, error) {
	if s == nil || s.Repo == nil {
		return nil, errors.New("repository not initialized")
	}
	return s.Repo.ListUsers()
}

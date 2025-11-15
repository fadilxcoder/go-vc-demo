package user

import (
	"strings"
)

type Service struct {
	repo *Repository
}

func NewService(repo *Repository) *Service {
	return &Service{repo: repo}
}

func (s *Service) Create(name, email string) (*User, error) {
	if strings.TrimSpace(name) == "" {
		return nil, NewError("name cannot be empty")
	}
	if strings.TrimSpace(email) == "" {
		return nil, NewError("email cannot be empty")
	}
	if !strings.Contains(email, "@") {
		return nil, NewError("email must contain @")
	}

	return s.repo.Create(name, email)
}

func (s *Service) GetByID(id int) (*User, error) {
	return s.repo.GetByID(id)
}

func (s *Service) GetAll() ([]User, error) {
	return s.repo.GetAll()
}

func (s *Service) Update(id int, name, email string) (*User, error) {
	if strings.TrimSpace(name) == "" {
		return nil, NewError("name cannot be empty")
	}
	if strings.TrimSpace(email) == "" {
		return nil, NewError("email cannot be empty")
	}
	if !strings.Contains(email, "@") {
		return nil, NewError("email must contain @")
	}

	return s.repo.Update(id, name, email)
}

func (s *Service) Delete(id int) error {
	return s.repo.Delete(id)
}

type ValidationError struct {
	message string
}

func NewError(message string) *ValidationError {
	return &ValidationError{message: message}
}

func (e *ValidationError) Error() string {
	return e.message
}

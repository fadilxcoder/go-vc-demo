package offer

import (
	"strings"

	"myapp/user"
)

type Service struct {
	offerRepo *Repository
	userRepo  *user.Repository
}

func NewService(offerRepo *Repository, userRepo *user.Repository) *Service {
	return &Service{
		offerRepo: offerRepo,
		userRepo:  userRepo,
	}
}

func (s *Service) Create(title, description string, price float64, userID int) (*Offer, error) {
	if strings.TrimSpace(title) == "" {
		return nil, NewError("title cannot be empty")
	}
	if price <= 0 {
		return nil, NewError("price must be greater than 0")
	}

	_, err := s.userRepo.GetByID(userID)
	if err != nil {
		return nil, NewError("user does not exist")
	}

	return s.offerRepo.Create(title, description, price, userID)
}

func (s *Service) GetByID(id int) (*Offer, error) {
	return s.offerRepo.GetByID(id)
}

func (s *Service) GetAll() ([]Offer, error) {
	return s.offerRepo.GetAll()
}

func (s *Service) GetByUserID(userID int) ([]Offer, error) {
	return s.offerRepo.GetByUserID(userID)
}

func (s *Service) Update(id int, title, description string, price float64) (*Offer, error) {
	if strings.TrimSpace(title) == "" {
		return nil, NewError("title cannot be empty")
	}
	if price <= 0 {
		return nil, NewError("price must be greater than 0")
	}

	return s.offerRepo.Update(id, title, description, price)
}

func (s *Service) Delete(id int) error {
	return s.offerRepo.Delete(id)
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

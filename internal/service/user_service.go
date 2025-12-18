package service

import (
	"errors"
	"time"

	"go.uber.org/zap"

	"github.com/aiynx-solutions/user-api/internal/models"
	"github.com/aiynx-solutions/user-api/internal/repository"
)

type UserService struct {
	repo   repository.UserRepository
	logger *zap.Logger
}

func NewUserService(repo repository.UserRepository, logger *zap.Logger) *UserService {
	return &UserService{
		repo:   repo,
		logger: logger,
	}
}

func (s *UserService) CreateUser(req models.CreateUserRequest) (*models.UserResponse, error) {
	dob, err := time.Parse("2006-01-02", req.DOB)
	if err != nil {
		s.logger.Error("Invalid date format", zap.Error(err))
		return nil, errors.New("invalid date format, expected YYYY-MM-DD")
	}

	user, err := s.repo.Create(req.Name, dob)
	if err != nil {
		s.logger.Error("Failed to create user", zap.Error(err))
		return nil, err
	}

	s.logger.Info("User created", zap.Int32("user_id", user.ID))

	return &models.UserResponse{
		ID:   user.ID,
		Name: user.Name,
		DOB:  user.DOB.Format("2006-01-02"),
	}, nil
}

func (s *UserService) GetUserByID(id int32) (*models.UserResponseWithAge, error) {
	user, err := s.repo.GetByID(id)
	if err != nil {
		s.logger.Error("Failed to get user", zap.Int32("user_id", id), zap.Error(err))
		return nil, err
	}

	age := CalculateAge(user.DOB)

	return &models.UserResponseWithAge{
		ID:   user.ID,
		Name: user.Name,
		DOB:  user.DOB.Format("2006-01-02"),
		Age:  age,
	}, nil
}

func (s *UserService) UpdateUser(id int32, req models.UpdateUserRequest) (*models.UserResponse, error) {
	dob, err := time.Parse("2006-01-02", req.DOB)
	if err != nil {
		s.logger.Error("Invalid date format", zap.Error(err))
		return nil, errors.New("invalid date format, expected YYYY-MM-DD")
	}

	user, err := s.repo.Update(id, req.Name, dob)
	if err != nil {
		s.logger.Error("Failed to update user", zap.Int32("user_id", id), zap.Error(err))
		return nil, err
	}

	s.logger.Info("User updated", zap.Int32("user_id", id))

	return &models.UserResponse{
		ID:   user.ID,
		Name: user.Name,
		DOB:  user.DOB.Format("2006-01-02"),
	}, nil
}

func (s *UserService) DeleteUser(id int32) error {
	err := s.repo.Delete(id)
	if err != nil {
		s.logger.Error("Failed to delete user", zap.Int32("user_id", id), zap.Error(err))
		return err
	}

	s.logger.Info("User deleted", zap.Int32("user_id", id))
	return nil
}

func (s *UserService) ListUsers(page, pageSize int) (*models.PaginatedUsersResponse, error) {
	if page < 1 {
		page = 1
	}
	if pageSize < 1 {
		pageSize = 10
	}
	if pageSize > 100 {
		pageSize = 100
	}

	offset := (page - 1) * pageSize

	users, err := s.repo.List(pageSize, offset)
	if err != nil {
		s.logger.Error("Failed to list users", zap.Error(err))
		return nil, err
	}

	total, err := s.repo.Count()
	if err != nil {
		s.logger.Error("Failed to count users", zap.Error(err))
		return nil, err
	}

	totalPages := int(total) / pageSize
	if int(total)%pageSize > 0 {
		totalPages++
	}

	usersWithAge := make([]models.UserResponseWithAge, len(users))
	for i, user := range users {
		usersWithAge[i] = models.UserResponseWithAge{
			ID:   user.ID,
			Name: user.Name,
			DOB:  user.DOB.Format("2006-01-02"),
			Age:  CalculateAge(user.DOB),
		}
	}

	return &models.PaginatedUsersResponse{
		Users:      usersWithAge,
		Page:       page,
		PageSize:   pageSize,
		Total:      total,
		TotalPages: totalPages,
	}, nil
}

// CalculateAge calculates age from date of birth
func CalculateAge(dob time.Time) int {
	now := time.Now()
	age := now.Year() - dob.Year()

	// Adjust if birthday hasn't occurred this year
	if now.Month() < dob.Month() || (now.Month() == dob.Month() && now.Day() < dob.Day()) {
		age--
	}

	return age
}


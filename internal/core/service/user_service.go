package service

import (
	"context"
	"encoding/json"

	"github.com/dotuan0601/go-backend-template/internal/core/domain"
	"github.com/dotuan0601/go-backend-template/internal/core/port"
)

type userService struct {
	userRepository port.UserRepository
	jobRepository  port.JobRepository
	userCache      port.UserCache
}

var _ port.UserUseCase = (*userService)(nil)

func NewUserService(
	userRepository port.UserRepository,
	jobRepository port.JobRepository,
	userCache port.UserCache,
) port.UserUseCase {

	return &userService{
		userRepository: userRepository,
		jobRepository:  jobRepository,
		userCache:      userCache,
	}
}

func (s *userService) GetUser(
	ctx context.Context,
	id int64,
) (*domain.User, error) {

	if user, ok := s.userCache.Get(ctx, id); ok {
		return user, nil
	}

	user, err := s.userRepository.GetByID(ctx, id)
	if err != nil {
		return nil, err
	}

	s.userCache.Set(ctx, user)

	return user, nil
}

func (s *userService) GetUsers(
	ctx context.Context,
) ([]*domain.User, error) {

	return s.userRepository.GetAll(ctx)
}

func (s *userService) CreateUser(
	ctx context.Context,
	user *domain.User,
) error {

	if err := user.Validate(); err != nil {
		return err
	}

	if err := s.userRepository.Create(ctx, user); err != nil {
		return err
	}

	payload, err := json.Marshal(
		domain.SendEmailPayload{UserID: user.ID},
	)
	if err != nil {
		return err
	}

	return s.jobRepository.Create(ctx, &domain.Job{
		Type:    domain.JobTypeSendEmail,
		Payload: string(payload),
		Status:  domain.JobStatusPending,
	})
}

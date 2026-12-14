package port

import (
	"context"

	"github.com/dotuan0601/go-backend-template/internal/core/domain"
)

// ===== Driving (inbound) port =====

// UserUseCase is what driving adapters (HTTP, CLI, gRPC...) call.
type UserUseCase interface {
	GetUser(ctx context.Context, id int64) (*domain.User, error)
	GetUsers(ctx context.Context) ([]*domain.User, error)
	CreateUser(ctx context.Context, user *domain.User) error
}

// ===== Driven (outbound) ports =====

// UserRepository persists users. GetByID returns domain.ErrNotFound when
// the user does not exist.
type UserRepository interface {
	GetByID(ctx context.Context, id int64) (*domain.User, error)
	GetAll(ctx context.Context) ([]*domain.User, error)
	Create(ctx context.Context, user *domain.User) error
}

// UserCache is a best-effort cache. Get returns (nil, false) on a miss or
// on any cache failure; callers must not depend on the cache for
// correctness.
type UserCache interface {
	Get(ctx context.Context, id int64) (*domain.User, bool)
	Set(ctx context.Context, user *domain.User)
}

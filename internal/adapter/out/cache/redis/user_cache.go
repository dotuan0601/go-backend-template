package redis

import (
	"context"
	"encoding/json"
	"fmt"
	"log/slog"
	"time"

	"github.com/redis/go-redis/v9"

	"github.com/dotuan0601/go-backend-template/internal/core/domain"
	"github.com/dotuan0601/go-backend-template/internal/core/port"
)

const userCacheTTL = 5 * time.Minute

// cachedUser is the storage format in Redis, kept separate from the domain
// entity so the entity can change without breaking cached values.
type cachedUser struct {
	ID        int64     `json:"id"`
	Name      string    `json:"name"`
	Email     string    `json:"email"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

type userCache struct {
	client *redis.Client
	log    *slog.Logger
}

func NewUserCache(
	client *redis.Client,
	log *slog.Logger,
) port.UserCache {

	return &userCache{
		client: client,
		log:    log,
	}
}

func userKey(id int64) string {
	return fmt.Sprintf("user:%d", id)
}

func (c *userCache) Get(
	ctx context.Context,
	id int64,
) (*domain.User, bool) {

	data, err := c.client.Get(ctx, userKey(id)).Bytes()
	if err != nil {
		if err != redis.Nil {
			c.log.Warn("user cache get failed", "user_id", id, "error", err)
		}
		return nil, false
	}

	var cu cachedUser

	if err := json.Unmarshal(data, &cu); err != nil {
		c.log.Warn("user cache decode failed", "user_id", id, "error", err)
		return nil, false
	}

	return &domain.User{
		ID:        cu.ID,
		Name:      cu.Name,
		Email:     cu.Email,
		CreatedAt: cu.CreatedAt,
		UpdatedAt: cu.UpdatedAt,
	}, true
}

func (c *userCache) Set(
	ctx context.Context,
	user *domain.User,
) {

	data, err := json.Marshal(cachedUser{
		ID:        user.ID,
		Name:      user.Name,
		Email:     user.Email,
		CreatedAt: user.CreatedAt,
		UpdatedAt: user.UpdatedAt,
	})
	if err != nil {
		c.log.Warn("user cache encode failed", "user_id", user.ID, "error", err)
		return
	}

	// A cache write failure must not affect the business flow.
	if err := c.client.Set(ctx, userKey(user.ID), data, userCacheTTL).Err(); err != nil {
		c.log.Warn("user cache set failed", "user_id", user.ID, "error", err)
	}
}

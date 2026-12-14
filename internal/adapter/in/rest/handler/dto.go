package handler

import (
	"time"

	"github.com/dotuan0601/go-backend-template/internal/core/domain"
)

// Transport DTOs: the HTTP contract lives here, not on domain entities.
//
// The user DTOs carry no json tags on purpose: their field names match
// what the API returned before the hexagonal refactor ("ID", "Name", ...).
// Add tags here when the contract is allowed to change.

type createUserRequest struct {
	Name  string
	Email string
}

func (r createUserRequest) toDomain() *domain.User {
	return &domain.User{
		Name:  r.Name,
		Email: r.Email,
	}
}

type userResponse struct {
	ID        int64
	Name      string
	Email     string
	CreatedAt time.Time
	UpdatedAt time.Time
}

func newUserResponse(u *domain.User) userResponse {
	return userResponse{
		ID:        u.ID,
		Name:      u.Name,
		Email:     u.Email,
		CreatedAt: u.CreatedAt,
		UpdatedAt: u.UpdatedAt,
	}
}

func newUserResponses(users []*domain.User) []userResponse {
	out := make([]userResponse, 0, len(users))
	for _, u := range users {
		out = append(out, newUserResponse(u))
	}
	return out
}

type statisticResponse struct {
	Uptime     string          `json:"uptime"`
	Goroutines int             `json:"goroutines"`
	Memory     memoryStatistic `json:"memory"`
	GC         gcStatistic     `json:"gc"`
}

type memoryStatistic struct {
	AllocMB      uint64 `json:"alloc_mb"`
	TotalAllocMB uint64 `json:"total_alloc_mb"`
	SysMB        uint64 `json:"sys_mb"`
	HeapAllocMB  uint64 `json:"heap_alloc_mb"`
	HeapObjects  uint64 `json:"heap_objects"`
}

type gcStatistic struct {
	NumGC  uint32    `json:"num_gc"`
	LastGC time.Time `json:"last_gc"`
}

func newStatisticResponse(s domain.SystemStatistic) statisticResponse {
	return statisticResponse{
		Uptime:     s.Uptime.String(),
		Goroutines: s.Goroutines,
		Memory: memoryStatistic{
			AllocMB:      s.Memory.AllocMB,
			TotalAllocMB: s.Memory.TotalAllocMB,
			SysMB:        s.Memory.SysMB,
			HeapAllocMB:  s.Memory.HeapAllocMB,
			HeapObjects:  s.Memory.HeapObjects,
		},
		GC: gcStatistic{
			NumGC:  s.GC.NumGC,
			LastGC: s.GC.LastGC,
		},
	}
}

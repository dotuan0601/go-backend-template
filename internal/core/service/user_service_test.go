package service

import (
	"context"
	"errors"
	"testing"

	"github.com/dotuan0601/go-backend-template/internal/core/domain"
)

// ===== in-memory fakes for the driven ports =====

type fakeUserRepo struct {
	users  map[int64]*domain.User
	nextID int64
	gets   int
}

func newFakeUserRepo() *fakeUserRepo {
	return &fakeUserRepo{users: map[int64]*domain.User{}}
}

func (r *fakeUserRepo) GetByID(_ context.Context, id int64) (*domain.User, error) {
	r.gets++
	u, ok := r.users[id]
	if !ok {
		return nil, domain.ErrNotFound
	}
	return u, nil
}

func (r *fakeUserRepo) GetAll(_ context.Context) ([]*domain.User, error) {
	out := make([]*domain.User, 0, len(r.users))
	for _, u := range r.users {
		out = append(out, u)
	}
	return out, nil
}

func (r *fakeUserRepo) Create(_ context.Context, u *domain.User) error {
	r.nextID++
	u.ID = r.nextID
	r.users[u.ID] = u
	return nil
}

type fakeJobRepo struct {
	jobs []*domain.Job
}

func (r *fakeJobRepo) Create(_ context.Context, j *domain.Job) error {
	r.jobs = append(r.jobs, j)
	return nil
}
func (r *fakeJobRepo) ClaimJobs(context.Context, string, int) ([]*domain.Job, error) {
	return nil, nil
}
func (r *fakeJobRepo) MarkSent(context.Context, int64) error          { return nil }
func (r *fakeJobRepo) MarkFailed(context.Context, int64, error) error { return nil }

type fakeCache struct {
	users map[int64]*domain.User
}

func (c *fakeCache) Get(_ context.Context, id int64) (*domain.User, bool) {
	u, ok := c.users[id]
	return u, ok
}
func (c *fakeCache) Set(_ context.Context, u *domain.User) { c.users[u.ID] = u }

// ===== tests =====

func TestCreateUser_ValidationError(t *testing.T) {
	repo, jobs := newFakeUserRepo(), &fakeJobRepo{}
	svc := NewUserService(repo, jobs, &fakeCache{users: map[int64]*domain.User{}})

	err := svc.CreateUser(context.Background(), &domain.User{Email: "a@b.c"})

	if !domain.IsValidationError(err) {
		t.Fatalf("want validation error, got %v", err)
	}
	if len(repo.users) != 0 || len(jobs.jobs) != 0 {
		t.Fatal("nothing must be persisted on invalid input")
	}
}

func TestCreateUser_EnqueuesEmailJob(t *testing.T) {
	repo, jobs := newFakeUserRepo(), &fakeJobRepo{}
	svc := NewUserService(repo, jobs, &fakeCache{users: map[int64]*domain.User{}})

	u := &domain.User{Name: "A", Email: "a@b.c"}
	if err := svc.CreateUser(context.Background(), u); err != nil {
		t.Fatal(err)
	}

	if len(jobs.jobs) != 1 {
		t.Fatalf("want 1 job, got %d", len(jobs.jobs))
	}
	j := jobs.jobs[0]
	if j.Type != domain.JobTypeSendEmail || j.Status != domain.JobStatusPending {
		t.Fatalf("unexpected job %+v", j)
	}
	if j.Payload != `{"user_id":1}` {
		t.Fatalf("unexpected payload %s", j.Payload)
	}
}

func TestGetUser_UsesCache(t *testing.T) {
	repo := newFakeUserRepo()
	_ = repo.Create(context.Background(), &domain.User{Name: "A", Email: "a@b.c"})
	svc := NewUserService(repo, &fakeJobRepo{}, &fakeCache{users: map[int64]*domain.User{}})

	for i := 0; i < 3; i++ {
		if _, err := svc.GetUser(context.Background(), 1); err != nil {
			t.Fatal(err)
		}
	}

	if repo.gets != 1 {
		t.Fatalf("want 1 repository read, got %d", repo.gets)
	}
}

func TestGetUser_NotFound(t *testing.T) {
	svc := NewUserService(newFakeUserRepo(), &fakeJobRepo{}, &fakeCache{users: map[int64]*domain.User{}})

	_, err := svc.GetUser(context.Background(), 42)

	if !errors.Is(err, domain.ErrNotFound) {
		t.Fatalf("want ErrNotFound, got %v", err)
	}
}

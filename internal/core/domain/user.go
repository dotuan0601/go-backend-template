package domain

import "time"

// User is the core user entity. It has no knowledge of storage,
// transport or serialization formats.
type User struct {
	ID        int64
	Name      string
	Email     string
	CreatedAt time.Time
	UpdatedAt time.Time
}

// Validate checks the business invariants required to create a user.
func (u *User) Validate() error {

	if u.Name == "" {
		return NewValidationError("name is required")
	}

	if u.Email == "" {
		return NewValidationError("email is required")
	}

	return nil
}

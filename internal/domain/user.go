package domain

import (
	"context"
	"time"

	"github.com/google/uuid"
)

type User struct {
	Id        uuid.UUID
	Name      string
	Email     string
	CreatedAt time.Time
}

type UserRepository interface {
	Save(context context.Context, user *User) error
	List(context context.Context, page *Page) ([]*User, error)
	Count(context context.Context) (int, error)
	Get(id uuid.UUID) (*User, error)
}

// NewUser creates a new User with a generated UUID v7
func NewUser(name, email string) *User {
	return &User{
		Id:        uuid.Must(uuid.NewV7()),
		Name:      name,
		Email:     email,
		CreatedAt: time.Now(),
	}
}

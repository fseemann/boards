package domain

import (
	"context"
	"errors"
	"strings"
	"time"

	"github.com/google/uuid"
)

var (
	ErrInvalidBoardName = errors.New("board name cannot be empty or only whitespace")
)

type Board struct {
	Id        uuid.UUID `json:"id"`
	Name      string    `json:"name"`
	CreatedAt time.Time `json:"created_at"`
}

type BoardRepository interface {
	Save(context context.Context, board *Board) error
	List(context context.Context, page *Page) ([]*Board, error)
	Count(context context.Context) (int, error)
	Get(context context.Context, id uuid.UUID) (*Board, error)
	FindByName(context context.Context, name string) *Board
}

// NewBoard creates a new Board with a generated UUID v7
func NewBoard(name string) (*Board, error) {
	trimmedName := strings.TrimSpace(name)
	if trimmedName == "" {
		return nil, ErrInvalidBoardName
	}

	return &Board{
		Id:        uuid.Must(uuid.NewV7()),
		Name:      trimmedName,
		CreatedAt: time.Now(),
	}, nil
}

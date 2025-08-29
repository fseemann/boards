package domain

import (
	"context"
	"errors"
	"strings"
	"time"

	"github.com/google/uuid"
)

var (
	ErrInvalidPostTitle = errors.New("post title cannot be empty or only whitespace")
)

type Post struct {
	Id        uuid.UUID
	BoardId   uuid.UUID
	Title     string
	Body      string
	Upvotes   int
	CreatedAt time.Time
}

type PostRepository interface {
	Save(context context.Context, post *Post) error
	List(context context.Context, page *Page) ([]*Post, error)
	Count(context context.Context) (int, error)
	Get(context context.Context, id uuid.UUID) (*Post, error)
}

// NewPost creates a new Post with a generated UUID v7
func NewPost(boardId uuid.UUID, title, body string) (*Post, error) {
	trimmedTitle := strings.TrimSpace(title)
	if trimmedTitle == "" {
		return nil, ErrInvalidPostTitle
	}
	return &Post{
		Id:        uuid.Must(uuid.NewV7()),
		BoardId:   boardId,
		Title:     title,
		Body:      body,
		Upvotes:   0,
		CreatedAt: time.Now(),
	}, nil
}

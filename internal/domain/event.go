package domain

import (
	"context"

	"github.com/google/uuid"
)

type UpvoteEvent struct {
	Id     uuid.UUID
	UserId uuid.UUID
	PostId uuid.UUID
}

func (e *UpvoteEvent) GetUserId() uuid.UUID {
	return e.UserId
}

type Event interface {
	GetUserId() uuid.UUID
}

type EventRepository interface {
	Save(context context.Context, event Event) error
	Get(context context.Context, id uuid.UUID) (Event, error)
	Delete(context context.Context, userId uuid.UUID, id uuid.UUID) error
	List(context context.Context, userId uuid.UUID, page *Page) ([]*Event, error)
	Count(context context.Context, userId uuid.UUID) (int, error)
}

// NewUpvoteEvent creates a new UpvoteEvent with provided user and post IDs
func NewUpvoteEvent(userId, postId uuid.UUID) *UpvoteEvent {
	return &UpvoteEvent{
		UserId: userId,
		PostId: postId,
	}
}

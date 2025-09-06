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

type UpvoteEventRepository interface {
	Save(context context.Context, event *UpvoteEvent) error
	Get(context context.Context, id uuid.UUID) (*UpvoteEvent, error)
	Delete(context context.Context, userId uuid.UUID, id uuid.UUID) error
	List(context context.Context, userId uuid.UUID, page *Page) ([]*UpvoteEvent, error)
	ListByIds(context context.Context, userId uuid.UUID, ids ...uuid.UUID) ([]*UpvoteEvent, error)
	Count(context context.Context, userId uuid.UUID) (int, error)
}

// NewUpvoteEvent creates a new UpvoteEvent with provided user and post IDs
func NewUpvoteEvent(userId, postId uuid.UUID) *UpvoteEvent {
	return &UpvoteEvent{
		UserId: userId,
		PostId: postId,
	}
}

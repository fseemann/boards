package internal

import (
	"context"
	"errors"

	"github.com/fseemann/boards/internal/domain"
	"github.com/google/uuid"
)

var (
	ErrBoardNotFound = errors.New("board not found")
)

type PostService struct {
	boardRepository       domain.BoardRepository
	postRepository        domain.PostRepository
	upvoteEventRepository domain.UpvoteEventRepository
}

func NewPostService(boardRepository domain.BoardRepository, postRepository domain.PostRepository, eventRepository domain.UpvoteEventRepository) *PostService {
	return &PostService{
		boardRepository:       boardRepository,
		postRepository:        postRepository,
		upvoteEventRepository: eventRepository,
	}
}
func (s *PostService) CreatePost(ctx context.Context, boardId uuid.UUID, title string, content string) (*domain.Post, error) {
	board, err := s.boardRepository.Get(ctx, boardId)
	if err != nil {
		return nil, ErrBoardNotFound
	}

	post, err := domain.NewPost(board.Id, title, content)
	if err != nil {
		return nil, err
	}

	if err := s.postRepository.Save(ctx, post); err != nil {
		return nil, err
	}
	return post, nil
}

func (s *PostService) ListPosts(ctx context.Context, boardId uuid.UUID, page *domain.Page) ([]*domain.Post, error) {
	return s.postRepository.List(ctx, page)
}

func (s *PostService) CountPosts(ctx context.Context, boardId uuid.UUID) (int, error) {
	return s.postRepository.Count(ctx)
}

func (s *PostService) GetPost(ctx context.Context, boardId uuid.UUID, id uuid.UUID) (*domain.Post, error) {
	return s.postRepository.Get(ctx, id)
}

func (s *PostService) UpvotePost(ctx context.Context, userId uuid.UUID, postId uuid.UUID) (*domain.UpvoteEvent, error) {
	event := domain.NewUpvoteEvent(userId, postId)
	if err := s.upvoteEventRepository.Save(ctx, event); err != nil {
		return nil, err
	}
	return event, nil
}

func (s *PostService) RemoveUpvote(ctx context.Context, userId uuid.UUID, postId uuid.UUID) error {
	if err := s.upvoteEventRepository.Delete(ctx, userId, postId); err != nil {
		return err
	}
	return nil
}

func (s *PostService) GetUpvotes(ctx context.Context, userId uuid.UUID, postId ...uuid.UUID) ([]*domain.UpvoteEvent, error) {
	events, err := s.upvoteEventRepository.ListByIds(ctx, userId, postId...)
	if err != nil {
		return nil, err
	}
	return events, nil
}

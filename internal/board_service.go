package internal

import (
	"context"
	"errors"

	"github.com/fseemann/boards/internal/domain"
	"github.com/google/uuid"
)

var (
	ErrBoardAlreadyExists = errors.New("board already exists")
)

type BoardService struct {
	repository domain.BoardRepository
}

func NewBoardService(repository domain.BoardRepository) *BoardService {
	return &BoardService{
		repository: repository,
	}
}

func (s *BoardService) CreateBoard(ctx context.Context, name string) (*domain.Board, error) {
	board, err := domain.NewBoard(name)
	if err != nil {
		return nil, err
	}

	if s.repository.FindByName(ctx, board.Name) != nil {
		return nil, ErrBoardAlreadyExists
	}

	if err := s.repository.Save(ctx, board); err != nil {
		return nil, err
	}

	return board, nil
}

func (s *BoardService) ListBoards(ctx context.Context, page *domain.Page) ([]*domain.Board, error) {
	return s.repository.List(ctx, page)
}

func (s *BoardService) CountBoards(ctx context.Context) (int, error) {
	return s.repository.Count(ctx)
}

func (s *BoardService) GetBoard(ctx context.Context, id uuid.UUID) (*domain.Board, error) {
	return s.repository.Get(ctx, id)
}

package internal

import (
	"context"
	"errors"

	"github.com/fseemann/boards/internal/domain"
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

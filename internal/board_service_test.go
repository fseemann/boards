package internal

import (
	"context"
	"errors"
	"testing"

	"github.com/fseemann/boards/internal/domain"
	"github.com/google/uuid"
)

// MockBoardRepository is a mock implementation of BoardRepository for testing
type MockBoardRepository struct {
	boards    map[string]*domain.Board
	saveError error
}

func NewMockBoardRepository() *MockBoardRepository {
	return &MockBoardRepository{
		boards: make(map[string]*domain.Board),
	}
}

func (m *MockBoardRepository) Save(ctx context.Context, board *domain.Board) error {
	if m.saveError != nil {
		return m.saveError
	}
	m.boards[board.Name] = board
	return nil
}

func (m *MockBoardRepository) List(ctx context.Context, page *domain.Page) ([]*domain.Board, error) {
	return nil, nil // Not needed for CreateBoard tests
}

func (m *MockBoardRepository) Count(ctx context.Context) (int, error) {
	return 0, nil // Not needed for CreateBoard tests
}

func (m *MockBoardRepository) Get(ctx context.Context, id uuid.UUID) (*domain.Board, error) {
	return nil, nil // Not needed for CreateBoard tests
}

func (m *MockBoardRepository) FindByName(ctx context.Context, name string) *domain.Board {
	return m.boards[name]
}

func (m *MockBoardRepository) SetSaveError(err error) {
	m.saveError = err
}

func (m *MockBoardRepository) AddBoard(board *domain.Board) {
	m.boards[board.Name] = board
}

func TestBoardService_CreateBoard(t *testing.T) {
	tests := []struct {
		name          string
		boardName     string
		setupMock     func(*MockBoardRepository)
		expectedError error
		shouldSucceed bool
	}{
		{
			name:          "successful board creation",
			boardName:     "Test Board",
			setupMock:     func(m *MockBoardRepository) {},
			expectedError: nil,
			shouldSucceed: true,
		},
		{
			name:          "empty board name",
			boardName:     "",
			setupMock:     func(m *MockBoardRepository) {},
			expectedError: domain.ErrInvalidBoardName,
			shouldSucceed: false,
		},
		{
			name:          "whitespace only board name",
			boardName:     "   ",
			setupMock:     func(m *MockBoardRepository) {},
			expectedError: domain.ErrInvalidBoardName,
			shouldSucceed: false,
		},
		{
			name:      "board already exists",
			boardName: "Existing Board",
			setupMock: func(m *MockBoardRepository) {
				existingBoard, _ := domain.NewBoard("Existing Board")
				m.AddBoard(existingBoard)
			},
			expectedError: ErrBoardAlreadyExists,
			shouldSucceed: false,
		},
		{
			name:      "repository save error",
			boardName: "Valid Board",
			setupMock: func(m *MockBoardRepository) {
				m.SetSaveError(errors.New("database connection failed"))
			},
			expectedError: errors.New("database connection failed"),
			shouldSucceed: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Setup
			mockRepo := NewMockBoardRepository()
			tt.setupMock(mockRepo)
			service := NewBoardService(mockRepo)
			ctx := context.Background()

			// Execute
			board, err := service.CreateBoard(ctx, tt.boardName)

			// Assert
			if tt.shouldSucceed {
				if err != nil {
					t.Errorf("expected no error, got %v", err)
				}
				if board == nil {
					t.Error("expected board to be created, got nil")
				}
				if board != nil && board.Name != tt.boardName {
					t.Errorf("expected board name %q, got %q", tt.boardName, board.Name)
				}
			} else {
				if err == nil {
					t.Error("expected error, got nil")
				}
				if board != nil {
					t.Error("expected nil board, got non-nil")
				}
				if tt.expectedError != nil && err.Error() != tt.expectedError.Error() {
					t.Errorf("expected error %q, got %q", tt.expectedError.Error(), err.Error())
				}
			}
		})
	}
}

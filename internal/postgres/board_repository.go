package postgres

import (
	"context"
	"errors"

	"github.com/fseemann/boards/internal/domain"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
)

var (
	ErrBoardNotFound = errors.New("board not found")
)

type PostgresBoardRepository struct{}

func NewPostgresBoardRepository() *PostgresBoardRepository {
	return &PostgresBoardRepository{}
}

func WithTx(ctx context.Context, tx pgx.Tx) context.Context {
	return context.WithValue(ctx, "tx", tx)
}

func GetTx(ctx context.Context) pgx.Tx {
	tx, _ := ctx.Value("tx").(pgx.Tx)
	return tx
}

func (r *PostgresBoardRepository) Save(ctx context.Context, board *domain.Board) error {
	tx := GetTx(ctx)
	if tx == nil {
		return errors.New("no transaction in context")
	}

	query := `
		INSERT INTO boards (id, name, created_at) 
		VALUES ($1, $2, $3)
		ON CONFLICT (id) DO UPDATE SET 
			name = EXCLUDED.name,
			created_at = EXCLUDED.created_at`

	_, err := tx.Exec(ctx, query, board.Id, board.Name, board.CreatedAt)
	return err
}

func (r *PostgresBoardRepository) List(ctx context.Context, page *domain.Page) ([]*domain.Board, error) {
	tx := GetTx(ctx)
	if tx == nil {
		return nil, errors.New("no transaction in context")
	}

	query := `
		SELECT id, name, created_at 
		FROM boards 
		ORDER BY created_at DESC 
		LIMIT $1 OFFSET $2`

	rows, err := tx.Query(ctx, query, page.Limit, page.Offset)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var boards []*domain.Board
	for rows.Next() {
		board := &domain.Board{}
		err := rows.Scan(&board.Id, &board.Name, &board.CreatedAt)
		if err != nil {
			return nil, err
		}
		boards = append(boards, board)
	}

	if rows.Err() != nil {
		return nil, rows.Err()
	}

	return boards, nil
}

func (r *PostgresBoardRepository) Count(ctx context.Context) (int, error) {
	tx := GetTx(ctx)
	if tx == nil {
		return 0, errors.New("no transaction in context")
	}

	query := `SELECT COUNT(*) FROM boards`

	var count int
	err := tx.QueryRow(ctx, query).Scan(&count)
	if err != nil {
		return 0, err
	}

	return count, nil
}

func (r *PostgresBoardRepository) Get(ctx context.Context, id uuid.UUID) (*domain.Board, error) {
	tx := GetTx(ctx)
	if tx == nil {
		return nil, errors.New("no transaction in context")
	}

	query := `
		SELECT id, name, created_at 
		FROM boards 
		WHERE id = $1`

	board := &domain.Board{}
	err := tx.QueryRow(ctx, query, id).Scan(&board.Id, &board.Name, &board.CreatedAt)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrBoardNotFound
		}
		return nil, err
	}

	return board, nil
}

func (r *PostgresBoardRepository) FindByName(ctx context.Context, name string) *domain.Board {
	tx := GetTx(ctx)
	if tx == nil {
		return nil
	}

	query := `
		SELECT id, name, created_at 
		FROM boards 
		WHERE name = $1`

	board := &domain.Board{}
	err := tx.QueryRow(ctx, query, name).Scan(&board.Id, &board.Name, &board.CreatedAt)
	if err != nil {
		return nil
	}

	return board
}

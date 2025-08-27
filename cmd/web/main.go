package main

import (
	"context"
	"log"
	"net/http"
	"os"

	"github.com/fseemann/boards/internal"
	"github.com/fseemann/boards/internal/migrations"
	"github.com/fseemann/boards/internal/postgres"
	"github.com/fseemann/boards/internal/rest"
	"github.com/jackc/pgx/v5"
)

func main() {
	conn := setupDB(context.Background())
	withTx := createWithTx(conn)
	// Initialize repository, service, and handler
	boardRepo := postgres.NewPostgresBoardRepository()
	boardService := internal.NewBoardService(boardRepo)
	boardHandler := rest.NewBoardHandler(boardService)

	// Middleware to handle database transactions

	http.HandleFunc("POST /api/boards", withTx(boardHandler.CreateBoard))
	http.HandleFunc("GET /api/boards", withTx(boardHandler.ListBoards))
	http.HandleFunc("GET /api/boards/count", withTx(boardHandler.CountBoards))
	http.HandleFunc("GET /api/boards/{id}", withTx(boardHandler.GetBoard))

	log.Println("Server starting on :8080")
	log.Fatal(http.ListenAndServe(":8080", nil))
}

func setupDB(ctx context.Context) *pgx.Conn {
	databaseURL := os.Getenv("DATABASE_URL")
	if databaseURL == "" {
		log.Fatal("DATABASE_URL environment variable is required")
	}

	// Database connection using pgx
	conn, err := pgx.Connect(ctx, databaseURL)
	if err != nil {
		log.Fatal("Failed to connect to database:", err)
	}
	defer conn.Close(ctx)

	// Run migrations using pgx connection
	if err := migrations.RunMigrations(conn); err != nil {
		log.Fatal("Failed to run migrations:", err)
	}
	log.Println("Migrations completed successfully")
	return conn
}

func createWithTx(conn *pgx.Conn) func(http.HandlerFunc) http.HandlerFunc {
	withTx := func(handler http.HandlerFunc) http.HandlerFunc {
		return func(w http.ResponseWriter, r *http.Request) {
			tx, err := conn.Begin(r.Context())
			if err != nil {
				http.Error(w, "Database error", http.StatusInternalServerError)
				return
			}

			ctx := postgres.WithTx(r.Context(), tx)
			r = r.WithContext(ctx)

			handler(w, r)

			if err := tx.Commit(r.Context()); err != nil {
				tx.Rollback(r.Context())
				http.Error(w, "Database error", http.StatusInternalServerError)
				return
			}
		}
	}
	return withTx
}

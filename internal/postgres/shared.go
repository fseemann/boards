package postgres

import (
	"context"
	"log"
	"net/http"
	"os"

	"github.com/fseemann/boards/internal/migrations"
	"github.com/jackc/pgx/v5"
)

func SetupDB(ctx context.Context) *pgx.Conn {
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

func CreateWithTx(conn *pgx.Conn) func(http.HandlerFunc) http.HandlerFunc {
	withTx := func(handler http.HandlerFunc) http.HandlerFunc {
		return func(w http.ResponseWriter, r *http.Request) {
			tx, err := conn.Begin(r.Context())
			if err != nil {
				http.Error(w, "Database error", http.StatusInternalServerError)
				return
			}

			ctx := WithTx(r.Context(), tx)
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
func WithTx(ctx context.Context, tx pgx.Tx) context.Context {
	return context.WithValue(ctx, "tx", tx)
}

func GetTx(ctx context.Context) pgx.Tx {
	tx, _ := ctx.Value("tx").(pgx.Tx)
	return tx
}

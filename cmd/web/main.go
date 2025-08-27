package main

import (
	"context"
	"log"
	"net/http"

	"github.com/fseemann/boards/internal"
	"github.com/fseemann/boards/internal/postgres"
	"github.com/fseemann/boards/internal/rest"
)

func main() {
	conn := postgres.SetupDB(context.Background())
	withTx := postgres.CreateWithTx(conn)

	boardRepo := postgres.NewPostgresBoardRepository()
	boardService := internal.NewBoardService(boardRepo)
	boardHandler := rest.NewBoardHandler(boardService)

	http.HandleFunc("POST /api/boards", withTx(boardHandler.CreateBoard))
	http.HandleFunc("GET /api/boards", withTx(boardHandler.ListBoards))
	http.HandleFunc("GET /api/boards/count", withTx(boardHandler.CountBoards))
	http.HandleFunc("GET /api/boards/{id}", withTx(boardHandler.GetBoard))

	log.Println("Server starting on :8080")
	log.Fatal(http.ListenAndServe(":8080", nil))
}

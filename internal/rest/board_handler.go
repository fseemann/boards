package rest

import (
	"encoding/json"
	"net/http"
	"time"

	"github.com/fseemann/boards/internal"
	"github.com/fseemann/boards/internal/domain"
)

type BoardHandler struct {
	boardService *internal.BoardService
}

func NewBoardHandler(boardService *internal.BoardService) *BoardHandler {
	return &BoardHandler{
		boardService: boardService,
	}
}

type CreateBoardRequest struct {
	Name string `json:"name"`
}

type CreateBoardResponse struct {
	Id        string `json:"id"`
	Name      string `json:"name"`
	CreatedAt string `json:"created_at"`
}

func (h *BoardHandler) CreateBoard(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	var req CreateBoardRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "Invalid JSON", http.StatusBadRequest)
		return
	}

	if req.Name == "" {
		http.Error(w, "Board name is required", http.StatusBadRequest)
		return
	}

	board, err := h.boardService.CreateBoard(r.Context(), req.Name)
	if err != nil {
		if err == internal.ErrBoardAlreadyExists {
			http.Error(w, "Board already exists", http.StatusConflict)
			return
		}
		if err == domain.ErrInvalidBoardName {
			http.Error(w, "Invalid board name", http.StatusBadRequest)
			return
		}
		http.Error(w, "Internal server error", http.StatusInternalServerError)
		return
	}

	response := CreateBoardResponse{
		Id:        board.Id.String(),
		Name:      board.Name,
		CreatedAt: board.CreatedAt.Format(time.RFC3339),
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(response)
}

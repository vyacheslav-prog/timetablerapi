package httpserver

import (
	"context"
	"encoding/json"
	"log"
	"net/http"

	"timetablerapi/overview"
)

type viewPerformerService interface {
	ViewPerformerBoard(context.Context, string) (*overview.PerformerBoard, error)
}

func handleViewPerformerBoard(s viewPerformerService, w http.ResponseWriter, r *http.Request) {
	board, ovErr := s.ViewPerformerBoard(r.Context(), r.PathValue("boardId"))
	if ovErr != nil {
		http.Error(w, ovErr.Error(), http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	resErr := json.NewEncoder(w).Encode(struct {
		Title string `json:"title"`
	}{
		Title: board.Title(),
	})
	if resErr != nil {
		log.Print("can not to write a response:", resErr)
	}
}

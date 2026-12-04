package httpserver

import (
	"context"
	"log"
	"net/http"

	"timetablerapi/overview"
)

type viewPerformerService interface {
	ViewPerformerBoard(context.Context, string) (*overview.PerformerBoard, error)
}

func handleViewPerformerBoard(s viewPerformerService, w http.ResponseWriter, r *http.Request) {
	res, ovErr := s.ViewPerformerBoard(r.Context(), r.PathValue("boardId"))
	if ovErr != nil {
		http.Error(w, ovErr.Error(), http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	_, resErr := w.Write([]byte(`{"id":"` + res.Title() + `"}`))
	if resErr != nil {
		log.Print("can not to write a response:", resErr)
	}
}

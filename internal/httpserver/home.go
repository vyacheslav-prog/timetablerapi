package httpserver

import (
	"log"
	"net/http"
)

func handleHome(w http.ResponseWriter, _ *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	_, resErr := w.Write([]byte(`
{
	"actions": [
		{
			"http": "GET /performer-boards/{boardId}",
			"title": "view a performer board"
		},
		{
			"http": "POST /performers",
			"title": "add performer"
		},
		{
			"http": "POST /tasks",
			"title": "add task"
		}
	]
}
	`))
	if resErr != nil {
		log.Print("can not to write a response:", resErr)
	}
}

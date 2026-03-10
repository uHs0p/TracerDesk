package main

import (
	"net/http"
	"tracerdesk/backend/internal/app"
)

func main() {
	server, cleanup, err := app.NewServer()
	if err != nil {
		panic(err)
	}
	defer cleanup()
	if err := http.ListenAndServe(":8080", server.Handler); err != nil {
		panic(err)
	}
}

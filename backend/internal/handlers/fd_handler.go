package handlers

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"
)

type FD struct {
	ID      uint64 `json:"id"`
	Content string `json:"content"`
}

func FDHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Add("Content-Type", "application/json")
	w.WriteHeader(200)

	fds := []FD{}

	for i := range 100 {
		id := uint64(i) + 1
		fd := FD{
			ID:      id,
			Content: fmt.Sprintf("content: %d", id),
		}
		fds = append(fds, fd)
	}

	fdJson, err := json.Marshal(fds)
	if err != nil {
		log.Fatal("Error marshalling JSON:", err)
	}

	w.Write(fdJson)
}

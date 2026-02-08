package handlers

import (
	"encoding/json"
	"fmt"
	"net/http"
	"time"
)

type Handlers struct {
	mux *http.ServeMux
}

func (h *Handlers) HandleSSE(w http.ResponseWriter, r *http.Request) {
	fmt.Println("Client connected")
	w.Header().Set("Content-Type", "text/event-stream")
	w.Header().Set("Cache-Control", "no-cache")
	w.Header().Set("Connection", "keep-alive")

	flusher, ok := w.(http.Flusher)
	if !ok {
		http.Error(w, "Streaming not supported", http.StatusInternalServerError)
		return
	}

	ticker := time.NewTicker(5 * time.Second)
	defer ticker.Stop()

	for {
		select {
		case <-r.Context().Done():
			fmt.Println("Client disconnected")
			return

		case <-ticker.C:
			msg := map[string]any{
				"timestamp": time.Now(),
				"message":   "PONG",
			}

			b, err := json.Marshal(msg)
			if err != nil {
				return
			}

			fmt.Fprintf(w, "data: %s\n\n", b)
			flusher.Flush()
		}
	}
}

func (h *Handlers) Register() {
	fs := http.FileServer(http.Dir("./static"))

	h.mux.Handle("/", fs)
	h.mux.HandleFunc("/event/ping", h.HandleSSE)
}

func NewHandler(mux *http.ServeMux) *Handlers {
	return &Handlers{mux}
}
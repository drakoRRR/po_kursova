package server

import (
	"encoding/json"
	"net/http"

	"github.com/drakoRRR/po_kursova/internal/index"
)

type HTTPHandler struct {
	idx *index.InvertedIndex
}

func NewHTTPHandler(idx *index.InvertedIndex) *HTTPHandler {
	return &HTTPHandler{idx: idx}
}

func (h *HTTPHandler) RegisterRoutes(mux *http.ServeMux) {
	mux.HandleFunc("/search", h.searchHandler)
	mux.HandleFunc("/health", h.healthHandler)
}

func (h *HTTPHandler) searchHandler(w http.ResponseWriter, r *http.Request) {
	query := r.URL.Query().Get("q")
	if query == "" {
		http.Error(w, "missing query parameter 'q'", http.StatusBadRequest)
		return
	}

	results := h.idx.Search(query)
	resp := map[string]any{"query": query, "results": results}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(resp)
}

func (h *HTTPHandler) healthHandler(w http.ResponseWriter, r *http.Request) {
	w.WriteHeader(http.StatusOK)
	w.Write([]byte("OK"))
}

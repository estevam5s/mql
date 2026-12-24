package rest

import (
	"encoding/json"
	"fmt"
	"net/http"
)

type Handler struct {
	mux *http.ServeMux
}

func NewHandler() *Handler {
	h := &Handler{
		mux: http.NewServeMux(),
	}
	h.registerRoutes()
	return h
}

func (h *Handler) registerRoutes() {
	h.mux.HandleFunc("/health", h.health)
	h.mux.HandleFunc("/query", h.query)
	h.mux.HandleFunc("/collections", h.collections)
	h.mux.HandleFunc("/databases", h.databases)
}

func (h *Handler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	h.mux.ServeHTTP(w, r)
}

func (h *Handler) health(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]string{"status": "ok"})
}

func (h *Handler) query(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	var req struct {
		Query string `json:"query"`
		Db    string `json:"db"`
	}

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]string{
		"result": "query executed",
		"query":  req.Query,
	})
}

func (h *Handler) collections(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{
		"collections": []string{},
	})
}

func (h *Handler) databases(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{
		"databases": []string{},
	})
}

func StartServer(port string) error {
	handler := NewHandler()
	fmt.Printf("REST API server listening on port %s\n", port)
	return http.ListenAndServe(":"+port, handler)
}

var _ = fmt.Sprintf("")

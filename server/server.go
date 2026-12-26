package server

import (
	"encoding/json"
	"io"
	"net/http"
	"os"
	"path/filepath"

	"gittea.dev/lorenz-xyz/slide/shared"
)

type Handler struct {
	engine   *shared.Engine
	frontend http.Handler
}

func NewHandler(engine *shared.Engine) http.Handler {
	s := &Handler{engine: engine, frontend: newFrontendHandler()}
	mux := http.NewServeMux()
	mux.HandleFunc("GET /", s.index)
	mux.HandleFunc("GET /api/world", s.world)
	mux.HandleFunc("POST /api/pause", s.pause)
	mux.HandleFunc("POST /api/control", s.control)
	mux.HandleFunc("POST /api/shift", s.shift)
	mux.HandleFunc("POST /api/dyno", s.dyno)
	return mux
}

func (s *Handler) index(w http.ResponseWriter, r *http.Request) {
	if s.frontend == nil {
		http.Error(w, "frontend assets are missing; run make build-ui", http.StatusServiceUnavailable)
		return
	}
	s.frontend.ServeHTTP(w, r)
}

func newFrontendHandler() http.Handler {
	candidates := []string{}
	if configured := os.Getenv("WEB_DIR"); configured != "" {
		candidates = append(candidates, configured)
	}
	cwd, err := os.Getwd()
	if err == nil {
		candidates = append(candidates, filepath.Join(cwd, "web", "dist"), filepath.Join(cwd, "..", "web", "dist"))
	}
	if executable, err := os.Executable(); err == nil {
		dir := filepath.Dir(executable)
		candidates = append(candidates, filepath.Join(dir, "web", "dist"), filepath.Join(dir, "..", "web", "dist"))
	}
	for _, candidate := range candidates {
		if info, err := os.Stat(filepath.Join(candidate, "index.html")); err == nil && !info.IsDir() {
			return http.FileServer(http.Dir(candidate))
		}
	}
	return nil
}

func (s *Handler) world(w http.ResponseWriter, r *http.Request) {
	if r.URL.Query().Has("test") {
		s.engine.SetPaused(true)
	}
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(s.engine.Snapshot())
}

func (s *Handler) pause(w http.ResponseWriter, _ *http.Request) {
	s.engine.SetPaused(true)
	w.WriteHeader(http.StatusNoContent)
}

func (s *Handler) control(w http.ResponseWriter, r *http.Request) {
	var control shared.Control
	decoder := json.NewDecoder(r.Body)
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(&control); err != nil {
		http.Error(w, "invalid control input", http.StatusBadRequest)
		return
	}
	if err := decoder.Decode(new(any)); err != io.EOF {
		http.Error(w, "request must contain one JSON object", http.StatusBadRequest)
		return
	}
	if err := s.engine.SetControl(control); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (s *Handler) shift(w http.ResponseWriter, r *http.Request) {
	direction := 0
	switch r.URL.Query().Get("direction") {
	case "down":
		direction = -1
	case "up":
		direction = 1
	default:
		http.Error(w, "direction must be up or down", http.StatusBadRequest)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]int{"gear": s.engine.Shift(direction)})
}

func (s *Handler) dyno(w http.ResponseWriter, r *http.Request) {
	var input struct {
		Points []shared.DynoPoint `json:"points"`
	}
	decoder := json.NewDecoder(r.Body)
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(&input); err != nil {
		http.Error(w, "invalid dyno map", http.StatusBadRequest)
		return
	}
	if err := decoder.Decode(new(any)); err != io.EOF {
		http.Error(w, "request must contain one JSON object", http.StatusBadRequest)
		return
	}
	if err := s.engine.SetDynoMap(input.Points); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

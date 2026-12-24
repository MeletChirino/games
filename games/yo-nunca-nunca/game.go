package yonuncanunca

import (
	"embed"
	"encoding/json"
	"errors"
	"io"
	"io/fs"
	"math/rand/v2"
	"net/http"
	"strings"
	"sync"
)

//go:embed frases.json
var catalogJSON []byte

//go:embed web/*
var webFiles embed.FS

type catalog struct {
	ID              string       `json:"id"`
	SchemaVersion   int          `json:"schemaVersion"`
	Name            translations `json:"name"`
	DefaultLanguage string       `json:"defaultLanguage"`
	DefaultCategory string       `json:"defaultCategory"`
	DefaultMaxSpice int          `json:"defaultMaxSpice"`
	SpiceLevels     []spiceLevel `json:"spiceLevels"`
	Categories      []category   `json:"categories"`
	Phrases         []phrase     `json:"phrases"`
}

type translations map[string]string

type spiceLevel struct {
	Value  int          `json:"value"`
	Labels translations `json:"labels"`
}

type category struct {
	ID     string       `json:"id"`
	Labels translations `json:"labels"`
}

type phrase struct {
	ID         string       `json:"id"`
	Category   string       `json:"category"`
	SpiceLevel int          `json:"spiceLevel"`
	Text       translations `json:"text"`
}

type state struct {
	Revision      uint64 `json:"revision"`
	Category      string `json:"category"`
	MaxSpice      int    `json:"maxSpice"`
	CurrentPhrase phrase `json:"currentPhrase"`
}

type drawRequest struct {
	Category string `json:"category"`
	MaxSpice int    `json:"maxSpice"`
}

type gameServer struct {
	catalog catalog
	mu      sync.RWMutex
	state   state
	used    map[string]struct{}
}

// NewHandler creates the in-memory group game and serves its mobile UI and API.
func NewHandler() (http.Handler, error) {
	var data catalog
	if err := json.Unmarshal(catalogJSON, &data); err != nil {
		return nil, err
	}
	if err := validateCatalog(data); err != nil {
		return nil, err
	}

	game := &gameServer{
		catalog: data,
		used:    make(map[string]struct{}),
		state: state{
			Revision: 1,
			Category: data.DefaultCategory,
			MaxSpice: data.DefaultMaxSpice,
		},
	}
	eligible := game.eligible(data.DefaultCategory, data.DefaultMaxSpice)
	game.state.CurrentPhrase = eligible[rand.IntN(len(eligible))]
	game.used[game.state.CurrentPhrase.ID] = struct{}{}

	mux := http.NewServeMux()
	mux.HandleFunc("/api/v1/catalog", game.handleCatalog)
	mux.HandleFunc("/api/v1/state", game.handleState)
	mux.HandleFunc("/api/v1/draw", game.handleDraw)
	web, err := fs.Sub(webFiles, "web")
	if err != nil {
		return nil, err
	}
	mux.Handle("/", http.FileServer(http.FS(web)))
	return securityHeaders(mux), nil
}

func validateCatalog(data catalog) error {
	if data.ID != "yo-nunca-nunca" || data.SchemaVersion != 1 {
		return errors.New("unsupported Yo nunca nunca catalog")
	}
	languages := []string{"es", "en", "fr"}
	if !hasTranslations(data.Name, languages) {
		return errors.New("game name must be translated into es, en and fr")
	}
	if len(data.Phrases) == 0 || len(data.Categories) == 0 || len(data.SpiceLevels) == 0 {
		return errors.New("catalog must contain phrases, categories and spice levels")
	}

	categories := make(map[string]struct{}, len(data.Categories))
	for _, item := range data.Categories {
		if item.ID == "" || !hasTranslations(item.Labels, languages) {
			return errors.New("each category needs an id and es/en/fr labels")
		}
		if _, exists := categories[item.ID]; exists {
			return errors.New("duplicate category id: " + item.ID)
		}
		categories[item.ID] = struct{}{}
	}
	levels := make(map[int]struct{}, len(data.SpiceLevels))
	for _, level := range data.SpiceLevels {
		if !hasTranslations(level.Labels, languages) {
			return errors.New("each spice level needs es/en/fr labels")
		}
		levels[level.Value] = struct{}{}
	}
	if _, ok := categories[data.DefaultCategory]; !ok && data.DefaultCategory != "all" {
		return errors.New("default category does not exist")
	}
	if _, ok := levels[data.DefaultMaxSpice]; !ok {
		return errors.New("default spice level does not exist")
	}

	phraseIDs := make(map[string]struct{}, len(data.Phrases))
	for _, item := range data.Phrases {
		if item.ID == "" || !hasTranslations(item.Text, languages) {
			return errors.New("each phrase needs an id and es/en/fr text")
		}
		if _, exists := phraseIDs[item.ID]; exists {
			return errors.New("duplicate phrase id: " + item.ID)
		}
		phraseIDs[item.ID] = struct{}{}
		if _, ok := categories[item.Category]; !ok {
			return errors.New("phrase has an unknown category: " + item.ID)
		}
		if _, ok := levels[item.SpiceLevel]; !ok {
			return errors.New("phrase has an unknown spice level: " + item.ID)
		}
	}
	return nil
}

func hasTranslations(values translations, languages []string) bool {
	for _, language := range languages {
		if strings.TrimSpace(values[language]) == "" {
			return false
		}
	}
	return true
}

func (g *gameServer) eligible(categoryID string, maxSpice int) []phrase {
	items := make([]phrase, 0, len(g.catalog.Phrases))
	for _, item := range g.catalog.Phrases {
		if (categoryID == "all" || item.Category == categoryID) && item.SpiceLevel <= maxSpice {
			items = append(items, item)
		}
	}
	return items
}

func (g *gameServer) handleCatalog(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		writeError(w, http.StatusMethodNotAllowed, "method-not-allowed")
		return
	}
	writeJSON(w, http.StatusOK, g.catalog)
}

func (g *gameServer) handleState(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		writeError(w, http.StatusMethodNotAllowed, "method-not-allowed")
		return
	}
	g.mu.RLock()
	current := g.state
	g.mu.RUnlock()
	writeJSON(w, http.StatusOK, current)
}

func (g *gameServer) handleDraw(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeError(w, http.StatusMethodNotAllowed, "method-not-allowed")
		return
	}
	defer r.Body.Close()
	decoder := json.NewDecoder(http.MaxBytesReader(w, r.Body, 1024))
	decoder.DisallowUnknownFields()
	var request drawRequest
	if err := decoder.Decode(&request); err != nil {
		writeError(w, http.StatusBadRequest, "invalid-json")
		return
	}
	if err := decoder.Decode(&struct{}{}); err != io.EOF {
		writeError(w, http.StatusBadRequest, "invalid-json")
		return
	}

	categoryExists := request.Category == "all"
	for _, item := range g.catalog.Categories {
		if item.ID == request.Category {
			categoryExists = true
			break
		}
	}
	if !categoryExists {
		writeError(w, http.StatusBadRequest, "invalid-category")
		return
	}
	levelExists := false
	for _, item := range g.catalog.SpiceLevels {
		if item.Value == request.MaxSpice {
			levelExists = true
			break
		}
	}
	if !levelExists {
		writeError(w, http.StatusBadRequest, "invalid-spice-level")
		return
	}

	g.mu.Lock()
	eligible := g.eligible(request.Category, request.MaxSpice)
	if len(eligible) == 0 {
		g.mu.Unlock()
		writeError(w, http.StatusUnprocessableEntity, "no-matching-phrases")
		return
	}
	if request.Category != g.state.Category || request.MaxSpice != g.state.MaxSpice {
		g.used = make(map[string]struct{})
	}
	candidates := make([]phrase, 0, len(eligible))
	for _, item := range eligible {
		if _, seen := g.used[item.ID]; !seen {
			candidates = append(candidates, item)
		}
	}
	if len(candidates) == 0 {
		g.used = make(map[string]struct{})
		candidates = eligible
	}
	if len(candidates) > 1 {
		withoutCurrent := make([]phrase, 0, len(candidates)-1)
		for _, item := range candidates {
			if item.ID != g.state.CurrentPhrase.ID {
				withoutCurrent = append(withoutCurrent, item)
			}
		}
		if len(withoutCurrent) > 0 {
			candidates = withoutCurrent
		}
	}

	g.state.Revision++
	g.state.Category = request.Category
	g.state.MaxSpice = request.MaxSpice
	g.state.CurrentPhrase = candidates[rand.IntN(len(candidates))]
	g.used[g.state.CurrentPhrase.ID] = struct{}{}
	current := g.state
	g.mu.Unlock()
	writeJSON(w, http.StatusOK, current)
}

func writeJSON(w http.ResponseWriter, status int, value any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.Header().Set("Cache-Control", "no-store")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(value)
}

func writeError(w http.ResponseWriter, status int, message string) {
	writeJSON(w, status, map[string]string{"error": message})
}

func securityHeaders(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("X-Content-Type-Options", "nosniff")
		w.Header().Set("Content-Security-Policy", "default-src 'self'; script-src 'self'; style-src 'self'; img-src 'self' data:; connect-src 'self'; base-uri 'none'; frame-ancestors 'none'")
		next.ServeHTTP(w, r)
	})
}

package yonuncanunca

import (
	"embed"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"log"
	"math/rand/v2"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"unicode/utf8"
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
	DefaultMaxSpice int          `json:"defaultMaxSpice"`
	SpiceLevels     []spiceLevel `json:"spiceLevels"`
	Phrases         []phrase     `json:"phrases"`
}

type translations map[string]string

type spiceLevel struct {
	Value  int          `json:"value"`
	Labels translations `json:"labels"`
}

type phrase struct {
	ID         string       `json:"id"`
	SpiceLevel int          `json:"spiceLevel"`
	Banned     bool         `json:"banned"`
	Text       translations `json:"text"`
}

type state struct {
	Revision      uint64  `json:"revision"`
	MaxSpice      int     `json:"maxSpice"`
	CurrentPhrase *phrase `json:"currentPhrase"`
}

type drawRequest struct {
	MaxSpice int `json:"maxSpice"`
}
type banRequest struct {
	PhraseID string `json:"phraseId"`
	Revision uint64 `json:"revision"`
}

type gameServer struct {
	catalog     catalog
	mu          sync.RWMutex
	state       state
	used        map[string]struct{}
	pending     *pendingStore
	catalogPath string
}

// NewHandler loads the game and pending phrase store, then serves its mobile UI and API.
func NewHandler(pendingPath string) (http.Handler, error) {
	pending, err := newPendingStore(pendingPath)
	if err != nil {
		return nil, err
	}
	catalogPath := filepath.Join(filepath.Dir(pendingPath), "frases.json")
	data, err := loadCatalog(catalogPath)
	if err != nil {
		return nil, err
	}
	if err := validateCatalog(data); err != nil {
		return nil, err
	}

	game := &gameServer{
		catalog:     data,
		catalogPath: catalogPath,
		pending:     pending,
		used:        make(map[string]struct{}),
		state: state{
			Revision: 1,
			MaxSpice: data.DefaultMaxSpice,
		},
	}
	game.state.CurrentPhrase = game.nextPhraseLocked(data.DefaultMaxSpice)

	mux := http.NewServeMux()
	mux.HandleFunc("/api/v1/catalog", game.handleCatalog)
	mux.HandleFunc("/api/v1/state", game.handleState)
	mux.HandleFunc("/api/v1/draw", game.handleDraw)
	mux.HandleFunc("/api/v1/ban", game.handleBan)
	mux.HandleFunc("/api/v1/submissions", game.handleSubmission)
	web, err := fs.Sub(webFiles, "web")
	if err != nil {
		return nil, err
	}
	mux.Handle("/", http.FileServer(http.FS(web)))
	return securityHeaders(mux), nil
}

func loadCatalog(path string) (catalog, error) {
	data, err := os.ReadFile(path)
	if errors.Is(err, os.ErrNotExist) {
		if err := writeAtomicJSON(path, json.RawMessage(catalogJSON)); err != nil {
			return catalog{}, fmt.Errorf("initialize phrase catalog: %w", err)
		}
		data = catalogJSON
	} else if err != nil {
		return catalog{}, fmt.Errorf("read phrase catalog: %w", err)
	}
	var result catalog
	if err := json.Unmarshal(data, &result); err != nil {
		return catalog{}, fmt.Errorf("decode phrase catalog: %w", err)
	}
	return result, nil
}

func validateCatalog(data catalog) error {
	if data.ID != "yo-nunca-nunca" || data.SchemaVersion != 1 {
		return errors.New("unsupported Yo nunca nunca catalog")
	}
	languages := []string{"es", "en", "fr"}
	if !hasTranslations(data.Name, languages) {
		return errors.New("game name must be translated into es, en and fr")
	}
	if len(data.Phrases) == 0 || len(data.SpiceLevels) == 0 {
		return errors.New("catalog must contain phrases and spice levels")
	}
	levels := make(map[int]struct{}, len(data.SpiceLevels))
	for _, level := range data.SpiceLevels {
		if !hasTranslations(level.Labels, languages) {
			return errors.New("each spice level needs es/en/fr labels")
		}
		levels[level.Value] = struct{}{}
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

func (g *gameServer) eligible(maxSpice int) []phrase {
	items := make([]phrase, 0, len(g.catalog.Phrases))
	for _, item := range g.catalog.Phrases {
		if item.SpiceLevel <= maxSpice && !item.Banned {
			items = append(items, item)
		}
	}
	return items
}

func (g *gameServer) nextPhraseLocked(maxSpice int) *phrase {
	eligible := g.eligible(maxSpice)
	if len(eligible) == 0 {
		return nil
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
	if g.state.CurrentPhrase != nil && len(candidates) > 1 {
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
	selected := candidates[rand.IntN(len(candidates))]
	g.used[selected.ID] = struct{}{}
	return &selected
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
	if request.MaxSpice != g.state.MaxSpice {
		g.used = make(map[string]struct{})
	}
	next := g.nextPhraseLocked(request.MaxSpice)
	if next == nil {
		g.mu.Unlock()
		writeError(w, http.StatusUnprocessableEntity, "no-matching-phrases")
		return
	}
	g.state.Revision++
	g.state.MaxSpice = request.MaxSpice
	g.state.CurrentPhrase = next
	current := g.state
	g.mu.Unlock()
	writeJSON(w, http.StatusOK, current)
}

func (g *gameServer) handleBan(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeError(w, http.StatusMethodNotAllowed, "method-not-allowed")
		return
	}
	defer r.Body.Close()
	decoder := json.NewDecoder(http.MaxBytesReader(w, r.Body, 1024))
	decoder.DisallowUnknownFields()
	var request banRequest
	if err := decoder.Decode(&request); err != nil {
		writeError(w, http.StatusBadRequest, "invalid-json")
		return
	}
	if err := decoder.Decode(&struct{}{}); err != io.EOF {
		writeError(w, http.StatusBadRequest, "invalid-json")
		return
	}
	if strings.TrimSpace(request.PhraseID) == "" {
		writeError(w, http.StatusBadRequest, "invalid-phrase-id")
		return
	}

	g.mu.Lock()
	if g.state.CurrentPhrase == nil || g.state.CurrentPhrase.ID != request.PhraseID || g.state.Revision != request.Revision {
		g.mu.Unlock()
		writeError(w, http.StatusConflict, "phrase-not-current")
		return
	}
	reported := *g.state.CurrentPhrase
	updated := g.catalog
	updated.Phrases = append([]phrase(nil), g.catalog.Phrases...)
	for index := range updated.Phrases {
		if updated.Phrases[index].ID == reported.ID {
			updated.Phrases[index].Banned = true
			break
		}
	}
	if err := writeAtomicJSON(g.catalogPath, updated); err != nil {
		g.mu.Unlock()
		log.Printf("marcar frase como baneada: %v", err)
		writeError(w, http.StatusInternalServerError, "ban-failed")
		return
	}
	g.catalog = updated
	g.state.CurrentPhrase = g.nextPhraseLocked(g.state.MaxSpice)
	g.state.Revision++
	current := g.state
	g.mu.Unlock()
	writeJSON(w, http.StatusOK, current)
}

func (g *gameServer) handleSubmission(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeError(w, http.StatusMethodNotAllowed, "method-not-allowed")
		return
	}
	defer r.Body.Close()
	decoder := json.NewDecoder(http.MaxBytesReader(w, r.Body, 8192))
	decoder.DisallowUnknownFields()
	var request struct {
		Text     string `json:"text"`
		Language string `json:"language"`
	}
	if err := decoder.Decode(&request); err != nil {
		writeError(w, http.StatusBadRequest, "invalid-json")
		return
	}
	if err := decoder.Decode(&struct{}{}); err != io.EOF {
		writeError(w, http.StatusBadRequest, "invalid-json")
		return
	}

	language := strings.ToLower(strings.TrimSpace(request.Language))
	switch language {
	case "es", "en", "fr":
	default:
		writeError(w, http.StatusBadRequest, "unsupported-language")
		return
	}
	text := normalizePhrase(request.Text)
	runeCount := utf8.RuneCountInString(text)
	if runeCount < 5 {
		writeError(w, http.StatusUnprocessableEntity, "phrase-too-short")
		return
	}
	if runeCount > 500 {
		writeError(w, http.StatusRequestEntityTooLarge, "phrase-too-long")
		return
	}

	entry, err := g.pending.add(text, language)
	if errors.Is(err, errDuplicatePendingPhrase) {
		writeError(w, http.StatusConflict, "duplicate-phrase")
		return
	}
	if err != nil {
		log.Printf("guardar frase pendiente: %v", err)
		writeError(w, http.StatusInternalServerError, "save-failed")
		return
	}
	writeJSON(w, http.StatusCreated, struct {
		ID          string `json:"id"`
		Status      string `json:"status"`
		SubmittedAt string `json:"submittedAt"`
	}{ID: entry.ID, Status: entry.Status, SubmittedAt: entry.SubmittedAt})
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

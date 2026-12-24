package yonuncanunca

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
)

func TestPendingStoreConcurrentAddsPreserveAIFields(t *testing.T) {
	path := filepath.Join(t.TempDir(), "frases-pendientes.json")
	initial := `{"schemaVersion":1,"phrases":[{"id":"existing","text":"A phrase waiting for review","language":"en","submittedAt":"2026-01-01T00:00:00Z","status":"pending_review","translations":{"en":"A phrase waiting for review"},"spiceLevel":1}]}`
	if err := os.WriteFile(path, []byte(initial), 0o600); err != nil {
		t.Fatal(err)
	}
	store, err := newPendingStore(path)
	if err != nil {
		t.Fatal(err)
	}

	const count = 24
	var wait sync.WaitGroup
	errs := make(chan error, count)
	for i := range count {
		wait.Add(1)
		go func(i int) {
			defer wait.Done()
			_, err := store.add(fmt.Sprintf("A distinct suggested phrase number %02d", i), "en")
			errs <- err
		}(i)
	}
	wait.Wait()
	close(errs)
	for err := range errs {
		if err != nil {
			t.Errorf("concurrent add failed: %v", err)
		}
	}

	document, err := store.read()
	if err != nil {
		t.Fatal(err)
	}
	if got, want := len(document.Phrases), count+1; got != want {
		t.Fatalf("stored phrase count = %d, want %d", got, want)
	}
	var enriched map[string]json.RawMessage
	if err := json.Unmarshal(document.Phrases[0], &enriched); err != nil {
		t.Fatal(err)
	}
	for _, key := range []string{"translations", "spiceLevel"} {
		if _, ok := enriched[key]; !ok {
			t.Errorf("AI-enriched field %q was lost during append", key)
		}
	}
}

func TestSubmissionHandlerKeepsPhrasesOutOfPublishedDeck(t *testing.T) {
	publishedCount := len(phraseCatalogForTest(t))
	path := filepath.Join(t.TempDir(), "frases-pendientes.json")
	handler, err := NewHandler(path)
	if err != nil {
		t.Fatal(err)
	}

	request := func(body string) *httptest.ResponseRecorder {
		t.Helper()
		req := httptest.NewRequest("POST", "/api/v1/submissions", strings.NewReader(body))
		req.Header.Set("Content-Type", "application/json")
		response := httptest.NewRecorder()
		handler.ServeHTTP(response, req)
		return response
	}

	if response := request(`{"text":"ok","language":"es"}`); response.Code != 422 {
		t.Fatalf("short phrase status = %d, want 422", response.Code)
	}
	if response := request(`{"text":"Una frase de prueba","language":"xx"}`); response.Code != 400 {
		t.Fatalf("unsupported language status = %d, want 400", response.Code)
	}
	if response := request(fmt.Sprintf(`{"text":%q,"language":"es"}`, strings.Repeat("a", 501))); response.Code != 413 {
		t.Fatalf("long phrase status = %d, want 413", response.Code)
	}
	response := request(`{"text":"  Yo nunca nunca bailé  ","language":"es"}`)
	if response.Code != 201 {
		t.Fatalf("valid submission status = %d, want 201: %s", response.Code, response.Body.String())
	}
	if response := request(`{"text":"Yo   nunca nunca bailé","language":"es"}`); response.Code != 409 {
		t.Fatalf("duplicate phrase status = %d, want 409", response.Code)
	}

	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	var document struct {
		SchemaVersion int               `json:"schemaVersion"`
		Phrases       []json.RawMessage `json:"phrases"`
	}
	if err := json.Unmarshal(data, &document); err != nil {
		t.Fatal(err)
	}
	if document.SchemaVersion != pendingSchemaVersion || len(document.Phrases) != 1 {
		t.Fatalf("pending JSON = version %d with %d phrases, want version %d with 1 phrase", document.SchemaVersion, len(document.Phrases), pendingSchemaVersion)
	}
	var saved pendingPhrase
	if err := json.Unmarshal(document.Phrases[0], &saved); err != nil {
		t.Fatal(err)
	}
	if saved.Text != "Yo nunca nunca bailé" || saved.Language != "es" || saved.Status != "pending_review" {
		t.Fatalf("saved phrase = %#v", saved)
	}
	var savedFields map[string]json.RawMessage
	if err := json.Unmarshal(document.Phrases[0], &savedFields); err != nil {
		t.Fatal(err)
	}
	for _, key := range []string{"translations", "spiceLevel"} {
		if _, ok := savedFields[key]; ok {
			t.Errorf("new phrase unexpectedly has %q before review", key)
		}
	}
	if got := len(phraseCatalogForTest(t)); got != publishedCount {
		t.Fatalf("published catalog has %d phrases after submission, want unchanged count %d", got, publishedCount)
	}
}

func phraseCatalogForTest(t *testing.T) []phrase {
	t.Helper()
	var data catalog
	if err := json.Unmarshal(catalogJSON, &data); err != nil {
		t.Fatal(err)
	}
	for _, item := range data.Phrases {
		if item.Text["es"] == "Yo nunca nunca bailé" {
			t.Fatal("user submission was added to the published phrase catalog")
		}
	}
	return data.Phrases
}

func TestCatalogAndDrawHaveNoCategories(t *testing.T) {
	handler, err := NewHandler(filepath.Join(t.TempDir(), "frases-pendientes.json"))
	if err != nil {
		t.Fatal(err)
	}
	catalogResponse := httptest.NewRecorder()
	handler.ServeHTTP(catalogResponse, httptest.NewRequest(http.MethodGet, "/api/v1/catalog", nil))
	var catalogData map[string]json.RawMessage
	if err := json.Unmarshal(catalogResponse.Body.Bytes(), &catalogData); err != nil {
		t.Fatal(err)
	}
	for _, key := range []string{"categories", "defaultCategory"} {
		if _, ok := catalogData[key]; ok {
			t.Errorf("catalog still exposes %q", key)
		}
	}
	var published struct {
		Phrases []json.RawMessage `json:"phrases"`
	}
	if err := json.Unmarshal(catalogResponse.Body.Bytes(), &published); err != nil {
		t.Fatal(err)
	}
	for _, raw := range published.Phrases {
		var item map[string]json.RawMessage
		if err := json.Unmarshal(raw, &item); err != nil {
			t.Fatal(err)
		}
		if _, ok := item["category"]; ok {
			t.Fatal("published phrase still has a category")
		}
	}

	draw := httptest.NewRecorder()
	handler.ServeHTTP(draw, httptest.NewRequest(http.MethodPost, "/api/v1/draw", strings.NewReader(`{"maxSpice":0}`)))
	if draw.Code != http.StatusOK {
		t.Fatalf("category-free draw status = %d, want 200: %s", draw.Code, draw.Body.String())
	}
	var drawState map[string]json.RawMessage
	if err := json.Unmarshal(draw.Body.Bytes(), &drawState); err != nil {
		t.Fatal(err)
	}
	if _, ok := drawState["category"]; ok {
		t.Fatal("game state still has a category")
	}

	oldFilter := httptest.NewRecorder()
	handler.ServeHTTP(oldFilter, httptest.NewRequest(http.MethodPost, "/api/v1/draw", strings.NewReader(`{"category":"food","maxSpice":0}`)))
	if oldFilter.Code != http.StatusBadRequest {
		t.Fatalf("old category filter status = %d, want 400", oldFilter.Code)
	}
}

func TestConcurrentBanPersistsOnceAndSurvivesRestart(t *testing.T) {
	pendingPath := filepath.Join(t.TempDir(), "frases-pendientes.json")
	handler, err := NewHandler(pendingPath)
	if err != nil {
		t.Fatal(err)
	}
	initial := gameStateForTest(t, handler)
	if initial.CurrentPhrase == nil {
		t.Fatal("expected an initial phrase")
	}
	requestBody, err := json.Marshal(banRequest{PhraseID: initial.CurrentPhrase.ID, Revision: initial.Revision})
	if err != nil {
		t.Fatal(err)
	}

	const attempts = 2
	var wait sync.WaitGroup
	statuses := make(chan int, attempts)
	start := make(chan struct{})
	for range attempts {
		wait.Add(1)
		go func() {
			defer wait.Done()
			<-start
			request := httptest.NewRequest(http.MethodPost, "/api/v1/ban", bytes.NewReader(requestBody))
			response := httptest.NewRecorder()
			handler.ServeHTTP(response, request)
			statuses <- response.Code
		}()
	}
	close(start)
	wait.Wait()
	close(statuses)
	var accepted, stale int
	for status := range statuses {
		switch status {
		case http.StatusOK:
			accepted++
		case http.StatusConflict:
			stale++
		default:
			t.Errorf("ban status = %d, want 200 or 409", status)
		}
	}
	if accepted != 1 || stale != 1 {
		t.Fatalf("concurrent ban results = %d accepted, %d stale; want one of each", accepted, stale)
	}

	banPath := filepath.Join(filepath.Dir(pendingPath), "frases-baneadas.json")
	data, err := os.ReadFile(banPath)
	if err != nil {
		t.Fatal(err)
	}
	var bans bannedDocument
	if err := json.Unmarshal(data, &bans); err != nil {
		t.Fatal(err)
	}
	if len(bans.Phrases) != 1 || bans.Phrases[0].ID != initial.CurrentPhrase.ID {
		t.Fatalf("persisted bans = %#v, want only %s", bans.Phrases, initial.CurrentPhrase.ID)
	}
	current := gameStateForTest(t, handler)
	if current.CurrentPhrase == nil || current.CurrentPhrase.ID == initial.CurrentPhrase.ID {
		t.Fatal("banned phrase remained the shared current phrase")
	}

	restarted, err := NewHandler(pendingPath)
	if err != nil {
		t.Fatal(err)
	}
	if afterRestart := gameStateForTest(t, restarted); afterRestart.CurrentPhrase == nil || afterRestart.CurrentPhrase.ID == initial.CurrentPhrase.ID {
		t.Fatal("banned phrase returned after restarting the game")
	}
}

func TestBanRejectsStalePhoneState(t *testing.T) {
	pendingPath := filepath.Join(t.TempDir(), "frases-pendientes.json")
	handler, err := NewHandler(pendingPath)
	if err != nil {
		t.Fatal(err)
	}
	stale := gameStateForTest(t, handler)
	body, err := json.Marshal(drawRequest{MaxSpice: stale.MaxSpice})
	if err != nil {
		t.Fatal(err)
	}
	draw := httptest.NewRecorder()
	handler.ServeHTTP(draw, httptest.NewRequest(http.MethodPost, "/api/v1/draw", bytes.NewReader(body)))
	if draw.Code != http.StatusOK {
		t.Fatalf("draw status = %d, want 200", draw.Code)
	}
	banBody, err := json.Marshal(banRequest{PhraseID: stale.CurrentPhrase.ID, Revision: stale.Revision})
	if err != nil {
		t.Fatal(err)
	}
	response := httptest.NewRecorder()
	handler.ServeHTTP(response, httptest.NewRequest(http.MethodPost, "/api/v1/ban", bytes.NewReader(banBody)))
	if response.Code != http.StatusConflict {
		t.Fatalf("stale ban status = %d, want 409", response.Code)
	}
	data, err := os.ReadFile(filepath.Join(filepath.Dir(pendingPath), "frases-baneadas.json"))
	if err != nil {
		t.Fatal(err)
	}
	var bans bannedDocument
	if err := json.Unmarshal(data, &bans); err != nil {
		t.Fatal(err)
	}
	if len(bans.Phrases) != 0 {
		t.Fatalf("stale ban was persisted: %#v", bans.Phrases)
	}
}

func gameStateForTest(t *testing.T, handler http.Handler) state {
	t.Helper()
	response := httptest.NewRecorder()
	handler.ServeHTTP(response, httptest.NewRequest(http.MethodGet, "/api/v1/state", nil))
	if response.Code != http.StatusOK {
		t.Fatalf("state status = %d, want 200", response.Code)
	}
	var current state
	if err := json.Unmarshal(response.Body.Bytes(), &current); err != nil {
		t.Fatal(err)
	}
	return current
}

func TestPendingStoreRejectsDuplicate(t *testing.T) {
	store, err := newPendingStore(filepath.Join(t.TempDir(), "frases-pendientes.json"))
	if err != nil {
		t.Fatal(err)
	}
	if _, err := store.add("Una frase irrepetible para probar", "es"); err != nil {
		t.Fatal(err)
	}
	if _, err := store.add(" Una   frase irrepetible para probar ", "es"); !errors.Is(err, errDuplicatePendingPhrase) {
		t.Fatalf("duplicate add error = %v, want %v", err, errDuplicatePendingPhrase)
	}
}

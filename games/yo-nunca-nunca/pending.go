package yonuncanunca

import (
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"
)

const pendingSchemaVersion = 1

var errDuplicatePendingPhrase = errors.New("phrase is already pending")

type pendingDocument struct {
	SchemaVersion int               `json:"schemaVersion"`
	Phrases       []json.RawMessage `json:"phrases"`
}

type pendingPhrase struct {
	ID          string `json:"id"`
	Text        string `json:"text"`
	Language    string `json:"language"`
	SubmittedAt string `json:"submittedAt"`
	Status      string `json:"status"`
}

type pendingStore struct {
	path string
	mu   sync.Mutex
}

func newPendingStore(path string) (*pendingStore, error) {
	if strings.TrimSpace(path) == "" {
		return nil, errors.New("pending phrase path must not be empty")
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return nil, fmt.Errorf("create pending phrase directory: %w", err)
	}

	store := &pendingStore{path: path}
	if _, err := os.Stat(path); errors.Is(err, os.ErrNotExist) {
		if err := store.write(pendingDocument{SchemaVersion: pendingSchemaVersion, Phrases: []json.RawMessage{}}); err != nil {
			return nil, fmt.Errorf("create pending phrase file: %w", err)
		}
	} else if err != nil {
		return nil, fmt.Errorf("stat pending phrase file: %w", err)
	}
	if _, err := store.read(); err != nil {
		return nil, err
	}
	return store, nil
}

func (store *pendingStore) add(text, language string) (pendingPhrase, error) {
	text = normalizePhrase(text)
	id, err := newPendingID()
	if err != nil {
		return pendingPhrase{}, fmt.Errorf("create pending phrase id: %w", err)
	}
	entry := pendingPhrase{
		ID:          id,
		Text:        text,
		Language:    language,
		SubmittedAt: time.Now().UTC().Format(time.RFC3339Nano),
		Status:      "pending_review",
	}

	store.mu.Lock()
	defer store.mu.Unlock()

	document, err := store.read()
	if err != nil {
		return pendingPhrase{}, err
	}
	for _, raw := range document.Phrases {
		var existing pendingPhrase
		if err := json.Unmarshal(raw, &existing); err != nil {
			return pendingPhrase{}, fmt.Errorf("decode pending phrase: %w", err)
		}
		if strings.EqualFold(existing.Language, language) && strings.EqualFold(normalizePhrase(existing.Text), text) {
			return pendingPhrase{}, errDuplicatePendingPhrase
		}
	}

	raw, err := json.Marshal(entry)
	if err != nil {
		return pendingPhrase{}, fmt.Errorf("encode pending phrase: %w", err)
	}
	document.Phrases = append(document.Phrases, raw)
	if err := store.write(document); err != nil {
		return pendingPhrase{}, err
	}
	return entry, nil
}

func (store *pendingStore) read() (pendingDocument, error) {
	data, err := os.ReadFile(store.path)
	if err != nil {
		return pendingDocument{}, fmt.Errorf("read pending phrase file: %w", err)
	}
	var document pendingDocument
	if err := json.Unmarshal(data, &document); err != nil {
		return pendingDocument{}, fmt.Errorf("decode pending phrase file: %w", err)
	}
	if document.SchemaVersion != pendingSchemaVersion {
		return pendingDocument{}, fmt.Errorf("unsupported pending phrase schema version %d", document.SchemaVersion)
	}
	if document.Phrases == nil {
		document.Phrases = []json.RawMessage{}
	}
	for _, raw := range document.Phrases {
		var entry pendingPhrase
		if err := json.Unmarshal(raw, &entry); err != nil {
			return pendingDocument{}, fmt.Errorf("decode pending phrase entry: %w", err)
		}
		if strings.TrimSpace(entry.ID) == "" || strings.TrimSpace(entry.Text) == "" || strings.TrimSpace(entry.Language) == "" {
			return pendingDocument{}, errors.New("pending phrase entry is missing id, text or language")
		}
	}
	return document, nil
}

func (store *pendingStore) write(document pendingDocument) error {
	return writeAtomicJSON(store.path, document)
}

func writeAtomicJSON(path string, value any) error {
	temp, err := os.CreateTemp(filepath.Dir(path), ".json-write-*.tmp")
	if err != nil {
		return fmt.Errorf("create temporary JSON file: %w", err)
	}
	tempPath := temp.Name()
	defer os.Remove(tempPath)

	encoder := json.NewEncoder(temp)
	encoder.SetIndent("", "  ")
	if err := encoder.Encode(value); err != nil {
		_ = temp.Close()
		return fmt.Errorf("encode JSON file: %w", err)
	}
	if err := temp.Sync(); err != nil {
		_ = temp.Close()
		return fmt.Errorf("sync JSON file: %w", err)
	}
	if err := temp.Close(); err != nil {
		return fmt.Errorf("close JSON file: %w", err)
	}
	if err := os.Rename(tempPath, path); err != nil {
		return fmt.Errorf("replace JSON file: %w", err)
	}
	return nil
}

func normalizePhrase(text string) string {
	return strings.Join(strings.Fields(text), " ")
}

func newPendingID() (string, error) {
	var bytes [16]byte
	if _, err := rand.Read(bytes[:]); err != nil {
		return "", err
	}
	return hex.EncodeToString(bytes[:]), nil
}

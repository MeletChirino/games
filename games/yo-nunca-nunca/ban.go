package yonuncanunca

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"sync"
	"time"
)

const banSchemaVersion = 1

type bannedDocument struct {
	SchemaVersion int            `json:"schemaVersion"`
	Phrases       []bannedPhrase `json:"phrases"`
}

type bannedPhrase struct {
	ID       string `json:"id"`
	TextES   string `json:"textEs"`
	BannedAt string `json:"bannedAt"`
}

type banStore struct {
	path string
	mu   sync.Mutex
}

func newBanStore(path string) (*banStore, map[string]struct{}, error) {
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return nil, nil, fmt.Errorf("create banned phrase directory: %w", err)
	}
	store := &banStore{path: path}
	if _, err := os.Stat(path); errors.Is(err, os.ErrNotExist) {
		if err := writeAtomicJSON(path, bannedDocument{SchemaVersion: banSchemaVersion, Phrases: []bannedPhrase{}}); err != nil {
			return nil, nil, fmt.Errorf("create banned phrase file: %w", err)
		}
	} else if err != nil {
		return nil, nil, fmt.Errorf("stat banned phrase file: %w", err)
	}
	document, err := store.read()
	if err != nil {
		return nil, nil, err
	}
	ids := make(map[string]struct{}, len(document.Phrases))
	for _, item := range document.Phrases {
		ids[item.ID] = struct{}{}
	}
	return store, ids, nil
}

func (store *banStore) read() (bannedDocument, error) {
	data, err := os.ReadFile(store.path)
	if err != nil {
		return bannedDocument{}, fmt.Errorf("read banned phrase file: %w", err)
	}
	var document bannedDocument
	if err := json.Unmarshal(data, &document); err != nil {
		return bannedDocument{}, fmt.Errorf("decode banned phrase file: %w", err)
	}
	if document.SchemaVersion != banSchemaVersion {
		return bannedDocument{}, fmt.Errorf("unsupported banned phrase schema version %d", document.SchemaVersion)
	}
	if document.Phrases == nil {
		document.Phrases = []bannedPhrase{}
	}
	seen := make(map[string]struct{}, len(document.Phrases))
	for _, item := range document.Phrases {
		if item.ID == "" {
			return bannedDocument{}, errors.New("banned phrase entry is missing an id")
		}
		if _, exists := seen[item.ID]; exists {
			return bannedDocument{}, fmt.Errorf("duplicate banned phrase id: %s", item.ID)
		}
		seen[item.ID] = struct{}{}
	}
	return document, nil
}

func (store *banStore) add(item phrase) error {
	store.mu.Lock()
	defer store.mu.Unlock()

	document, err := store.read()
	if err != nil {
		return err
	}
	for _, existing := range document.Phrases {
		if existing.ID == item.ID {
			return nil
		}
	}
	document.Phrases = append(document.Phrases, bannedPhrase{
		ID:       item.ID,
		TextES:   item.Text["es"],
		BannedAt: time.Now().UTC().Format(time.RFC3339Nano),
	})
	if err := writeAtomicJSON(store.path, document); err != nil {
		return fmt.Errorf("persist banned phrase: %w", err)
	}
	return nil
}

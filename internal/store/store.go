// Package store persists saved QRIS payloads locally in data/saved-qris.json.
// The file contains PAN/NMID and is therefore sensitive: it must never be
// committed to git (see .gitignore) and must never be shared carelessly.
package store

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"

	"github.com/denniramadianto/qris-go-dinamis/internal/qris"
)

// Item is one saved QRIS: the ORIGINAL payload plus parsed metadata.
type Item struct {
	Name     string    `json:"name"`
	Payload  string    `json:"payload"`
	Merchant string    `json:"merchant"`
	City     string    `json:"city"`
	Postal   string    `json:"postal"`
	MCC      string    `json:"mcc"`
	Issuer   string    `json:"issuer"`
	NMID     string    `json:"nmid"`
	Criteria string    `json:"criteria"`
	Mode     string    `json:"mode"`
	Source   string    `json:"source"` // kamera | upload | teks
	SavedAt  time.Time `json:"saved_at"`
	LastUsed time.Time `json:"last_used"`
}

// Store is a JSON-file backed collection.
type Store struct {
	path  string
	items []Item
}

// DefaultPath returns data/saved-qris.json relative to the working directory.
func DefaultPath() string { return filepath.Join("data", "saved-qris.json") }

// Load reads the store file; a missing file means an empty store.
func Load(path string) (*Store, error) {
	s := &Store{path: path}
	data, err := os.ReadFile(path)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return s, nil
		}
		return nil, err
	}
	if len(data) == 0 {
		return s, nil
	}
	if err := json.Unmarshal(data, &s.items); err != nil {
		return nil, fmt.Errorf("file tersimpan rusak (%s): %w", path, err)
	}
	return s, nil
}

func (s *Store) save() error {
	if err := os.MkdirAll(filepath.Dir(s.path), 0o755); err != nil {
		return err
	}
	data, err := json.MarshalIndent(s.items, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(s.path, data, 0o600)
}

// All returns items sorted by saved date, newest first.
func (s *Store) All() []Item {
	out := make([]Item, len(s.items))
	copy(out, s.items)
	sort.Slice(out, func(i, j int) bool { return out[i].SavedAt.After(out[j].SavedAt) })
	return out
}

// Get returns an item by exact name (case-insensitive).
func (s *Store) Get(name string) (Item, bool) {
	for _, it := range s.items {
		if strings.EqualFold(it.Name, name) {
			return it, true
		}
	}
	return Item{}, false
}

// Exists reports whether a name is already used.
func (s *Store) Exists(name string) bool {
	_, ok := s.Get(name)
	return ok
}

// HasPayload reports whether the exact payload is already saved.
func (s *Store) HasPayload(payload string) bool {
	for _, it := range s.items {
		if it.Payload == payload {
			return true
		}
	}
	return false
}

// Add saves a parsed payload under name. Overwrite=false refuses duplicates.
func (s *Store) Add(p *qris.Parsed, name, source string, overwrite bool) error {
	name = strings.TrimSpace(name)
	if name == "" {
		return fmt.Errorf("nama simpan tidak boleh kosong")
	}
	if s.Exists(name) && !overwrite {
		return fmt.Errorf("nama %q sudah dipakai", name)
	}
	now := time.Now()
	it := Item{
		Name: name, Payload: p.Payload, Merchant: p.Merchant, City: p.City,
		Postal: p.Postal, MCC: p.MCC, Issuer: p.Issuer, NMID: p.NMID,
		Criteria: p.Criteria, Mode: p.Mode, Source: source,
		SavedAt: now, LastUsed: now,
	}
	if s.Exists(name) {
		for i := range s.items {
			if strings.EqualFold(s.items[i].Name, name) {
				it.SavedAt = s.items[i].SavedAt
				s.items[i] = it
			}
		}
	} else {
		s.items = append(s.items, it)
	}
	return s.save()
}

// Rename changes an item's name (duplicate names are refused).
func (s *Store) Rename(oldName, newName string) error {
	newName = strings.TrimSpace(newName)
	if newName == "" {
		return fmt.Errorf("nama baru tidak boleh kosong")
	}
	if s.Exists(newName) && !strings.EqualFold(oldName, newName) {
		return fmt.Errorf("nama %q sudah dipakai", newName)
	}
	for i := range s.items {
		if strings.EqualFold(s.items[i].Name, oldName) {
			s.items[i].Name = newName
			return s.save()
		}
	}
	return fmt.Errorf("tidak ada QRIS tersimpan bernama %q", oldName)
}

// Delete removes an item by name.
func (s *Store) Delete(name string) error {
	for i := range s.items {
		if strings.EqualFold(s.items[i].Name, name) {
			s.items = append(s.items[:i], s.items[i+1:]...)
			return s.save()
		}
	}
	return fmt.Errorf("tidak ada QRIS tersimpan bernama %q", name)
}

// Touch updates LastUsed when an item is loaded/used.
func (s *Store) Touch(name string) error {
	for i := range s.items {
		if strings.EqualFold(s.items[i].Name, name) {
			s.items[i].LastUsed = time.Now()
			return s.save()
		}
	}
	return nil
}

// Search filters by name/merchant/city substring (case-insensitive).
// issuer and mode filters are exact matches when non-empty ("-" = any).
func (s *Store) Search(query, issuer, mode string) []Item {
	q := strings.ToLower(strings.TrimSpace(query))
	var out []Item
	for _, it := range s.All() {
		if q != "" && !strings.Contains(strings.ToLower(it.Name+" "+it.Merchant+" "+it.City), q) {
			continue
		}
		if issuer != "" && issuer != "-" && it.Issuer != issuer {
			continue
		}
		if mode != "" && mode != "-" && !strings.EqualFold(it.Mode, mode) {
			continue
		}
		out = append(out, it)
	}
	return out
}

// Export returns the whole store as indented JSON.
func (s *Store) Export() ([]byte, error) {
	return json.MarshalIndent(s.items, "", "  ")
}

// ImportResult summarises an import operation.
type ImportResult struct {
	Imported int
	Skipped  int // duplicate payload
}

// Import merges items from JSON. Duplicate payloads are skipped;
// same-name conflicts are overwritten only when overwrite is true.
func (s *Store) Import(data []byte, overwrite bool) (ImportResult, error) {
	var items []Item
	if err := json.Unmarshal(data, &items); err != nil {
		return ImportResult{}, fmt.Errorf("file JSON tidak valid: %w", err)
	}
	var res ImportResult
	for _, it := range items {
		if it.Payload == "" || it.Name == "" {
			res.Skipped++
			continue
		}
		if err := qris.Validate(it.Payload); err != nil {
			res.Skipped++
			continue
		}
		if s.HasPayload(it.Payload) {
			res.Skipped++
			continue
		}
		if s.Exists(it.Name) && !overwrite {
			res.Skipped++
			continue
		}
		p, err := qris.Parse(it.Payload)
		if err != nil {
			res.Skipped++
			continue
		}
		if err := s.Add(p, it.Name, it.Source, overwrite); err != nil {
			res.Skipped++
			continue
		}
		res.Imported++
	}
	return res, nil
}

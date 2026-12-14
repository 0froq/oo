package state

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
)

// Key identifies one command rule's exact argv on this machine.
func Key(ruleName string, argv []string) string {
	h := sha256.New()
	h.Write([]byte(ruleName))
	h.Write([]byte{0})
	h.Write([]byte(strings.Join(argv, "\x00")))
	return hex.EncodeToString(h.Sum(nil))[:16]
}

// Store is the set of confirmed command rules.
type Store struct {
	path      string
	Confirmed map[string]bool
}

type fileFormat struct {
	Confirmed map[string]bool `json:"confirmed"`
}

// Load reads confirmed.json from dir. A missing file is an empty store.
func Load(dir string) (*Store, error) {
	s := &Store{path: filepath.Join(dir, "confirmed.json"), Confirmed: map[string]bool{}}
	data, err := os.ReadFile(s.path)
	if err != nil {
		if os.IsNotExist(err) {
			return s, nil
		}
		return nil, err
	}
	if len(data) == 0 {
		return s, nil
	}
	var ff fileFormat
	if err := json.Unmarshal(data, &ff); err != nil {
		return nil, err
	}
	if ff.Confirmed != nil {
		s.Confirmed = ff.Confirmed
	}
	return s, nil
}

// IsConfirmed reports whether key has been confirmed.
func (s *Store) IsConfirmed(key string) bool {
	return s.Confirmed[key]
}

// Confirm records key and writes the file.
func (s *Store) Confirm(key string) error {
	s.Confirmed[key] = true
	if err := os.MkdirAll(filepath.Dir(s.path), 0o755); err != nil {
		return err
	}
	data, err := json.MarshalIndent(fileFormat{Confirmed: s.Confirmed}, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(s.path, data, 0o644)
}

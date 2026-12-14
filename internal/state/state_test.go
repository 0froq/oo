package state

import (
	"os"
	"path/filepath"
	"testing"
)

func TestKeyDependsOnNameAndArgv(t *testing.T) {
	a := Key("r", []string{"git", "log"})
	b := Key("r", []string{"git", "status"})
	c := Key("other", []string{"git", "log"})
	if a == b || a == c || b == c {
		t.Fatalf("keys collide: %s %s %s", a, b, c)
	}
	if a != Key("r", []string{"git", "log"}) {
		t.Fatal("key not stable")
	}
}

func TestStoreRoundTrip(t *testing.T) {
	dir := t.TempDir()
	s, err := Load(dir)
	if err != nil {
		t.Fatal(err)
	}
	k := Key("r", []string{"echo", "hi"})
	if s.IsConfirmed(k) {
		t.Fatal("fresh store should be empty")
	}
	if err := s.Confirm(k); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(filepath.Join(dir, "confirmed.json")); err != nil {
		t.Fatal(err)
	}
	again, err := Load(dir)
	if err != nil {
		t.Fatal(err)
	}
	if !again.IsConfirmed(k) {
		t.Fatal("confirmation not persisted")
	}
	if again.IsConfirmed(Key("r2", []string{"echo", "hi"})) {
		t.Fatal("other key should not be confirmed")
	}
}

func TestLoadCorruptFileIsError(t *testing.T) {
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "confirmed.json"), []byte("{"), 0o644); err != nil {
		t.Fatal(err)
	}
	if _, err := Load(dir); err == nil {
		t.Fatal("want error")
	}
}

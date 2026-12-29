package main

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/sreenivas-sadhu-prabhakara/gem-seller-kit-artisan-shgs-co/internal/gem"
)

// Way to mislead 6: a damaged data file must never open as an empty kit.
func TestDamagedDataFilesAreRefused(t *testing.T) {
	dir := t.TempDir()
	cases := map[string]string{
		"empty":    "",
		"cut off":  `{"version":1,"bids":[{"number":"GEM/2026/B/1"`,
		"newer":    `{"version":2}`,
		"bad rate": `{"version":1,"params":{"chargeRateBP":3000,"microInvestPaise":1,"smallInvestPaise":2,"mediumInvestPaise":3,"microTurnoverPaise":1,"smallTurnoverPaise":2,"mediumTurnoverPaise":3}}`,
		// an unknown status would read as "submitted" and hide a missed deadline
		"bad status": `{"version":1,"bids":[{"id":"a1","number":"GEM/2026/B/1","deadline":"2026-12-01T15:00:00+05:30","status":"watchng"}]}`,
		"same id":    `{"version":1,"bids":[{"id":"a1","number":"GEM/2026/B/1","deadline":"2026-12-01T15:00:00+05:30","status":"watching"},{"id":"a1","number":"GEM/2026/B/2","deadline":"2026-12-01T15:00:00+05:30","status":"watching"}]}`,
	}
	for name, body := range cases {
		path := filepath.Join(dir, strings.ReplaceAll(name, " ", "-")+".json")
		if err := os.WriteFile(path, []byte(body), 0o600); err != nil {
			t.Fatal(err)
		}
		if _, err := OpenStore(path); err == nil {
			t.Errorf("%s data file opened", name)
		}
	}
	if _, err := OpenStore(filepath.Join(dir, "absent.json")); err != nil {
		t.Errorf("a missing file should start a new kit: %v", err)
	}
}

func TestFailedWriteChangesNothing(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "data")
	s, err := OpenStore(filepath.Join(dir, "kit.json"))
	if err != nil {
		t.Fatal(err)
	}
	name := func() (n string) { s.Read(func(d *gem.Data) { n = d.Profile.Name }); return }
	rename := func(to string, fail error) error {
		return s.Write(func(d *gem.Data) error { d.Profile.Name = to; return fail })
	}
	if err := rename("Good", nil); err != nil {
		t.Fatal(err)
	}
	if err := rename("Rejected", errors.New("no")); err == nil || name() != "Good" {
		t.Fatalf("a rejected edit left %q in memory (err %v)", name(), err)
	}
	if err := os.RemoveAll(dir); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(dir, nil, 0o600); err != nil { // the folder is now a file, so every save fails
		t.Fatal(err)
	}
	if err := rename("Unsaved", nil); err == nil || name() != "Good" {
		t.Fatalf("a failed save left %q in memory (err %v)", name(), err)
	}
}

func TestDataFileIsPrivate(t *testing.T) {
	path := filepath.Join(t.TempDir(), "kit.json")
	s, _ := OpenStore(path)
	if err := s.Write(func(d *gem.Data) error { d.Profile.Name = "x"; return nil }); err != nil {
		t.Fatal(err)
	}
	info, err := os.Stat(path)
	if err != nil || info.Mode().Perm() != 0o600 {
		t.Fatalf("mode %v %v", info.Mode(), err)
	}
}

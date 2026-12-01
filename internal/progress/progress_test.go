package progress

import (
	"os"
	"path/filepath"
	"reflect"
	"testing"
)

func storePath(t *testing.T) string {
	return filepath.Join(t.TempDir(), ".progress.json")
}

func TestLoadMissingFileIsFresh(t *testing.T) {
	p, err := NewStore(storePath(t)).Load()
	if err != nil {
		t.Fatalf("Load: %v", err)
	}
	if !reflect.DeepEqual(p, New()) {
		t.Errorf("Load = %+v, want %+v", p, New())
	}
}

func TestUpdatePersists(t *testing.T) {
	path := storePath(t)
	if _, err := NewStore(path).Update(func(p *Progress) {
		p.SetStars("01-hello/1", 2)
		p.Defeat("01-hello")
	}); err != nil {
		t.Fatalf("Update: %v", err)
	}
	p, err := NewStore(path).Load()
	if err != nil {
		t.Fatalf("Load: %v", err)
	}
	if p.Levels["01-hello/1"] != 2 {
		t.Errorf("stars = %d, want 2", p.Levels["01-hello/1"])
	}
	if !p.Bosses["01-hello"] {
		t.Error("boss 01-hello not defeated after reload")
	}
}

func TestSetStarsKeepsBestAndClamps(t *testing.T) {
	p := New()
	p.SetStars("a", 3)
	p.SetStars("a", 1)
	if p.Levels["a"] != 3 {
		t.Errorf("after 3 then 1: %d, want 3", p.Levels["a"])
	}
	p.SetStars("b", 0)
	if p.Levels["b"] != 1 {
		t.Errorf("0 stars stored as %d, want 1", p.Levels["b"])
	}
	p.SetStars("c", 9)
	if p.Levels["c"] != 3 {
		t.Errorf("9 stars stored as %d, want 3", p.Levels["c"])
	}
}

func TestLoadCorruptFileBacksUpAndStartsFresh(t *testing.T) {
	path := storePath(t)
	if err := os.WriteFile(path, []byte("{not json"), 0o644); err != nil {
		t.Fatal(err)
	}
	p, err := NewStore(path).Load()
	if err != nil {
		t.Fatalf("Load: %v", err)
	}
	if !reflect.DeepEqual(p, New()) {
		t.Errorf("Load = %+v, want fresh progress", p)
	}
	bak, err := os.ReadFile(path + ".bak")
	if err != nil {
		t.Fatalf("backup missing: %v", err)
	}
	if string(bak) != "{not json" {
		t.Errorf("backup holds %q", bak)
	}
}

func TestLoadNilMapsAreInitialised(t *testing.T) {
	path := storePath(t)
	if err := os.WriteFile(path, []byte(`{"version":1}`), 0o644); err != nil {
		t.Fatal(err)
	}
	p, err := NewStore(path).Load()
	if err != nil {
		t.Fatalf("Load: %v", err)
	}
	if p.Levels == nil || p.Bosses == nil {
		t.Errorf("maps not initialised: %+v", p)
	}
}

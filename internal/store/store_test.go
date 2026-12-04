package store

import (
	"errors"
	"path/filepath"
	"testing"

	"rpg/internal/models"
)

func TestPersistenceAndUpdate(t *testing.T) {
	path := filepath.Join(t.TempDir(), "players.json")
	s, err := Open(path)
	if err != nil {
		t.Fatal(err)
	}
	if err := s.Register("Alice", "salt", "hash", models.NewPlayer("Alice")); err != nil {
		t.Fatal(err)
	}
	if err := s.Register("alice", "s", "h", models.NewPlayer("alice")); !errors.Is(err, ErrExists) {
		t.Fatalf("имена не должны различать регистр, получили %v", err)
	}
	if _, err := s.Update("alice", func(p *models.Player) error { p.Gold += 5; return nil }); err != nil {
		t.Fatal(err)
	}

	// Ошибка в fn откатывает изменения.
	_, err = s.Update("alice", func(p *models.Player) error { p.Gold = 0; return errors.New("boom") })
	if err == nil {
		t.Fatal("ожидали ошибку")
	}

	s2, err := Open(path) // «перезапуск сервера»
	if err != nil {
		t.Fatal(err)
	}
	p, ok := s2.Get("ALICE")
	if !ok || p.Gold != 25 {
		t.Fatalf("после перезапуска ожидали золото 25, получили %+v (найден=%v)", p, ok)
	}
}

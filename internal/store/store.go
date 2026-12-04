// Пакет store — хранилище игроков. Данные лежат в одном JSON-файле.
//
// Все операции идут под мьютексом, а запись на диск атомарная
// (сначала временный файл, потом переименование), поэтому файл не повредится
// при сбое посреди записи. Для небольшой игры этого достаточно; при росте
// нагрузки хранилище можно заменить на SQLite/PostgreSQL, не трогая остальной код.
package store

import (
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"sync"

	"rpg/internal/models"
)

var (
	ErrExists   = errors.New("такой игрок уже существует")
	ErrNotFound = errors.New("игрок не найден")
)

// record — то, что реально лежит в файле: игрок + данные для проверки пароля.
// Пароль и хеш не входят в models.Player, поэтому случайно не попадут в ответ API.
type record struct {
	Player models.Player `json:"player"`
	Salt   string        `json:"salt"`
	Hash   string        `json:"hash"`
}

type JSONStore struct {
	mu   sync.Mutex
	path string
	data map[string]*record // ключ — имя в нижнем регистре
}

// Open загружает данные из файла (если его ещё нет — начинает с пустой базы).
func Open(path string) (*JSONStore, error) {
	s := &JSONStore{path: path, data: map[string]*record{}}
	b, err := os.ReadFile(path)
	if errors.Is(err, os.ErrNotExist) {
		return s, nil
	}
	if err != nil {
		return nil, err
	}
	if err := json.Unmarshal(b, &s.data); err != nil {
		return nil, err
	}
	for _, r := range s.data {
		if r.Player.Inventory == nil {
			r.Player.Inventory = map[string]int{}
		}
	}
	return s, nil
}

func key(username string) string { return strings.ToLower(username) }

// Register создаёт нового игрока. Имена не различают регистр.
func (s *JSONStore) Register(username, salt, hash string, p models.Player) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	k := key(username)
	if _, ok := s.data[k]; ok {
		return ErrExists
	}
	s.data[k] = &record{Player: p.Clone(), Salt: salt, Hash: hash}
	if err := s.flush(); err != nil {
		delete(s.data, k)
		return err
	}
	return nil
}

// Credentials возвращает соль и хеш пароля для проверки входа.
func (s *JSONStore) Credentials(username string) (salt, hash string, ok bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	r, ok := s.data[key(username)]
	if !ok {
		return "", "", false
	}
	return r.Salt, r.Hash, true
}

// Get возвращает копию игрока.
func (s *JSONStore) Get(username string) (models.Player, bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	r, ok := s.data[key(username)]
	if !ok {
		return models.Player{}, false
	}
	return r.Player.Clone(), true
}

// Update — единственный способ менять игрока. Функция fn работает с копией
// под блокировкой: если она вернула ошибку, изменения отбрасываются,
// иначе копия сохраняется на диск. Так два одновременных запроса
// не затрут друг друга и игрок никогда не окажется «наполовину изменённым».
func (s *JSONStore) Update(username string, fn func(p *models.Player) error) (models.Player, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	r, ok := s.data[key(username)]
	if !ok {
		return models.Player{}, ErrNotFound
	}
	work := r.Player.Clone()
	if err := fn(&work); err != nil {
		return models.Player{}, err
	}
	old := r.Player
	r.Player = work
	if err := s.flush(); err != nil {
		r.Player = old
		return models.Player{}, err
	}
	return work.Clone(), nil
}

// Top возвращает лучших игроков: по уровню, затем по опыту и победам.
func (s *JSONStore) Top(n int) []models.Player {
	s.mu.Lock()
	defer s.mu.Unlock()
	all := make([]models.Player, 0, len(s.data))
	for _, r := range s.data {
		all = append(all, r.Player.Clone())
	}
	sort.Slice(all, func(i, j int) bool {
		a, b := all[i], all[j]
		if a.Level != b.Level {
			return a.Level > b.Level
		}
		if a.XP != b.XP {
			return a.XP > b.XP
		}
		return a.Wins > b.Wins
	})
	if len(all) > n {
		all = all[:n]
	}
	return all
}

// flush записывает все данные на диск. Вызывать только под s.mu.
func (s *JSONStore) flush() error {
	b, err := json.MarshalIndent(s.data, "", "  ")
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(s.path), 0o755); err != nil {
		return err
	}
	tmp := s.path + ".tmp"
	if err := os.WriteFile(tmp, b, 0o600); err != nil {
		return err
	}
	return os.Rename(tmp, s.path)
}

// Пакет api — HTTP-слой. Принимает запросы, проверяет вход,
// вызывает игровую логику (пакет game) и отдаёт JSON.
package api

import (
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"errors"
	"io/fs"
	"log"
	mrand "math/rand/v2"
	"net/http"
	"regexp"
	"sync"
	"time"

	"rpg/internal/auth"
	"rpg/internal/catalog"
	"rpg/internal/game"
	"rpg/internal/models"
	"rpg/internal/store"
)

const cookieName = "rpg_session"

var usernameRe = regexp.MustCompile(`^[A-Za-z0-9_]{3,16}$`)

type Server struct {
	store *store.JSONStore

	mu       sync.Mutex
	sessions map[string]string // токен сессии -> имя игрока (только в памяти)
}

func New(st *store.JSONStore) *Server {
	return &Server{store: st, sessions: map[string]string{}}
}

// Routes собирает маршрутизатор: /api/* — API, всё остальное — статические файлы.
func (s *Server) Routes(static fs.FS) http.Handler {
	mux := http.NewServeMux()

	mux.HandleFunc("POST /api/register", s.register)
	mux.HandleFunc("POST /api/login", s.login)
	mux.HandleFunc("POST /api/logout", s.logout)
	mux.HandleFunc("GET /api/catalog", s.catalog)
	mux.HandleFunc("GET /api/leaderboard", s.leaderboard)

	mux.HandleFunc("GET /api/me", s.authed(s.me))
	mux.HandleFunc("POST /api/battle/start", s.authed(s.battleStart))
	mux.HandleFunc("POST /api/battle/action", s.authed(s.battleAction))
	mux.HandleFunc("POST /api/shop/buy", s.authed(s.shopBuy))
	mux.HandleFunc("POST /api/shop/sell", s.authed(s.shopSell))
	mux.HandleFunc("POST /api/shop/equip", s.authed(s.shopEquip))
	mux.HandleFunc("POST /api/rest", s.authed(s.rest))

	mux.Handle("/", http.FileServerFS(static))
	return logging(mux)
}

// ---------- вспомогательное ----------

func logging(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()
		next.ServeHTTP(w, r)
		log.Printf("%s %s %s", r.Method, r.URL.Path, time.Since(start).Round(time.Microsecond))
	})
}

func writeJSON(w http.ResponseWriter, code int, v any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(code)
	_ = json.NewEncoder(w).Encode(v)
}

func writeErr(w http.ResponseWriter, code int, msg string) {
	writeJSON(w, code, map[string]string{"error": msg})
}

func decode(w http.ResponseWriter, r *http.Request, v any) bool {
	r.Body = http.MaxBytesReader(w, r.Body, 1<<16)
	if err := json.NewDecoder(r.Body).Decode(v); err != nil {
		writeErr(w, http.StatusBadRequest, "некорректный запрос")
		return false
	}
	return true
}

func (s *Server) newSession(w http.ResponseWriter, username string) error {
	b := make([]byte, 24)
	if _, err := rand.Read(b); err != nil {
		return err
	}
	token := hex.EncodeToString(b)
	s.mu.Lock()
	s.sessions[token] = username
	s.mu.Unlock()
	http.SetCookie(w, &http.Cookie{
		Name: cookieName, Value: token, Path: "/",
		HttpOnly: true, SameSite: http.SameSiteLaxMode, MaxAge: 7 * 24 * 3600,
	})
	return nil
}

type authedHandler func(w http.ResponseWriter, r *http.Request, user string)

// authed — обёртка: пропускает запрос дальше, только если есть действующая сессия.
func (s *Server) authed(next authedHandler) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		c, err := r.Cookie(cookieName)
		if err != nil {
			writeErr(w, http.StatusUnauthorized, "нужно войти")
			return
		}
		s.mu.Lock()
		user, ok := s.sessions[c.Value]
		s.mu.Unlock()
		if !ok {
			writeErr(w, http.StatusUnauthorized, "нужно войти")
			return
		}
		next(w, r, user)
	}
}

// mutate выполняет изменение игрока через store.Update и отвечает {player, result}.
// Ошибки игровой логики (не хватает золота и т.п.) — это 400 с понятным текстом.
func (s *Server) mutate(w http.ResponseWriter, user string, fn func(p *models.Player) (any, error)) {
	var result any
	p, err := s.store.Update(user, func(p *models.Player) error {
		var e error
		result, e = fn(p)
		return e
	})
	if err != nil {
		writeErr(w, http.StatusBadRequest, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"player": p, "result": result})
}

// ---------- аккаунты ----------

type credentials struct {
	Username string `json:"username"`
	Password string `json:"password"`
}

func (s *Server) register(w http.ResponseWriter, r *http.Request) {
	var in credentials
	if !decode(w, r, &in) {
		return
	}
	if !usernameRe.MatchString(in.Username) {
		writeErr(w, http.StatusBadRequest, "имя: 3–16 символов, латиница, цифры и _")
		return
	}
	if len(in.Password) < 6 {
		writeErr(w, http.StatusBadRequest, "пароль должен быть не короче 6 символов")
		return
	}
	salt, hash, err := auth.Hash(in.Password)
	if err != nil {
		writeErr(w, http.StatusInternalServerError, "внутренняя ошибка")
		return
	}
	p := models.NewPlayer(in.Username)
	if err := s.store.Register(in.Username, salt, hash, p); err != nil {
		if errors.Is(err, store.ErrExists) {
			writeErr(w, http.StatusConflict, err.Error())
			return
		}
		log.Printf("register: %v", err)
		writeErr(w, http.StatusInternalServerError, "внутренняя ошибка")
		return
	}
	if err := s.newSession(w, in.Username); err != nil {
		writeErr(w, http.StatusInternalServerError, "внутренняя ошибка")
		return
	}
	writeJSON(w, http.StatusCreated, map[string]any{"player": p})
}

func (s *Server) login(w http.ResponseWriter, r *http.Request) {
	var in credentials
	if !decode(w, r, &in) {
		return
	}
	salt, hash, ok := s.store.Credentials(in.Username)
	if !ok || !auth.Check(in.Password, salt, hash) {
		writeErr(w, http.StatusUnauthorized, "неверное имя или пароль")
		return
	}
	p, _ := s.store.Get(in.Username)
	if err := s.newSession(w, p.Username); err != nil {
		writeErr(w, http.StatusInternalServerError, "внутренняя ошибка")
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"player": p})
}

func (s *Server) logout(w http.ResponseWriter, r *http.Request) {
	if c, err := r.Cookie(cookieName); err == nil {
		s.mu.Lock()
		delete(s.sessions, c.Value)
		s.mu.Unlock()
	}
	http.SetCookie(w, &http.Cookie{Name: cookieName, Value: "", Path: "/", MaxAge: -1})
	writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
}

func (s *Server) me(w http.ResponseWriter, r *http.Request, user string) {
	p, ok := s.store.Get(user)
	if !ok {
		writeErr(w, http.StatusUnauthorized, "нужно войти")
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"player": p})
}

// ---------- публичные данные ----------

func (s *Server) catalog(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, map[string]any{
		"items": catalog.Items, "monsters": catalog.Monsters,
		"rest_cost": game.RestCost, "xp_per_level": 50,
	})
}

func (s *Server) leaderboard(w http.ResponseWriter, r *http.Request) {
	type row struct {
		Username string `json:"username"`
		Level    int    `json:"level"`
		XP       int    `json:"xp"`
		Wins     int    `json:"wins"`
	}
	rows := []row{}
	for _, p := range s.store.Top(10) {
		rows = append(rows, row{p.Username, p.Level, p.XP, p.Wins})
	}
	writeJSON(w, http.StatusOK, map[string]any{"players": rows})
}

// ---------- игровые действия ----------

func (s *Server) battleStart(w http.ResponseWriter, r *http.Request, user string) {
	var in struct {
		MonsterID string `json:"monster_id"`
	}
	if !decode(w, r, &in) {
		return
	}
	s.mutate(w, user, func(p *models.Player) (any, error) {
		return nil, game.StartBattle(p, in.MonsterID)
	})
}

func (s *Server) battleAction(w http.ResponseWriter, r *http.Request, user string) {
	var in struct {
		Action string `json:"action"`
	}
	if !decode(w, r, &in) {
		return
	}
	s.mutate(w, user, func(p *models.Player) (any, error) {
		return game.Act(p, in.Action, mrand.IntN)
	})
}

type itemRequest struct {
	ItemID string `json:"item_id"`
}

func (s *Server) shopBuy(w http.ResponseWriter, r *http.Request, user string) {
	var in itemRequest
	if !decode(w, r, &in) {
		return
	}
	s.mutate(w, user, func(p *models.Player) (any, error) { return nil, game.Buy(p, in.ItemID) })
}

func (s *Server) shopSell(w http.ResponseWriter, r *http.Request, user string) {
	var in itemRequest
	if !decode(w, r, &in) {
		return
	}
	s.mutate(w, user, func(p *models.Player) (any, error) { return nil, game.Sell(p, in.ItemID) })
}

func (s *Server) shopEquip(w http.ResponseWriter, r *http.Request, user string) {
	var in itemRequest
	if !decode(w, r, &in) {
		return
	}
	s.mutate(w, user, func(p *models.Player) (any, error) { return nil, game.Equip(p, in.ItemID) })
}

func (s *Server) rest(w http.ResponseWriter, r *http.Request, user string) {
	s.mutate(w, user, func(p *models.Player) (any, error) { return nil, game.Rest(p) })
}

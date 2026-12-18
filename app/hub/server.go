package hub

import (
	"bytes"
	"crypto/rand"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"sync"
	"time"

	"app/auth"
	"app/internal/fn"
	"app/perm"
	"app/store"
)

// SessionIdle is how long a session lives without a call. Every accepted call
// pushes the expiry out again.
const SessionIdle = 12 * time.Hour

type session struct {
	id        string
	userID    string
	name      string
	role      string // device role: waiter or kitchen
	device    string // device name shown in the paired device list
	createdAt time.Time
	lastSeen  time.Time
	expiresAt time.Time
}

// Device is one paired device session as the server app settings list shows
// it. The token never leaves the hub.
type Device struct {
	ID        string
	UserId    string
	UserName  string
	Role      string
	Device    string
	CreatedAt string
	LastSeen  string
}

type sessions struct {
	mu   sync.RWMutex
	byID map[string]session
	path string
	now  func() time.Time
}

type sessionFile struct {
	Sessions map[string]savedSession `json:"sessions"`
}

type savedSession struct {
	ID        string    `json:"id"`
	UserID    string    `json:"user_id"`
	Name      string    `json:"name"`
	Role      string    `json:"role"`
	Device    string    `json:"device"`
	CreatedAt time.Time `json:"created_at"`
	LastSeen  time.Time `json:"last_seen"`
	ExpiresAt time.Time `json:"expires_at"`
}

// newSessions keeps hub sessions in a file in the data folder, so a POS
// restart keeps signed-in devices. FloCafe signs device tokens with the
// jwt_secret row in settings (main/routes/auth.ts:700, main/security/jwt-secret.ts:93)
// and stores no session rows in flo.db, so the file holds them here and the
// 12 h idle expiry stays.
func newSessions(dir string, now func() time.Time) *sessions {
	s := &sessions{byID: map[string]session{}, path: filepath.Join(dir, "sessions.json"), now: now}
	if b, err := os.ReadFile(s.path); err == nil {
		var f sessionFile
		if json.Unmarshal(b, &f) == nil {
			for tok, v := range f.Sessions {
				if now().Before(v.ExpiresAt) {
					s.byID[tok] = session{id: v.ID, userID: v.UserID, name: v.Name, role: v.Role, device: v.Device,
						createdAt: v.CreatedAt, lastSeen: v.LastSeen, expiresAt: v.ExpiresAt}
				}
			}
		}
	}
	return s
}

// save writes the live sessions to the file. Callers hold s.mu.
func (s *sessions) save() error {
	f := sessionFile{Sessions: map[string]savedSession{}}
	for tok, v := range s.byID {
		f.Sessions[tok] = savedSession{ID: v.id, UserID: v.userID, Name: v.name, Role: v.role, Device: v.device,
			CreatedAt: v.createdAt, LastSeen: v.lastSeen, ExpiresAt: v.expiresAt}
	}
	b, err := json.Marshal(f)
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(s.path), 0o700); err != nil {
		return err
	}
	tmp := s.path + ".tmp"
	if err := os.WriteFile(tmp, b, 0o600); err != nil {
		return err
	}
	return os.Rename(tmp, s.path)
}

func (s *sessions) add(userID, name, role, device string) (string, error) {
	buf := make([]byte, 32)
	if _, err := rand.Read(buf); err != nil {
		return "", err
	}
	tok := base64.RawURLEncoding.EncodeToString(buf)
	ibuf := make([]byte, 8)
	if _, err := rand.Read(ibuf); err != nil {
		return "", err
	}
	now := s.now()
	s.mu.Lock()
	defer s.mu.Unlock()
	s.byID[tok] = session{
		id: hex.EncodeToString(ibuf), userID: userID, name: name, role: role, device: device,
		createdAt: now, lastSeen: now, expiresAt: now.Add(SessionIdle),
	}
	if err := s.save(); err != nil {
		delete(s.byID, tok)
		return "", err
	}
	return tok, nil
}

// list returns every live session as a paired device, oldest first.
func (s *sessions) list() []Device {
	s.mu.Lock()
	defer s.mu.Unlock()
	now := s.now()
	out := []Device{}
	for tok, sess := range s.byID {
		if !now.Before(sess.expiresAt) {
			delete(s.byID, tok)
			continue
		}
		out = append(out, Device{
			ID: sess.id, UserId: sess.userID, UserName: sess.name, Role: sess.role, Device: sess.device,
			CreatedAt: sess.createdAt.UTC().Format(time.RFC3339), LastSeen: sess.lastSeen.UTC().Format(time.RFC3339),
		})
	}
	for i := 1; i < len(out); i++ {
		for j := i; j > 0 && out[j].CreatedAt < out[j-1].CreatedAt; j-- {
			out[j], out[j-1] = out[j-1], out[j]
		}
	}
	return out
}

// revoke drops the session with the given device id. It reports whether one matched.
func (s *sessions) revoke(id string) bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	for tok, sess := range s.byID {
		if sess.id == id {
			delete(s.byID, tok)
			_ = s.save() // a revoked device must stay revoked after a restart
			return true
		}
	}
	return false
}

// get returns the session and slides its expiry forward. An idle session past
// its expiry is dropped.
func (s *sessions) get(tok string) (session, bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	sess, ok := s.byID[tok]
	if !ok {
		return session{}, false
	}
	if !s.now().Before(sess.expiresAt) {
		delete(s.byID, tok)
		_ = s.save()
		return session{}, false
	}
	now := s.now()
	sess.lastSeen = now
	sess.expiresAt = now.Add(SessionIdle)
	s.byID[tok] = sess
	_ = s.save()
	return sess, true
}

func (s *sessions) drop(tok string) {
	s.mu.Lock()
	delete(s.byID, tok)
	_ = s.save()
	s.mu.Unlock()
}

func (h *Hub) routes() *http.ServeMux {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /api/pin-users", h.pinUsersHandler)
	mux.HandleFunc("POST /api/login", h.loginHandler)
	mux.HandleFunc("POST /api/logout", h.logoutHandler)
	mux.HandleFunc("GET /api/info", h.infoHandler)
	mux.HandleFunc("GET /menu", h.menuHandler)
	mux.HandleFunc("GET /menu/card", h.menuCardHandler)
	mux.HandleFunc("POST /api/fn/{path...}", h.fnHandler)
	mux.HandleFunc("GET /events", h.eventsHandler)
	mux.HandleFunc("GET /kds", func(w http.ResponseWriter, r *http.Request) {
		http.Redirect(w, r, "/kds/", http.StatusMovedPermanently)
	})
	mux.HandleFunc("GET /kds/{path...}", h.kdsHandler)
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		writeError(w, http.StatusNotFound, "not found")
	})
	return mux
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}

func writeError(w http.ResponseWriter, status int, msg string) {
	writeJSON(w, status, map[string]string{"error": msg})
}

// session reads the bearer token. GET /events also accepts ?token= because a
// browser EventSource cannot set a header.
func (h *Hub) session(r *http.Request) (session, bool) {
	tok := ""
	if a := r.Header.Get("Authorization"); strings.HasPrefix(a, "Bearer ") {
		tok = strings.TrimSpace(strings.TrimPrefix(a, "Bearer "))
	}
	if tok == "" && r.URL.Path == "/events" {
		tok = r.URL.Query().Get("token")
	}
	if tok == "" {
		return session{}, false
	}
	return h.sessions.get(tok)
}

// pinUsersHandler is the public quick-switch picker: the id and name of every
// active staff member with a PIN. FloCafe serves it at GET /api/auth/pin-users
// (main/routes/auth.ts:434-478); the standalone KDS login reads it
// (frontend/src/app/kds-standalone/page.tsx:93). It returns no PIN data.
func (h *Hub) pinUsersHandler(w http.ResponseWriter, r *http.Request) {
	if !h.serverAppEnabled() {
		writeError(w, http.StatusNotFound, "not found")
		return
	}
	users, err := auth.ListPinUsers()
	if err != nil {
		writeError(w, http.StatusInternalServerError, "could not list users")
		return
	}
	if r.URL.Query().Get("scope") == "kds" {
		users, err = kdsPinUsers(users)
		if err != nil {
			writeError(w, http.StatusInternalServerError, "could not list users")
			return
		}
	}
	type pinUser struct {
		ID   string `json:"id"`
		Name string `json:"name"`
	}
	list := make([]pinUser, 0, len(users))
	for _, u := range users {
		list = append(list, pinUser{ID: u.ID, Name: u.Name})
	}
	writeJSON(w, http.StatusOK, map[string]any{"users": list})
}

type loginRequest struct {
	UserID string `json:"user_id"`
	PIN    string `json:"pin"`
	Role   string `json:"role"`
	Device string `json:"device"`
}

type loginResponse struct {
	Token string   `json:"token"`
	User  userView `json:"user"`
}

type userView struct {
	ID   string `json:"id"`
	Name string `json:"name"`
	Role string `json:"role"`
}

// logoutHandler drops the bearer session. It answers the same way for a
// missing or unknown token so a client can always sign out.
func (h *Hub) logoutHandler(w http.ResponseWriter, r *http.Request) {
	if a := r.Header.Get("Authorization"); strings.HasPrefix(a, "Bearer ") {
		if tok := strings.TrimSpace(strings.TrimPrefix(a, "Bearer ")); tok != "" {
			h.sessions.drop(tok)
		}
	}
	writeJSON(w, http.StatusOK, map[string]bool{"ok": true})
}

func (h *Hub) loginHandler(w http.ResponseWriter, r *http.Request) {
	body := http.MaxBytesReader(w, r.Body, 8<<10)
	var req loginRequest
	if err := json.NewDecoder(body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "bad request")
		return
	}
	if !h.serverAppEnabled() {
		writeError(w, http.StatusNotFound, "not found")
		return
	}
	if req.Role != RoleWaiter && req.Role != RoleKitchen {
		writeError(w, http.StatusBadRequest, "role must be waiter or kitchen")
		return
	}
	if req.UserID == "" || req.PIN == "" {
		writeError(w, http.StatusBadRequest, "user_id and pin are required")
		return
	}
	user, err := auth.SignIn(req.UserID, req.PIN)
	if err != nil {
		status := http.StatusUnauthorized
		if strings.Contains(err.Error(), "Try again") {
			status = http.StatusTooManyRequests
		}
		writeError(w, status, err.Error())
		return
	}
	// FloCafe refuses the wrong role on each device surface after the PIN
	// check: waiter/server app needs server-app.use (main/server-app.ts:347,482),
	// kitchen needs kitchen.use (main/kds-server.ts:195,510).
	permission, denied := "server-app.use", "Access denied. Only server, manager, or owner accounts allowed."
	if req.Role == RoleKitchen {
		permission, denied = "kitchen.use", "Access denied. Only kitchen staff allowed."
	}
	if !perm.Allowed(user.ID, permission) {
		writeError(w, http.StatusForbidden, denied)
		return
	}
	device := strings.TrimSpace(req.Device)
	if device == "" {
		device = "Device"
	}
	tok, err := h.sessions.add(user.ID, user.Name, req.Role, device)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "cannot create session")
		return
	}
	writeJSON(w, http.StatusOK, loginResponse{
		Token: tok,
		User:  userView{ID: user.ID, Name: user.Name, Role: user.Role},
	})
}

type infoResponse struct {
	Name    string `json:"name"`
	Version string `json:"version"`
	HostID  string `json:"host_id"`
	Schema  int    `json:"schema"`
}

func (h *Hub) infoHandler(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, infoResponse{
		Name:    "FloCafe",
		Version: Version,
		HostID:  h.hostID,
		Schema:  h.schemaVersion(),
	})
}

func (h *Hub) schemaVersion() int {
	db, err := store.Open()
	if err != nil {
		return 0
	}
	defer db.Close()
	v, err := store.SchemaVersion(db)
	if err != nil {
		return 0
	}
	return v
}

type fnRequest struct {
	Args []json.RawMessage `json:"args"`
}

func (h *Hub) fnHandler(w http.ResponseWriter, r *http.Request) {
	if !h.serverAppEnabled() {
		writeError(w, http.StatusNotFound, "not found")
		return
	}
	sess, ok := h.session(r)
	if !ok {
		writeError(w, http.StatusUnauthorized, "unauthorized")
		return
	}
	path := r.PathValue("path")
	idx := strings.LastIndex(path, "/")
	if idx <= 0 || idx == len(path)-1 {
		writeError(w, http.StatusNotFound, "not found")
		return
	}
	pkg, name := path[:idx], path[idx+1:]
	full := pkg + "." + name
	if !allowed(sess.role, full) {
		writeError(w, http.StatusForbidden, "forbidden")
		return
	}
	f, ok := fn.Lookup(pkg, name)
	if !ok {
		writeError(w, http.StatusNotFound, "unknown function")
		return
	}
	body := http.MaxBytesReader(w, r.Body, 64<<10)
	var req fnRequest
	if err := json.NewDecoder(body).Decode(&req); err != nil && err.Error() != "EOF" {
		writeError(w, http.StatusBadRequest, "bad request")
		return
	}
	ft := f.Value.Type()
	in := make([]reflect.Value, ft.NumIn())
	// Only a function the registry marks as an actor function has its first
	// argument filled from the session. Every other argument comes from the
	// request body, so a caller can never fill a non-actor argument with a
	// user id.
	argIdx := 0
	if f.TakesActor {
		in[0] = reflect.ValueOf(sess.userID).Convert(ft.In(0))
		argIdx = 1
	}
	for i := argIdx; i < ft.NumIn(); i++ {
		t := ft.In(i)
		if i < len(req.Args) {
			v, err := decodeArg(req.Args[i], t)
			if err != nil {
				writeError(w, http.StatusBadRequest, err.Error())
				return
			}
			in[i] = v
		} else {
			in[i] = reflect.Zero(t)
		}
	}
	out, err := callRecover(f.Value, in)
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	res, err := resultOf(ft, out)
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"result": fn.EncodeValue(res)})
}

func decodeArg(raw json.RawMessage, t reflect.Type) (reflect.Value, error) {
	dec := json.NewDecoder(bytes.NewReader(raw))
	dec.UseNumber()
	var v any
	if err := dec.Decode(&v); err != nil {
		return reflect.Value{}, fmt.Errorf("bad arguments")
	}
	return fn.DecodeRaw(v, t)
}

func callRecover(fv reflect.Value, in []reflect.Value) (out []reflect.Value, err error) {
	defer func() {
		if p := recover(); p != nil {
			out, err = nil, fmt.Errorf("internal error")
		}
	}()
	return fv.Call(in), nil
}

func resultOf(ft reflect.Type, out []reflect.Value) (any, error) {
	if ft.NumOut() == 0 {
		return nil, nil
	}
	if last := ft.Out(ft.NumOut() - 1); last == reflect.TypeFor[error]() {
		if e, _ := out[ft.NumOut()-1].Interface().(error); e != nil {
			return nil, e
		}
		if ft.NumOut() == 1 {
			return nil, nil
		}
		return out[0].Interface(), nil
	}
	if ft.NumOut() != 1 {
		return nil, fmt.Errorf("function returns too many values")
	}
	return out[0].Interface(), nil
}

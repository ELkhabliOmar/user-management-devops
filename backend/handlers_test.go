package main

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

type memoryStore struct {
	users map[int64]User
	nextID int64
	pingErr error
}

func (s *memoryStore) Ping(context.Context) error { return s.pingErr }
func (s *memoryStore) List(context.Context) ([]User, error) {
	out := []User{}
	for _, u := range s.users { out = append(out, u) }
	return out, nil
}
func (s *memoryStore) Get(_ context.Context, id int64) (User, error) {
	u, ok := s.users[id]
	if !ok { return User{}, errNotFound }
	return u, nil
}
func (s *memoryStore) Create(_ context.Context, in UserInput) (User, error) {
	for _, u := range s.users {
		if u.Email == in.Email { return User{}, errConflict }
	}
	s.nextID++
	u := User{ID: s.nextID, Name: in.Name, Email: in.Email, Role: in.Role}
	s.users[u.ID] = u
	return u, nil
}
func (s *memoryStore) Update(_ context.Context, id int64, in UserInput) (User, error) {
	if _, ok := s.users[id]; !ok { return User{}, errNotFound }
	for _, u := range s.users {
		if u.ID != id && u.Email == in.Email { return User{}, errConflict }
	}
	u := User{ID: id, Name: in.Name, Email: in.Email, Role: in.Role}
	s.users[id] = u
	return u, nil
}
func (s *memoryStore) Delete(_ context.Context, id int64) error {
	if _, ok := s.users[id]; !ok { return errNotFound }
	delete(s.users, id)
	return nil
}

func request(t *testing.T, h http.Handler, method, path, body string, status int) *httptest.ResponseRecorder {
	t.Helper()
	r := httptest.NewRequest(method, path, strings.NewReader(body))
	r.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	h.ServeHTTP(w, r)
	if w.Code != status {
		t.Fatalf("%s %s: want %d, got %d: %s", method, path, status, w.Code, w.Body.String())
	}
	return w
}

func TestCRUD(t *testing.T) {
	h := newHandler(&memoryStore{users: map[int64]User{}})
	request(t, h, "GET", "/api/health", "", 200)
	w := request(t, h, "GET", "/api/users", "", 200)
	if strings.TrimSpace(w.Body.String()) != "[]" { t.Fatal("expected empty array") }
	const input = `{"name":"Omar","email":"OMAR@example.com","role":"user"}`
	w = request(t, h, "POST", "/api/users", input, 201)
	var u User
	if err := json.Unmarshal(w.Body.Bytes(), &u); err != nil { t.Fatal(err) }
	if u.ID != 1 || u.Email != "omar@example.com" { t.Fatalf("unexpected user: %+v", u) }
	if w.Header().Get("Location") != "/api/users/1" { t.Fatal("missing location") }
	w = request(t, h, "GET", "/api/users/1", "", 200)
	if err := json.Unmarshal(w.Body.Bytes(), &u); err != nil || u.Name != "Omar" { t.Fatal("incorrect user") }
	request(t, h, "POST", "/api/users", input, 409)
	w = request(t, h, "PUT", "/api/users/1", `{"name":"Omar DevOps","email":"omar@example.com","role":"admin"}`, 200)
	if err := json.Unmarshal(w.Body.Bytes(), &u); err != nil || u.Role != "admin" { t.Fatal("incorrect update") }
	request(t, h, "DELETE", "/api/users/1", "", 204)
	request(t, h, "GET", "/api/users/1", "", 404)
	request(t, h, "DELETE", "/api/users/1", "", 404)
}

func TestValidation(t *testing.T) {
	h := newHandler(&memoryStore{users: map[int64]User{}})
	for _, body := range []string{
		`{}`,
		`{"name":"Test","email":"bad","role":"user"}`,
		`{"name":"Test","email":"a@example.com","role":"owner"}`,
		`{"name":"Test","email":"a@example.com","role":"user","unexpected":true}`,
		`{"name":"Test","email":"a@example.com","role":"user"} {}`,
		`not-json`,
	} {
		request(t, h, "POST", "/api/users", body, 400)
	}
	request(t, h, "GET", "/api/users/-1", "", 400)
	request(t, h, "GET", "/api/users/42", "", 404)
}

func TestUnavailableDatabase(t *testing.T) {
	h := newHandler(&memoryStore{users: map[int64]User{}, pingErr: errors.New("database unavailable")})
	request(t, h, "GET", "/api/health", "", 503)
}

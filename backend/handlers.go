package main

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log"
	"net/http"
	"net/mail"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"
)

type api struct {
	store userStore
}

func newHandler(store userStore) http.Handler {
	a := &api{store: store}
	mux := http.NewServeMux()
	mux.HandleFunc("GET /api/health", a.health)
	mux.HandleFunc("GET /api/users", a.list)
	mux.HandleFunc("GET /api/users/{id}", a.get)
	mux.HandleFunc("POST /api/users", a.create)
	mux.HandleFunc("PUT /api/users/{id}", a.update)
	mux.HandleFunc("DELETE /api/users/{id}", a.remove)
	return mux
}

func jsonResponse(w http.ResponseWriter, status int, value any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.Header().Set("Cache-Control", "no-store")
	w.WriteHeader(status)
	if err := json.NewEncoder(w).Encode(value); err != nil {
		log.Printf("encode response: %v", err)
	}
}

func problem(w http.ResponseWriter, status int, message string) {
	jsonResponse(w, status, map[string]string{"error": message})
}

func storeError(w http.ResponseWriter, err error) {
	switch {
	case errors.Is(err, errNotFound):
		problem(w, http.StatusNotFound, "Utilisateur introuvable.")
	case errors.Is(err, errConflict):
		problem(w, http.StatusConflict, "Cette adresse e-mail est déjà utilisée.")
	default:
		log.Printf("storage error: %v", err)
		problem(w, http.StatusInternalServerError, "Erreur interne.")
	}
}

func userID(w http.ResponseWriter, r *http.Request) (int64, bool) {
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil || id <= 0 {
		problem(w, http.StatusBadRequest, "Identifiant invalide.")
		return 0, false
	}
	return id, true
}

func readInput(w http.ResponseWriter, r *http.Request) (UserInput, bool) {
	var in UserInput
	r.Body = http.MaxBytesReader(w, r.Body, 64*1024)
	defer r.Body.Close()
	decoder := json.NewDecoder(r.Body)
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(&in); err != nil {
		problem(w, http.StatusBadRequest, "Corps JSON invalide.")
		return in, false
	}
	if err := decoder.Decode(new(any)); err != io.EOF {
		problem(w, http.StatusBadRequest, "Un seul objet JSON est attendu.")
		return in, false
	}
	in.Name = strings.TrimSpace(in.Name)
	in.Email = strings.ToLower(strings.TrimSpace(in.Email))
	in.Role = strings.TrimSpace(in.Role)
	if in.Name == "" || utf8.RuneCountInString(in.Name) > 100 {
		problem(w, http.StatusBadRequest, "Le nom doit contenir entre 1 et 100 caractères.")
		return in, false
	}
	address, err := mail.ParseAddress(in.Email)
	if err != nil || address.Address != in.Email || len(in.Email) > 254 {
		problem(w, http.StatusBadRequest, "Adresse e-mail invalide.")
		return in, false
	}
	if in.Role != "user" && in.Role != "admin" {
		problem(w, http.StatusBadRequest, "Le rôle doit être user ou admin.")
		return in, false
	}
	return in, true
}

func (a *api) health(w http.ResponseWriter, r *http.Request) {
	// A readiness check, including database connectivity.
	ctx, cancel := context.WithTimeout(r.Context(), 2*time.Second)
	defer cancel()
	if err := a.store.Ping(ctx); err != nil {
		jsonResponse(w, http.StatusServiceUnavailable, map[string]string{"status": "unavailable"})
		return
	}
	jsonResponse(w, http.StatusOK, map[string]string{"status": "ok"})
}

func (a *api) list(w http.ResponseWriter, r *http.Request) {
	users, err := a.store.List(r.Context())
	if err != nil {
		storeError(w, err)
		return
	}
	if users == nil {
		users = []User{}
	}
	jsonResponse(w, http.StatusOK, users)
}

func (a *api) get(w http.ResponseWriter, r *http.Request) {
	id, ok := userID(w, r)
	if !ok {
		return
	}
	u, err := a.store.Get(r.Context(), id)
	if err != nil {
		storeError(w, err)
		return
	}
	jsonResponse(w, http.StatusOK, u)
}

func (a *api) create(w http.ResponseWriter, r *http.Request) {
	in, ok := readInput(w, r)
	if !ok {
		return
	}
	u, err := a.store.Create(r.Context(), in)
	if err != nil {
		storeError(w, err)
		return
	}
	w.Header().Set("Location", fmt.Sprintf("/api/users/%d", u.ID))
	jsonResponse(w, http.StatusCreated, u)
}

func (a *api) update(w http.ResponseWriter, r *http.Request) {
	id, ok := userID(w, r)
	if !ok {
		return
	}
	in, ok := readInput(w, r)
	if !ok {
		return
	}
	u, err := a.store.Update(r.Context(), id, in)
	if err != nil {
		storeError(w, err)
		return
	}
	jsonResponse(w, http.StatusOK, u)
}

func (a *api) remove(w http.ResponseWriter, r *http.Request) {
	id, ok := userID(w, r)
	if !ok {
		return
	}
	if err := a.store.Delete(r.Context(), id); err != nil {
		storeError(w, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

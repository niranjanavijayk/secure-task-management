package main

import (
	"context"
	"encoding/json"
	"errors"
	"log"
	"net/http"
	"strconv"
	"strings"
)

// Handler translates HTTP to service calls and back.
type Handler struct{ svc Service }

type key struct{}

type taskInput struct{ Title, Description, Status string }

func (in taskInput) task() Task {
	return Task{Title: in.Title, Description: in.Description, Status: in.Status}
}

func current(r *http.Request) User { return r.Context().Value(key{}).(User) }

func reply(w http.ResponseWriter, code int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(code)
	json.NewEncoder(w).Encode(v)
}

func fail(w http.ResponseWriter, code int, msg string) {
	reply(w, code, map[string]string{"error": msg})
}

// send writes the result, or maps a business error to its status code.
func send(w http.ResponseWriter, code int, v any, err error) {
	var e Error
	switch {
	case err == nil:
		reply(w, code, v)
	case errors.As(err, &e):
		fail(w, map[string]int{"invalid": 400, "auth": 401, "forbidden": 403, "missing": 404}[e.Kind], e.Msg)
	default:
		log.Println(err)
		fail(w, 500, "internal server error")
	}
}

func decode(w http.ResponseWriter, r *http.Request, v any) bool {
	d := json.NewDecoder(http.MaxBytesReader(w, r.Body, 1<<20))
	d.DisallowUnknownFields()
	if d.Decode(v) != nil {
		fail(w, 400, "invalid request body")
		return false
	}
	return true
}

func taskID(w http.ResponseWriter, r *http.Request) (int64, bool) {
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil {
		fail(w, 400, "task id must be a number")
	}
	return id, err == nil
}

func (h Handler) auth(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		token, ok := strings.CutPrefix(r.Header.Get("Authorization"), "Bearer ")
		if !ok {
			fail(w, 401, "missing token")
			return
		}
		u, err := h.svc.Authenticate(token)
		if err != nil {
			send(w, 0, nil, err)
			return
		}
		next(w, r.WithContext(context.WithValue(r.Context(), key{}, u)))
	}
}

func (h Handler) register(w http.ResponseWriter, r *http.Request) {
	var in struct{ Name, Email, Password string }
	if decode(w, r, &in) {
		u, err := h.svc.Register(in.Name, in.Email, in.Password)
		send(w, 201, u, err)
	}
}

func (h Handler) login(w http.ResponseWriter, r *http.Request) {
	var in struct{ Email, Password string }
	if decode(w, r, &in) {
		token, u, err := h.svc.Login(in.Email, in.Password)
		send(w, 200, map[string]any{"token": token, "user": u}, err)
	}
}

func (h Handler) create(w http.ResponseWriter, r *http.Request) {
	var in taskInput
	if decode(w, r, &in) {
		t, err := h.svc.Create(current(r), in.task())
		send(w, 201, t, err)
	}
}

func (h Handler) list(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	number := func(name string, def int) int {
		if q.Get(name) == "" {
			return def
		}
		n, err := strconv.Atoi(q.Get(name))
		if err != nil {
			return -1 // rejected by the service
		}
		return n
	}
	list, err := h.svc.List(current(r), q.Get("status"), number("limit", 50), number("offset", 0))
	send(w, 200, list, err)
}

func (h Handler) get(w http.ResponseWriter, r *http.Request) {
	if id, ok := taskID(w, r); ok {
		t, err := h.svc.Get(current(r), id)
		send(w, 200, t, err)
	}
}

func (h Handler) update(w http.ResponseWriter, r *http.Request) {
	var in taskInput
	if id, ok := taskID(w, r); ok && decode(w, r, &in) {
		t, err := h.svc.Update(current(r), id, in.task())
		send(w, 200, t, err)
	}
}

func (h Handler) remove(w http.ResponseWriter, r *http.Request) {
	if id, ok := taskID(w, r); ok {
		send(w, 200, map[string]string{"message": "task deleted"}, h.svc.Delete(current(r), id))
	}
}

func (h Handler) users(w http.ResponseWriter, r *http.Request) {
	list, err := h.svc.Users(current(r))
	send(w, 200, list, err)
}

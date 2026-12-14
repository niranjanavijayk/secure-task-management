package main

import (
	"encoding/json"
	"errors"
	"log"
	"net/http"
	"strconv"
	"strings"

	"github.com/gin-gonic/gin"
)

// Handler translates HTTP to service calls and back.
type Handler struct{ svc Service }

type taskInput struct{ Title, Description, Status string }

func (in taskInput) task() Task {
	return Task{Title: in.Title, Description: in.Description, Status: in.Status}
}

func current(c *gin.Context) User { return c.MustGet("user").(User) }

func reply(c *gin.Context, code int, v any) { c.JSON(code, v) }

func fail(c *gin.Context, code int, msg string) {
	reply(c, code, map[string]string{"error": msg})
}

// send writes the result, or maps a business error to its status code.
func send(c *gin.Context, code int, v any, err error) {
	var e Error
	switch {
	case err == nil:
		reply(c, code, v)
	case errors.As(err, &e):
		fail(c, map[string]int{"invalid": 400, "auth": 401, "forbidden": 403, "missing": 404}[e.Kind], e.Msg)
	default:
		log.Println(err)
		fail(c, 500, "internal server error")
	}
}

func decode(c *gin.Context, v any) bool {
	d := json.NewDecoder(http.MaxBytesReader(c.Writer, c.Request.Body, 1<<20))
	d.DisallowUnknownFields()
	if d.Decode(v) != nil {
		fail(c, 400, "invalid request body")
		return false
	}
	return true
}

func taskID(c *gin.Context) (int64, bool) {
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil {
		fail(c, 400, "task id must be a number")
	}
	return id, err == nil
}

func (h Handler) auth() gin.HandlerFunc {
	return func(c *gin.Context) {
		token, ok := strings.CutPrefix(c.GetHeader("Authorization"), "Bearer ")
		if !ok {
			fail(c, 401, "missing token")
			c.Abort()
			return
		}
		u, err := h.svc.Authenticate(token)
		if err != nil {
			send(c, 0, nil, err)
			c.Abort()
			return
		}
		c.Set("user", u)
		c.Next()
	}
}

func (h Handler) register(c *gin.Context) {
	var in struct{ Name, Email, Password string }
	if decode(c, &in) {
		u, err := h.svc.Register(in.Name, in.Email, in.Password)
		send(c, 201, u, err)
	}
}

func (h Handler) login(c *gin.Context) {
	var in struct{ Email, Password string }
	if decode(c, &in) {
		token, u, err := h.svc.Login(in.Email, in.Password)
		send(c, 200, map[string]any{"token": token, "user": u}, err)
	}
}

func (h Handler) create(c *gin.Context) {
	var in taskInput
	if decode(c, &in) {
		t, err := h.svc.Create(current(c), in.task())
		send(c, 201, t, err)
	}
}

func (h Handler) list(c *gin.Context) {
	q := c.Request.URL.Query()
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
	list, err := h.svc.List(current(c), q.Get("status"), number("limit", 50), number("offset", 0))
	send(c, 200, list, err)
}

func (h Handler) get(c *gin.Context) {
	if id, ok := taskID(c); ok {
		t, err := h.svc.Get(current(c), id)
		send(c, 200, t, err)
	}
}

func (h Handler) update(c *gin.Context) {
	var in taskInput
	if id, ok := taskID(c); ok && decode(c, &in) {
		t, err := h.svc.Update(current(c), id, in.task())
		send(c, 200, t, err)
	}
}

func (h Handler) remove(c *gin.Context) {
	if id, ok := taskID(c); ok {
		send(c, 200, map[string]string{"message": "task deleted"}, h.svc.Delete(current(c), id))
	}
}

func (h Handler) users(c *gin.Context) {
	list, err := h.svc.Users(current(c))
	send(c, 200, list, err)
}

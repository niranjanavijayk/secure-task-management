package main

import (
	"context"
	"database/sql"
	"errors"
	_ "github.com/lib/pq"
	"golang.org/x/crypto/bcrypt"
	"log"
	"net/http"
	"os"
	"os/signal"
	"strconv"
	"strings"
	"syscall"
	"time"
)

var db *sql.DB
var secret, dummyHash []byte

// routes builds the layers and wires the endpoints; tests use it too.
func routes(authLimit int) http.Handler {
	h := Handler{Service{Repo{db}, secret, dummyHash}}
	m, limited := http.NewServeMux(), rateLimit(authLimit, time.Minute)
	m.HandleFunc("POST /api/auth/register", limited(h.register))
	m.HandleFunc("POST /api/auth/login", limited(h.login))
	m.HandleFunc("POST /api/tasks", h.auth(h.create))
	m.HandleFunc("GET /api/tasks", h.auth(h.list))
	m.HandleFunc("GET /api/tasks/{id}", h.auth(h.get))
	m.HandleFunc("PUT /api/tasks/{id}", h.auth(h.update))
	m.HandleFunc("DELETE /api/tasks/{id}", h.auth(h.remove))
	m.HandleFunc("GET /api/admin/users", h.auth(h.users))
	return secure(m)
}

func main() {
	secret = []byte(os.Getenv("JWT_SECRET"))
	if len(secret) < 32 {
		log.Fatal("JWT_SECRET must be at least 32 characters")
	}
	var err error
	if db, err = sql.Open("postgres", os.Getenv("DATABASE_URL")); err == nil {
		err = db.Ping()
	}
	if err != nil {
		log.Fatal("database: ", err)
	}
	if dummyHash, err = bcrypt.GenerateFromPassword([]byte("placeholder"), 12); err != nil {
		log.Fatal(err)
	}
	if email, pass := strings.ToLower(os.Getenv("ADMIN_EMAIL")), os.Getenv("ADMIN_PASSWORD"); email != "" && len(pass) >= 8 {
		h, err := bcrypt.GenerateFromPassword([]byte(pass), 12)
		if err == nil {
			_, err = db.Exec("INSERT INTO users(name,email,password_hash,role) VALUES('Admin',$1,$2,'admin') ON CONFLICT (email) DO NOTHING", email, string(h))
		}
		if err != nil {
			log.Fatal("admin seed: ", err)
		}
	}
	db.SetMaxOpenConns(20)
	db.SetMaxIdleConns(10)
	db.SetConnMaxLifetime(30 * time.Minute)
	limit, err := strconv.Atoi(os.Getenv("AUTH_RATE_LIMIT"))
	if err != nil || limit < 1 {
		limit = 20
	}
	srv := &http.Server{Addr: ":8080", Handler: routes(limit), ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout: 10 * time.Second, WriteTimeout: 15 * time.Second, IdleTimeout: time.Minute}
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	go func() {
		if err := srv.ListenAndServe(); !errors.Is(err, http.ErrServerClosed) {
			log.Fatal(err)
		}
	}()
	log.Println("listening on :8080")
	<-ctx.Done()
	shutdown, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	if err := srv.Shutdown(shutdown); err != nil {
		log.Println(err)
	}
}

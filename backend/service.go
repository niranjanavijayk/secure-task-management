package main

import (
	"database/sql"
	"errors"
	"net/mail"
	"strconv"
	"strings"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"golang.org/x/crypto/bcrypt"
)

// Service holds the business rules. It knows nothing about HTTP or SQL queries.
type Service struct {
	store             Store
	secret, dummyHash []byte
}

var errCredentials = Error{"auth", "invalid email or password"}
var errToken = Error{"auth", "invalid or expired token"}

func (s Service) Register(name, email, password string) (User, error) {
	u := User{Name: strings.TrimSpace(name), Email: strings.ToLower(strings.TrimSpace(email))}
	a, err := mail.ParseAddress(u.Email)
	if u.Name == "" || err != nil || a.Address != u.Email || len(password) < 8 || len(password) > 72 {
		return User{}, Error{"invalid", "name, a valid email and a password of 8-72 characters are required"}
	}
	h, err := bcrypt.GenerateFromPassword([]byte(password), 12)
	if err != nil {
		return User{}, err
	}
	return s.store.CreateUser(u, string(h))
}

func (s Service) Login(email, password string) (string, User, error) {
	u, hash, err := s.store.UserByEmail(strings.ToLower(strings.TrimSpace(email)))
	unknown := errors.Is(err, sql.ErrNoRows)
	if unknown {
		hash = string(s.dummyHash) // same timing for unknown emails
	} else if err != nil {
		return "", User{}, err
	}
	if bcrypt.CompareHashAndPassword([]byte(hash), []byte(password)) != nil || unknown {
		return "", User{}, errCredentials
	}
	token, err := jwt.NewWithClaims(jwt.SigningMethodHS256, jwt.RegisteredClaims{
		Subject: strconv.FormatInt(u.ID, 10), ExpiresAt: jwt.NewNumericDate(time.Now().Add(time.Hour)),
	}).SignedString(s.secret)
	return token, u, err
}

// Authenticate validates the token and loads the current role from storage.
func (s Service) Authenticate(token string) (User, error) {
	var c jwt.RegisteredClaims
	_, err := jwt.ParseWithClaims(token, &c, func(*jwt.Token) (any, error) { return s.secret, nil },
		jwt.WithValidMethods([]string{"HS256"}), jwt.WithExpirationRequired())
	if err != nil {
		return User{}, errToken
	}
	u, err := s.store.UserByID(c.Subject)
	if err != nil {
		return User{}, errToken
	}
	return u, nil
}

func validStatus(s string) bool { return s == "Pending" || s == "In Progress" || s == "Completed" }

func validate(t *Task) error {
	t.Title = strings.TrimSpace(t.Title)
	if t.Title == "" || !validStatus(t.Status) {
		return Error{"invalid", "title is required; status must be Pending, In Progress or Completed"}
	}
	return nil
}

// Get enforces the owner-or-admin rule used by view, update and delete.
func (s Service) Get(u User, id int64) (Task, error) {
	t, err := s.store.Task(id)
	if err == nil && u.Role != "admin" && t.CreatedBy != u.ID {
		return Task{}, ErrForbidden
	}
	return t, err
}

func (s Service) Create(u User, t Task) (Task, error) {
	if t.Status == "" {
		t.Status = "Pending"
	}
	if err := validate(&t); err != nil {
		return Task{}, err
	}
	t.CreatedBy = u.ID
	return s.store.CreateTask(t)
}

func (s Service) Update(u User, id int64, in Task) (Task, error) {
	if _, err := s.Get(u, id); err != nil {
		return Task{}, err
	}
	if err := validate(&in); err != nil {
		return Task{}, err
	}
	in.ID = id
	return s.store.UpdateTask(in)
}

func (s Service) Delete(u User, id int64) error {
	if _, err := s.Get(u, id); err != nil {
		return err
	}
	return s.store.DeleteTask(id)
}

func (s Service) List(u User, status string, limit, offset int) ([]Task, error) {
	if limit < 1 || limit > 100 || offset < 0 || (status != "" && !validStatus(status)) {
		return nil, Error{"invalid", "limit must be 1-100, offset 0 or more, status a valid value"}
	}
	owner := u.ID
	if u.Role == "admin" {
		owner = 0
	}
	return s.store.Tasks(owner, status, limit, offset)
}

func (s Service) Users(u User) ([]User, error) {
	if u.Role != "admin" {
		return nil, Error{"forbidden", "admin access required"}
	}
	return s.store.Users()
}

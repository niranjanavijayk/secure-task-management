package main

import (
	"database/sql"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"golang.org/x/crypto/bcrypt"
)

func call(t *testing.T, h http.Handler, want int, method, path, token, body string) map[string]any {
	t.Helper()
	r := httptest.NewRequest(method, path, strings.NewReader(body))
	if token != "" {
		r.Header.Set("Authorization", "Bearer "+token)
	}
	w := httptest.NewRecorder()
	h.ServeHTTP(w, r)
	if w.Code != want {
		t.Fatalf("%s %s: got %d, want %d: %s", method, path, w.Code, want, w.Body)
	}
	if strings.Contains(strings.ToLower(w.Body.String()), "password_hash") {
		t.Fatal("password hash exposed")
	}
	var out map[string]any
	json.Unmarshal(w.Body.Bytes(), &out)
	return out
}

func TestAPI(t *testing.T) {
	url := os.Getenv("TEST_DATABASE_URL")
	if url == "" {
		t.Skip("set TEST_DATABASE_URL to run integration tests")
	}
	var err error
	if db, err = sql.Open("postgres", url); err != nil {
		t.Fatal(err)
	}
	secret = []byte("test-secret-that-is-at-least-32-chars")
	dummyHash, _ = bcrypt.GenerateFromPassword([]byte("x"), 12)
	h := routes(1000)
	id := time.Now().UnixNano()
	user := func(name string) (string, string) {
		body := fmt.Sprintf(`{"name":"%s","email":"%s%d@test.com","password":"Passw0rd!"}`, name, name, id)
		call(t, h, 201, "POST", "/api/auth/register", "", body)
		call(t, h, 400, "POST", "/api/auth/register", "", body) // duplicate
		login := fmt.Sprintf(`{"email":"%s%d@test.com","password":"Passw0rd!"}`, name, id)
		call(t, h, 401, "POST", "/api/auth/login", "", strings.Replace(login, "Passw0rd!", "wrong-pass", 1))
		return call(t, h, 200, "POST", "/api/auth/login", "", login)["token"].(string), body
	}
	a, _ := user("asha")
	b, _ := user("bala")
	admin, _ := user("admin")
	if _, err = db.Exec("UPDATE users SET role='admin' WHERE email=$1", fmt.Sprintf("admin%d@test.com", id)); err != nil {
		t.Fatal(err)
	}
	expired, _ := jwt.NewWithClaims(jwt.SigningMethodHS256, jwt.RegisteredClaims{Subject: "1", ExpiresAt: jwt.NewNumericDate(time.Now().Add(-time.Minute))}).SignedString(secret)
	for _, token := range []string{"", "bad.token", expired} {
		call(t, h, 401, "GET", "/api/tasks", token, "")
	}
	task := call(t, h, 201, "POST", "/api/tasks", a, `{"title":"Mine"}`)
	path := fmt.Sprintf("/api/tasks/%.0f", task["id"])
	edit := `{"title":"Edited","status":"Completed"}`
	call(t, h, 200, "GET", "/api/tasks?status=Pending&limit=10", a, "")
	call(t, h, 200, "GET", path, a, "")
	call(t, h, 200, "PUT", path, a, edit)
	for _, m := range []string{"GET", "PUT", "DELETE"} {
		call(t, h, 403, m, path, b, edit)
	}
	call(t, h, 403, "GET", "/api/admin/users", a, "")
	call(t, h, 200, "GET", "/api/admin/users", admin, "")
	call(t, h, 200, "PUT", path, admin, edit)
	call(t, h, 400, "POST", "/api/tasks", a, `{"title":""}`)
	call(t, h, 400, "PUT", path, a, `{"title":"x","status":"Nope"}`)
	call(t, h, 400, "GET", "/api/tasks?limit=1000", a, "")
	call(t, h, 400, "GET", "/api/tasks/abc", a, "")
	call(t, h, 200, "DELETE", path, admin, "")
	call(t, h, 404, "GET", path, a, "")
}

func TestRateLimit(t *testing.T) {
	h := routes(2)
	for _, want := range []int{400, 400, 429} {
		call(t, h, want, "POST", "/api/auth/login", "", "not json")
	}
}

func TestGinSecurityHeaders(t *testing.T) {
	h := routes(10)
	r := httptest.NewRequest("GET", "/api/tasks", nil)
	w := httptest.NewRecorder()
	h.ServeHTTP(w, r)

	if w.Code != http.StatusUnauthorized {
		t.Fatalf("got status %d, want %d", w.Code, http.StatusUnauthorized)
	}
	for name, want := range map[string]string{
		"X-Content-Type-Options": "nosniff",
		"X-Frame-Options":        "DENY",
		"Cache-Control":          "no-store",
	} {
		if got := w.Header().Get(name); got != want {
			t.Errorf("%s: got %q, want %q", name, got, want)
		}
	}
}

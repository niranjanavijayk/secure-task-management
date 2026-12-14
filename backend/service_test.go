package main

import (
	"errors"
	"testing"
)

// fakeStore overrides only what the rule under test needs; no database required.
type fakeStore struct{ Store }

func (fakeStore) Task(int64) (Task, error) { return Task{ID: 1, CreatedBy: 1}, nil }

func TestAccessRule(t *testing.T) {
	s := Service{store: fakeStore{}}
	for _, c := range []struct {
		user User
		want error
	}{
		{User{ID: 1, Role: "user"}, nil},
		{User{ID: 2, Role: "user"}, ErrForbidden},
		{User{ID: 3, Role: "admin"}, nil},
	} {
		if _, err := s.Get(c.user, 1); !errors.Is(err, c.want) {
			t.Errorf("user %d: got %v, want %v", c.user.ID, err, c.want)
		}
	}
}

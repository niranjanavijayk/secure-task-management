package main

import (
	"database/sql"
	"errors"

	"github.com/lib/pq"
)

// Store is what the service needs from storage, so tests can fake it.
type Store interface {
	CreateUser(u User, hash string) (User, error)
	UserByEmail(email string) (User, string, error)
	UserByID(id string) (User, error)
	Users() ([]User, error)
	CreateTask(t Task) (Task, error)
	Task(id int64) (Task, error)
	Tasks(owner int64, status string, limit, offset int) ([]Task, error)
	UpdateTask(t Task) (Task, error)
	DeleteTask(id int64) error
}

type Repo struct{ db *sql.DB }

const cols = "id,title,description,status,created_by,created_at"

type row interface{ Scan(...any) error }

func scanTask(r row) (t Task, err error) {
	err = r.Scan(&t.ID, &t.Title, &t.Description, &t.Status, &t.CreatedBy, &t.CreatedAt)
	if errors.Is(err, sql.ErrNoRows) {
		err = ErrNotFound
	}
	return
}

func (r Repo) CreateUser(u User, hash string) (User, error) {
	err := r.db.QueryRow("INSERT INTO users(name,email,password_hash) VALUES($1,$2,$3) RETURNING id,role", u.Name, u.Email, hash).Scan(&u.ID, &u.Role)
	var pe *pq.Error
	if errors.As(err, &pe) && pe.Code == "23505" {
		err = ErrDuplicate
	}
	return u, err
}

func (r Repo) UserByEmail(email string) (u User, hash string, err error) {
	err = r.db.QueryRow("SELECT id,name,email,role,password_hash FROM users WHERE email=$1", email).Scan(&u.ID, &u.Name, &u.Email, &u.Role, &hash)
	return
}

func (r Repo) UserByID(id string) (u User, err error) {
	err = r.db.QueryRow("SELECT id,name,email,role FROM users WHERE id=$1", id).Scan(&u.ID, &u.Name, &u.Email, &u.Role)
	return
}

func (r Repo) Users() ([]User, error) {
	rows, err := r.db.Query("SELECT id,name,email,role FROM users ORDER BY id")
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	list := []User{}
	for rows.Next() {
		var u User
		if err := rows.Scan(&u.ID, &u.Name, &u.Email, &u.Role); err != nil {
			return nil, err
		}
		list = append(list, u)
	}
	return list, rows.Err()
}

func (r Repo) CreateTask(t Task) (Task, error) {
	return scanTask(r.db.QueryRow("INSERT INTO tasks(title,description,status,created_by) VALUES($1,$2,$3,$4) RETURNING "+cols, t.Title, t.Description, t.Status, t.CreatedBy))
}

func (r Repo) Task(id int64) (Task, error) {
	return scanTask(r.db.QueryRow("SELECT "+cols+" FROM tasks WHERE id=$1", id))
}

// Tasks lists all tasks when owner is 0. Separate clauses keep the owner index usable.
func (r Repo) Tasks(owner int64, status string, limit, offset int) ([]Task, error) {
	where, args := "($1='' OR status=$1)", []any{status, limit, offset}
	if owner != 0 {
		where, args = where+" AND created_by=$4", append(args, owner)
	}
	rows, err := r.db.Query("SELECT "+cols+" FROM tasks WHERE "+where+" ORDER BY id LIMIT $2 OFFSET $3", args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	list := []Task{}
	for rows.Next() {
		t, err := scanTask(rows)
		if err != nil {
			return nil, err
		}
		list = append(list, t)
	}
	return list, rows.Err()
}

func (r Repo) UpdateTask(t Task) (Task, error) {
	return scanTask(r.db.QueryRow("UPDATE tasks SET title=$1,description=$2,status=$3 WHERE id=$4 RETURNING "+cols, t.Title, t.Description, t.Status, t.ID))
}

func (r Repo) DeleteTask(id int64) error {
	_, err := r.db.Exec("DELETE FROM tasks WHERE id=$1", id)
	return err
}

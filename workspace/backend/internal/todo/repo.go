package todo

import "database/sql"

type Repo interface {
	List() ([]Todo, error)
	Create(title string) (Todo, error)
	Toggle(id int64) (Todo, error)
	Delete(id int64) error
}

type repo struct{ db *sql.DB }

func NewRepo(db *sql.DB) Repo { return &repo{db: db} }

func (r *repo) List() ([]Todo, error) {
	rows, err := r.db.Query(`SELECT id, title, completed, created_at FROM todos ORDER BY id DESC`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []Todo
	for rows.Next() {
		var t Todo
		var completed int
		if err := rows.Scan(&t.ID, &t.Title, &completed, &t.CreatedAt); err != nil {
			return nil, err
		}
		t.Completed = completed == 1
		out = append(out, t)
	}
	return out, rows.Err()
}

func (r *repo) Create(title string) (Todo, error) {
	res, err := r.db.Exec(`INSERT INTO todos (title, completed) VALUES (?, 0)`, title)
	if err != nil {
		return Todo{}, err
	}
	id, _ := res.LastInsertId()
	var t Todo
	var completed int
	err = r.db.QueryRow(`SELECT id, title, completed, created_at FROM todos WHERE id = ?`, id).
		Scan(&t.ID, &t.Title, &completed, &t.CreatedAt)
	if err != nil {
		return Todo{}, err
	}
	t.Completed = completed == 1
	return t, nil
}

func (r *repo) Toggle(id int64) (Todo, error) {
	// flip completed
	_, err := r.db.Exec(`UPDATE todos SET completed = 1 - completed WHERE id = ?`, id)
	if err != nil {
		return Todo{}, err
	}
	var t Todo
	var completed int
	err = r.db.QueryRow(`SELECT id, title, completed, created_at FROM todos WHERE id = ?`, id).
		Scan(&t.ID, &t.Title, &completed, &t.CreatedAt)
	if err != nil {
		return Todo{}, err
	}
	t.Completed = completed == 1
	return t, nil
}

func (r *repo) Delete(id int64) error {
	_, err := r.db.Exec(`DELETE FROM todos WHERE id = ?`, id)
	return err
}

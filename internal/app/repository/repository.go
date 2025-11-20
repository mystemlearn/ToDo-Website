package repository

import (
	"database/sql"
	"fmt"

	_ "github.com/mattn/go-sqlite3"
)

// Todo Struct (Model Data)
type Todo struct {
	ID        int
	Title     string
	Completed bool
}

// Struct Repository (Menampung Koneksi DB)
type Repository struct {
	DB *sql.DB
}

// Konstruktor Repository
func NewRepository() (*Repository, error) {
    // Membuka file database (akan otomatis dibuat jika belum ada)
	db, err := sql.Open("sqlite3", "./todos.db")
	if err != nil {
		return nil, fmt.Errorf("gagal membuka database: %w", err)
	}

	repo := &Repository{DB: db}

    // Pastikan tabel sudah ada
	if err := repo.initDBTable(); err != nil {
		db.Close()
		return nil, err
	}

	return repo, nil
}

// Fungsi inisialisasi tabel (Private)
func (r *Repository) initDBTable() error {
	createTableSQL := `
	CREATE TABLE IF NOT EXISTS todos (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		title TEXT NOT NULL,
		completed BOOLEAN NOT NULL CHECK (completed IN (0, 1))
	);`

	if _, err := r.DB.Exec(createTableSQL); err != nil {
		return fmt.Errorf("gagal membuat tabel todos: %w", err)
	}
	
    // Cek data dummy
	var jumlah int
	r.DB.QueryRow("SELECT COUNT(*) FROM todos").Scan(&jumlah)
	if jumlah == 0 {
		r.DB.Exec("INSERT INTO todos (title, completed) VALUES ('Belajar Golang Struktur', 0)")
		r.DB.Exec("INSERT INTO todos (title, completed) VALUES ('Paham Folder Layout', 1)")
		fmt.Println("Data dummy ditambahkan.")
	}
	fmt.Println("Database & Tabel siap.")
	return nil
}

// --- FUNGSI CRUD ---

// 1. GET (Ambil Data)
func (r *Repository) GetTodos() ([]Todo, error) {
	rows, err := r.DB.Query("SELECT id, title, completed FROM todos ORDER BY id DESC")
	if err != nil {
		return nil, fmt.Errorf("gagal query data: %w", err)
	}
	defer rows.Close()

	var hasil []Todo
	for rows.Next() {
		var t Todo
		if err := rows.Scan(&t.ID, &t.Title, &t.Completed); err != nil {
			return nil, fmt.Errorf("gagal memindai baris: %w", err)
		}
		hasil = append(hasil, t)
	}
	return hasil, nil
}

// 2. CREATE (Tambah Data)
func (r *Repository) InsertTodo(title string) (int64, error) {
    res, err := r.DB.Exec("INSERT INTO todos(title, completed) VALUES(?, 0)", title)
    if err != nil {
        return 0, err
    }
    return res.LastInsertId()
}

// 3. UPDATE (Toggle Status)
func (r *Repository) ToggleTodo(id string) (Todo, error) {
    _, err := r.DB.Exec("UPDATE todos SET completed = NOT completed WHERE id = ?", id)
    if err != nil {
        return Todo{}, err
    }
    
    var t Todo
    err = r.DB.QueryRow("SELECT id, title, completed FROM todos WHERE id = ?", id).Scan(&t.ID, &t.Title, &t.Completed)
    return t, err
}

// 4. DELETE (Hapus Data)
func (r *Repository) DeleteTodo(id string) error {
    _, err := r.DB.Exec("DELETE FROM todos WHERE id = ?", id)
    return err
}
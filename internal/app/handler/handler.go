package handler

import (
	"fmt"
	"html/template"
	"net/http"
	"time"

	// Import package repository yang baru kita buat
	"ToDo-Website/internal/app/repository"
)

// Struct Handler (Penyambung ke Repository)
type Handler struct {
	Repo *repository.Repository
}

// Struct Data Halaman (Untuk dikirim ke HTML)
type HalamanData struct {
	Judul         string
	PesanSambutan string
	PesanIsi      string
	TahunSekarang int
	ListTodos     []repository.Todo // Menggunakan Struct Todo dari Repository
}

// Konstruktor Handler
func NewHandler(repo *repository.Repository) *Handler {
	return &Handler{Repo: repo}
}

// --- HANDLER FUNCTIONS ---

// 1. Halaman Utama (READ)
func (h *Handler) HalamanUtama(w http.ResponseWriter, r *http.Request) {
	// Panggil Repository untuk ambil data
	todosDariDB, err := h.Repo.GetTodos()
	if err != nil {
		http.Error(w, "Gagal mengambil data: "+err.Error(), http.StatusInternalServerError)
		return
	}

	data := HalamanData{
		Judul:         "Go Fullstack Pro",
		PesanSambutan: "Aplikasi Todo Terstruktur",
		PesanIsi:      "Struktur Folder Standar Industri (Layered Architecture)",
		TahunSekarang: time.Now().Year(),
		ListTodos:     todosDariDB,
	}

	// Parsing Template HTML
	// Perhatikan path-nya menunjuk ke folder web/template
	t, err := template.ParseFiles("web/template/index.html")
	if err != nil {
		http.Error(w, "Gagal memuat template: "+err.Error(), http.StatusInternalServerError)
		return
	}
	t.Execute(w, data)
}

// 2. Tambah Todo (CREATE + HTMX)
func (h *Handler) TambahTodo(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}
	judul := r.FormValue("judul_tugas")
	if judul == "" { return }

	// Panggil Repository
	lastID, err := h.Repo.InsertTodo(judul)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	// Kirim Balik HTML (HTMX Fragment)
	fmt.Fprintf(w, `
		<li class="todo-item">
            <span hx-put="/toggle-todo?id=%d" hx-target="closest li" hx-swap="outerHTML" style="cursor: pointer; flex-grow: 1;">
			    <span class="belum" style="font-weight: bold; color: #007d9c;">⬜ %s</span>
            </span>
            <button hx-delete="/hapus-todo?id=%d" hx-target="closest li" hx-swap="outerHTML" class="btn-delete">X</button>
		</li>
	`, lastID, judul, lastID)
}

// 3. Toggle Status (UPDATE + HTMX)
func (h *Handler) ToggleTodo(w http.ResponseWriter, r *http.Request) {
	id := r.URL.Query().Get("id")
	if id == "" {
		http.Error(w, "ID Error", http.StatusBadRequest)
		return
	}

	// Panggil Repository
	t, err := h.Repo.ToggleTodo(id)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	// Siapkan Tampilan Baru
	icon := "⬜"
	style := "font-weight: bold; color: #007d9c;"
	if t.Completed {
		icon = "✅"
		style = "text-decoration: line-through; color: #888;"
	}

	// Kirim HTML Baru
	fmt.Fprintf(w, `
		<li class="todo-item">
            <span hx-put="/toggle-todo?id=%d" hx-target="closest li" hx-swap="outerHTML" style="cursor: pointer; flex-grow: 1;">
			    <span style="%s">%s %s</span>
            </span>
            <button hx-delete="/hapus-todo?id=%d" hx-target="closest li" hx-swap="outerHTML" hx-confirm="Yakin hapus?" class="btn-delete">X</button>
		</li>
	`, t.ID, style, icon, t.Title, t.ID)
}

// 4. Hapus Todo (DELETE + HTMX)
func (h *Handler) HapusTodo(w http.ResponseWriter, r *http.Request) {
	id := r.URL.Query().Get("id")
	if id == "" { return }

	// Panggil Repository
	h.Repo.DeleteTodo(id)
	
	// Response Kosong = Elemen Hilang di Browser
	w.WriteHeader(http.StatusOK)
}

// 5. Fitur Tambahan
func (h *Handler) AmbilWaktu(w http.ResponseWriter, r *http.Request) {
	fmt.Fprintf(w, `<div id="waktu-display"><p>Jam Server: <strong>%s</strong></p></div>`, time.Now().Format("15:04:05"))
}

func (h *Handler) HalamanAbout(w http.ResponseWriter, r *http.Request) {
	fmt.Fprintf(w, "<h1>About</h1><p>Dibuat dengan Struktur Go Standar.</p><a href='/'>Home</a>")
}
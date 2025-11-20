package main

import (
	"fmt"
	"log"
	"net/http"

	// Import kedua layer yang sudah kita buat
	"ToDo-Website/internal/app/handler"
	"ToDo-Website/internal/app/repository"
)

func main() {
	fmt.Println("🚀 Memulai Aplikasi Todo (Standard Layout)...")

	// 1. Inisialisasi Database (Repository Layer)
	repo, err := repository.NewRepository()
	if err != nil {
		log.Fatalf("FATAL: Gagal koneksi database: %v", err)
	}
	// Pastikan koneksi ditutup saat aplikasi mati
	defer repo.DB.Close()

	// 2. Inisialisasi HTTP Handler (Handler Layer)
	// Kita masukkan 'repo' ke dalam 'handler' agar handler bisa akses DB
	h := handler.NewHandler(repo)

	// 3. Routing (Menentukan Alamat URL)
	// Perhatikan: Kita memanggil method dari variabel 'h'
	http.HandleFunc("/", h.HalamanUtama)
	http.HandleFunc("/waktu-dinamis", h.AmbilWaktu)
	http.HandleFunc("/about", h.HalamanAbout)
	
	// Endpoint API untuk HTMX
	http.HandleFunc("/tambah-todo", h.TambahTodo)
	http.HandleFunc("/toggle-todo", h.ToggleTodo)
	http.HandleFunc("/hapus-todo", h.HapusTodo)

	// 4. Menyalakan Server
	port := ":8080"
	fmt.Printf("✅ Server berjalan di http://localhost%s\n", port)
	fmt.Println("tekan Ctrl+C untuk berhenti.")
	
	// Block program di sini (looping server)
	err = http.ListenAndServe(port, nil)
	if err != nil {
		log.Fatal("Server crash: ", err)
	}
}
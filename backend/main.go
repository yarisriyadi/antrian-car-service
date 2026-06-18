package main

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"net/http"
	"strconv"

	_ "github.com/go-sql-driver/mysql"
)

// =========================================================================
// 1. DOMAIN LAYER (Definisi Struktur Data & Kontrak Interface)
// =========================================================================

type Queue struct {
	ID           int    `json:"id"`
	CarModel     string `json:"car_model"`
	LicensePlate string `json:"license_plate"`
	ServiceType  string `json:"service_type"`
	Status       string `json:"status"`
	Price        int    `json:"price"`
}

type QueueRepository interface {
	Fetch(ctx context.Context) ([]Queue, error)
	Store(ctx context.Context, q *Queue) (int64, error)
	Update(ctx context.Context, q *Queue) error
	UpdateStatus(ctx context.Context, id int, status string) error
	Delete(ctx context.Context, id int) error
	CountByPlate(ctx context.Context, plate string) (int, error)
}

type QueueUsecase interface {
	GetAll(ctx context.Context) ([]Queue, error)
	Create(ctx context.Context, q *Queue) (int64, error)
	Update(ctx context.Context, id int, q *Queue) error
	UpdateStatus(ctx context.Context, id int, status string) error
	Delete(ctx context.Context, id int) error
}

// =========================================================================
// 2. REPOSITORY LAYER (Akses Langsung ke Database MySQL)
// =========================================================================

type mysqlQueueRepository struct {
	db *sql.DB
}

func NewMysqlQueueRepository(db *sql.DB) QueueRepository {
	return &mysqlQueueRepository{db: db}
}

func (m *mysqlQueueRepository) Fetch(ctx context.Context) ([]Queue, error) {
	query := "SELECT id, facility, license_plate, description, status, price FROM tickets ORDER BY id DESC"
	rows, err := m.db.QueryContext(ctx, query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var listAntrean []Queue
	for rows.Next() {
		var q Queue
		err := rows.Scan(&q.ID, &q.CarModel, &q.LicensePlate, &q.ServiceType, &q.Status, &q.Price)
		if err != nil {
			return nil, err
		}
		listAntrean = append(listAntrean, q)
	}
	return listAntrean, nil
}

func (m *mysqlQueueRepository) Store(ctx context.Context, q *Queue) (int64, error) {
	query := "INSERT INTO tickets (facility, license_plate, description, status, price) VALUES (?, ?, ?, 'ANTRI', 0)"
	result, err := m.db.ExecContext(ctx, query, q.CarModel, q.LicensePlate, q.ServiceType)
	if err != nil {
		return 0, err
	}
	return result.LastInsertId()
}

func (m *mysqlQueueRepository) Update(ctx context.Context, q *Queue) error {
	query := "UPDATE tickets SET facility = ?, license_plate = ?, description = ?, price = ? WHERE id = ?"
	_, err := m.db.ExecContext(ctx, query, q.CarModel, q.LicensePlate, q.ServiceType, q.Price, q.ID)
	return err
}

func (m *mysqlQueueRepository) UpdateStatus(ctx context.Context, id int, status string) error {
	query := "UPDATE tickets SET status = ? WHERE id = ?"
	_, err := m.db.ExecContext(ctx, query, status, id)
	return err
}

func (m *mysqlQueueRepository) Delete(ctx context.Context, id int) error {
	query := "DELETE FROM tickets WHERE id = ?"
	_, err := m.db.ExecContext(ctx, query, id)
	return err
}

func (m *mysqlQueueRepository) CountByPlate(ctx context.Context, plate string) (int, error) {
	query := "SELECT COUNT(*) FROM tickets WHERE license_plate = ?"
	var count int
	err := m.db.QueryRowContext(ctx, query, plate).Scan(&count)
	if err != nil {
		return 0, err
	}
	return count, nil
}

// =========================================================================
// 3. USECASE LAYER (Pusat Logika Bisnis & Aturan Diskon)
// =========================================================================

type queueUsecase struct {
	repo QueueRepository
}

func NewQueueUsecase(repo QueueRepository) QueueUsecase {
	return &queueUsecase{repo: repo}
}

func (u *queueUsecase) GetAll(ctx context.Context) ([]Queue, error) {
	return u.repo.Fetch(ctx)
}

func (u *queueUsecase) Create(ctx context.Context, q *Queue) (int64, error) {
	return u.repo.Store(ctx, q)
}

func (u *queueUsecase) Update(ctx context.Context, id int, q *Queue) error {
	// Pengecekan Loyalty program dipindahkan ke Core Logic Usecase
	count, err := u.repo.CountByPlate(ctx, q.LicensePlate)
	if err != nil {
		return err
	}

	if count > 0 && count%15 == 0 {
		discount := float64(q.Price) * 0.10
		q.Price = int(float64(q.Price) - discount)
	}

	q.ID = id
	return u.repo.Update(ctx, q)
}

func (u *queueUsecase) UpdateStatus(ctx context.Context, id int, status string) error {
	if status == "" {
		return errors.New("status tidak boleh kosong")
	}
	return u.repo.UpdateStatus(ctx, id, status)
}

func (u *queueUsecase) Delete(ctx context.Context, id int) error {
	return u.repo.Delete(ctx, id)
}

// =========================================================================
// 4. DELIVERY LAYER (HTTP Router, Header CORS & Validasi Payload JSON)
// =========================================================================

type QueueHandler struct {
	usecase QueueUsecase
}

func NewQueueHandler(u QueueUsecase) *QueueHandler {
	return &QueueHandler{usecase: u}
}

func (h *QueueHandler) setCORS(w http.ResponseWriter) {
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Access-Control-Allow-Origin", "*")
	w.Header().Set("Access-Control-Allow-Methods", "GET, POST, PUT, DELETE, OPTIONS")
	w.Header().Set("Access-Control-Allow-Headers", "Content-Type")
}

func (h *QueueHandler) QueuesHandler(w http.ResponseWriter, r *http.Request) {
	h.setCORS(w)
	if r.Method == "OPTIONS" {
		return
	}

	ctx := r.Context()

	switch r.Method {
	case "GET":
		listAntrean, err := h.usecase.GetAll(ctx)
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		if listAntrean == nil {
			listAntrean = []Queue{}
		}
		json.NewEncoder(w).Encode(listAntrean)

	case "POST":
		var q Queue
		err := json.NewDecoder(r.Body).Decode(&q)
		if err != nil {
			http.Error(w, "Format JSON tidak valid", http.StatusBadRequest)
			return
		}

		lastID, err := h.usecase.Create(ctx, &q)
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}

		w.WriteHeader(http.StatusCreated)
		json.NewEncoder(w).Encode(map[string]interface{}{
			"message": "Mobil berhasil masuk antrean!",
			"id":      lastID,
		})

	default:
		http.Error(w, "Method tidak diizinkan", http.StatusMethodNotAllowed)
	}
}

func (h *QueueHandler) QueueDetailHandler(w http.ResponseWriter, r *http.Request) {
	h.setCORS(w)
	if r.Method == "OPTIONS" {
		return
	}

	ctx := r.Context()
	idStr := r.URL.Query().Get("id")
	id, err := strconv.Atoi(idStr)
	if err != nil || id <= 0 {
		http.Error(w, "ID tidak valid", http.StatusBadRequest)
		return
	}

	switch r.Method {
	case "PUT":
		var data map[string]interface{}
		err := json.NewDecoder(r.Body).Decode(&data)
		if err != nil {
			http.Error(w, "JSON Tidak Valid", http.StatusBadRequest)
			return
		}

		if statusBaru, ok := data["status"]; ok {
			err = h.usecase.UpdateStatus(ctx, id, statusBaru.(string))
		} else {
			var q Queue
			q.CarModel = data["car_model"].(string)
			q.LicensePlate = data["license_plate"].(string)
			q.ServiceType = data["service_type"].(string)

			price := 0
			if p, ok := data["price"].(float64); ok {
				price = int(p)
			} else if pStr, ok := data["price"].(string); ok {
				price, _ = strconv.Atoi(pStr)
			}
			q.Price = price

			err = h.usecase.Update(ctx, id, &q)
		}

		if err != nil {
			http.Error(w, "Gagal memperbarui data", http.StatusInternalServerError)
			return
		}
		json.NewEncoder(w).Encode(map[string]string{"message": "Data berhasil diperbarui!"})

	case "DELETE":
		err = h.usecase.Delete(ctx, id)
		if err != nil {
			http.Error(w, "Gagal menghapus data", http.StatusInternalServerError)
			return
		}
		json.NewEncoder(w).Encode(map[string]string{"message": "Data permanen dihapus!"})

	default:
		http.Error(w, "Method tidak diizinkan", http.StatusMethodNotAllowed)
	}
}

// =========================================================================
// 5. MAIN ENGINE (Inisialisasi Database & Dependency Injection)
// =========================================================================

func main() {
	dsn := "root:@tcp(127.0.0.1:3306)/db_complain"
	mysqlDB, err := sql.Open("mysql", dsn)
	if err != nil {
		log.Fatal(err)
	}
	defer mysqlDB.Close()

	if err = mysqlDB.Ping(); err != nil {
		log.Fatal("Koneksi database mati:", err)
	}
	fmt.Println("✓ Sistem Antrean Bengkel terhubung ke MySQL (Clean Architecture Monolithic)")

	// Proses Jalur Hubungan Antar Komponen (Dependency Injection)
	repo := NewMysqlQueueRepository(mysqlDB)
	usecase := NewQueueUsecase(repo)
	handler := NewQueueHandler(usecase)

	// Routing Endpoint HTTP API menggunakan Handler dari Delivery Layer
	http.HandleFunc("/api/queues", handler.QueuesHandler)
	http.HandleFunc("/api/queue", handler.QueueDetailHandler)

	fmt.Println("Server Bengkel berjalan di http://localhost:8080")
	log.Fatal(http.ListenAndServe(":8080", nil))
}

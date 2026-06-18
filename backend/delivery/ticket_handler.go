package delivery

import (
	"antrian-car-service/domain" // PERBAIKAN: Hapus kata /backend/
	"encoding/json"
	"net/http"
	"strconv"
)

type TicketHandler struct {
	TicketUsecase domain.QueueUsecase // PERBAIKAN: Gunakan QueueUsecase
}

func NewTicketHandler(u domain.QueueUsecase) *TicketHandler {
	return &TicketHandler{TicketUsecase: u}
}

func (h *TicketHandler) setCORS(w http.ResponseWriter) {
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Access-Control-Allow-Origin", "*")
	w.Header().Set("Access-Control-Allow-Methods", "GET, POST, PUT, DELETE, OPTIONS")
	w.Header().Set("Access-Control-Allow-Headers", "Content-Type")
}

func (h *TicketHandler) QueuesHandler(w http.ResponseWriter, r *http.Request) {
	h.setCORS(w)
	if r.Method == "OPTIONS" {
		return
	}

	ctx := r.Context()

	switch r.Method {
	case "GET":
		tickets, err := h.TicketUsecase.GetAll(ctx)
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		if tickets == nil {
			tickets = []domain.Queue{} // PERBAIKAN: Ubah menjadi domain.Queue
		}
		json.NewEncoder(w).Encode(tickets)

	case "POST":
		var t domain.Queue // PERBAIKAN: Ubah menjadi domain.Queue
		if err := json.NewDecoder(r.Body).Decode(&t); err != nil {
			http.Error(w, "Format JSON tidak valid", http.StatusBadRequest)
			return
		}

		lastID, err := h.TicketUsecase.Create(ctx, &t)
		if err != nil {
			http.Error(w, "Gagal menambahkan ke database", http.StatusInternalServerError)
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

func (h *TicketHandler) QueueDetailHandler(w http.ResponseWriter, r *http.Request) {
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
		if err := json.NewDecoder(r.Body).Decode(&data); err != nil {
			http.Error(w, "JSON Tidak Valid", http.StatusBadRequest)
			return
		}

		if statusBaru, ok := data["status"]; ok {
			err = h.TicketUsecase.UpdateStatus(ctx, id, statusBaru.(string))
		} else {
			var t domain.Queue // PERBAIKAN: Ubah menjadi domain.Queue
			t.CarModel = data["car_model"].(string)
			t.LicensePlate = data["license_plate"].(string)
			t.ServiceType = data["service_type"].(string)

			price := 0
			if p, ok := data["price"].(float64); ok {
				price = int(p)
			} else if pStr, ok := data["price"].(string); ok {
				price, _ = strconv.Atoi(pStr)
			}
			t.Price = price

			err = h.TicketUsecase.Update(ctx, id, &t)
		}

		if err != nil {
			http.Error(w, "Gagal memperbarui data", http.StatusInternalServerError)
			return
		}
		json.NewEncoder(w).Encode(map[string]string{"message": "Data berhasil diperbarui!"})

	case "DELETE":
		if err := h.TicketUsecase.Delete(ctx, id); err != nil {
			http.Error(w, "Gagal menghapus data", http.StatusInternalServerError)
			return
		}
		json.NewEncoder(w).Encode(map[string]string{"message": "Data permanen dihapus!"})
	default:
		http.Error(w, "Method tidak diizinkan", http.StatusMethodNotAllowed)
	}
}

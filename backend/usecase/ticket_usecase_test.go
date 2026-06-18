package usecase_test

import (
	"context"
	"testing"

	"antrian-car-service/backend/usecase"
	"antrian-car-service/domain"
)

// MockRepository untuk meniru perilaku database asli tanpa perlu koneksi MySQL nyata
type mockQueueRepository struct {
	mockCount int
}

func (m *mockQueueRepository) Fetch(ctx context.Context) ([]domain.Queue, error) { return nil, nil }
func (m *mockQueueRepository) Store(ctx context.Context, q *domain.Queue) (int64, error) {
	return 0, nil
}
func (m *mockQueueRepository) Update(ctx context.Context, q *domain.Queue) error { return nil }
func (m *mockQueueRepository) UpdateStatus(ctx context.Context, id int, status string) error {
	return nil
}
func (m *mockQueueRepository) Delete(ctx context.Context, id int) error { return nil }
func (m *mockQueueRepository) CountByPlate(ctx context.Context, plate string) (int, error) {
	return m.mockCount, nil
}

// 🟢 TEST 1: Memastikan diskon 10% aktif saat kunjungan ke-15
func TestUpdate_ShouldGiveDiscountOn15thVisit(t *testing.T) {
	mockRepo := &mockQueueRepository{mockCount: 15} // Set kunjungan ke-15
	u := usecase.NewTicketUsecase(mockRepo)

	inputQueue := &domain.Queue{
		LicensePlate: "B 7895 TMR",
		Price:        2000000, // Harga awal 2 Juta
	}

	err := u.Update(context.Background(), 15, inputQueue)
	if err != nil {
		t.Fatalf("Expected no error, got %v", err)
	}

	expectedPrice := 1800000 // 2.000.000 - 10% = 1.800.000
	if inputQueue.Price != expectedPrice {
		t.Errorf("LOGIKA DISKON SALAH! Harusnya harga jadi %d, tapi sistem menghasilkan %d", expectedPrice, inputQueue.Price)
	}
}

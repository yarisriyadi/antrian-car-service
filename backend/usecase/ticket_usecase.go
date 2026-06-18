package usecase

import (
	"context"
	"errors"

	// ⚠️ PERBAIKAN: Langsung arahkan ke root module + folder domain
	"antrian-car-service/domain"
)

type ticketUsecase struct {
	ticketRepo domain.QueueRepository
}

func NewTicketUsecase(repo domain.QueueRepository) domain.QueueUsecase {
	return &ticketUsecase{
		ticketRepo: repo,
	}
}

func (u *ticketUsecase) GetAll(ctx context.Context) ([]domain.Queue, error) {
	return u.ticketRepo.Fetch(ctx)
}

func (u *ticketUsecase) Create(ctx context.Context, q *domain.Queue) (int64, error) {
	return u.ticketRepo.Store(ctx, q)
}

func (u *ticketUsecase) Update(ctx context.Context, id int, q *domain.Queue) error {
	// 1. Ambil jumlah kunjungan plat nomor ini dari database
	count, err := u.ticketRepo.CountByPlate(ctx, q.LicensePlate)
	if err != nil {
		return err
	}

	// 2. Logika Loyalitas: Jika kunjungan adalah kelipatan 15, potong harga 10%
	if count > 0 && count%15 == 0 {
		discount := float64(q.Price) * 0.10
		q.Price = int(float64(q.Price) - discount)
	}

	q.ID = id
	return u.ticketRepo.Update(ctx, q)
}

func (u *ticketUsecase) UpdateStatus(ctx context.Context, id int, status string) error {
	if status == "" {
		return errors.New("status tidak boleh kosong")
	}
	return u.ticketRepo.UpdateStatus(ctx, id, status)
}

func (u *ticketUsecase) Delete(ctx context.Context, id int) error {
	return u.ticketRepo.Delete(ctx, id)
}

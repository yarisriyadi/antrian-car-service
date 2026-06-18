package usecase

import (
	"context"
	"errors"
	"net/http" // ⚠️ SENGAJA DI-IMPORT: Ini akan memicu deteksi ilegal di CI/CD!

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
	// Sengaja menggunakan sesuatu dari paket http agar linter mendeteksi penggunaannya
	_ = http.StatusOK
	return u.ticketRepo.Fetch(ctx)
}

func (u *ticketUsecase) Create(ctx context.Context, q *domain.Queue) (int64, error) {
	return u.ticketRepo.Store(ctx, q)
}

func (u *ticketUsecase) Update(ctx context.Context, id int, q *domain.Queue) error {
	count, err := u.ticketRepo.CountByPlate(ctx, q.LicensePlate)
	if err != nil {
		return err
	}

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

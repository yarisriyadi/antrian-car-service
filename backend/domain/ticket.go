package domain

import "context"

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

package repository

import (
	"antrian-car-service/domain" // Pastikan import path-nya benar tanpa kata /backend/
	"context"
	"database/sql"
)

type mysqlTicketRepository struct {
	Conn *sql.DB
}

// Gunakan domain.QueueRepository dan bukan TicketRepository
func NewMysqlTicketRepository(conn *sql.DB) domain.QueueRepository {
	return &mysqlTicketRepository{Conn: conn}
}

// Gunakan domain.Queue dan bukan domain.Ticket
func (m *mysqlTicketRepository) Fetch(ctx context.Context) ([]domain.Queue, error) {
	query := "SELECT id, facility, license_plate, description, status, price FROM tickets ORDER BY id DESC"
	rows, err := m.Conn.QueryContext(ctx, query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var res []domain.Queue
	for rows.Next() {
		var t domain.Queue
		err := rows.Scan(&t.ID, &t.CarModel, &t.LicensePlate, &t.ServiceType, &t.Status, &t.Price)
		if err != nil {
			return nil, err
		}
		res = append(res, t)
	}
	return res, nil
}

// Gunakan domain.Queue dan bukan domain.Ticket
func (m *mysqlTicketRepository) Store(ctx context.Context, t *domain.Queue) (int64, error) {
	query := "INSERT INTO tickets (facility, license_plate, description, status, price) VALUES (?, ?, ?, 'ANTRI', 0)"
	res, err := m.Conn.ExecContext(ctx, query, t.CarModel, t.LicensePlate, t.ServiceType)
	if err != nil {
		return 0, err
	}
	return res.LastInsertId()
}

// Gunakan domain.Queue dan bukan domain.Ticket
func (m *mysqlTicketRepository) Update(ctx context.Context, t *domain.Queue) error {
	query := "UPDATE tickets SET facility = ?, license_plate = ?, description = ?, price = ? WHERE id = ?"
	_, err := m.Conn.ExecContext(ctx, query, t.CarModel, t.LicensePlate, t.ServiceType, t.Price, t.ID)
	return err
}

func (m *mysqlTicketRepository) UpdateStatus(ctx context.Context, id int, status string) error {
	query := "UPDATE tickets SET status = ? WHERE id = ?"
	_, err := m.Conn.ExecContext(ctx, query, status, id)
	return err
}

func (m *mysqlTicketRepository) Delete(ctx context.Context, id int) error {
	query := "DELETE FROM tickets WHERE id = ?"
	_, err := m.Conn.ExecContext(ctx, query, id)
	return err
}

func (m *mysqlTicketRepository) CountByPlate(ctx context.Context, plate string) (int, error) {
	query := "SELECT COUNT(*) FROM tickets WHERE license_plate = ?"
	var count int
	err := m.Conn.QueryRowContext(ctx, query, plate).Scan(&count)
	if err != nil {
		return 0, err
	}
	return count, nil
}

package repository

import (
	"context"
	"errors"
	"time"

	"calendar/internal/model"

	"github.com/jmoiron/sqlx"
)

var (
	ErrEventNotFound = errors.New("event not found")
)

type PostgresRepository struct {
	db *sqlx.DB
}

func NewPostgresRepository(db *sqlx.DB) *PostgresRepository {
	return &PostgresRepository{db: db}
}

func (r *PostgresRepository) CreateEvent(ctx context.Context, event *model.Event) error {
	query := `
		INSERT INTO events (id, user_id, date, event_text)
		VALUES ($1, $2, $3, $4)
	`

	_, err := r.db.ExecContext(ctx, query,
		event.ID, event.UserID, event.Date, event.EventText)
	return err
}

func (r *PostgresRepository) GetEvent(ctx context.Context, eventID string) (*model.Event, error) {
	query := `
		SELECT id, user_id, date, event_text
		FROM events 
		WHERE id = $1
	`

	var event model.Event
	err := r.db.GetContext(ctx, &event, query, eventID)
	if err != nil {
		return nil, ErrEventNotFound
	}
	return &event, nil
}

func (r *PostgresRepository) UpdateEvent(ctx context.Context, eventID, eventText string) error {
	query := `
		UPDATE events 
		SET event_text = $1
		WHERE id = $2
	`

	result, err := r.db.ExecContext(ctx, query, eventText, eventID)
	if err != nil {
		return err
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return err
	}
	if rowsAffected == 0 {
		return ErrEventNotFound
	}

	return nil
}

func (r *PostgresRepository) DeleteEvent(ctx context.Context, eventID string) error {
	query := `DELETE FROM events WHERE id = $1`

	result, err := r.db.ExecContext(ctx, query, eventID)
	if err != nil {
		return err
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return err
	}
	if rowsAffected == 0 {
		return ErrEventNotFound
	}

	return nil
}

func (r *PostgresRepository) GetEventsByDate(ctx context.Context, userID string, date time.Time) ([]*model.Event, error) {
	query := `
		SELECT id, user_id, date, event_text
		FROM events 
		WHERE user_id = $1 AND date = $2
		ORDER BY date
	`

	var events []*model.Event
	err := r.db.SelectContext(ctx, &events, query, userID, date)
	return events, err
}

func (r *PostgresRepository) GetEventsByDateRange(ctx context.Context, userID string, start, end time.Time) ([]*model.Event, error) {
	query := `
		SELECT id, user_id, date, event_text
		FROM events 
		WHERE user_id = $1 AND date >= $2 AND date < $3
		ORDER BY date
	`

	var events []*model.Event
	err := r.db.SelectContext(ctx, &events, query, userID, start, end)
	return events, err
}

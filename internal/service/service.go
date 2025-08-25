package service

import (
	"context"
	"errors"
	"time"

	"calendar/internal/model"
	"calendar/internal/repository"

	"github.com/google/uuid"
)

type CalendarService struct {
	repo *repository.PostgresRepository
}

func NewCalendarService(repo *repository.PostgresRepository) *CalendarService {
	return &CalendarService{repo: repo}
}

func (s *CalendarService) CreateEvent(ctx context.Context, req *model.CreateEventRequest) (*model.Event, error) {
	date, err := time.Parse("2006-01-02", req.Date)
	if err != nil {
		return nil, errors.New("invalid date format, expected YYYY-MM-DD")
	}

	event := &model.Event{
		ID:        uuid.New().String(),
		UserID:    req.UserID,
		Date:      date,
		EventText: req.EventText,
	}

	if err := s.repo.CreateEvent(ctx, event); err != nil {
		return nil, err
	}

	return event, nil
}

func (s *CalendarService) UpdateEvent(ctx context.Context, req *model.UpdateEventRequest) (*model.Event, error) {

	existingEvent, err := s.repo.GetEvent(ctx, req.ID)
	if err != nil {
		return nil, errors.New("event not found")
	}

	if err := s.repo.UpdateEvent(ctx, req.ID, req.EventText); err != nil {
		return nil, err
	}

	existingEvent.EventText = req.EventText
	return existingEvent, nil
}

func (s *CalendarService) DeleteEvent(ctx context.Context, eventID string) error {
	return s.repo.DeleteEvent(ctx, eventID)
}

func (s *CalendarService) GetEventsForDay(ctx context.Context, userID, dateStr string) ([]*model.Event, error) {
	date, err := time.Parse("2006-01-02", dateStr)
	if err != nil {
		return nil, errors.New("invalid date format, expected YYYY-MM-DD")
	}

	return s.repo.GetEventsByDate(ctx, userID, date)
}
func (s *CalendarService) GetEventsForWeek(ctx context.Context, userID, dateStr string) ([]*model.Event, error) {
	date, err := time.Parse("2006-01-02", dateStr)
	if err != nil {
		return nil, errors.New("invalid date format, expected YYYY-MM-DD")
	}

	startOfWeek := date
	endOfWeek := date.AddDate(0, 0, 7)

	return s.repo.GetEventsByDateRange(ctx, userID, startOfWeek, endOfWeek)
}

func (s *CalendarService) GetEventsForMonth(ctx context.Context, userID, dateStr string) ([]*model.Event, error) {
	date, err := time.Parse("2006-01-02", dateStr)
	if err != nil {
		return nil, errors.New("invalid date format, expected YYYY-MM-DD")
	}

	startOfMonth := date
	endOfMonth := startOfMonth.AddDate(0, 1, 0)

	return s.repo.GetEventsByDateRange(ctx, userID, startOfMonth, endOfMonth)
}

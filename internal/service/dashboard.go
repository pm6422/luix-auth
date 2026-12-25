package service

import (
	"context"
	"fmt"
	"time"

	"github.com/pm6422/luix-passport/internal/db"
)

// DailyActivePoint represents a single day's active user count in the DAU trend series.
type DailyActivePoint struct {
	Date  string `json:"date"`
	Count int64  `json:"count"`
}

// DashboardOverview aggregates user growth and activity metrics anchored on a UTC date.
type DashboardOverview struct {
	Date                   string             `json:"date"`
	TotalUsers             int64              `json:"totalUsers"`
	NewUsersToday          int64              `json:"newUsersToday"`
	NewUsersTodayDelta     int64              `json:"newUsersTodayDelta"`
	NewUsersLast7Days      int64              `json:"newUsersLast7Days"`
	NewUsersLast7DaysDelta int64              `json:"newUsersLast7DaysDelta"`
	DAU                    int64              `json:"dau"`
	DAUDelta               int64              `json:"dauDelta"`
	WAU                    int64              `json:"wau"`
	WAUDelta               int64              `json:"wauDelta"`
	MAU                    int64              `json:"mau"`
	MAUDelta               int64              `json:"mauDelta"`
	DAUSeries              []DailyActivePoint `json:"dauSeries"`
}

// DashboardService computes overview KPIs and 30-day DAU series directly from PostgreSQL.
type DashboardService struct {
	queries *db.Queries
}

// NewDashboardService creates a new DashboardService.
func NewDashboardService(q *db.Queries) *DashboardService {
	return &DashboardService{queries: q}
}

// GetOverview returns user growth and DAU/WAU/MAU metrics for the UTC day containing endDate.
func (s *DashboardService) GetOverview(ctx context.Context, endDate time.Time) (*DashboardOverview, error) {
	if endDate.IsZero() {
		endDate = time.Now().UTC()
	}
	utc := endDate.UTC()
	dayStart := time.Date(utc.Year(), utc.Month(), utc.Day(), 0, 0, 0, 0, time.UTC)
	dayEnd := dayStart.Add(24 * time.Hour)

	totalUsers, err := s.queries.CountTotalUsers(ctx)
	if err != nil {
		return nil, fmt.Errorf("service: count total users: %w", err)
	}

	newToday, err := s.countNewUsers(ctx, dayStart, dayEnd)
	if err != nil {
		return nil, err
	}
	newYesterday, err := s.countNewUsers(ctx, dayStart.Add(-24*time.Hour), dayStart)
	if err != nil {
		return nil, err
	}

	weekStart := dayEnd.Add(-7 * 24 * time.Hour)
	newWeek, err := s.countNewUsers(ctx, weekStart, dayEnd)
	if err != nil {
		return nil, err
	}
	newPrevWeek, err := s.countNewUsers(ctx, weekStart.Add(-7*24*time.Hour), weekStart)
	if err != nil {
		return nil, err
	}

	dau, err := s.countActiveUsers(ctx, dayStart, dayEnd)
	if err != nil {
		return nil, err
	}
	prevDAU, err := s.countActiveUsers(ctx, dayStart.Add(-24*time.Hour), dayStart)
	if err != nil {
		return nil, err
	}

	wau, err := s.countActiveUsers(ctx, weekStart, dayEnd)
	if err != nil {
		return nil, err
	}
	prevWAU, err := s.countActiveUsers(ctx, weekStart.Add(-7*24*time.Hour), weekStart)
	if err != nil {
		return nil, err
	}

	monthStart := dayEnd.Add(-30 * 24 * time.Hour)
	mau, err := s.countActiveUsers(ctx, monthStart, dayEnd)
	if err != nil {
		return nil, err
	}
	prevMAU, err := s.countActiveUsers(ctx, monthStart.Add(-30*24*time.Hour), monthStart)
	if err != nil {
		return nil, err
	}

	seriesStart := dayStart.Add(-29 * 24 * time.Hour)
	rows, err := s.queries.ListDailyActiveUsers(ctx, db.ListDailyActiveUsersParams{
		Column1: seriesStart,
		Column2: dayStart,
	})
	if err != nil {
		return nil, fmt.Errorf("service: list daily active users: %w", err)
	}
	series := make([]DailyActivePoint, 0, len(rows))
	for _, r := range rows {
		series = append(series, DailyActivePoint{
			Date:  r.Day,
			Count: r.ActiveCount,
		})
	}

	return &DashboardOverview{
		Date:                   dayStart.Format("2006-01-02"),
		TotalUsers:             totalUsers,
		NewUsersToday:          newToday,
		NewUsersTodayDelta:     newToday - newYesterday,
		NewUsersLast7Days:      newWeek,
		NewUsersLast7DaysDelta: newWeek - newPrevWeek,
		DAU:                    dau,
		DAUDelta:               dau - prevDAU,
		WAU:                    wau,
		WAUDelta:               wau - prevWAU,
		MAU:                    mau,
		MAUDelta:               mau - prevMAU,
		DAUSeries:              series,
	}, nil
}

func (s *DashboardService) countNewUsers(ctx context.Context, start, end time.Time) (int64, error) {
	n, err := s.queries.CountUsersCreatedBetween(ctx, db.CountUsersCreatedBetweenParams{
		CreatedAt:   start,
		CreatedAt_2: end,
	})
	if err != nil {
		return 0, fmt.Errorf("service: count new users: %w", err)
	}
	return n, nil
}

func (s *DashboardService) countActiveUsers(ctx context.Context, start, end time.Time) (int64, error) {
	n, err := s.queries.CountActiveUsersBetween(ctx, db.CountActiveUsersBetweenParams{
		LastActiveAt:   start,
		LastActiveAt_2: end,
	})
	if err != nil {
		return 0, fmt.Errorf("service: count active users: %w", err)
	}
	return n, nil
}

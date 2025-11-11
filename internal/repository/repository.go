package repository

import (
	"Shortener/internal/models"
	"context"
	"database/sql"
	"errors"
	"fmt"
	"github.com/golang-migrate/migrate/v4"
	_ "github.com/golang-migrate/migrate/v4/database/postgres"
	_ "github.com/golang-migrate/migrate/v4/source/file"
	"github.com/wb-go/wbf/dbpg"
	"github.com/wb-go/wbf/retry"
	"go.uber.org/zap"
	"os"
	"path/filepath"
	"strings"
	"time"
)

type Repository struct {
	db  *dbpg.DB
	log *zap.Logger
}

var (
	retryStrategy = retry.Strategy{
		Attempts: 5,
		Delay:    time.Millisecond,
		Backoff:  2,
	}
)

const (
	createQuery            = `INSERT INTO links (id, url,alias,expires_at) VALUES ($1, $2, $3, $4)`
	getUrlByAliasQuery     = `SELECT url FROM links WHERE alias = $1`
	checkAliasQuery        = `SELECT 1 FROM links WHERE alias = $1`
	getAnalyticsQuery      = `SELECT links.url, links.alias,analytics.visited_at,analytics.user_agent,analytics.ip_address FROM links INNER JOIN analytics ON links.id = $1 AND analytics.id = $1`
	getIDByAliasQuery      = `SELECT id FROM links WHERE alias = $1`
	saveAnalyticsQuery     = `INSERT INTO analytics (id, visited_at,user_agent,ip_address) VALUES ($1, $2, $3,$4)`
	getAnalyticsByDayQuery = `
		SELECT
			DATE_TRUNC('day', visited_at)::DATE AS click_day,
			COUNT(*) AS total_clicks
		FROM analytics
		WHERE id = $1
		GROUP BY click_day
		ORDER BY click_day DESC;
	`
	getAnalyticsByMonthQuery = `
		SELECT
			DATE_TRUNC('month', visited_at)::DATE AS click_month,
			COUNT(*) AS total_clicks
		FROM analytics
		WHERE id = $1
		GROUP BY click_month
		ORDER BY click_month DESC;
	`
	getAnalyticsByUserAgentQuery = `
		SELECT
			user_agent,
			COUNT(*) AS total_clicks
		FROM analytics
		WHERE id = $1
		GROUP BY user_agent
		ORDER BY total_clicks DESC;
	`
)

func NewRepository(masterDSN string, slaveDSNs []string, log *zap.Logger) (*Repository, error) {
	opts := dbpg.Options{
		MaxOpenConns: 10,
		MaxIdleConns: 5,
	}
	db, err := dbpg.New(masterDSN, slaveDSNs, &opts)
	if err != nil {
		log.Fatal("Failed to connect to database", zap.Error(err))
		return nil, fmt.Errorf("failed to connect to database: %w", err)
	}

	log.Info("Starting database migrations")

	if err := runMigrations(masterDSN); err != nil {
		log.Error("Failed to run migrations", zap.Error(err))
		return nil, fmt.Errorf("failed to run migration: %w", err)
	}
	log.Info("Successfully migrated database")

	return &Repository{db: db, log: log.Named("repository")}, nil
}

func (r *Repository) CreateShort(ctx context.Context, link models.Link) error {
	_, err := r.db.ExecWithRetry(ctx, retryStrategy, createQuery, link.ID, link.URL, link.Alias, link.ExpiresAt)
	if err != nil {
		r.log.Error("Failed to create shortener", zap.Error(err))
		return fmt.Errorf("failed to create shortener: %w", err)
	}
	return nil
}

func (r *Repository) GetUrlByAlias(ctx context.Context, alias string) (string, error) {
	row, err := r.db.QueryRowWithRetry(ctx, retryStrategy, getUrlByAliasQuery, alias)
	if err != nil {
		r.log.Error("Failed to get url by alias", zap.Error(err))
		return "", fmt.Errorf("failed to get url by alias: %w", err)
	}
	var url string
	err = row.Scan(&url)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			r.log.Warn("Alias not found", zap.String("alias", alias))
			return "", models.ErrNotFound
		}
		r.log.Error("Failed to scan url by alias", zap.Error(err))
		return "", fmt.Errorf("failed to scan url by alias: %w", err)
	}
	return url, nil
}

func (r *Repository) CheckAlias(ctx context.Context, alias string) error {
	var dummy int

	err := r.db.QueryRowContext(ctx, checkAliasQuery, alias).Scan(&dummy)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return models.ErrNotFound
		}
		r.log.Error("Failed to check alias", zap.Error(err))
		return fmt.Errorf("failed to check alias: %w", err)
	}
	return nil
}

func (r *Repository) GetAnalytics(ctx context.Context, id string) ([]*models.Analytics, error) {
	rows, err := r.db.QueryWithRetry(ctx, retryStrategy, getAnalyticsQuery, id)
	if err != nil {
		r.log.Error("Failed to get analytics", zap.Error(err))
		return nil, fmt.Errorf("failed to get analytics: %w", err)
	}

	var analytics []*models.Analytics

	for rows.Next() {
		analytic := &models.Analytics{}
		err := rows.Scan(&analytic.URL, &analytic.Alias, &analytic.VisitedAt, &analytic.UserAgent, &analytic.IPAddress)
		if err != nil {
			r.log.Error("Failed to scan analytics", zap.Error(err))
			return nil, fmt.Errorf("failed to scan analytics: %w", err)
		}
		analytics = append(analytics, analytic)
	}

	return analytics, nil
}

func (r *Repository) GetIDByAlias(ctx context.Context, alias string) (string, error) {
	row, err := r.db.QueryRowWithRetry(ctx, retryStrategy, getIDByAliasQuery, alias)
	if err != nil {
		r.log.Error("Failed to get id by alias", zap.Error(err))
		return "", fmt.Errorf("failed to get id by alias: %w", err)
	}
	var id string
	err = row.Scan(&id)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			r.log.Warn("Id not found", zap.String("alias", alias))
			return "", models.ErrNotFound
		}
		r.log.Error("Failed to scan id by alias", zap.Error(err))
		return "", fmt.Errorf("failed to scan id by alias: %w", err)
	}
	return id, nil
}

func (r *Repository) SaveAnalytic(ctx context.Context, analytic *models.AnalyticsInsert) error {
	_, err := r.db.ExecWithRetry(ctx, retryStrategy, saveAnalyticsQuery, analytic.ID, analytic.VisitedAt, analytic.UserAgent, strings.Split(analytic.IPAddress, ":")[0])
	if err != nil {
		r.log.Error("Failed to save analytic", zap.Error(err))
		return fmt.Errorf("failed to save analytic: %w", err)
	}
	return nil
}

func (r *Repository) GetAnalyticsByDay(ctx context.Context, id string) ([]models.DayStat, error) {
	rows, err := r.db.QueryWithRetry(ctx, retryStrategy, getAnalyticsByDayQuery, id)
	if err != nil {
		r.log.Error("Failed to get analytics by day", zap.Error(err))
		return nil, fmt.Errorf("failed to get analytics by day: %w", err)
	}
	var analytics []models.DayStat
	for rows.Next() {
		var dayStat models.DayStat
		var date time.Time
		if err := rows.Scan(&date, &dayStat.Clicks); err != nil {
			r.log.Error("Failed to scan analytics by day", zap.Error(err))
			return nil, fmt.Errorf("failed to scan analytics by day: %w", err)
		}
		dayStat.Date = date.Format("2006-01-02")
		analytics = append(analytics, dayStat)
	}
	return analytics, nil
}

func (r *Repository) GetAnalyticsByMonth(ctx context.Context, id string) ([]models.DayStat, error) {
	rows, err := r.db.QueryWithRetry(ctx, retryStrategy, getAnalyticsByMonthQuery, id)
	if err != nil {
		r.log.Error("Failed to get analytics by month", zap.Error(err))
		return nil, fmt.Errorf("failed to get analytics by month: %w", err)
	}
	var analytics []models.DayStat
	for rows.Next() {
		var dayStat models.DayStat
		var date time.Time
		if err := rows.Scan(&date, &dayStat.Clicks); err != nil {
			r.log.Error("Failed to scan analytics by month", zap.Error(err))
			return nil, fmt.Errorf("failed to scan analytics by month: %w", err)
		}
		dayStat.Date = date.Format("2006-01-02")
		analytics = append(analytics, dayStat)
	}
	return analytics, nil
}

func (r *Repository) GetAnalyticsByUserAgent(ctx context.Context, id string) ([]models.UserAgentStat, error) {
	rows, err := r.db.QueryWithRetry(ctx, retryStrategy, getAnalyticsByUserAgentQuery, id)
	if err != nil {
		r.log.Error("Failed to get analytics by user agent", zap.Error(err))
		return nil, fmt.Errorf("failed to get analytics by user agent: %w", err)
	}
	var analytics []models.UserAgentStat
	for rows.Next() {
		var userAgentStat models.UserAgentStat
		if err := rows.Scan(&userAgentStat.UserAgent, &userAgentStat.Clicks); err != nil {
			r.log.Error("Failed to scan analytics by user agent", zap.Error(err))
			return nil, fmt.Errorf("failed to scan analytics by user agent: %w", err)
		}
		analytics = append(analytics, userAgentStat)
	}
	return analytics, nil
}

func runMigrations(connStr string) error {
	migratePath := os.Getenv("MIGRATE_PATH")
	if migratePath == "" {
		migratePath = "./migrations"
	}
	absPath, err := filepath.Abs(migratePath)
	if err != nil {
		return fmt.Errorf("failed to get absolute path: %w", err)
	}
	absPath = filepath.ToSlash(absPath)
	migrateUrl := fmt.Sprintf("file://%s", absPath)
	m, err := migrate.New(migrateUrl, connStr)
	if err != nil {
		return fmt.Errorf("start migrations error %v", err)
	}
	if err := m.Up(); err != nil {
		if errors.Is(err, migrate.ErrNoChange) {
			return nil
		}
		return fmt.Errorf("migration up error: %v", err)
	}
	return nil
}

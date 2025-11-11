package service

import (
	"Shortener/internal/models"
	"context"
	"errors"
	"fmt"
	"github.com/google/uuid"
	"go.uber.org/zap"
	"math/rand"
)

var letters = []rune("abcdefghijklmnopqrstuvwxyz1234567890")

type Repo interface {
	CreateShort(ctx context.Context, link models.Link) error
	GetUrlByAlias(ctx context.Context, alias string) (string, error)
	CheckAlias(ctx context.Context, alias string) error
	GetAnalytics(ctx context.Context, id string) ([]*models.Analytics, error)
	GetIDByAlias(ctx context.Context, alias string) (string, error)
	SaveAnalytic(ctx context.Context, analytic *models.AnalyticsInsert) error
	GetAnalyticsByDay(ctx context.Context, id string) ([]models.DayStat, error)
	GetAnalyticsByMonth(ctx context.Context, id string) ([]models.DayStat, error)
	GetAnalyticsByUserAgent(ctx context.Context, id string) ([]models.UserAgentStat, error)
}

type Service struct {
	repo Repo
	log  *zap.Logger
}

func NewService(repo Repo, log *zap.Logger) Service {
	return Service{
		repo: repo,
		log:  log.Named("service"),
	}
}

func (s *Service) Create(ctx context.Context, shortenReq models.ShortenRequest) (string, error) {
	var alias string
	if shortenReq.Alias != "" {
		alias = shortenReq.Alias
		if err := s.repo.CheckAlias(ctx, alias); err == nil {
			return "", models.ErrAliasExists
		}
	} else {
		// TODO: Вынести длину в конфиг
		for i := 0; i < 10; i++ {
			newAlias := generateAlias(5)
			if err := s.repo.CheckAlias(ctx, alias); err == nil {
				s.log.Warn("Alias already exists,increase the length. Retying", zap.Int("Attempt", i), zap.String("alias", alias))
			} else {
				alias = newAlias
				break
			}
		}
		if alias == "" {
			return "", models.ErrAliasGenerationFailed
		}
	}
	id := uuid.New().String()
	link := models.Link{
		ID:        id,
		URL:       shortenReq.URL,
		Alias:     alias,
		ExpiresAt: shortenReq.ExpiresAt,
	}
	if err := s.repo.CreateShort(ctx, link); err != nil {
		s.log.Error("Failed to create short url", zap.Error(err))
		return "", fmt.Errorf("failed to create short url: %w", err)
	}
	s.log.Info("Created short url", zap.String("id", id), zap.String("alias", alias))
	return alias, nil
}

func (s *Service) GetUrlID(ctx context.Context, alias string) (string, string, error) {
	url, err := s.repo.GetUrlByAlias(ctx, alias)
	if err != nil {
		if errors.Is(err, models.ErrNotFound) {
			s.log.Warn("Url not found", zap.String("alias", alias))
			return "", "", models.ErrNotFound
		}
		s.log.Error("Failed to get url from alias", zap.String("alias", alias), zap.Error(err))
		return "", "", fmt.Errorf("failed to get url from alias: %w", err)
	}
	id, err := s.repo.GetIDByAlias(ctx, alias)
	if err != nil {
		s.log.Error("Failed to get id from alias", zap.String("alias", alias), zap.Error(err))
		return "", "", fmt.Errorf("failed to get id from alias: %w", err)
	}

	return url, id, nil
}

func (s *Service) GetAnalytics(ctx context.Context, alias string, groupBy string) (any, error) {
	id, err := s.repo.GetIDByAlias(ctx, alias)
	if err != nil {
		if errors.Is(err, models.ErrNotFound) {
			s.log.Warn("alias not found", zap.String("alias", alias))
			return nil, models.ErrNotFound
		}
		s.log.Error("Failed to get id from alias", zap.String("alias", alias), zap.Error(err))
		return nil, fmt.Errorf("failed to get id from alias: %w", err)
	}
	var res any
	switch groupBy {
	case "day":
		res, err = s.repo.GetAnalyticsByDay(ctx, id)
		if err != nil {
			s.log.Error("Failed to get analytics by day", zap.String("id", id), zap.Error(err))
			return nil, fmt.Errorf("failed to get analytics by day: %w", err)
		}
	case "month":
		res, err = s.repo.GetAnalyticsByMonth(ctx, id)
		if err != nil {
			s.log.Error("Failed to get analytics by month", zap.String("id", id), zap.Error(err))
			return nil, fmt.Errorf("failed to get analytics by month: %w", err)
		}
	case "user_agent":
		res, err = s.repo.GetAnalyticsByUserAgent(ctx, id)
		if err != nil {
			s.log.Error("Failed to get analytics by user agent", zap.String("alias", alias), zap.Error(err))
			return nil, fmt.Errorf("failed to get analytics by user agent: %w", err)
		}
	default:
		res, err = s.repo.GetAnalytics(ctx, id)
		if err != nil {
			s.log.Error("Failed to get analytics", zap.String("alias", alias), zap.Error(err))
			return nil, fmt.Errorf("failed to get analytics: %w", err)
		}
	}

	return res, nil
}

func (s *Service) SaveAnalytic(ctx context.Context, analytic *models.AnalyticsInsert) error {
	if err := s.repo.SaveAnalytic(ctx, analytic); err != nil {
		s.log.Error("Failed to save analytic", zap.Error(err))
		return fmt.Errorf("failed to save analytic: %w", err)
	}
	return nil
}

func generateAlias(length int) string {
	alias := make([]rune, length)
	for i := range alias {
		alias[i] = letters[rand.Intn(len(letters))]
	}
	return string(alias)
}

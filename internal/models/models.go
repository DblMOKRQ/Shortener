package models

import (
	"errors"
	"net/url"
	"time"
)

var (
	ErrAliasExists = errors.New("alias already exists")
	// ErrAliasGenerationFailed - ошибка, если не удалось сгенерировать уникальный alias за N попыток
	ErrAliasGenerationFailed = errors.New("failed to generate a unique alias after multiple attempts")
	ErrNotFound              = errors.New("not found")
)

type ShortenRequest struct {
	URL       string    `json:"url"`
	Alias     string    `json:"alias,omitempty"`
	ExpiresAt time.Time `json:"expires_at"`
}

func (sr *ShortenRequest) Validate() error {
	if sr.URL == "" {
		return errors.New("URL is required")
	}
	_, err := url.Parse(sr.URL)
	if err != nil {
		return err
	}
	if sr.ExpiresAt.IsZero() {
		return errors.New("expires_at is required")
	}
	if sr.Alias != "" {
		if len(sr.Alias) != 5 {
			return errors.New("alias length should be 5")
		}
	}
	return nil
}

type Analytics struct {
	URL       string    `json:"url"`
	Alias     string    `json:"alias"`
	VisitedAt time.Time `json:"visited_at"`
	UserAgent string    `json:"user_agent"`
	IPAddress string    `json:"ip_address"`
}

type AnalyticsInsert struct {
	ID        string    `json:"id"`
	VisitedAt time.Time `json:"visited_at"`
	UserAgent string    `json:"user_agent"`
	IPAddress string    `json:"ip_address"`
}

type Link struct {
	ID        string    `json:"id"`
	URL       string    `json:"url"`
	Alias     string    `json:"alias"`
	ExpiresAt time.Time `json:"expires_at"`
}

// DayStat хранит статистику кликов за один день или месяц.
type DayStat struct {
	Date   string `json:"date"` // Дата в формате YYYY-MM-DD
	Clicks int    `json:"clicks"`
}

// UserAgentStat хранит статистику по одному User-Agent.
type UserAgentStat struct {
	UserAgent string `json:"user_agent"`
	Clicks    int    `json:"clicks"`
}

package handlers

import (
	"Shortener/internal/models"
	"Shortener/internal/service"
	"encoding/json"
	"errors"
	"github.com/gin-gonic/gin"
	"github.com/wb-go/wbf/ginext"
	"go.uber.org/zap"
	"net/http"
	"time"
)

type HandlerShortener struct {
	serviceShortener service.Service
}

func NewHandlerShortener(serviceShortener service.Service) *HandlerShortener {
	return &HandlerShortener{serviceShortener}
}

func (h *HandlerShortener) CreateShort(c *ginext.Context) {
	log := c.MustGet("logger").(*zap.Logger)
	log.Debug("Creating short url started")
	shortenReq := models.ShortenRequest{}
	if err := json.NewDecoder(c.Request.Body).Decode(&shortenReq); err != nil {
		log.Error("Failed to parse request body", zap.Error(err))
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid request body"})
		return
	}

	if err := shortenReq.Validate(); err != nil {
		log.Error("Failed to validate request", zap.Error(err))
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	alias, err := h.serviceShortener.Create(c.Request.Context(), shortenReq)
	if err != nil {
		if errors.Is(err, models.ErrAliasExists) {
			log.Warn("Alias already exists", zap.String("alias", alias))
			c.JSON(http.StatusConflict, gin.H{"error": err.Error()})
			return
		}
		log.Error("Failed to create short url", zap.Error(err))
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to create short url"})
		return
	}
	log.Debug("Created short url finished")
	c.JSON(http.StatusOK, gin.H{"alias": alias})
}

func (h *HandlerShortener) Redirect(c *ginext.Context) {
	log := c.MustGet("logger").(*zap.Logger)
	alias := c.Param("alias")
	log.Debug("Redirecting short url started", zap.String("alias", alias))
	// TODO: Вынести длину алиаса в конфиг
	if len(alias) < 5 || len(alias) > 5 {
		log.Warn("Failed to redirect short url: invalid alias")
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid alias"})
		return
	}

	url, id, err := h.serviceShortener.GetUrlID(c.Request.Context(), alias)
	if err != nil {
		if errors.Is(err, models.ErrNotFound) {
			log.Warn("Alias not found", zap.Error(err))
			c.JSON(http.StatusNotFound, gin.H{"error": "Alias not found"})
			return
		}
		log.Error("Failed to redirect short url", zap.Error(err))
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to redirect short url"})
	}
	log.Debug("Starting collecting analytics")
	analytic := models.AnalyticsInsert{
		ID:        id,
		VisitedAt: time.Now(),
		UserAgent: c.Request.UserAgent(),
		IPAddress: c.Request.RemoteAddr,
	}

	if err := h.serviceShortener.SaveAnalytic(c.Request.Context(), &analytic); err != nil {
		log.Warn("Failed to save analytic", zap.Error(err))
	}
	log.Debug("Finished collecting analytics")

	log.Debug("Redirecting short url finished", zap.String("alias", alias), zap.String("url", url))
	c.Redirect(http.StatusMovedPermanently, url)
}

func (h *HandlerShortener) GetAnalytics(c *ginext.Context) {
	log := c.MustGet("logger").(*zap.Logger)
	alias := c.Param("alias")
	if len(alias) != 5 {
		log.Warn("Failed to get analytics url: invalid alias")
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid alias"})
		return
	}
	groupBy := c.Query("group_by")
	log.Debug("Getting analytics started", zap.String("alias", alias), zap.String("group_by", groupBy))
	analytics, err := h.serviceShortener.GetAnalytics(c.Request.Context(), alias, groupBy)
	if err != nil {
		if errors.Is(err, models.ErrNotFound) {
			log.Warn("Alias not found", zap.Error(err))
			c.JSON(http.StatusNotFound, gin.H{"error": "Alias not found"})
			return
		}
		log.Error("Failed to get analytics url", zap.Error(err))
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to get analytics url"})
		return
	}
	log.Debug("Getting analytics finished")
	c.JSON(http.StatusOK, gin.H{"analytics": analytics})
}

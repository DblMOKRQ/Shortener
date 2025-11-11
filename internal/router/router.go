package router

import (
	"Shortener/internal/router/handlers"
	"Shortener/internal/router/middleware"
	"github.com/wb-go/wbf/ginext"
	"go.uber.org/zap"
)

type Router struct {
	rout    *ginext.Engine
	handler *handlers.HandlerShortener
	log     *zap.Logger
}

func NewRouter(mode string, handler *handlers.HandlerShortener, log *zap.Logger) *Router {
	router := Router{
		rout:    ginext.New(mode),
		handler: handler,
		log:     log.Named("router"),
	}
	router.setupRouter()
	return &router
}

func (r *Router) setupRouter() {
	r.rout.Use(middleware.LoggingMiddleware(r.log))
	r.rout.POST("/shorten", r.handler.CreateShort)
	r.rout.GET("/s/:alias", r.handler.Redirect)
	r.rout.GET("/analytics/:alias", r.handler.GetAnalytics)
	r.rout.GET("/", func(c *ginext.Context) {
		c.File("./static/index.html")
	})
}

func (r *Router) GetEngine() *ginext.Engine {
	return r.rout
}

func (r *Router) Start(addr string) error {
	return r.rout.Run(addr)
}

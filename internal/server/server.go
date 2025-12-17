package server

import (
	"context"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"

	"hermes/internal/config"
	"hermes/internal/http/handlers"
	"hermes/internal/services"
)

type Dependencies struct {
	Config   *config.Manager
	Board    *services.BoardReaderWriter
	Analyzer *services.MessageAnalyzer
	Azure    *services.AzureSynchronizer
	Tcp      *services.TcpSynchronizer
	Rest     *services.RestSynchronizer
	Logs     *services.LogStore
}

type Server struct {
	engine *gin.Engine
}

func New(deps Dependencies) *Server {
	gin.SetMode(gin.ReleaseMode)
	r := gin.Default()

	// Serve static UI under /ui
	r.Static("/ui", "web")
	r.GET("/", func(c *gin.Context) {
		c.Redirect(http.StatusMovedPermanently, "/ui/")
	})

	api := r.Group("/api")
	handlers.RegisterConfigRoutes(api.Group("/config"), deps.Config, deps.Board)
	handlers.RegisterLogRoutes(api.Group("/log"), deps.Logs, deps.Config)
	handlers.RegisterNetworkRoutes(api.Group("/network"))
	handlers.RegisterStatisticRoutes(api.Group("/statistic"), deps.Board, deps.Analyzer, deps.Azure, deps.Tcp)
	handlers.RegisterTestRoutes(api.Group("/test"), deps.Board)

	return &Server{engine: r}
}

func (s *Server) Run(ctx context.Context, addr string) error {
	srv := &http.Server{
		Addr:    addr,
		Handler: s.engine,
	}

	go func() {
		<-ctx.Done()
		shutdownCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		_ = srv.Shutdown(shutdownCtx)
	}()

	return srv.ListenAndServe()
}

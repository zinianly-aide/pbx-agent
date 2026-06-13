package flinksrv

import (
	"context"
	"net/http"

	"github.com/gin-gonic/gin"
)

// Server is the analytics HTTP server.
type Server struct {
	Aggregator *Aggregator
	Addr       string
	engine     *gin.Engine
	srv        *http.Server
}

// NewServer creates a new analytics server.
func NewServer(addr string, agg *Aggregator) *Server {
	gin.SetMode(gin.ReleaseMode)
	r := gin.Default()
	s := &Server{
		Aggregator: agg,
		Addr:       addr,
		engine:     r,
	}

	api := r.Group("/api/v1")
	registerQueryRoutes(api, agg)
	registerIngestRoutes(api, agg)

	return s
}

// Run starts the HTTP server.
func (s *Server) Run(ctx context.Context) error {
	s.srv = &http.Server{
		Addr:    s.Addr,
		Handler: s.engine,
	}
	go func() {
		<-ctx.Done()
		s.srv.Close()
	}()
	if err := s.srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
		return err
	}
	return nil
}

// Handler returns the HTTP handler for testing.
func (s *Server) Handler() http.Handler {
	return s.engine
}

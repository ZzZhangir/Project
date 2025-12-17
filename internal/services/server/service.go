package server

import (
	"context"
	"log"
	"net/http"
	"time"

	"github.com/gorilla/mux"
)

type service struct {
	configs Configs
	router  *mux.Router
	server  *http.Server
}

func NewService(configs Configs, router *mux.Router) Service {
	return &service{
		configs: configs,
		router:  router,
	}
}

func (s *service) Exec() error {
	s.server = &http.Server{
		Addr:         s.configs.Addr,
		Handler:      s.router,
		ReadTimeout:  time.Duration(s.configs.ReadTimeoutSeconds) * time.Second,
		WriteTimeout: time.Duration(s.configs.WriteTimeoutSeconds) * time.Second,
		IdleTimeout:  time.Duration(s.configs.IdleTimeoutSeconds) * time.Second,
	}

	log.Printf("listening on %s", s.server.Addr)
	err := s.server.ListenAndServe()
	if err != nil && err != http.ErrServerClosed {
		return err
	}
	return nil
}

func (s *service) Stop() error {
	if s.server == nil {
		return nil
	}
	return s.server.Shutdown(context.Background())
}

func (s *service) GetHandler() *http.ServeMux {
	return nil
}

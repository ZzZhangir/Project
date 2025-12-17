package services

import (
	"fmt"

	"github.com/zzzhangir/project/internal/services/repository"
	"github.com/zzzhangir/project/internal/services/server"
)

var (
	cfg Configs
	srv server.Service
	rp  repository.Service
)

func Init(configs Configs) error {
	cfg = configs

	repoService, err := repository.NewService(cfg.Repository)
	if err != nil {
		return fmt.Errorf("failed to create repository service: %w", err)
	}

	rp = repoService
	return nil
}

func Server() server.Service {
	return srv
}

func SetServer(server server.Service) {
	srv = server
}

func Repository() repository.Service {
	return rp
}

func Stop() []error {
	errSlice := make([]error, 0)
	return errSlice
}

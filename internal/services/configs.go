package services

import (
	"github.com/zzzhangir/project/internal/services/repository"
	"github.com/zzzhangir/project/internal/services/server"
)

type Configs struct {
	Server     server.Configs     `json:"server"`
	Repository repository.Configs `json:"repository"`
}



package server

import "net/http"

type Service interface {
	Exec() error
	GetHandler() *http.ServeMux
	Stop() error
}

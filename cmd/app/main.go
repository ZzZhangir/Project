// main.go
package main

import (
	"fmt"
	"log"
	"os"
	"os/signal"
	"syscall"

	"github.com/zzzhangir/project/delivery"
	"github.com/zzzhangir/project/internal/services"
	"github.com/zzzhangir/project/internal/services/repository"
	"github.com/zzzhangir/project/internal/services/server"
)

func main() {
	err := Init()
	if err != nil {
		log.Fatalf("app init err:%v", err)
	}

	err = Exec()
	if err != nil {
		log.Fatalf("app exec err:%v", err)
	}
}

func Init() error {
	configs := services.Configs{
		Server: server.Configs{
			Addr:                ":8082",
			ReadTimeoutSeconds:  5,
			WriteTimeoutSeconds: 10,
			IdleTimeoutSeconds:  60,
		},
		Repository: repository.Configs{
			Host:     "localhost",
			Port:     "5432",
			Login:    "postgres",
			Password: "1234",
			DbName:   "postgres",
		},
	}

	err := services.Init(configs)
	if err != nil {
		return fmt.Errorf("failed to init services: %v", err)
	}

	router := delivery.InitEndpoints()

	srv := server.NewService(configs.Server, router)
	services.SetServer(srv)

	return nil
}

func Exec() error {
	server := services.Server()

	go func() {
		err := server.Exec()
		if err != nil {
			log.Fatalf("server closed: %v", err)
		}
	}()

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	log.Print("shutting down")
	if err := server.Stop(); err != nil {
		log.Fatalf("shutdown: %v", err)
	}
	log.Print("server stopped gracefully")
	return nil
}

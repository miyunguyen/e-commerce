package main

import (
	"log"
	"net/http"
	"time"

	"github.com/miyunguyen/e-commerce/internal/user"
)

func main() {

	userRepo := user.NewMemoryRepository()
	userSvc := user.NewService(userRepo)
	userHandler := user.NewHandler(userSvc)

	mux := http.NewServeMux()

	userHandler.Register(mux)

	svr := &http.Server{
		Addr:              ":8080",
		Handler:           mux,
		ReadHeaderTimeout: 5 * time.Second,
	}
	log.Println("Server is running")

	if err := svr.ListenAndServe(); err != nil {
		log.Fatalln("Failed to start server: ", err)
	}
}

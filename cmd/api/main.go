package main

import (
	"context"
	"log"
	"net/http"
	"time"

	"github.com/miyunguyen/e-commerce/internal/order"
	"github.com/miyunguyen/e-commerce/internal/product"
	"github.com/miyunguyen/e-commerce/internal/user"
)

func main() {
	ctx := context.Background()

	userRepo := user.NewMemoryRepository()
	userSvc := user.NewService(userRepo)
	userHandler := user.NewHandler(userSvc)

	productRepo := product.NewMemoryRepository()
	productSvc := product.NewService(productRepo)
	productHandler := product.NewHandler(productSvc)

	orderRepo := order.NewMemoryRepository()
	orderSvc := order.NewService(orderRepo, productRepo, userRepo)
	orderHandler := order.NewHandler(orderSvc)

	mux := http.NewServeMux()

	userHandler.Register(mux)
	orderHandler.Register(mux)
	productHandler.Register(mux)

	if err := product.Seed(ctx, productRepo); err != nil {
		log.Fatalln("Failed to seed product: ", err)
	}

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

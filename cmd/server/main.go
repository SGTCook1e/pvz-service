package main

import (
	"PVZService/internal/handlers"
	"PVZService/internal/middleware"
	"PVZService/internal/store"
	"context"
	"fmt"
	"log"
	"net/http"
	"os"

	"github.com/joho/godotenv"
)

func main() {
	godotenv.Load()
	ctx := context.Background()
	dbURL := os.Getenv("DATABASE_URL")
	if dbURL == "" {
		log.Fatal("DATABASE_URL is not set")
	}
	st, err := store.New(ctx, dbURL)
	if err != nil {
		log.Fatalf("init store :%v", err)
	}
	h := handlers.New(st)

	mux := http.NewServeMux()
	mux.HandleFunc("POST /dummyLogin", handlers.DummyLogin)
	mux.Handle("POST /pvz", middleware.Auth(middleware.RequireRole("moderator")(http.HandlerFunc(h.CreatePVZ))))
	mux.Handle("GET /pvz", middleware.Auth(middleware.RequireRole("employee", "moderator")(http.HandlerFunc(h.ListPVZ))))
	mux.Handle("POST /receptions", middleware.Auth(middleware.RequireRole("employee")(http.HandlerFunc(h.CreateReception))))
	mux.Handle("POST /products", middleware.Auth(middleware.RequireRole("employee")(http.HandlerFunc(h.AddProduct))))
	mux.Handle("POST /pvz/{pvzId}/delete_last_product", middleware.Auth(middleware.RequireRole("employee")(http.HandlerFunc(h.DeleteLastProduct))))
	mux.Handle("POST /pvz/{pvzId}/close_last_reception", middleware.Auth(middleware.RequireRole("employee")(http.HandlerFunc(h.CloseLastReception))))

	ping := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte("pong"))
	})
	mux.Handle("GET /ping", middleware.Auth(middleware.RequireRole("moderator")(ping)))

	fmt.Println("Сервер запущен на :8080")

	err = http.ListenAndServe(":8080", mux)
	if err != nil {
		log.Fatalf("listen and serve error: %v", err)
	}
}

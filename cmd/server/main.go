package main

import (
	
	"log"
	nethttp "net/http"

	"github.com/gorilla/mux"
	deliveryhttp "ron/internal/delivery/http"
	"ron/internal/infrastructure/db"
	repoimpl "ron/internal/infrastructure/repository"
	"ron/internal/usecase"
	httpSwagger "github.com/swaggo/http-swagger"
	_ "ron/docs"
)

func main() {
	dsn := "postgres://postgres:password@localhost:5432/ron?sslmode=disable"

	database := db.NewPostgresDB(dsn)

	userRepo := repoimpl.NewUserRepository(database)
	userUC := usecase.NewUserUsecase(userRepo)

	r := mux.NewRouter()
	deliveryhttp.NewUserHandler(r, userUC)
	r.PathPrefix("/swagger/").Handler(httpSwagger.WrapHandler)

	log.Println("Server running on :8080")
	log.Fatal(nethttp.ListenAndServe(":8080", r))
}

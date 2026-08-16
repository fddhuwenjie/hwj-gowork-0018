package main

import (
	"log"
	"net/http"

	"bridge-inspection-service/internal/api"
	"bridge-inspection-service/internal/service"
	"bridge-inspection-service/internal/store"
)

func main() {
	memStore := store.NewMemoryStore()
	svc := service.NewService(memStore)
	router := api.NewRouter(svc)

	log.Println("服务启动，监听 :8080")
	if err := http.ListenAndServe(":8080", router); err != nil {
		log.Fatal(err)
	}
}

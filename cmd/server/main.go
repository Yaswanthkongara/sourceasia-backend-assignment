package main

import (
    "log"
    "net/http"

    "github.com/go-chi/chi/v5"

    "sourceasia-backend-assignment/internal/handlers"
    "sourceasia-backend-assignment/internal/service"
    "sourceasia-backend-assignment/internal/store"
)

func main() {
    router := chi.NewRouter()

    rateStore := store.NewRateLimitStore()
    rateService := service.NewRateLimitService(rateStore)
    rateHandler := handlers.NewRateLimitHandler(rateService)

    productStore := store.NewProductStore()
    productService := service.NewProductService(productStore)
    productHandler := handlers.NewProductHandler(productService)

    router.Post("/request", rateHandler.HandleRequest)
    router.Get("/stats", rateHandler.GetStats)

    router.Post("/products", productHandler.CreateProduct)
    router.Get("/products", productHandler.ListProducts)
    router.Get("/products/{id}", productHandler.GetProduct)
    router.Post("/products/{id}/media", productHandler.AddMedia)

    log.Println("server running on :8080")

    err := http.ListenAndServe(":8080", router)
    if err != nil {
        log.Fatal(err)
    }
}

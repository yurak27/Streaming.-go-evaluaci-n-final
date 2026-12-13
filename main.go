package main

import (
	"fmt"
	"log"
	"net/http"
	"time"

	"streaming.evaluacion/api"
	"streaming.evaluacion/catalog"
	"streaming.evaluacion/domain"
	"streaming.evaluacion/streaming"
)

func main() {
	repo := catalog.NuevoRepositorioCatalogo()
	motor := streaming.NuevoMotorStreaming(64)
	defer motor.Cerrar()

	// Semilla inicial de catálogo para probar rápidamente los endpoints.
	p1, err := domain.NuevaPelicula(repo.GenerarID(), "Interestelar", "Christopher Nolan", 169, []string{"Ciencia Ficción", "Drama"})
	if err != nil {
		log.Fatalf("error creando película inicial: %v", err)
	}
	s1, err := domain.NuevaSerie(repo.GenerarID(), "Dark", 55, 3, 26, []string{"Misterio", "Ciencia Ficción"})
	if err != nil {
		log.Fatalf("error creando serie inicial: %v", err)
	}

	_ = repo.RegistrarMedia(p1)
	_ = repo.RegistrarMedia(s1)

	totalSeed := domain.ResumenCatalogo([]domain.Reproducible{p1, s1})
	fmt.Printf("Catálogo inicial cargado con %d títulos.\n", totalSeed)

	srvAPI := api.NuevoServidorAPI(repo, motor)

	server := &http.Server{
		Addr:         ":8080",
		Handler:      srvAPI.Handler(),
		ReadTimeout:  10 * time.Second,
		WriteTimeout: 10 * time.Second,
	}

	fmt.Println("Servidor de Streaming OOP escuchando en http://localhost:8080")
	if err := server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
		log.Fatalf("fallo en servidor HTTP: %v", err)
	}
}

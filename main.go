package main

import (
	"log"
	"net/http"
	"time"

	"projet-datadex/controllers"
	"projet-datadex/helpers"
	"projet-datadex/routes"
	"projet-datadex/services"
)

func main() {
	templates, err := helpers.ChargerTemplates("templates/*.html")
	if err != nil {
		log.Fatalf("chargement des templates : %v", err)
	}

	serviceLancements := services.NewLancementService()
	controleurLancements := controllers.NewLancementController(serviceLancements, templates)

	serveur := &http.Server{
		Addr:              ":8080",
		Handler:           routes.New(controleurLancements),
		ReadHeaderTimeout: 5 * time.Second,
	}

	log.Println("Datadex est disponible sur http://localhost:8080")
	if err := serveur.ListenAndServe(); err != nil && err != http.ErrServerClosed {
		log.Fatalf("arrêt du serveur : %v", err)
	}
}

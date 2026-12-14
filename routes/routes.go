// Package routes associe chaque URL du site à son contrôleur.
package routes

import (
	"net/http"

	"projet-datadex/controllers"
)

// New construit toutes les routes HTTP de Datadex.
func New(controleur *controllers.LancementController) http.Handler {
	routeur := http.NewServeMux()

	routeur.Handle("/assets/", http.StripPrefix("/assets/", http.FileServer(http.Dir("assets"))))
	routeur.HandleFunc("/api/lancements/recherche", controleur.RechercherLancements)
	routeur.HandleFunc("/", controleur.Accueil)

	return routeur
}

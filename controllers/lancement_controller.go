// Package controllers reçoit les requêtes HTTP et choisit la réponse à renvoyer.
package controllers

import (
	"errors"
	"html/template"
	"log"
	"net/http"

	"projet-datadex/helpers"
	"projet-datadex/models"
	"projet-datadex/services"
)

const limiteRecherche = 6

// ServiceLancements décrit uniquement ce dont le contrôleur a besoin.
type ServiceLancements interface {
	Rechercher(terme string, limite int) (models.ResultatsLancements, error)
}

// LancementController relie les pages du site au service des lancements.
type LancementController struct {
	service   ServiceLancements
	templates *template.Template
}

// NewLancementController construit le contrôleur avec ses dépendances.
func NewLancementController(
	service ServiceLancements,
	templates *template.Template,
) *LancementController {
	return &LancementController{service: service, templates: templates}
}

// Accueil renvoie la page d'accueil ou une page d'erreur.
func (controleur *LancementController) Accueil(ecrivain http.ResponseWriter, requete *http.Request) {
	if requete.URL.Path != "/" {
		controleur.afficherErreur(ecrivain, http.StatusNotFound, "Page introuvable", "Cette page n'existe pas.")
		return
	}
	if requete.Method != http.MethodGet {
		controleur.afficherErreur(ecrivain, http.StatusMethodNotAllowed, "Méthode refusée", "Cette action n'est pas autorisée.")
		return
	}

	if err := helpers.RendreHTML(ecrivain, http.StatusOK, controleur.templates, "accueil.html", nil); err != nil {
		log.Printf("rendu de l'accueil : %v", err)
		http.Error(ecrivain, "Impossible d'afficher la page", http.StatusInternalServerError)
	}
}

// RechercherLancements reçoit la saisie du navigateur et renvoie les résultats en JSON.
func (controleur *LancementController) RechercherLancements(ecrivain http.ResponseWriter, requete *http.Request) {
	if requete.Method != http.MethodGet {
		ecrivain.Header().Set("Allow", http.MethodGet)
		helpers.RepondreErreurJSON(ecrivain, http.StatusMethodNotAllowed, "Méthode non autorisée")
		return
	}

	resultats, err := controleur.service.Rechercher(requete.URL.Query().Get("q"), limiteRecherche)
	if err != nil {
		controleur.repondreErreurService(ecrivain, err)
		return
	}

	if err := helpers.RepondreJSON(ecrivain, http.StatusOK, resultats); err != nil {
		log.Printf("encodage des résultats : %v", err)
		http.Error(ecrivain, "Impossible d'envoyer les résultats", http.StatusInternalServerError)
	}
}

func (controleur *LancementController) afficherErreur(
	ecrivain http.ResponseWriter,
	statut int,
	titre string,
	message string,
) {
	donnees := struct {
		Code    int
		Titre   string
		Message string
	}{statut, titre, message}

	if err := helpers.RendreHTML(ecrivain, statut, controleur.templates, "erreur.html", donnees); err != nil {
		log.Printf("rendu de l'erreur : %v", err)
		http.Error(ecrivain, message, statut)
	}
}

func (controleur *LancementController) repondreErreurService(ecrivain http.ResponseWriter, err error) {
	switch {
	case errors.Is(err, services.ErrBadRequest):
		helpers.RepondreErreurJSON(ecrivain, http.StatusBadRequest, "Saisis au moins deux caractères")
	case errors.Is(err, services.ErrTimeout):
		helpers.RepondreErreurJSON(ecrivain, http.StatusGatewayTimeout, "L'API met trop de temps à répondre")
	case errors.Is(err, services.ErrUnavailable):
		helpers.RepondreErreurJSON(ecrivain, http.StatusServiceUnavailable, "La recherche est momentanément indisponible")
	default:
		log.Printf("recherche de lancements : %v", err)
		helpers.RepondreErreurJSON(ecrivain, http.StatusInternalServerError, "Une erreur interne est survenue")
	}
}

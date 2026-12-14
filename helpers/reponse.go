// Package helpers regroupe les fonctions réutilisables par plusieurs contrôleurs.
package helpers

import (
	"bytes"
	"encoding/json"
	"html/template"
	"net/http"
)

// ChargerTemplates charge toutes les pages HTML au démarrage du serveur.
func ChargerTemplates(motif string) (*template.Template, error) {
	return template.ParseGlob(motif)
}

// RendreHTML exécute un template avant d'envoyer la réponse au navigateur.
func RendreHTML(
	ecrivain http.ResponseWriter,
	statut int,
	templates *template.Template,
	nom string,
	donnees any,
) error {
	var contenu bytes.Buffer
	if err := templates.ExecuteTemplate(&contenu, nom, donnees); err != nil {
		return err
	}

	ecrivain.Header().Set("Content-Type", "text/html; charset=utf-8")
	ecrivain.WriteHeader(statut)
	_, err := contenu.WriteTo(ecrivain)
	return err
}

// RepondreJSON encode une réponse JSON de façon identique dans tous les contrôleurs.
func RepondreJSON(ecrivain http.ResponseWriter, statut int, donnees any) error {
	var contenu bytes.Buffer
	encodeur := json.NewEncoder(&contenu)
	encodeur.SetEscapeHTML(true)
	if err := encodeur.Encode(donnees); err != nil {
		return err
	}

	ecrivain.Header().Set("Content-Type", "application/json; charset=utf-8")
	ecrivain.WriteHeader(statut)
	_, err := contenu.WriteTo(ecrivain)
	return err
}

// RepondreErreurJSON renvoie un message d'erreur stable au JavaScript du site.
func RepondreErreurJSON(ecrivain http.ResponseWriter, statut int, message string) {
	if err := RepondreJSON(ecrivain, statut, map[string]string{"error": message}); err != nil {
		http.Error(ecrivain, http.StatusText(http.StatusInternalServerError), http.StatusInternalServerError)
	}
}

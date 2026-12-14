package models

import "time"

// DonneesLancements représente le contenu complet du fichier JSON.
type DonneesLancements struct {
	Lancements []Lancement `json:"lancements"`
}

// ResultatsLancements représente une liste paginée renvoyée au navigateur.
type ResultatsLancements struct {
	Nombre     int         `json:"count"`
	Lancements []Lancement `json:"results"`
}

// Lancement contient les informations principales affichées sur le site.
type Lancement struct {
	ID               string    `json:"id"`
	Nom              string    `json:"nom"`
	DatePrevueUTC    time.Time `json:"datePrevueUtc"`
	PrecisionHoraire string    `json:"precisionHoraire"`
	Statut           Statut    `json:"statut"`
	Fusee            string    `json:"fusee"`
	Operateur        string    `json:"operateur"`
	Lieu             Lieu      `json:"lieu"`
	Mission          Mission   `json:"mission"`
	Image            Image     `json:"image"`
	URLDirect        *string   `json:"urlDirect"`
	URLAPI           string    `json:"urlApi"`
}

// Statut indique si le lancement est prévu, confirmé, terminé ou annulé.
type Statut struct {
	ID  int    `json:"id"`
	Nom string `json:"nom"`
}

// Lieu contient la base spatiale et le pas de tir.
type Lieu struct {
	Base     string `json:"base"`
	PasDeTir string `json:"pasDeTir"`
}

// Mission contient les informations détaillées sur la mission.
type Mission struct {
	Nom      string `json:"nom"`
	Type     string `json:"type"`
	Objectif string `json:"objectif"`
	Orbite   string `json:"orbite"`
}

// Image contient l'illustration du lancement et ses crédits.
type Image struct {
	URL     string `json:"url"`
	Credit  string `json:"credit"`
	Licence string `json:"licence"`
}

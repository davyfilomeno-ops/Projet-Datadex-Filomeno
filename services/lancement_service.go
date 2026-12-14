// Package services contient les règles propres au site et les appels aux API externes.
package services

import (
	"encoding/json"
	"errors"
	"fmt"
	"net"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"

	"projet-datadex/models"
)

const (
	baseURL         = "https://ll.thespacedevs.com/2.3.0"
	userAgent       = "projet-datadex"
	limiteParDefaut = 10
	limiteMaximum   = 100
)

var (
	ErrTimeout     = errors.New("le délai de réponse de l'API est dépassé")
	ErrUnavailable = errors.New("l'API des lancements est indisponible")
	ErrNotFound    = errors.New("lancement introuvable")
	ErrBadRequest  = errors.New("requête invalide")
)

// LancementService applique les règles métier puis dialogue avec Launch Library 2.
type LancementService struct {
	client *http.Client
}

// NewLancementService construit le service utilisé par les contrôleurs.
func NewLancementService() *LancementService {
	return &LancementService{
		client: &http.Client{Timeout: 10 * time.Second},
	}
}

type reponseLancements struct {
	Count   int            `json:"count"`
	Results []lancementAPI `json:"results"`
}

// lancementAPI contient uniquement les champs externes utiles au site.
// Cette structure reste privée : le navigateur reçoit toujours les modèles du projet.
type lancementAPI struct {
	ID           string    `json:"id"`
	URL          string    `json:"url"`
	Nom          string    `json:"name"`
	DatePrevue   time.Time `json:"net"`
	VideoURL     *string   `json:"video_url"`
	PrecisionNET *struct {
		Nom string `json:"name"`
	} `json:"net_precision"`
	Statut struct {
		ID  int    `json:"id"`
		Nom string `json:"name"`
	} `json:"status"`
	Operateur struct {
		Nom string `json:"name"`
	} `json:"launch_service_provider"`
	Fusee struct {
		Configuration struct {
			NomComplet string `json:"full_name"`
			Nom        string `json:"name"`
		} `json:"configuration"`
	} `json:"rocket"`
	Mission *struct {
		Nom      string `json:"name"`
		Type     string `json:"type"`
		Objectif string `json:"description"`
		Orbite   *struct {
			Nom string `json:"name"`
		} `json:"orbit"`
		Videos []videoAPI `json:"vid_urls"`
	} `json:"mission"`
	Lieu *struct {
		PasDeTir string `json:"name"`
		Base     *struct {
			Nom string `json:"name"`
		} `json:"location"`
	} `json:"pad"`
	Image *struct {
		URL     string  `json:"image_url"`
		Credit  *string `json:"credit"`
		Licence *struct {
			Nom string `json:"name"`
		} `json:"license"`
	} `json:"image"`
	Videos []videoAPI `json:"vid_urls"`
}

type videoAPI struct {
	URL string `json:"url"`
}

// Prochains récupère les prochains lancements classés par date.
func (service *LancementService) Prochains(limite int) ([]models.Lancement, error) {
	limite = normaliserLimite(limite)
	parametres := parametresCommuns(limite)
	parametres.Set("ordering", "net")

	var reponse reponseLancements
	if err := service.get("/launches/upcoming/?"+parametres.Encode(), &reponse); err != nil {
		return nil, err
	}

	return convertirLancements(reponse.Results), nil
}

// Rechercher cherche une fusée, une mission, un opérateur ou un lieu.
func (service *LancementService) Rechercher(terme string, limite int) (models.ResultatsLancements, error) {
	terme = strings.TrimSpace(terme)
	if len([]rune(terme)) < 2 {
		return models.ResultatsLancements{}, fmt.Errorf("%w : deux caractères minimum", ErrBadRequest)
	}

	limite = normaliserLimite(limite)
	parametres := parametresCommuns(limite)
	parametres.Set("ordering", "-net")
	parametres.Set("search", terme)

	var reponse reponseLancements
	if err := service.get("/launches/?"+parametres.Encode(), &reponse); err != nil {
		return models.ResultatsLancements{}, err
	}

	return models.ResultatsLancements{
		Nombre:     reponse.Count,
		Lancements: convertirLancements(reponse.Results),
	}, nil
}

// Detail récupère le détail d'un lancement à partir de son UUID.
func (service *LancementService) Detail(id string) (models.Lancement, error) {
	id = strings.TrimSpace(id)
	if id == "" {
		return models.Lancement{}, ErrBadRequest
	}

	var resultat lancementAPI
	endpoint := "/launches/" + url.PathEscape(id) + "/?format=json&mode=normal"
	if err := service.get(endpoint, &resultat); err != nil {
		return models.Lancement{}, err
	}

	return convertirLancement(resultat), nil
}

func (service *LancementService) get(endpoint string, destination any) error {
	requete, err := http.NewRequest(http.MethodGet, baseURL+endpoint, nil)
	if err != nil {
		return fmt.Errorf("création de la requête : %w", err)
	}

	requete.Header.Set("Accept", "application/json")
	requete.Header.Set("User-Agent", userAgent)

	reponse, err := service.client.Do(requete)
	if err != nil {
		var erreurReseau net.Error
		if errors.As(err, &erreurReseau) && erreurReseau.Timeout() {
			return ErrTimeout
		}
		return fmt.Errorf("%w : %v", ErrUnavailable, err)
	}
	defer reponse.Body.Close()

	switch {
	case reponse.StatusCode == http.StatusOK:
	case reponse.StatusCode == http.StatusNotFound:
		return ErrNotFound
	case reponse.StatusCode == http.StatusBadRequest:
		return ErrBadRequest
	case reponse.StatusCode == http.StatusTooManyRequests:
		return fmt.Errorf("%w : trop de requêtes", ErrUnavailable)
	case reponse.StatusCode >= http.StatusInternalServerError:
		return fmt.Errorf("%w : %s", ErrUnavailable, reponse.Status)
	default:
		return fmt.Errorf("réponse inattendue de l'API : %s", reponse.Status)
	}

	if err := json.NewDecoder(reponse.Body).Decode(destination); err != nil {
		return fmt.Errorf("décodage de la réponse : %w", err)
	}

	return nil
}

func normaliserLimite(limite int) int {
	if limite < 1 || limite > limiteMaximum {
		return limiteParDefaut
	}
	return limite
}

func parametresCommuns(limite int) url.Values {
	parametres := url.Values{}
	parametres.Set("format", "json")
	parametres.Set("limit", strconv.Itoa(limite))
	parametres.Set("mode", "normal")
	return parametres
}

func convertirLancements(resultats []lancementAPI) []models.Lancement {
	lancements := make([]models.Lancement, 0, len(resultats))
	for _, resultat := range resultats {
		lancements = append(lancements, convertirLancement(resultat))
	}
	return lancements
}

func convertirLancement(source lancementAPI) models.Lancement {
	lancement := models.Lancement{
		ID:            source.ID,
		Nom:           source.Nom,
		DatePrevueUTC: source.DatePrevue,
		Statut: models.Statut{
			ID:  source.Statut.ID,
			Nom: source.Statut.Nom,
		},
		Fusee:     source.Fusee.Configuration.NomComplet,
		Operateur: source.Operateur.Nom,
		URLAPI:    source.URL,
		URLDirect: source.VideoURL,
	}

	if lancement.Fusee == "" {
		lancement.Fusee = source.Fusee.Configuration.Nom
	}
	if source.PrecisionNET != nil {
		lancement.PrecisionHoraire = source.PrecisionNET.Nom
	}
	if source.Lieu != nil {
		lancement.Lieu.PasDeTir = source.Lieu.PasDeTir
		if source.Lieu.Base != nil {
			lancement.Lieu.Base = source.Lieu.Base.Nom
		}
	}
	if source.Mission != nil {
		lancement.Mission.Nom = source.Mission.Nom
		lancement.Mission.Type = source.Mission.Type
		lancement.Mission.Objectif = source.Mission.Objectif
		if source.Mission.Orbite != nil {
			lancement.Mission.Orbite = source.Mission.Orbite.Nom
		}
	}
	if source.Image != nil {
		lancement.Image.URL = source.Image.URL
		if source.Image.Credit != nil {
			lancement.Image.Credit = *source.Image.Credit
		}
		if source.Image.Licence != nil {
			lancement.Image.Licence = source.Image.Licence.Nom
		}
	}
	if lancement.URLDirect == nil {
		lancement.URLDirect = premiereVideo(source.Videos)
	}
	if lancement.URLDirect == nil && source.Mission != nil {
		lancement.URLDirect = premiereVideo(source.Mission.Videos)
	}

	return lancement
}

func premiereVideo(videos []videoAPI) *string {
	for _, video := range videos {
		if video.URL != "" {
			urlVideo := video.URL
			return &urlVideo
		}
	}
	return nil
}

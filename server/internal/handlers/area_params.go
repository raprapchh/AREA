package handlers

import (
    "encoding/json"
    "fmt"
    "net/http"
    "strings"

    "area-server/internal/database"
    "area-server/internal/models"
    "area-server/pkg/auth"

    "github.com/gin-gonic/gin"
)

type AreaParamsHandler struct {
	jwtManager *auth.JWTManager
}

func NewAreaParamsHandler(jwtManager *auth.JWTManager) *AreaParamsHandler {
    return &AreaParamsHandler{
        jwtManager: jwtManager,
    }
}

func normalizeToISO(s string) string {
    in := strings.TrimSpace(s)
    if in == "" { return in }
    if len(in) >= 10 && strings.Count(in, "-") >= 2 {
        return strings.ReplaceAll(in, " ", "T")
    }
    if strings.Contains(in, "/") {
        parts := strings.Fields(strings.ReplaceAll(in, "T", " "))
        date := parts[0]
        time := ""
        if len(parts) > 1 { time = parts[1] }
        d := strings.Split(date, "/")
        if len(d) == 3 {
            day, month, year := d[0], d[1], d[2]
            if len(time) >= 5 { time = time[:5] } else if time == "" { time = "00:00" }
            return fmt.Sprintf("%s-%02s-%02sT%s", year, month, day, time)
        }
        return strings.ReplaceAll(in, " ", "T")
    }
    if strings.Count(in, "-") == 2 && len(in) >= 10 && in[2] == '-' && in[5] == '-' {
        parts := strings.Fields(strings.ReplaceAll(in, "T", " "))
        date := parts[0]
        time := ""
        if len(parts) > 1 { time = parts[1] }
        d := strings.Split(date, "-")
        if len(d) == 3 {
            day, month, year := d[0], d[1], d[2]
            if len(time) >= 5 { time = time[:5] } else if time == "" { time = "00:00" }
            return fmt.Sprintf("%s-%02s-%02sT%s", year, month, day, time)
        }
    }
    return strings.ReplaceAll(in, " ", "T")
}

func (h *AreaParamsHandler) GetActionParams(c *gin.Context) {
	actionID := c.Param("id")
	
	var action models.Action
    if err := database.DB.Where("id = ?", actionID).Preload("Service").First(&action).Error; err != nil {
        c.JSON(http.StatusNotFound, gin.H{"error": "Action introuvable"})
        return
    }

	params := h.getActionParameters(action)
	c.JSON(http.StatusOK, gin.H{"parameters": params})
}

func (h *AreaParamsHandler) GetReactionParams(c *gin.Context) {
	reactionID := c.Param("id")
	fmt.Printf("[DEBUG] GetReactionParams called for ID: %s\n", reactionID)
	
	var reaction models.Reaction
    if err := database.DB.Where("id = ?", reactionID).Preload("Service").First(&reaction).Error; err != nil {
        fmt.Printf("[DEBUG] Reaction not found: %v\n", err)
        c.JSON(http.StatusNotFound, gin.H{"error": "Réaction introuvable"})
        return
    }

	fmt.Printf("[DEBUG] Reaction found: %s, Service: %s, Parameters: %s\n", reaction.Name, reaction.Service.Name, string(reaction.Parameters))
	params := h.getReactionParameters(reaction)
	fmt.Printf("[DEBUG] Converted params: %+v\n", params)
	c.JSON(http.StatusOK, gin.H{"parameters": params})
}

func (h *AreaParamsHandler) getActionParameters(action models.Action) []map[string]interface{} {
	// Si les paramètres sont définis dans la base de données, les utiliser
	if len(action.Parameters) > 0 {
		var paramsSchema map[string]map[string]interface{}
		if err := json.Unmarshal(action.Parameters, &paramsSchema); err == nil {
			// Convertir le schéma JSON en format attendu par le frontend
			result := make([]map[string]interface{}, 0)
			for paramName, paramDef := range paramsSchema {
				param := map[string]interface{}{
					"name":        paramName,
					"type":        paramDef["type"],
					"required":    paramDef["required"],
					"description": paramDef["label"],
				}
				if placeholder, ok := paramDef["placeholder"]; ok {
					param["example"] = placeholder
				}
				if defaultVal, ok := paramDef["default"]; ok {
					param["default"] = defaultVal
				}
				result = append(result, param)
			}
			return result
		}
	}

	switch action.Service.Name {
    case "dropbox":
        switch action.Name {
        case "new_file_uploaded":
            return []map[string]interface{}{
                {"name": "path", "type": "string", "required": false, "description": "Chemin dossier à surveiller (optionnel)", "example": "/"},
            }
        }
	case "discord":
		switch action.Name {
		case "new_message":
            return []map[string]interface{}{
                {
                    "name":        "channel_id",
                    "type":        "string",
                    "required":    true,
                    "description": "ID du canal Discord à surveiller",
                    "example":     "123456789012345678",
                },
            }
		case "new_mention":
            return []map[string]interface{}{
                {
                    "name":        "channel_id",
                    "type":        "string",
                    "required":    true,
                    "description": "ID du canal Discord à surveiller",
                    "example":     "123456789012345678",
                },
            }
		}

	case "gmail":
		switch action.Name {
		case "new_gmail_message":
            return []map[string]interface{}{
                {
                    "name":        "query",
                    "type":        "string",
                    "required":    false,
                    "description": "Requête de recherche Gmail (optionnel)",
                    "example":     "from:example@gmail.com",
                },
            }
		case "email_labeled":
            return []map[string]interface{}{
                {
                    "name":        "label",
                    "type":        "string",
                    "required":    false,
                    "description": "Libellé Gmail à surveiller (optionnel)",
                    "example":     "Important",
                },
            }
		}

	case "outlook":
		switch action.Name {
		case "email_from_user":
			return []map[string]interface{}{
				{"name": "from", "type": "string", "required": true, "description": "Adresse email expéditeur", "example": "someone@example.com"},
			}
		case "email_with_subject":
			return []map[string]interface{}{
				{"name": "subject_contains", "type": "string", "required": true, "description": "Texte à rechercher dans le sujet", "example": "URGENT"},
			}
		case "email_with_attachment":
			return []map[string]interface{}{}
        case "draft_email_created":
            return []map[string]interface{}{}
        case "check_calendar_event":
            return []map[string]interface{}{
                {"name": "subject", "type": "string", "required": true, "description": "Sujet de l'événement à rechercher", "example": "Réunion"},
                {"name": "date", "type": "datetime", "required": true, "description": "Date/heure (RFC3339)", "example": "2025-01-15T10:00:00Z"},
            }
        case "check_unread_emails":
            return []map[string]interface{}{}
        case "check_email_from_domain":
            return []map[string]interface{}{
                {"name": "domain", "type": "string", "required": true, "description": "Domaine de l'expéditeur (ex: example.com)", "example": "example.com"},
            }
        case "new_contact_added":
            return []map[string]interface{}{}
		}

	case "timer":
		switch action.Name {
		case "daily_trigger":
			return []map[string]interface{}{
                {
                    "name":        "hour",
                    "type":        "number",
                    "required":    true,
                    "description": "Heure de déclenchement (0–23)",
                    "min":         0,
                    "max":         23,
                    "example":     9,
                },
                {
                    "name":        "minute",
                    "type":        "number",
                    "required":    true,
                    "description": "Minute de déclenchement (0–59)",
                    "min":         0,
                    "max":         59,
                    "example":     0,
                },
			}
		case "weekly_trigger":
			return []map[string]interface{}{
				{
					"name":        "weekday",
					"type":        "select",
					"required":    true,
					"description": "Jour de la semaine",
					"options": []map[string]interface{}{
						{"value": 1, "label": "Lundi"},
						{"value": 2, "label": "Mardi"},
						{"value": 3, "label": "Mercredi"},
						{"value": 4, "label": "Jeudi"},
						{"value": 5, "label": "Vendredi"},
						{"value": 6, "label": "Samedi"},
						{"value": 0, "label": "Dimanche"},
					},
				},
				{
					"name":        "hour",
					"type":        "number",
					"required":    true,
					"description": "Heure (0-23)",
					"min":         0,
					"max":         23,
					"example":     9,
				},
				{
					"name":        "minute",
					"type":        "number",
					"required":    true,
					"description": "Minute (0-59)",
					"min":         0,
					"max":         59,
					"example":     0,
				},
			}
		case "monthly_trigger":
			return []map[string]interface{}{
                {
                    "name":        "day",
                    "type":        "number",
                    "required":    true,
                    "description": "Jour du mois (1–31)",
                    "min":         1,
                    "max":         31,
                    "example":     1,
                },
                {
                    "name":        "hour",
                    "type":        "number",
                    "required":    true,
                    "description": "Heure (0–23)",
                    "min":         0,
                    "max":         23,
                    "example":     9,
                },
                {
                    "name":        "minute",
                    "type":        "number",
                    "required":    true,
                    "description": "Minute (0–59)",
                    "min":         0,
                    "max":         59,
                    "example":     0,
                },
			}
		}
	
	case "google_calendar":
		return []map[string]interface{}{}

    case "google_sheets":
        switch action.Name {
        case "sheet_created":
            return []map[string]interface{}{
                {"name": "spreadsheet_id", "type": "string", "required": true,  "description": "ID du spreadsheet", "example": "1BxiMVs0XRA5nFMdKvBdBZjgmUUqptlbs74OgvE2upms"},
                {"name": "last_sheet_count", "type": "number", "required": false,  "description": "Nombre de feuilles connu (optionnel)", "example": 0},
            }
        default:
            return []map[string]interface{}{}
        }

	case "google_drive":
		return []map[string]interface{}{}

	case "google_tasks":
		return []map[string]interface{}{}

	case "spotify":
		switch action.Name {
		case "track_started":
			return []map[string]interface{}{
				{"name": "last_track_id", "type": "string", "required": false, "description": "Dernier track ID connu (optionnel)", "example": "4iV5W9uYEdYUVa79Axb7Rh"},
			}
		case "playback_paused":
			return []map[string]interface{}{}
		case "playlist_updated":
			return []map[string]interface{}{
				{"name": "playlist_id", "type": "string", "required": true, "description": "ID de la playlist à surveiller", "example": "37i9dQZF1DXcBWIGoYBM5M"},
				{"name": "last_track_count", "type": "number", "required": true, "description": "Nombre de titres connu (pour détecter un changement)", "example": 25, "min": 0},
			}
		case "track_liked":
			return []map[string]interface{}{
				{"name": "last_track_id", "type": "string", "required": false, "description": "Dernier track ID connu (optionnel)", "example": "4iV5W9uYEdYUVa79Axb7Rh"},
			}
		}

		return []map[string]interface{}{}

	case "weather":
		switch action.Name {
		case "temperature_threshold":
			return []map[string]interface{}{
				{"name": "city", "type": "string", "required": true, "description": "Ville", "example": "Paris"},
				{"name": "threshold", "type": "number", "required": true, "description": "Température seuil (°C)", "example": 25},
				{"name": "condition", "type": "select", "required": true, "description": "Condition", "options": []map[string]interface{}{
					{"value": "above", "label": "Au-dessus"},
					{"value": "below", "label": "En-dessous"},
					{"value": "equal", "label": "Égal"},
				}},
			}
		case "weather_condition":
			return []map[string]interface{}{
				{"name": "city", "type": "string", "required": true, "description": "Ville", "example": "Paris"},
				{"name": "condition", "type": "select", "required": true, "description": "Condition météo", "options": []map[string]interface{}{
					{"value": "rain", "label": "Pluie"},
					{"value": "snow", "label": "Neige"},
					{"value": "clear", "label": "Ciel dégagé"},
					{"value": "clouds", "label": "Nuageux"},
					{"value": "storm", "label": "Orage"},
					{"value": "fog", "label": "Brouillard"},
				}},
			}
		case "humidity_threshold":
			return []map[string]interface{}{
				{"name": "city", "type": "string", "required": true, "description": "Ville", "example": "Paris"},
				{"name": "threshold", "type": "number", "required": true, "description": "Humidité seuil (%)", "example": 80},
				{"name": "condition", "type": "select", "required": true, "description": "Condition", "options": []map[string]interface{}{
					{"value": "above", "label": "Au-dessus"},
					{"value": "below", "label": "En-dessous"},
				}},
			}
		}

	case "github":
		switch action.Name {
		case "new_issue":
			return []map[string]interface{}{
				{"name": "owner", "type": "string", "required": true, "description": "Propriétaire du repository (username ou organisation)", "example": "octocat"},
				{"name": "repo", "type": "string", "required": true, "description": "Nom du repository", "example": "Hello-World"},
			}
		case "new_pull_request":
			return []map[string]interface{}{
				{"name": "owner", "type": "string", "required": true, "description": "Propriétaire du repository (username ou organisation)", "example": "octocat"},
				{"name": "repo", "type": "string", "required": true, "description": "Nom du repository", "example": "Hello-World"},
			}
		case "new_star":
			return []map[string]interface{}{
				{"name": "owner", "type": "string", "required": true, "description": "Propriétaire du repository (username ou organisation)", "example": "octocat"},
				{"name": "repo", "type": "string", "required": true, "description": "Nom du repository", "example": "Hello-World"},
			}
		case "new_commit":
			return []map[string]interface{}{
				{"name": "owner", "type": "string", "required": true, "description": "Propriétaire du repository (username ou organisation)", "example": "octocat"},
				{"name": "repo", "type": "string", "required": true, "description": "Nom du repository", "example": "Hello-World"},
				{"name": "branch", "type": "string", "required": false, "description": "Branche à surveiller (par défaut: main)", "example": "main"},
			}
		}
	}

	return []map[string]interface{}{}
}

func (h *AreaParamsHandler) getReactionParameters(reaction models.Reaction) []map[string]interface{} {
	if len(reaction.Parameters) > 0 {
		var paramsSchema map[string]map[string]interface{}
		if err := json.Unmarshal(reaction.Parameters, &paramsSchema); err == nil {
			// Convertir le schéma JSON en format attendu par le frontend
			result := make([]map[string]interface{}, 0)
			for paramName, paramDef := range paramsSchema {
				param := map[string]interface{}{
					"name":        paramName,
					"type":        paramDef["type"],
					"required":    paramDef["required"],
					"description": paramDef["label"],
				}
				if placeholder, ok := paramDef["placeholder"]; ok {
					param["example"] = placeholder
				}
				if defaultVal, ok := paramDef["default"]; ok {
					param["default"] = defaultVal
				}
				result = append(result, param)
			}
			return result
		}
	}

	switch reaction.Service.Name {
    case "dropbox":
        switch reaction.Name {
        case "upload_to_dropbox":
            return []map[string]interface{}{
                {"name": "path", "type": "string", "required": false, "description": "Chemin dossier (optionnel)", "example": "/"},
                {"name": "file_name", "type": "string", "required": true, "description": "Nom du fichier", "example": "note.txt"},
                {"name": "content", "type": "textarea", "required": true, "description": "Contenu du fichier", "example": "Bonjour"},
            }
        case "create_shared_link":
            return []map[string]interface{}{
                {"name": "path", "type": "string", "required": true, "description": "Chemin du fichier/dossier", "example": "/note.txt"},
            }
        case "create_folder":
            return []map[string]interface{}{
                {"name": "folder_path", "type": "string", "required": true, "description": "Chemin du nouveau dossier", "example": "/nouveau-dossier"},
            }
        }
	case "discord":
		switch reaction.Name {
		case "send_message":
            return []map[string]interface{}{
                {
                    "name":        "channel_id",
                    "type":        "string",
                    "required":    true,
                    "description": "ID du canal Discord où envoyer le message",
                    "example":     "123456789012345678",
                },
                {
                    "name":        "message",
                    "type":        "string",
                    "required":    true,
                    "description": "Message à envoyer",
                    "example":     "Bonjour depuis AREA !",
                },
            }
		}

    case "gmail":
		switch reaction.Name {
		case "send_gmail":
			return []map[string]interface{}{
                {
                    "name":        "to",
                    "type":        "string",
                    "required":    true,
                    "description": "Adresse email du destinataire",
                    "example":     "destinataire@example.com",
                },
                {
                    "name":        "subject",
                    "type":        "string",
                    "required":    true,
                    "description": "Sujet de l'email",
                    "example":     "Notification AREA",
                },
                {
                    "name":        "body",
                    "type":        "textarea",
                    "required":    true,
                    "description": "Corps de l'email",
                    "example":     "Ceci est un message automatique envoyé par votre automation AREA.",
                },
			}
		case "add_gmail_label":
			return []map[string]interface{}{
                {
                    "name":        "label",
                    "type":        "string",
                    "required":    true,
                    "description": "Libellé Gmail à ajouter",
                    "example":     "Important",
                },
			}
		}

    case "google":
        switch reaction.Name {
        case "send_email":
            return []map[string]interface{}{
                {
                    "name":        "to",
                    "type":        "string",
                    "required":    true,
                    "description": "Adresse email du destinataire",
                    "example":     "destinataire@example.com",
                },
                {
                    "name":        "subject",
                    "type":        "string",
                    "required":    true,
                    "description": "Sujet de l'email",
                    "example":     "Notification AREA",
                },
                {
                    "name":        "body",
                    "type":        "textarea",
                    "required":    true,
                    "description": "Corps de l'email",
                    "example":     "Ceci est un message automatique envoyé par votre automation AREA.",
                },
            }
        }

	case "timer":
		switch reaction.Name {
		case "send_notification":
            return []map[string]interface{}{
                {
                    "name":        "message",
                    "type":        "string",
                    "required":    true,
                    "description": "Message de notification",
                    "example":     "Déclenchement du Timer !",
                },
            }
		case "log_event":
            return []map[string]interface{}{
                {
                    "name":        "event",
                    "type":        "string",
                    "required":    true,
                    "description": "Description de l'événement à journaliser",
                    "example":     "Exécution d'AREA terminée",
                },
            }
		}

	case "outlook":
		switch reaction.Name {
		case "send_outlook_email":
			return []map[string]interface{}{
				{"name": "to", "type": "string", "required": true, "description": "Destinataire"},
				{"name": "subject", "type": "string", "required": true, "description": "Sujet"},
				{"name": "body", "type": "string", "required": true, "description": "Corps du message"},
			}
		case "create_calendar_event":
			return []map[string]interface{}{
				{"name": "subject", "type": "string", "required": true, "description": "Sujet de l'événement"},
				{"name": "body", "type": "string", "required": false, "description": "Description"},
				{"name": "start_datetime", "type": "datetime", "required": true, "description": "Date et heure de début"},
				{"name": "end_datetime", "type": "datetime", "required": true, "description": "Date et heure de fin"},
			}
        case "forward_email":
            return []map[string]interface{}{
                {"name": "email_id", "type": "string", "required": false, "description": "ID de l'email (option), sinon utiliser from/subject_contains"},
                {"name": "from", "type": "string", "required": false, "description": "Adresse expéditeur (recherche)"},
                {"name": "subject_contains", "type": "string", "required": false, "description": "Sujet contient (recherche)"},
                {"name": "to", "type": "string", "required": true, "description": "Destinataire"},
            }
        case "delete_email":
            return []map[string]interface{}{
                {"name": "email_id", "type": "string", "required": false, "description": "ID de l'email (option)"},
                {"name": "from", "type": "string", "required": false, "description": "Adresse expéditeur (recherche)"},
                {"name": "subject_contains", "type": "string", "required": false, "description": "Sujet contient (recherche)"},
            }
        case "update_calendar_event":
            return []map[string]interface{}{
                {"name": "event_id", "type": "string", "required": false, "description": "ID de l'événement (option), sinon utiliser subject"},
                {"name": "subject", "type": "string", "required": false, "description": "Sujet de l'événement (recherche/maj)"},
                {"name": "body", "type": "string", "required": false, "description": "Nouvelle description (optionnel)"},
                {"name": "start_datetime", "type": "datetime", "required": false, "description": "Nouvelle date de début (optionnel)"},
                {"name": "end_datetime", "type": "datetime", "required": false, "description": "Nouvelle date de fin (optionnel)"},
            }
        case "send_recurring_event":
            return []map[string]interface{}{
                {"name": "subject", "type": "string", "required": true, "description": "Sujet de l'événement récurrent"},
                {"name": "body", "type": "string", "required": false, "description": "Description"},
                {"name": "start_datetime", "type": "datetime", "required": true, "description": "Date de début"},
                {"name": "end_datetime", "type": "datetime", "required": true, "description": "Date de fin"},
                {"name": "recurrence_pattern", "type": "select", "required": true, "description": "Récurrence", "options": []map[string]interface{}{
                    {"value": "daily", "label": "Quotidien"},
                    {"value": "weekly", "label": "Hebdomadaire"},
                    {"value": "absoluteMonthly", "label": "Mensuel"},
                }},
            }
        case "delete_contact":
            return []map[string]interface{}{
                {"name": "contact_id", "type": "string", "required": false, "description": "ID du contact (option)"},
                {"name": "contact_name", "type": "string", "required": false, "description": "Nom du contact (recherche)"},
                {"name": "email", "type": "string", "required": false, "description": "Email du contact (recherche)"},
            }
        case "update_contact":
            return []map[string]interface{}{
                {"name": "contact_id", "type": "string", "required": false, "description": "ID du contact (option)"},
                {"name": "contact_name", "type": "string", "required": false, "description": "Nom du contact (recherche)"},
                {"name": "email", "type": "string", "required": false, "description": "Email du contact (recherche)"},
                {"name": "new_display_name", "type": "string", "required": false, "description": "Nouveau nom (option)"},
                {"name": "new_email", "type": "string", "required": false, "description": "Nouvel email (option)"},
            }
        case "delete_calendar_event":
            return []map[string]interface{}{
                {"name": "event_id", "type": "string", "required": false, "description": "ID de l'événement (option)"},
                {"name": "subject", "type": "string", "required": false, "description": "Sujet de l'événement (recherche)"},
            }
		}

	case "google_calendar":
		switch reaction.Name {
		case "create_event":
			return []map[string]interface{}{
				{"name": "summary", "type": "string", "required": true, "description": "Titre de l'événement", "example": "Réunion d'équipe"},
				{"name": "description", "type": "textarea", "required": false, "description": "Description de l'événement (optionnel)", "example": "Discussion sur le projet"},
				{"name": "location", "type": "string", "required": false, "description": "Lieu de l'événement (optionnel)", "example": "Salle de conférence"},
				{"name": "start_time", "type": "datetime", "required": true, "description": "Date et heure de début", "example": "2024-01-15T10:00:00+01:00"},
				{"name": "end_time", "type": "datetime", "required": true, "description": "Date et heure de fin", "example": "2024-01-15T11:00:00+01:00"},
			}
		}

    case "google_sheets":
        switch reaction.Name {
        case "create_sheet":
            return []map[string]interface{}{
                {"name": "spreadsheet_id", "type": "string", "required": true, "description": "ID du spreadsheet", "example": "1BxiMVs0XRA5nFMdKvBdBZjgmUUqptlbs74OgvE2upms"},
                {"name": "sheet_name", "type": "string", "required": true, "description": "Nom de la nouvelle feuille", "example": "Nouvelle feuille"},
            }
        }

	case "google_drive":
		switch reaction.Name {
		case "upload_file":
			return []map[string]interface{}{
				{"name": "name", "type": "string", "required": true, "description": "Nom du fichier", "example": "document.txt"},
				{"name": "content", "type": "textarea", "required": true, "description": "Contenu du fichier", "example": "Contenu du fichier"},
				{"name": "mime_type", "type": "string", "required": false, "description": "Type MIME (optionnel)", "example": "text/plain"},
			}
		case "create_folder":
			return []map[string]interface{}{
				{"name": "name", "type": "string", "required": true, "description": "Nom du dossier", "example": "Mon dossier"},
			}
		case "share_file":
			return []map[string]interface{}{
				{"name": "file_id", "type": "string", "required": true, "description": "ID du fichier à partager", "example": "1BxiMVs0XRA5nFMdKvBdBZjgmUUqptlbs74OgvE2upms"},
				{"name": "email", "type": "string", "required": true, "description": "Email du destinataire", "example": "user@example.com"},
				{"name": "role", "type": "select", "required": false, "description": "Rôle (optionnel)", "options": []map[string]interface{}{
					{"value": "reader", "label": "Lecteur"},
					{"value": "writer", "label": "Éditeur"},
					{"value": "commenter", "label": "Commentateur"},
				}},
			}
		case "delete_file":
			return []map[string]interface{}{
				{"name": "file_id", "type": "string", "required": true, "description": "ID du fichier à supprimer", "example": "1BxiMVs0XRA5nFMdKvBdBZjgmUUqptlbs74OgvE2upms"},
			}
		case "move_file":
			return []map[string]interface{}{
				{"name": "file_id", "type": "string", "required": true, "description": "ID du fichier à déplacer", "example": "1BxiMVs0XRA5nFMdKvBdBZjgmUUqptlbs74OgvE2upms"},
				{"name": "new_parent_id", "type": "string", "required": true, "description": "ID du dossier de destination", "example": "0B1234567890abcdefghij"},
			}
		case "rename_file":
			return []map[string]interface{}{
				{"name": "file_id", "type": "string", "required": true, "description": "ID du fichier à renommer", "example": "1BxiMVs0XRA5nFMdKvBdBZjgmUUqptlbs74OgvE2upms"},
				{"name": "new_name", "type": "string", "required": true, "description": "Nouveau nom du fichier", "example": "nouveau-nom.txt"},
			}
		}

	case "google_tasks":
		switch reaction.Name {
		case "create_task":
			return []map[string]interface{}{
				{"name": "title", "type": "string", "required": true, "description": "Titre de la tâche", "example": "Acheter du lait"},
				{"name": "notes", "type": "textarea", "required": false, "description": "Notes (optionnel)", "example": "Ne pas oublier le lait bio"},
				{"name": "due", "type": "datetime", "required": false, "description": "Date d'échéance (optionnel)", "example": "2024-01-20T18:00:00+01:00"},
			}
		case "complete_task":
			return []map[string]interface{}{
				{"name": "task_list_id", "type": "string", "required": true, "description": "ID de la liste de tâches", "example": "MTU2NzYzOTk5MzQ5NTk3MDMzNjk6MDow"},
				{"name": "task_id", "type": "string", "required": true, "description": "ID de la tâche", "example": "MTU2NzYzOTk5MzQ5NTk3MDMzNjk6MDox"},
			}
		case "update_task":
			return []map[string]interface{}{
				{"name": "task_list_id", "type": "string", "required": true, "description": "ID de la liste de tâches", "example": "MTU2NzYzOTk5MzQ5NTk3MDMzNjk6MDow"},
				{"name": "task_id", "type": "string", "required": true, "description": "ID de la tâche", "example": "MTU2NzYzOTk5MzQ5NTk3MDMzNjk6MDox"},
				{"name": "title", "type": "string", "required": false, "description": "Nouveau titre (optionnel)", "example": "Tâche mise à jour"},
				{"name": "notes", "type": "textarea", "required": false, "description": "Nouvelles notes (optionnel)", "example": "Notes mises à jour"},
			}
		case "delete_task":
			return []map[string]interface{}{
				{"name": "task_list_id", "type": "string", "required": true, "description": "ID de la liste de tâches", "example": "MTU2NzYzOTk5MzQ5NTk3MDMzNjk6MDow"},
				{"name": "task_id", "type": "string", "required": true, "description": "ID de la tâche à supprimer", "example": "MTU2NzYzOTk5MzQ5NTk3MDMzNjk6MDox"},
			}
		}

	case "spotify":
		switch reaction.Name {
		case "play_track":
			return []map[string]interface{}{
				{"name": "track_id", "type": "string", "required": true, "description": "ID de la piste Spotify", "example": "4iV5W9uYEdYUVa79Axb7Rh"},
			}
		case "add_to_playlist":
			return []map[string]interface{}{
				{"name": "playlist_id", "type": "string", "required": true, "description": "ID de la playlist", "example": "37i9dQZF1DXcBWIGoYBM5M"},
				{"name": "track_id", "type": "string", "required": true, "description": "ID de la piste à ajouter", "example": "4iV5W9uYEdYUVa79Axb7Rh"},
			}
		case "skip_track":
			return []map[string]interface{}{}
		case "set_volume":
			return []map[string]interface{}{
				{"name": "volume", "type": "number", "required": true, "description": "Volume (0-100)", "example": 50, "min": 0, "max": 100},
			}
		case "play_playlist":
			return []map[string]interface{}{
				{"name": "playlist_id", "type": "string", "required": true, "description": "ID de la playlist à jouer", "example": "37i9dQZF1DXcBWIGoYBM5M"},
			}
		case "follow_artist":
			return []map[string]interface{}{
				{"name": "artist_id", "type": "string", "required": true, "description": "ID de l'artiste à suivre", "example": "1vCWHaC5f2uS3yhpwWbIA6"},
			}
		}
	
	case "weather":
		switch reaction.Name {
		case "send_weather_alert":
			return []map[string]interface{}{
				{"name": "city", "type": "string", "required": true, "description": "Ville", "example": "Paris"},
				{"name": "message", "type": "string", "required": false, "description": "Message personnalisé (optionnel)", "example": "Alerte météo!"},
			}
		case "get_weather_info":
			return []map[string]interface{}{
				{"name": "city", "type": "string", "required": true, "description": "Ville", "example": "Paris"},
			}
		}

	case "github":
		switch reaction.Name {
		case "create_issue":
			return []map[string]interface{}{
				{"name": "owner", "type": "string", "required": true, "description": "Propriétaire du repository (username ou organisation)", "example": "octocat"},
				{"name": "repo", "type": "string", "required": true, "description": "Nom du repository", "example": "Hello-World"},
				{"name": "title", "type": "string", "required": true, "description": "Titre de l'issue", "example": "Nouvelle issue créée automatiquement"},
				{"name": "body", "type": "string", "required": false, "description": "Description de l'issue (optionnel)", "example": "Cette issue a été créée par une AREA"},
			}
		case "comment_on_issue":
			return []map[string]interface{}{
				{"name": "owner", "type": "string", "required": true, "description": "Propriétaire du repository (username ou organisation)", "example": "octocat"},
				{"name": "repo", "type": "string", "required": true, "description": "Nom du repository", "example": "Hello-World"},
				{"name": "issue_number", "type": "number", "required": true, "description": "Numéro de l'issue", "example": 1},
				{"name": "comment", "type": "string", "required": true, "description": "Commentaire à ajouter", "example": "Commentaire ajouté automatiquement"},
			}
		case "create_pull_request":
			return []map[string]interface{}{
				{"name": "owner", "type": "string", "required": true, "description": "Propriétaire du repository (username ou organisation)", "example": "octocat"},
				{"name": "repo", "type": "string", "required": true, "description": "Nom du repository", "example": "Hello-World"},
				{"name": "title", "type": "string", "required": true, "description": "Titre du Pull Request", "example": "Nouvelle fonctionnalité"},
				{"name": "body", "type": "string", "required": false, "description": "Description du Pull Request (optionnel)", "example": "Ce PR ajoute ..."},
				{"name": "head", "type": "string", "required": true, "description": "Branche source (ex: feature-branch)", "example": "feature-branch"},
				{"name": "base", "type": "string", "required": false, "description": "Branche cible (par défaut: main)", "example": "main"},
			}
		case "add_label_to_issue":
			return []map[string]interface{}{
				{"name": "owner", "type": "string", "required": true, "description": "Propriétaire du repository (username ou organisation)", "example": "octocat"},
				{"name": "repo", "type": "string", "required": true, "description": "Nom du repository", "example": "Hello-World"},
				{"name": "issue_number", "type": "number", "required": true, "description": "Numéro de l'issue", "example": 1},
				{"name": "label", "type": "string", "required": true, "description": "Nom du label à ajouter", "example": "bug"},
			}
		}
	}

	return []map[string]interface{}{}
}

func (h *AreaParamsHandler) ValidateActionParams(c *gin.Context) {
	actionID := c.Param("id")
	
	var req struct {
		Params map[string]interface{} `json:"params"`
	}
    if err := c.ShouldBindJSON(&req); err != nil {
        c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
        return
    }
	var action models.Action
	if err := database.DB.Where("id = ?", actionID).Preload("Service").First(&action).Error; err != nil {
        c.JSON(http.StatusNotFound, gin.H{"error": "Action introuvable"})
        return
    }

	if err := h.validateParameters(action, req.Params); err != nil {
        c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
        return
    }

	c.JSON(http.StatusOK, gin.H{"valid": true})
}

func (h *AreaParamsHandler) ValidateReactionParams(c *gin.Context) {
	reactionID := c.Param("id")
	
	var req struct {
		Params map[string]interface{} `json:"params"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
        c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
        return
    }

	var reaction models.Reaction
	if err := database.DB.Where("id = ?", reactionID).Preload("Service").First(&reaction).Error; err != nil {
        c.JSON(http.StatusNotFound, gin.H{"error": "Réaction introuvable"})
        return
    }

	if err := h.validateReactionParameters(reaction, req.Params); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"valid": true})
}

func (h *AreaParamsHandler) validateParameters(action models.Action, params map[string]interface{}) error {
	switch action.Service.Name {
    case "github":
        if owner, ok := params["owner"].(string); !ok || owner == "" {
            return fmt.Errorf("owner est requis et doit être une chaîne")
        }
        if repo, ok := params["repo"].(string); !ok || repo == "" {
            return fmt.Errorf("repo est requis et doit être une chaîne")
        }
        if action.Name == "new_commit" {
            if branch, ok := params["branch"]; ok {
                if _, ok2 := branch.(string); !ok2 {
                    return fmt.Errorf("branch doit être une chaîne si fourni")
                }
            }
        }
    case "discord":
        if channelID, ok := params["channel_id"].(string); !ok || channelID == "" {
            return fmt.Errorf("channel_id est requis et doit être une chaîne")
        }

    case "outlook":
        switch action.Name {
        case "email_from_user":
            if v, ok := params["from"].(string); !ok || strings.TrimSpace(v) == "" {
                return fmt.Errorf("from est requis et doit être une chaîne non vide")
            }
        case "email_with_subject":
            if v, ok := params["subject_contains"].(string); !ok || strings.TrimSpace(v) == "" {
                return fmt.Errorf("subject_contains est requis et doit être une chaîne non vide")
            }
        case "check_calendar_event":
            if v, ok := params["subject"].(string); !ok || strings.TrimSpace(v) == "" {
                return fmt.Errorf("subject est requis")
            }
            if v, ok := params["date"].(string); !ok || strings.TrimSpace(v) == "" {
                return fmt.Errorf("date est requis (RFC3339)")
            }
        case "check_email_from_domain":
            if v, ok := params["domain"].(string); !ok || strings.TrimSpace(v) == "" {
                return fmt.Errorf("domain est requis")
            }
        }

	case "timer":
        if hour, ok := params["hour"]; ok {
            if hourFloat, ok := hour.(float64); !ok || hourFloat < 0 || hourFloat > 23 {
                return fmt.Errorf("hour doit être un nombre entre 0 et 23")
            }
        }
        if minute, ok := params["minute"]; ok {
            if minuteFloat, ok := minute.(float64); !ok || minuteFloat < 0 || minuteFloat > 59 {
                return fmt.Errorf("minute doit être un nombre entre 0 et 59")
            }
        }
        if weekday, ok := params["weekday"]; ok {
            if w, ok := weekday.(float64); !ok || w < 0 || w > 6 {
                return fmt.Errorf("weekday doit être un nombre entre 0 (dimanche) et 6")
            }
        }
        if day, ok := params["day"]; ok {
            if d, ok := day.(float64); !ok || d < 1 || d > 31 {
                return fmt.Errorf("day doit être un nombre entre 1 et 31")
            }
        }
	}

	if action.Service.Name == "spotify" {
		switch action.Name {
		case "track_started":
			return nil
		case "playback_paused":
			return nil
		case "playlist_updated":
			if playlistID, ok := params["playlist_id"].(string); !ok || playlistID == "" {
				return fmt.Errorf("playlist_id est requis et doit être une chaîne")
			}
			if v, ok := params["last_track_count"]; ok {
				switch vv := v.(type) {
				case float64:
					if vv < 0 {
						return fmt.Errorf("last_track_count doit être >= 0")
					}
				case int:
					if vv < 0 {
						return fmt.Errorf("last_track_count doit être >= 0")
					}
				default:
					return fmt.Errorf("last_track_count doit être un nombre")
				}
			} else {
				return fmt.Errorf("last_track_count est requis")
			}
		case "track_liked":
			return nil
		}
	}

	return nil
}

func (h *AreaParamsHandler) validateReactionParameters(reaction models.Reaction, params map[string]interface{}) error {
    switch reaction.Service.Name {
    case "trello":
        switch reaction.Name {
        case "add_comment":
            rawID, _ := params["card_id"].(string)
            id := strings.TrimSpace(rawID)
            if id == "" {
                return fmt.Errorf("card_id est requis et doit être une chaîne")
            }
            low := strings.ToLower(id)
            if strings.HasPrefix(low, "http://") || strings.HasPrefix(low, "https://") || strings.Contains(low, "trello.com/") {
                segs := strings.Split(strings.Trim(id, "/"), "/")
                for i, s := range segs {
                    ss := strings.ToLower(strings.TrimSpace(s))
                    if ss == "c" || ss == "card" || ss == "cards" {
                        if i+1 < len(segs) {
                            id = segs[i+1]
                        }
                        break
                    }
                }
                id = strings.SplitN(id, "?", 2)[0]
                id = strings.SplitN(id, "#", 2)[0]
            }
            id = strings.TrimSpace(id)
            params["card_id"] = id
            text, _ := params["text"].(string)
            if strings.TrimSpace(text) == "" {
                return fmt.Errorf("text est requis et doit être une chaîne")
            }
        }
    case "github":
        if owner, ok := params["owner"].(string); !ok || strings.TrimSpace(owner) == "" {
            return fmt.Errorf("owner est requis et doit être une chaîne")
        } else { params["owner"] = strings.TrimSpace(owner) }
        if repo, ok := params["repo"].(string); !ok || strings.TrimSpace(repo) == "" {
            return fmt.Errorf("repo est requis et doit être une chaîne")
        } else { params["repo"] = strings.TrimSpace(repo) }
        switch reaction.Name {
        case "create_issue":
            if title, ok := params["title"].(string); !ok || strings.TrimSpace(title) == "" {
                return fmt.Errorf("title est requis et doit être une chaîne")
            } else { params["title"] = strings.TrimSpace(title) }
        case "comment_on_issue":
            if _, ok := params["issue_number"].(float64); !ok {
                return fmt.Errorf("issue_number est requis et doit être un nombre")
            }
            if comment, ok := params["comment"].(string); !ok || strings.TrimSpace(comment) == "" {
                return fmt.Errorf("comment est requis et doit être une chaîne")
            } else { params["comment"] = strings.TrimSpace(comment) }
        case "create_pull_request":
            if title, ok := params["title"].(string); !ok || strings.TrimSpace(title) == "" {
                return fmt.Errorf("title est requis et doit être une chaîne")
            } else { params["title"] = strings.TrimSpace(title) }
            if head, ok := params["head"].(string); !ok || strings.TrimSpace(head) == "" {
                return fmt.Errorf("head est requis et doit être une chaîne")
            } else { params["head"] = strings.TrimSpace(head) }
            if base, ok := params["base"]; ok {
                if bstr, ok2 := base.(string); ok2 {
                    params["base"] = strings.TrimSpace(bstr)
                } else {
                    return fmt.Errorf("base doit être une chaîne si fournie")
                }
            } else {
                params["base"] = "main"
            }
        case "add_label_to_issue":
            if _, ok := params["issue_number"].(float64); !ok {
                return fmt.Errorf("issue_number est requis et doit être un nombre")
            }
            if label, ok := params["label"].(string); !ok || strings.TrimSpace(label) == "" {
                return fmt.Errorf("label est requis et doit être une chaîne")
            } else { params["label"] = strings.TrimSpace(label) }
        }
    case "discord":
        if channelID, ok := params["channel_id"].(string); !ok || channelID == "" {
            return fmt.Errorf("channel_id est requis et doit être une chaîne")
        }
        if message, ok := params["message"].(string); !ok || message == "" {
            return fmt.Errorf("message est requis et doit être une chaîne")
        }

    case "google":
        if to, ok := params["to"].(string); !ok || to == "" {
            return fmt.Errorf("to est requis et doit être une chaîne")
        }
        if subject, ok := params["subject"].(string); !ok || subject == "" {
            return fmt.Errorf("subject est requis et doit être une chaîne")
        }
        if body, ok := params["body"].(string); !ok || body == "" {
            return fmt.Errorf("body est requis et doit être une chaîne")
        }

    case "outlook":
        switch reaction.Name {
        case "send_outlook_email":
            if to, ok := params["to"].(string); !ok || to == "" {
                return fmt.Errorf("to est requis et doit être une chaîne")
            }
            if subject, ok := params["subject"].(string); !ok || subject == "" {
                return fmt.Errorf("subject est requis et doit être une chaîne")
            }
            if body, ok := params["body"].(string); !ok || body == "" {
                return fmt.Errorf("body est requis et doit être une chaîne")
            }
        case "create_calendar_event":
            if subject, ok := params["subject"].(string); !ok || subject == "" {
                return fmt.Errorf("subject est requis et doit être une chaîne")
            }
            if start, ok := params["start_datetime"].(string); !ok || strings.TrimSpace(start) == "" {
                return fmt.Errorf("start_datetime est requis")
            } else { params["start_datetime"] = normalizeToISO(start) }
            if end, ok := params["end_datetime"].(string); !ok || strings.TrimSpace(end) == "" {
                return fmt.Errorf("end_datetime est requis")
            } else { params["end_datetime"] = normalizeToISO(end) }
        case "forward_email":
            id, _ := params["email_id"].(string)
            from, _ := params["from"].(string)
            subj, _ := params["subject_contains"].(string)
            if strings.TrimSpace(id) == "" && (strings.TrimSpace(from) == "" && strings.TrimSpace(subj) == "") {
                return fmt.Errorf("fournissez email_id ou un couple from/subject_contains")
            }
            if to, ok := params["to"].(string); !ok || to == "" {
                return fmt.Errorf("to est requis")
            }
        case "delete_email":
            id, _ := params["email_id"].(string)
            from, _ := params["from"].(string)
            subj, _ := params["subject_contains"].(string)
            if strings.TrimSpace(id) == "" && (strings.TrimSpace(from) == "" && strings.TrimSpace(subj) == "") {
                return fmt.Errorf("fournissez email_id ou un couple from/subject_contains")
            }
        case "update_calendar_event":
            id, _ := params["event_id"].(string)
            subject, _ := params["subject"].(string)
            if strings.TrimSpace(id) == "" && strings.TrimSpace(subject) == "" {
                return fmt.Errorf("fournissez event_id ou subject pour identifier l'événement")
            }
            if st, ok := params["start_datetime"].(string); ok && strings.TrimSpace(st) != "" {
                params["start_datetime"] = normalizeToISO(st)
            }
            if en, ok := params["end_datetime"].(string); ok && strings.TrimSpace(en) != "" {
                params["end_datetime"] = normalizeToISO(en)
            }
        case "send_recurring_event":
            if subject, ok := params["subject"].(string); !ok || subject == "" {
                return fmt.Errorf("subject est requis")
            }
            if start, ok := params["start_datetime"].(string); !ok || strings.TrimSpace(start) == "" {
                return fmt.Errorf("start_datetime est requis")
            } else { params["start_datetime"] = normalizeToISO(start) }
            if end, ok := params["end_datetime"].(string); !ok || strings.TrimSpace(end) == "" {
                return fmt.Errorf("end_datetime est requis")
            } else { params["end_datetime"] = normalizeToISO(end) }
            if rp, ok := params["recurrence_pattern"].(string); !ok || rp == "" {
                return fmt.Errorf("recurrence_pattern est requis")
            }
        case "delete_contact":
            cid, _ := params["contact_id"].(string)
            cname, _ := params["contact_name"].(string)
            email, _ := params["email"].(string)
            if strings.TrimSpace(cid) == "" && (strings.TrimSpace(cname) == "" && strings.TrimSpace(email) == "") {
                return fmt.Errorf("fournissez contact_id ou contact_name/email")
            }
        case "update_contact":
            cid, _ := params["contact_id"].(string)
            cname, _ := params["contact_name"].(string)
            email, _ := params["email"].(string)
            newName, _ := params["new_display_name"].(string)
            newEmail, _ := params["new_email"].(string)
            if strings.TrimSpace(cid) == "" && (strings.TrimSpace(cname) == "" && strings.TrimSpace(email) == "") {
                return fmt.Errorf("fournissez contact_id ou contact_name/email")
            }
            if strings.TrimSpace(newName) == "" && strings.TrimSpace(newEmail) == "" {
                return fmt.Errorf("aucun champ à mettre à jour (new_display_name/new_email)")
            }
        case "delete_calendar_event":
            id, _ := params["event_id"].(string)
            subject, _ := params["subject"].(string)
            if strings.TrimSpace(id) == "" && strings.TrimSpace(subject) == "" {
                return fmt.Errorf("fournissez event_id ou subject")
            }
        }

    case "google_calendar":
        if reaction.Name == "create_event" {
            if summary, ok := params["summary"].(string); !ok || summary == "" {
                return fmt.Errorf("summary est requis et doit être une chaîne")
            }
            if startTime, ok := params["start_time"].(string); !ok || startTime == "" {
                return fmt.Errorf("start_time est requis et doit être une chaîne")
            }
            if endTime, ok := params["end_time"].(string); !ok || endTime == "" {
                return fmt.Errorf("end_time est requis et doit être une chaîne")
            }
        }

    case "timer":
        if message, ok := params["message"].(string); !ok || message == "" {
            return fmt.Errorf("message est requis et doit être une chaîne")
        }

    case "spotify":
        switch reaction.Name {
        case "play_track":
            if trackID, ok := params["track_id"].(string); !ok || trackID == "" {
                return fmt.Errorf("track_id est requis et doit être une chaîne")
            }
        case "add_to_playlist":
            if playlistID, ok := params["playlist_id"].(string); !ok || playlistID == "" {
                return fmt.Errorf("playlist_id est requis et doit être une chaîne")
            }
            if trackID, ok := params["track_id"].(string); !ok || trackID == "" {
                return fmt.Errorf("track_id est requis et doit être une chaîne")
            }
        case "set_volume":
            volume, ok := params["volume"]
            if !ok {
                return fmt.Errorf("volume est requis")
            }
            if volumeFloat, ok := volume.(float64); !ok || volumeFloat < 0 || volumeFloat > 100 {
                return fmt.Errorf("volume doit être un nombre entre 0 et 100")
            }
        case "play_playlist":
            if playlistID, ok := params["playlist_id"].(string); !ok || playlistID == "" {
                return fmt.Errorf("playlist_id est requis et doit être une chaîne")
            }
        }
	}

	return nil
}

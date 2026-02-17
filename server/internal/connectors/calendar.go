package connectors

import (
	"context"
	"fmt"
	"log"
	"time"

	"golang.org/x/oauth2"
	"golang.org/x/oauth2/google"
	"google.golang.org/api/calendar/v3"
	"google.golang.org/api/option"
)

type CalendarConnector struct {
	service *calendar.Service
}

func NewCalendarConnector(token *oauth2.Token) (*CalendarConnector, error) {
	ctx := context.Background()
	
	config := &oauth2.Config{
		ClientID:     "YOUR_GOOGLE_CLIENT_ID",
		ClientSecret: "YOUR_GOOGLE_CLIENT_SECRET",
		RedirectURL:  "http://localhost:8082/auth/google/callback",
		Scopes: []string{
			calendar.CalendarScope,
			calendar.CalendarEventsScope,
		},
		Endpoint: google.Endpoint,
	}

	tokenSource := config.TokenSource(ctx, token)

	service, err := calendar.NewService(ctx, option.WithTokenSource(tokenSource))
	if err != nil {
		return nil, fmt.Errorf("failed to create Calendar service: %v", err)
	}

	return &CalendarConnector{
		service: service,
	}, nil
}

func (c *CalendarConnector) Service() *calendar.Service {
    return c.service
}

type CalendarEvent struct {
	ID          string    `json:"id"`
	Summary     string    `json:"summary"`
	Description string    `json:"description"`
	StartTime   time.Time `json:"start_time"`
	EndTime     time.Time `json:"end_time"`
	Location    string    `json:"location"`
	Attendees   []string  `json:"attendees"`
	Creator     string    `json:"creator"`
}

func (c *CalendarConnector) CheckNewEvent(lastEventID string) (*CalendarEvent, error) {
	now := time.Now()
	timeMin := now.Format(time.RFC3339)
	timeMax := now.Add(24 * time.Hour).Format(time.RFC3339)

	events, err := c.service.Events.List("primary").
		TimeMin(timeMin).
		TimeMax(timeMax).
		SingleEvents(true).
		OrderBy("startTime").
		Do()

	if err != nil {
		return nil, fmt.Errorf("failed to list events: %v", err)
	}

    if len(events.Items) == 0 {
		return nil, nil
	}

    next := events.Items[0]
    if next.Id != lastEventID {
        return c.parseEvent(next), nil
    }

    return nil, nil
}

func (c *CalendarConnector) CheckEventReminder(lastEventID string) (*CalendarEvent, error) {
	now := time.Now()
	timeMin := now.Format(time.RFC3339)
	timeMax := now.Add(1 * time.Hour).Format(time.RFC3339)

	events, err := c.service.Events.List("primary").
		TimeMin(timeMin).
		TimeMax(timeMax).
		SingleEvents(true).
		OrderBy("startTime").
		Do()

	if err != nil {
		return nil, fmt.Errorf("failed to list events: %v", err)
	}

	if len(events.Items) == 0 {
		return nil, nil
	}

    for _, event := range events.Items {
        if event.Start.DateTime != "" {
            startTime, err := time.Parse(time.RFC3339, event.Start.DateTime)
            if err == nil && startTime.After(now) && startTime.Before(now.Add(1*time.Hour)) {
                if event.Id == lastEventID {
                    return nil, nil
                }
                return c.parseEvent(event), nil
            }
        }
    }

	return nil, nil
}

func (c *CalendarConnector) parseEvent(event *calendar.Event) *CalendarEvent {
	calEvent := &CalendarEvent{
		ID:          event.Id,
		Summary:     event.Summary,
		Description: event.Description,
		Location:    event.Location,
		Creator:     event.Creator.Email,
	}
	// Parse start time
	if event.Start.DateTime != "" {
		if t, err := time.Parse(time.RFC3339, event.Start.DateTime); err == nil {
			calEvent.StartTime = t
		}
	} else if event.Start.Date != "" {
		if t, err := time.Parse("2006-01-02", event.Start.Date); err == nil {
			calEvent.StartTime = t
		}
	}

	if event.End.DateTime != "" {
		if t, err := time.Parse(time.RFC3339, event.End.DateTime); err == nil {
			calEvent.EndTime = t
		}
	} else if event.End.Date != "" {
		if t, err := time.Parse("2006-01-02", event.End.Date); err == nil {
			calEvent.EndTime = t
		}
	}

	for _, attendee := range event.Attendees {
		calEvent.Attendees = append(calEvent.Attendees, attendee.Email)
	}

	return calEvent
}

func (c *CalendarConnector) CreateEvent(summary, description, location string, startTime, endTime time.Time, attendees []string) error {
	event := &calendar.Event{
		Summary:     summary,
		Description: description,
		Location:    location,
		Start: &calendar.EventDateTime{
			DateTime: startTime.Format(time.RFC3339),
			TimeZone: "Europe/Paris",
		},
		End: &calendar.EventDateTime{
			DateTime: endTime.Format(time.RFC3339),
			TimeZone: "Europe/Paris",
		},
	}

	for _, email := range attendees {
		event.Attendees = append(event.Attendees, &calendar.EventAttendee{
			Email: email,
		})
	}

	_, err := c.service.Events.Insert("primary", event).Do()
	if err != nil {
		return fmt.Errorf("failed to create event: %v", err)
	}

	log.Printf("Created calendar event: %s", summary)
	return nil
}

type CalendarActionParams struct {
	LastEventID string `json:"last_event_id,omitempty"`
}

type CalendarReactionParams struct {
	Summary     string    `json:"summary"`
	Description string    `json:"description"`
	Location    string    `json:"location"`
	StartTime   time.Time `json:"start_time"`
	EndTime     time.Time `json:"end_time"`
	Attendees   []string  `json:"attendees"`
	EventID     string    `json:"event_id,omitempty"`
}

func ExecuteCalendarAction(actionName string, params map[string]interface{}, token *oauth2.Token) (bool, error) {
	connector, err := NewCalendarConnector(token)
	if err != nil {
		return false, fmt.Errorf("failed to create Calendar connector: %v", err)
	}

    lastEventID, _ := params["last_event_id"].(string)

    switch actionName {
	case "new_event":
		event, err := connector.CheckNewEvent(lastEventID)
		if err != nil {
			return false, err
		}
        if event != nil {
            if params != nil {
                params["last_event_id"] = event.ID
            }
            return true, nil
        }
        return false, nil

    case "event_reminder":
		event, err := connector.CheckEventReminder(lastEventID)
		if err != nil {
			return false, err
		}
        if event != nil {
            if params != nil {
                params["last_event_id"] = event.ID
            }
            return true, nil
        }
        return false, nil

	default:
		return false, fmt.Errorf("unknown Calendar action: %s", actionName)
	}
}

func ExecuteCalendarReaction(reactionName string, params map[string]interface{}, token *oauth2.Token) error {
	connector, err := NewCalendarConnector(token)
	if err != nil {
		return fmt.Errorf("failed to create Calendar connector: %v", err)
	}

    switch reactionName {
	case "create_event":
		summary, ok := params["summary"].(string)
		if !ok {
			return fmt.Errorf("summary parameter required")
		}

		description, _ := params["description"].(string)
		location, _ := params["location"].(string)

        startTimeStr, ok := params["start_time"].(string)
        if !ok {
            return fmt.Errorf("start_time parameter required")
        }
        startTime, err := parseCalendarTime(startTimeStr)
        if err != nil {
            return fmt.Errorf("invalid start_time format: %v", err)
        }

        endTimeStr, ok := params["end_time"].(string)
        if !ok {
            return fmt.Errorf("end_time parameter required")
        }
        endTime, err := parseCalendarTime(endTimeStr)
        if err != nil {
            return fmt.Errorf("invalid end_time format: %v", err)
        }

		attendeesInterface, _ := params["attendees"].([]interface{})
		attendees := make([]string, len(attendeesInterface))
		for i, attendee := range attendeesInterface {
			attendees[i] = attendee.(string)
		}

		return connector.CreateEvent(summary, description, location, startTime, endTime, attendees)

	default:
		return fmt.Errorf("unknown Calendar reaction: %s", reactionName)
	}
}

func parseCalendarTime(s string) (time.Time, error) {
    if t, err := time.Parse(time.RFC3339, s); err == nil {
        return t, nil
    }
    layouts := []string{"2006-01-02T15:04:05", "2006-01-02T15:04"}
    for _, layout := range layouts {
        if t, err := time.Parse(layout, s); err == nil {
            loc, _ := time.LoadLocation("Europe/Paris")
            if loc == nil { loc = time.Local }
            y, m, d := t.Date()
            hh, mm, ss := t.Clock()
            return time.Date(y, m, d, hh, mm, ss, 0, loc), nil
        }
    }
    return time.Time{}, fmt.Errorf("unsupported time format: %q", s)
}

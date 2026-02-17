package connectors

import (
	"context"
	"encoding/base64"
	"fmt"
	"strings"
	"time"

	"golang.org/x/oauth2"
	"google.golang.org/api/gmail/v1"
	"google.golang.org/api/option"
)

type GmailConnector struct {
	service *gmail.Service
}

func NewGmailConnector(token *oauth2.Token) (*GmailConnector, error) {
	ctx := context.Background()
	tokenSource := oauth2.StaticTokenSource(token)

	service, err := gmail.NewService(ctx, option.WithTokenSource(tokenSource))
	if err != nil {
		return nil, fmt.Errorf("failed to create Gmail service: %v", err)
	}

	return &GmailConnector{
		service: service,
	}, nil
}

type GmailMessageEvent struct {
	ID        string    `json:"id"`
	Subject   string    `json:"subject"`
	From      string    `json:"from"`
	To        string    `json:"to"`
	Body      string    `json:"body"`
	Timestamp time.Time `json:"timestamp"`
	HasAttachment bool  `json:"has_attachment"`
}

func (g *GmailConnector) CheckNewEmail(lastMessageID string) (*GmailMessageEvent, error) {
	req := g.service.Users.Messages.List("me").Q("in:inbox")
	if lastMessageID != "" {
		req = req.Q(fmt.Sprintf("in:inbox newer_than:%s", lastMessageID))
	}

	response, err := req.Do()
	if err != nil {
		return nil, fmt.Errorf("failed to list messages: %v", err)
	}

	if len(response.Messages) == 0 {
		return nil, nil
	}

	message, err := g.service.Users.Messages.Get("me", response.Messages[0].Id).Do()
	if err != nil {
		return nil, fmt.Errorf("failed to get message: %v", err)
	}

	event := g.parseMessage(message)
	return event, nil
}

func (g *GmailConnector) CheckEmailWithAttachment(lastMessageID string) (*GmailMessageEvent, error) {
	req := g.service.Users.Messages.List("me").Q("in:inbox has:attachment")
	if lastMessageID != "" {
		req = req.Q(fmt.Sprintf("in:inbox has:attachment newer_than:%s", lastMessageID))
	}

	response, err := req.Do()
	if err != nil {
		return nil, fmt.Errorf("failed to list messages: %v", err)
	}

	if len(response.Messages) == 0 {
		return nil, nil
	}

	message, err := g.service.Users.Messages.Get("me", response.Messages[0].Id).Do()
	if err != nil {
		return nil, fmt.Errorf("failed to get message: %v", err)
	}

	event := g.parseMessage(message)
	return event, nil
}

func (g *GmailConnector) parseMessage(message *gmail.Message) *GmailMessageEvent {
	event := &GmailMessageEvent{
		ID: message.Id,
	}

	for _, header := range message.Payload.Headers {
		switch header.Name {
		case "Subject":
			event.Subject = header.Value
		case "From":
			event.From = header.Value
		case "To":
			event.To = header.Value
		case "Date":
			if t, err := time.Parse(time.RFC1123Z, header.Value); err == nil {
				event.Timestamp = t
			}
		}
	}

	event.Body = g.extractBody(message.Payload)
	
	event.HasAttachment = len(message.Payload.Parts) > 1

	return event
}

func (g *GmailConnector) extractBody(payload *gmail.MessagePart) string {
	if payload.MimeType == "text/plain" {
		if payload.Body.Data != "" {
			decoded, err := base64.URLEncoding.DecodeString(payload.Body.Data)
			if err == nil {
				return string(decoded)
			}
		}
	}

	if strings.HasPrefix(payload.MimeType, "multipart/") {
		for _, part := range payload.Parts {
			if part.MimeType == "text/plain" {
				if part.Body.Data != "" {
					decoded, err := base64.URLEncoding.DecodeString(part.Body.Data)
					if err == nil {
						return string(decoded)
					}
				}
			}
		}
	}

	return ""
}

func (g *GmailConnector) SendEmail(to, subject, body string) error {
	fmt.Printf("[Gmail] Sending email to %s with subject: %s\n", to, subject)
	message := fmt.Sprintf("To: %s\r\nSubject: %s\r\nMIME-Version: 1.0\r\nContent-Type: text/plain; charset=utf-8\r\n\r\n%s", to, subject, body)

	encoded := base64.RawURLEncoding.EncodeToString([]byte(message))

	gmailMessage := &gmail.Message{
		Raw: encoded,
	}

	_, err := g.service.Users.Messages.Send("me", gmailMessage).Do()
	if err != nil {
		fmt.Printf("[Gmail] ✗ Failed to send email: %v\n", err)
		return fmt.Errorf("failed to send email: %v", err)
	}
	fmt.Printf("[Gmail] ✓ Email sent successfully to %s\n", to)
	return nil
}

func (g *GmailConnector) HasNewMessage(query string, since *time.Time) (bool, error) {
	if strings.TrimSpace(query) == "" {
		query = "in:inbox"
	}
	// Request last few messages matching the query
	req := g.service.Users.Messages.List("me").Q(query).MaxResults(10)
	res, err := req.Do()
	if err != nil {
		return false, fmt.Errorf("failed to list messages: %v", err)
	}
	if len(res.Messages) == 0 {
		return false, nil
	}
	if since == nil {
		return true, nil
	}
	// Compare internalDate (ms since epoch)
	threshold := since.UnixMilli()
	for _, m := range res.Messages {
		msg, err := g.service.Users.Messages.Get("me", m.Id).Format("metadata").Do()
		if err != nil { continue }
		if msg.InternalDate > threshold {
			return true, nil
		}
	}
	return false, nil
}

type GmailActionParams struct {
	Query string `json:"query,omitempty"`
	Label string `json:"label,omitempty"`
}

type GmailReactionParams struct {
	To      string `json:"to"`
	Subject string `json:"subject"`
	Body    string `json:"body"`
}

func ExecuteGmailAction(actionName string, params map[string]interface{}, token *oauth2.Token, since *time.Time) (bool, error) {
	connector, err := NewGmailConnector(token)
	if err != nil {
		return false, fmt.Errorf("failed to create Gmail connector: %v", err)
	}
	// Build query based on action
	q := "in:inbox"
	if v, ok := params["query"].(string); ok && strings.TrimSpace(v) != "" {
		q += " " + v
	}
	switch actionName {
	case "new_gmail_message", "new_email":
		return connector.HasNewMessage(q, since)
	case "email_labeled":
		if lbl, ok := params["label"].(string); ok && strings.TrimSpace(lbl) != "" {
			q += " label:" + lbl
		}
		return connector.HasNewMessage(q, since)
	case "email_with_attachment":
		q += " has:attachment"
		return connector.HasNewMessage(q, since)
	default:
		return false, fmt.Errorf("unknown Gmail action: %s", actionName)
	}
}

func ExecuteGmailReaction(reactionName string, params map[string]interface{}, token *oauth2.Token) error {
	connector, err := NewGmailConnector(token)
	if err != nil {
		return fmt.Errorf("failed to create Gmail connector: %v", err)
	}

	to, ok := params["to"].(string)
	if !ok {
		return fmt.Errorf("to parameter required")
	}

	subject, ok := params["subject"].(string)
	if !ok {
		return fmt.Errorf("subject parameter required")
	}

	body, ok := params["body"].(string)
	if !ok {
		return fmt.Errorf("body parameter required")
	}

    switch reactionName {
    case "send_email", "send_gmail":
        return connector.SendEmail(to, subject, body)
    default:
        return fmt.Errorf("unknown Gmail reaction: %s", reactionName)
    }
}

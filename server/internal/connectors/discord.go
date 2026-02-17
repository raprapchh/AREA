package connectors

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"os"
	"strings"
	"time"

	"github.com/bwmarrin/discordgo"
)

type DiscordConnector struct {
	session *discordgo.Session
	token   string
	isBot   bool
}

// NewDiscordConnector creates a Discord connector with a Bot token
func NewDiscordConnector(token string) (*DiscordConnector, error) {
	if token == "" {
		return nil, fmt.Errorf("Discord token is empty")
	}

	// Determine if it's a Bot token or OAuth token
	// Check if this is the bot token from environment variable
	botToken := os.Getenv("DISCORD_BOT_TOKEN")
	isBot := (botToken != "" && token == botToken)
	
	var session *discordgo.Session
	var err error
	
	if isBot {
		// Bot token - needs "Bot " prefix for WebSocket
		session, err = discordgo.New("Bot " + token)
	} else {
		// OAuth token - we won't use this session for OAuth, just create a placeholder
		// The actual OAuth requests will be done via HTTP in GetUserGuilds
		session, err = discordgo.New("Bot placeholder") // Dummy session, won't be used for OAuth
	}
	
	if err != nil {
		return nil, fmt.Errorf("failed to create Discord session: %v", err)
	}

	log.Printf("[Discord] Created connector (isBot: %v, tokenLength: %d)", isBot, len(token))
	return &DiscordConnector{
		session: session,
		token:   token,
		isBot:   isBot,
	}, nil
}

type DiscordMessageEvent struct {
	ChannelID string    `json:"channel_id"`
	GuildID   string    `json:"guild_id"`
	MessageID string    `json:"message_id"`
	AuthorID  string    `json:"author_id"`
	Content   string    `json:"content"`
	Timestamp time.Time `json:"timestamp"`
}

func (d *DiscordConnector) CheckNewMessage(channelID string, lastMessageID string) (*DiscordMessageEvent, error) {
	if !d.isBot {
		return nil, fmt.Errorf("checking messages requires a Bot token, not an OAuth token")
	}

	if err := d.session.Open(); err != nil {
		return nil, fmt.Errorf("failed to open Discord session: %v", err)
	}
	defer d.session.Close()

	log.Printf("[Discord] Checking new messages in channel %s (last: %s)", channelID, lastMessageID)

	messages, err := d.session.ChannelMessages(channelID, 1, "", "", "")
	if err != nil {
		return nil, fmt.Errorf("failed to get messages from channel %s: %v (make sure the bot has access to this channel)", channelID, err)
	}

	if len(messages) == 0 {
		log.Printf("[Discord] No messages found in channel %s", channelID)
		return nil, nil
	}

	message := messages[0]
	
	if lastMessageID != "" && message.ID == lastMessageID {
		log.Printf("[Discord] No new messages (last message ID matches)")
		return nil, nil
	}

	log.Printf("[Discord] New message found: %s from %s", message.ID, message.Author.Username)

	event := &DiscordMessageEvent{
		ChannelID: message.ChannelID,
		GuildID:   message.GuildID,
		MessageID: message.ID,
		AuthorID:  message.Author.ID,
		Content:   message.Content,
		Timestamp: message.Timestamp,
	}

	return event, nil
}

func (d *DiscordConnector) SendMessage(channelID, content string) error {
	if !d.isBot {
		return fmt.Errorf("sending messages requires a Bot token, not an OAuth token")
	}

	if err := d.session.Open(); err != nil {
		return fmt.Errorf("failed to open Discord session: %v", err)
	}
	defer d.session.Close()

	log.Printf("[Discord] Sending message to channel %s", channelID)

	_, err := d.session.ChannelMessageSend(channelID, content)
	if err != nil {
		return fmt.Errorf("failed to send message to channel %s: %v (make sure the bot has permission to send messages)", channelID, err)
	}

	log.Printf("[Discord] ✓ Message sent successfully to channel %s", channelID)
	return nil
}

// SendMessageViaWebhook sends a message to Discord using a webhook URL
// This method doesn't require a bot token or OAuth, just the webhook URL
func SendMessageViaWebhook(webhookURL, content string) error {
	if webhookURL == "" {
		return fmt.Errorf("webhook URL is empty")
	}
	if content == "" {
		return fmt.Errorf("message content is empty")
	}

	// Validate webhook URL format
	if !strings.HasPrefix(webhookURL, "https://discord.com/api/webhooks/") &&
		!strings.HasPrefix(webhookURL, "https://discordapp.com/api/webhooks/") {
		return fmt.Errorf("invalid webhook URL format (must start with https://discord.com/api/webhooks/)")
	}

	log.Printf("[Discord] Sending message via webhook")

	// Prepare the JSON payload
	payload := map[string]interface{}{
		"content": content,
	}

	jsonData, err := json.Marshal(payload)
	if err != nil {
		return fmt.Errorf("failed to marshal JSON payload: %v", err)
	}

	// Send POST request to webhook
	resp, err := http.Post(webhookURL, "application/json", bytes.NewBuffer(jsonData))
	if err != nil {
		return fmt.Errorf("failed to send webhook request: %v", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return fmt.Errorf("webhook request failed with status %d", resp.StatusCode)
	}

	log.Printf("[Discord] ✓ Message sent successfully via webhook")
	return nil
}

func (d *DiscordConnector) CheckMention(channelID string, lastMessageID string) (*DiscordMessageEvent, error) {
	if !d.isBot {
		return nil, fmt.Errorf("checking mentions requires a Bot token, not an OAuth token")
	}

	if err := d.session.Open(); err != nil {
		return nil, fmt.Errorf("failed to open Discord session: %v", err)
	}
	defer d.session.Close()

	log.Printf("[Discord] Checking mentions in channel %s (last: %s)", channelID, lastMessageID)

	messages, err := d.session.ChannelMessages(channelID, 10, "", "", "")
	if err != nil {
		return nil, fmt.Errorf("failed to get messages from channel %s: %v", channelID, err)
	}

	log.Printf("[Discord] Found %d messages to check for mentions", len(messages))

	// Messages are returned from newest to oldest
	// We want to check only NEW messages (those that came after lastMessageID)
	for _, message := range messages {
		// If we've reached the last checked message, stop (we've checked all new messages)
		if lastMessageID != "" && message.ID == lastMessageID {
			log.Printf("[Discord] Reached last checked message %s, stopping", lastMessageID)
			break
		}

		log.Printf("[Discord] Checking message %s: %q (mentions: %d)", message.ID, message.Content, len(message.Mentions))
		if d.isBotMentioned(message) {
			log.Printf("[Discord] ✓ Bot mentioned in message %s", message.ID)
			event := &DiscordMessageEvent{
				ChannelID: message.ChannelID,
				GuildID:   message.GuildID,
				MessageID: message.ID,
				AuthorID:  message.Author.ID,
				Content:   message.Content,
				Timestamp: message.Timestamp,
			}
			return event, nil
		}
	}

	log.Printf("[Discord] No new mentions found")
	return nil, nil
}

func (d *DiscordConnector) isBotMentioned(message *discordgo.Message) bool {
	user, err := d.session.User("@me")
	if err != nil {
		log.Printf("[Discord] Failed to get bot user info: %v", err)
		return false
	}

	log.Printf("[Discord] Bot ID: %s, checking %d mentions", user.ID, len(message.Mentions))
	for _, mention := range message.Mentions {
		log.Printf("[Discord] Mention ID: %s (username: %s)", mention.ID, mention.Username)
		if mention.ID == user.ID {
			log.Printf("[Discord] Match! Bot was mentioned")
			return true
		}
	}

	return false
}

// GetUserGuilds returns the guilds the user is a member of (works with OAuth token)
func (d *DiscordConnector) GetUserGuilds() ([]*discordgo.UserGuild, error) {
	// For OAuth tokens, we need to use direct HTTP requests instead of WebSocket
	if !d.isBot {
		// Use Discord REST API directly with OAuth token
		client := &http.Client{Timeout: 10 * time.Second}
		req, err := http.NewRequest("GET", "https://discord.com/api/v10/users/@me/guilds", nil)
		if err != nil {
			return nil, fmt.Errorf("failed to create request: %v", err)
		}
		
		// Add Bearer token to Authorization header
		req.Header.Set("Authorization", "Bearer "+d.token)
		req.Header.Set("Content-Type", "application/json")
		
		resp, err := client.Do(req)
		if err != nil {
			return nil, fmt.Errorf("failed to get guilds: %v", err)
		}
		defer resp.Body.Close()
		
		if resp.StatusCode != http.StatusOK {
			body, _ := io.ReadAll(resp.Body)
			return nil, fmt.Errorf("Discord API error (status %d): %s", resp.StatusCode, string(body))
		}
		
		var guilds []*discordgo.UserGuild
		if err := json.NewDecoder(resp.Body).Decode(&guilds); err != nil {
			return nil, fmt.Errorf("failed to decode guilds: %v", err)
		}
		
		log.Printf("[Discord] Retrieved %d guilds via OAuth", len(guilds))
		return guilds, nil
	}
	
	// For Bot tokens, use WebSocket session
	if err := d.session.Open(); err != nil {
		return nil, fmt.Errorf("failed to open Discord session: %v", err)
	}
	defer d.session.Close()

	guilds, err := d.session.UserGuilds(100, "", "", false)
	if err != nil {
		return nil, fmt.Errorf("failed to get guilds: %v", err)
	}

	return guilds, nil
}

// CheckUserJoinedGuild checks if user joined a new guild (works with OAuth token)
func (d *DiscordConnector) CheckUserJoinedGuild(lastGuildCount int) (bool, int, error) {
	guilds, err := d.GetUserGuilds()
	if err != nil {
		return false, lastGuildCount, err
	}

	currentCount := len(guilds)
	if currentCount > lastGuildCount {
		log.Printf("[Discord] User joined new guild(s): %d -> %d", lastGuildCount, currentCount)
		return true, currentCount, nil
	}

	return false, currentCount, nil
}

// GetChannels returns all text channels from all guilds (requires Bot token)
func (d *DiscordConnector) GetChannels() ([]map[string]interface{}, error) {
	if !d.isBot {
		return nil, fmt.Errorf("getting channels requires a Bot token")
	}

	if err := d.session.Open(); err != nil {
		return nil, fmt.Errorf("failed to open Discord session: %v", err)
	}
	defer d.session.Close()

	guilds, err := d.session.UserGuilds(100, "", "", false)
	if err != nil {
		return nil, fmt.Errorf("failed to get guilds: %v", err)
	}

	var channels []map[string]interface{}

	for _, guild := range guilds {
		guildChannels, err := d.session.GuildChannels(guild.ID)
		if err != nil {
			log.Printf("[Discord] Failed to get channels for guild %s: %v", guild.Name, err)
			continue
		}

		for _, channel := range guildChannels {
			if channel.Type == discordgo.ChannelTypeGuildText {
				channels = append(channels, map[string]interface{}{
					"id":         channel.ID,
					"name":       channel.Name,
					"guild_id":   guild.ID,
					"guild_name": guild.Name,
				})
			}
		}
	}

	return channels, nil
}

func ValidateDiscordToken(token string) error {
	session, err := discordgo.New("Bot " + token)
	if err != nil {
		return fmt.Errorf("invalid token format: %v", err)
	}

	user, err := session.User("@me")
	if err != nil {
		return fmt.Errorf("invalid token: %v", err)
	}

	log.Printf("Discord bot validated: %s#%s", user.Username, user.Discriminator)
	return nil
}

type DiscordActionParams struct {
	ChannelID     string `json:"channel_id"`
	LastMessageID string `json:"last_message_id,omitempty"`
}

type DiscordReactionParams struct {
	ChannelID string `json:"channel_id"`
	Message   string `json:"message"`
}

func ExecuteDiscordAction(actionName string, params map[string]interface{}, userID string, token string) (bool, error) {
	if token == "" {
		return false, fmt.Errorf("no Discord token available for user %s - please connect your Discord account or set DISCORD_BOT_TOKEN", userID)
	}
	
	log.Printf("[Discord] Executing action '%s' for user %s", actionName, userID)
	
	connector, err := NewDiscordConnector(token)
	if err != nil {
		return false, fmt.Errorf("failed to create Discord connector: %v", err)
	}

	switch actionName {
	case "new_message":
		channelID, ok := params["channel_id"].(string)
		if !ok || channelID == "" {
			return false, fmt.Errorf("channel_id parameter required")
		}
		lastMessageID, _ := params["last_message_id"].(string)
		event, err := connector.CheckNewMessage(channelID, lastMessageID)
		if err != nil {
			return false, err
		}
		if event != nil {
			// Store the new message ID for next check
			params["last_message_id"] = event.MessageID
		}
		return event != nil, nil

	case "new_mention":
		channelID, ok := params["channel_id"].(string)
		if !ok || channelID == "" {
			return false, fmt.Errorf("channel_id parameter required")
		}
		lastMessageID, _ := params["last_message_id"].(string)
		event, err := connector.CheckMention(channelID, lastMessageID)
		if err != nil {
			return false, err
		}
		if event != nil {
			params["last_message_id"] = event.MessageID
		}
		return event != nil, nil

	case "user_joined_guild":
		lastCount := 0
		if count, ok := params["last_guild_count"].(float64); ok {
			lastCount = int(count)
		}
		joined, newCount, err := connector.CheckUserJoinedGuild(lastCount)
		if err != nil {
			return false, err
		}
		params["last_guild_count"] = newCount
		return joined, nil

	default:
		return false, fmt.Errorf("unknown Discord action: %s", actionName)
	}
}

func ExecuteDiscordReaction(reactionName string, params map[string]interface{}, userID string, token string) error {
	log.Printf("[Discord] Executing reaction '%s' for user %s", reactionName, userID)

	switch reactionName {
	case "send_message":
		// Use bot token to send message
		if token == "" {
			return fmt.Errorf("no Discord bot token available - please set DISCORD_BOT_TOKEN")
		}

		connector, err := NewDiscordConnector(token)
		if err != nil {
			return fmt.Errorf("failed to create Discord connector: %v", err)
		}

		channelID, ok := params["channel_id"].(string)
		if !ok || channelID == "" {
			return fmt.Errorf("channel_id parameter required")
		}
		message, ok := params["message"].(string)
		if !ok || message == "" {
			return fmt.Errorf("message parameter required")
		}
		
		log.Printf("[Discord] Sending message to channel %s via bot", channelID)
		return connector.SendMessage(channelID, message)

	default:
		return fmt.Errorf("unknown Discord reaction: %s", reactionName)
	}
}

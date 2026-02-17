package database

import (
	"encoding/json"
	"fmt"
	"log"

	"area-server/internal/config"
	"area-server/internal/models"

	"github.com/google/uuid"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
	"gorm.io/gorm/clause"
)

var DB *gorm.DB

func Connect(cfg *config.Config) error {
	dsn := fmt.Sprintf("host=%s port=%s user=%s password=%s dbname=%s sslmode=%s",
		cfg.Database.Host,
		cfg.Database.Port,
		cfg.Database.User,
		cfg.Database.Password,
		cfg.Database.DBName,
		cfg.Database.SSLMode,
	)

	var err error
	DB, err = gorm.Open(postgres.Open(dsn), &gorm.Config{
		Logger: logger.Default.LogMode(logger.Info),
	})
	if err != nil {
		return fmt.Errorf("failed to connect to database: %w", err)
	}

	log.Println("Database connected successfully")
	return nil
}

func Migrate() error {
	if DB == nil {
		return fmt.Errorf("database connection not established")
	}

	err := DB.AutoMigrate(
		&models.User{},
		&models.OAuthAccount{},
		&models.OAuthToken{},
		&models.Service{},
		&models.UserService{},
		&models.Action{},
		&models.Reaction{},
		&models.Area{},
		&models.AreaExecution{},
		&models.Hook{},
		&models.HookExecution{},
	)
	if err != nil {
		return fmt.Errorf("failed to migrate database: %w", err)
	}

	log.Println("Database migrations completed successfully")
	return nil
}

func Seed() error {
	if DB == nil {
		return fmt.Errorf("database connection not established")
	}

	var count int64
	DB.Model(&models.Service{}).Count(&count)

	services := []models.Service{
        {
            Name:        "discord",
            DisplayName: "Discord",
            Description: "Discord messaging platform",
	    	IconURL:     "/icons/discord.png",
        },
        {
            Name:        "github",
            DisplayName: "GitHub",
            Description: "GitHub code repository platform",
	    	IconURL:     "/icons/github.png",
        },
        {
            Name:        "timer",
            DisplayName: "Timer",
            Description: "Time-based triggers and actions",
	    	IconURL:     "/icons/timer.png",
        },
        {
            Name:        "gmail",
            DisplayName: "Gmail",
            Description: "Google Gmail email service",
	    	IconURL:     "/icons/gmail.png",
        },
        {
            Name:        "google_calendar",
            DisplayName: "Google Calendar",
            Description: "Google Calendar service for events and scheduling",
	    	IconURL:     "/icons/google_calendar.png",
        },
        {
            Name:        "google_drive",
            DisplayName: "Google Drive",
            Description: "Google Drive file storage and sharing service",
	    	IconURL:     "/icons/google_drive.png",
        },
        {
            Name:        "google_sheets",
            DisplayName: "Google Sheets",
            Description: "Google Sheets spreadsheet service",
	    	IconURL:     "/icons/google_sheets.png",
        },
        {
            Name:        "google_tasks",
            DisplayName: "Google Tasks",
            Description: "Google Tasks todo list and task management",
	    	IconURL:     "/icons/google_tasks.png",
        },
        {
            Name:        "spotify",
            DisplayName: "Spotify",
            Description: "Spotify music streaming service",
	            IconURL:     "/icons/spotify.png",
        },
        {
            Name:        "dropbox",
            DisplayName: "Dropbox",
            Description: "Dropbox file storage service",
            IconURL:     "/icons/dropbox.png",
        },
        {
            Name:        "dribbble",
            DisplayName: "Dribbble",
            Description: "Dribbble design portfolio and community platform",
            IconURL:     "/icons/dribbble.png",
        },
        {
            Name:        "weather",
            DisplayName: "Weather",
            Description: "Weather information and alerts",
	    	IconURL:     "/icons/weather.png",
        },
		{
			Name:        "outlook",
			DisplayName: "Outlook",
			Description: "Microsoft Outlook and Microsoft 365 services",
	    	IconURL:     "/icons/outlook.png",
		},
		{
			Name:        "linkedin",
			DisplayName: "LinkedIn",
			Description: "LinkedIn professional networking platform",
	    	IconURL:     "/icons/linkedin.png",
		},
    }

	if err := DB.Clauses(clause.OnConflict{
		Columns:   []clause.Column{{Name: "name"}},
		DoUpdates: clause.AssignmentColumns([]string{"icon_url"}),
	}).Create(&services).Error; err != nil {
		return fmt.Errorf("failed to upsert services: %w", err)
	}

	if count > 0 {
		log.Println("Services upserted (icons updated); skipping actions/reactions seeding since database already seeded")
		return nil
	}

	if err := seedActionsAndReactions(); err != nil {
		return fmt.Errorf("failed to seed actions and reactions: %w", err)
	}

	log.Println("Database seeded successfully")
	return nil
}

func seedActionsAndReactions() error {
	var services []models.Service
	if err := DB.Find(&services).Error; err != nil {
		return err
	}

    for _, service := range services {
        switch service.Name {
        case "discord":
            if err := seedDiscordActionsReactions(service.ID.String()); err != nil {
                return err
            }
        case "github":
            if err := seedGitHubActionsReactions(service.ID.String()); err != nil {
                return err
            }
        case "timer":
            if err := seedTimerActionsReactions(service.ID.String()); err != nil {
                return err
            }
        case "gmail":
            if err := seedGmailActionsReactions(service.ID.String()); err != nil {
                return err
            }
        case "google_calendar":
            if err := seedGoogleCalendarActionsReactions(service.ID.String()); err != nil {
                return err
            }
        case "google_drive":
            if err := seedGoogleDriveActionsReactions(service.ID.String()); err != nil {
                return err
            }
        case "google_sheets":
            if err := seedGoogleSheetsActionsReactions(service.ID.String()); err != nil {
                return err
            }
        
        case "google_tasks":
            if err := seedGoogleTasksActionsReactions(service.ID.String()); err != nil {
                return err
            }
        case "spotify":
            if err := seedSpotifyActionsReactions(service.ID.String()); err != nil {
                return err
            }
        case "weather":
            if err := seedWeatherActionsReactions(service.ID.String()); err != nil {
                return err
            }
        case "dropbox":
            if err := seedDropboxActionsReactions(service.ID.String()); err != nil {
                return err
            }
        case "dribbble":
            if err := seedDribbbleActionsReactions(service.ID.String()); err != nil {
                return err
            }
		case "outlook":
			if err := seedOutlookActionsReactions(service.ID.String()); err != nil {
				return err
			}
        case "x":
            if err := seedXActionsReactions(service.ID.String()); err != nil {
                return err
            }
        }
    }

	return nil
}

func seedGoogleActionsReactions(serviceID string) error {
	serviceUUID := uuid.MustParse(serviceID)
	actions := []models.Action{
		{
			ServiceID:   serviceUUID,
			Name:        "new_email",
			DisplayName: "New Email",
			Description: "A new email is received",
		},
		{
			ServiceID:   serviceUUID,
			Name:        "email_with_attachment",
			DisplayName: "Email with Attachment",
			Description: "An email with attachment is received",
		},
	}

	reactions := []models.Reaction{
		{
			ServiceID:   serviceUUID,
			Name:        "send_email",
			DisplayName: "Send Email",
			Description: "Send an email to a recipient",
		},
		{
			ServiceID:   serviceUUID,
			Name:        "save_to_drive",
			DisplayName: "Save to Drive",
			Description: "Save a file to Google Drive",
		},
	}

	for _, action := range actions {
		if err := DB.Create(&action).Error; err != nil {
			return err
		}
	}

	for _, reaction := range reactions {
		if err := DB.Create(&reaction).Error; err != nil {
			return err
		}
	}

	return nil
}

func seedFacebookActionsReactions(serviceID string) error {
	serviceUUID := uuid.MustParse(serviceID)
	actions := []models.Action{
		{
			ServiceID:   serviceUUID,
			Name:        "new_message_in_group",
			DisplayName: "New Message in Group",
			Description: "A new message is posted in the group",
		},
		{
			ServiceID:   serviceUUID,
			Name:        "new_message_inbox",
			DisplayName: "New Private Message",
			Description: "A new private message is received by the user",
		},
		{
			ServiceID:   serviceUUID,
			Name:        "new_like",
			DisplayName: "New Like",
			Description: "The user gains a like from one of their messages",
		},
	}

	reactions := []models.Reaction{
		{
			ServiceID:   serviceUUID,
			Name:        "like_message",
			DisplayName: "Like Message",
			Description: "The user likes a message",
		},
		{
			ServiceID:   serviceUUID,
			Name:        "post_message",
			DisplayName: "Post Message",
			Description: "Post a message to a group or page",
		},
	}

	for _, action := range actions {
		if err := DB.Create(&action).Error; err != nil {
			return err
		}
	}

	for _, reaction := range reactions {
		if err := DB.Create(&reaction).Error; err != nil {
			return err
		}
	}

	return nil
}

func seedTwitterActionsReactions(serviceID string) error {
	serviceUUID := uuid.MustParse(serviceID)
	actions := []models.Action{
		{
			ServiceID:   serviceUUID,
			Name:        "new_mention",
			DisplayName: "New Mention",
			Description: "The user is mentioned in a tweet",
		},
		{
			ServiceID:   serviceUUID,
			Name:        "new_follower",
			DisplayName: "New Follower",
			Description: "The user gains a new follower",
		},
	}

	reactions := []models.Reaction{
		{
			ServiceID:   serviceUUID,
			Name:        "tweet",
			DisplayName: "Tweet",
			Description: "Post a tweet",
		},
		{
			ServiceID:   serviceUUID,
			Name:        "follow_user",
			DisplayName: "Follow User",
			Description: "Follow a specific user",
		},
	}

	for _, action := range actions {
		if err := DB.Create(&action).Error; err != nil {
			return err
		}
	}

	for _, reaction := range reactions {
		if err := DB.Create(&reaction).Error; err != nil {
			return err
		}
	}

	return nil
}

func seedGitHubActionsReactions(serviceID string) error {
	serviceUUID := uuid.MustParse(serviceID)
	actions := []models.Action{
		{
			ServiceID:   serviceUUID,
			Name:        "new_issue",
			DisplayName: "New Issue",
			Description: "A new issue is created on a repository",
			Parameters:  json.RawMessage(`{"owner": {"type": "string", "label": "Owner", "required": true, "placeholder": "username"}, "repo": {"type": "string", "label": "Repository", "required": true, "placeholder": "repository-name"}}`),
		},
		{
			ServiceID:   serviceUUID,
			Name:        "new_pull_request",
			DisplayName: "New Pull Request",
			Description: "A new pull request is created",
			Parameters:  json.RawMessage(`{"owner": {"type": "string", "label": "Owner", "required": true, "placeholder": "username"}, "repo": {"type": "string", "label": "Repository", "required": true, "placeholder": "repository-name"}}`),
		},
		{
			ServiceID:   serviceUUID,
			Name:        "new_star",
			DisplayName: "New Star",
			Description: "A new star is added to the repository",
			Parameters:  json.RawMessage(`{"owner": {"type": "string", "label": "Owner", "required": true, "placeholder": "username"}, "repo": {"type": "string", "label": "Repository", "required": true, "placeholder": "repository-name"}}`),
		},
		{
			ServiceID:   serviceUUID,
			Name:        "new_commit",
			DisplayName: "New Commit",
			Description: "A new commit is pushed to a branch",
			Parameters:  json.RawMessage(`{"owner": {"type": "string", "label": "Owner", "required": true, "placeholder": "username"}, "repo": {"type": "string", "label": "Repository", "required": true, "placeholder": "repository-name"}, "branch": {"type": "string", "label": "Branch", "required": true, "placeholder": "main", "default": "main"}}`),
		},
	}

	reactions := []models.Reaction{
		{
			ServiceID:   serviceUUID,
			Name:        "create_issue",
			DisplayName: "Create Issue",
			Description: "Create a new issue in a repository",
			Parameters:  json.RawMessage(`{"owner": {"type": "string", "label": "Owner", "required": true, "placeholder": "username"}, "repo": {"type": "string", "label": "Repository", "required": true, "placeholder": "repository-name"}, "title": {"type": "string", "label": "Title", "required": true, "placeholder": "Issue title"}, "body": {"type": "text", "label": "Body", "required": false, "placeholder": "Issue description"}}`),
		},
		{
			ServiceID:   serviceUUID,
			Name:        "comment_on_issue",
			DisplayName: "Comment on Issue",
			Description: "Add a comment to an issue",
			Parameters:  json.RawMessage(`{"owner": {"type": "string", "label": "Owner", "required": true, "placeholder": "username"}, "repo": {"type": "string", "label": "Repository", "required": true, "placeholder": "repository-name"}, "issue_number": {"type": "number", "label": "Issue Number", "required": true, "placeholder": "1"}, "comment": {"type": "text", "label": "Comment", "required": true, "placeholder": "Your comment"}}`),
		},
		{
			ServiceID:   serviceUUID,
			Name:        "create_pull_request",
			DisplayName: "Create Pull Request",
			Description: "Create a new pull request in a repository",
			Parameters:  json.RawMessage(`{"owner": {"type": "string", "label": "Owner", "required": true, "placeholder": "username"}, "repo": {"type": "string", "label": "Repository", "required": true, "placeholder": "repository-name"}, "title": {"type": "string", "label": "Title", "required": true, "placeholder": "PR title"}, "body": {"type": "text", "label": "Body", "required": false, "placeholder": "PR description"}, "head": {"type": "string", "label": "Head Branch", "required": true, "placeholder": "feature-branch"}, "base": {"type": "string", "label": "Base Branch", "required": true, "placeholder": "main", "default": "main"}}`),
		},
		{
			ServiceID:   serviceUUID,
			Name:        "add_label_to_issue",
			DisplayName: "Add Label to Issue",
			Description: "Add a label to an existing issue",
			Parameters:  json.RawMessage(`{"owner": {"type": "string", "label": "Owner", "required": true, "placeholder": "username"}, "repo": {"type": "string", "label": "Repository", "required": true, "placeholder": "repository-name"}, "issue_number": {"type": "number", "label": "Issue Number", "required": true, "placeholder": "1"}, "label": {"type": "string", "label": "Label", "required": true, "placeholder": "bug"}}`),
		},
	}

	for _, action := range actions {
		if err := DB.Create(&action).Error; err != nil {
			return err
		}
	}

	for _, reaction := range reactions {
		if err := DB.Create(&reaction).Error; err != nil {
			return err
		}
	}

	return nil
}

func seedTimerActionsReactions(serviceID string) error {
	serviceUUID := uuid.MustParse(serviceID)
	actions := []models.Action{
		{
			ServiceID:   serviceUUID,
			Name:        "daily_trigger",
			DisplayName: "Daily Trigger",
			Description: "Triggered every day at a specific time",
		},
		{
			ServiceID:   serviceUUID,
			Name:        "weekly_trigger",
			DisplayName: "Weekly Trigger",
			Description: "Triggered every week on a specific day",
		},
		{
			ServiceID:   serviceUUID,
			Name:        "monthly_trigger",
			DisplayName: "Monthly Trigger",
			Description: "Triggered every month on a specific date",
		},
	}

	reactions := []models.Reaction{
		{
			ServiceID:   serviceUUID,
			Name:        "send_notification",
			DisplayName: "Send Notification",
			Description: "Send a notification to the user",
		},
		{
			ServiceID:   serviceUUID,
			Name:        "log_event",
			DisplayName: "Log Event",
			Description: "Log an event to the system",
		},
	}

	for _, action := range actions {
		if err := DB.Create(&action).Error; err != nil {
			return err
		}
	}

	for _, reaction := range reactions {
		if err := DB.Create(&reaction).Error; err != nil {
			return err
		}
	}

	return nil
}

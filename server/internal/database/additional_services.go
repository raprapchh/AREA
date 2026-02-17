package database

import (
    "area-server/internal/models"
    "encoding/json"

    "github.com/google/uuid"
)

func ensureService(name, displayName, description string) (*models.Service, error) {
	var svc models.Service
	if err := DB.Where("name = ?", name).First(&svc).Error; err != nil {
		svc = models.Service{
			Name:        name,
			DisplayName: displayName,
			Description: description,
		}
		if err := DB.Create(&svc).Error; err != nil {
			return nil, err
		}
	}
	return &svc, nil
}

func SeedAdditionalServices() error {
	outlook, err := ensureService("outlook", "Outlook", "Microsoft Outlook mail and calendar")
	if err != nil {
		return err
	}
	if err := seedOutlookActionsReactions(outlook.ID.String()); err != nil {
		return err
	}
    // Ensure Dropbox exists and seed
    dropbox, err := ensureService("dropbox", "Dropbox", "Dropbox file storage service")
    if err != nil { return err }
    if err := seedDropboxActionsReactions(dropbox.ID.String()); err != nil { return err }
    if dropbox.IconURL == "" { dropbox.IconURL = "/icons/dropbox.png" }
    dropbox.IsActive = true
    if err := DB.Save(dropbox).Error; err != nil { return err }
    if err := DB.Model(&models.Action{}).Where("service_id = ?", dropbox.ID).Update("is_active", true).Error; err != nil { return err }
    if err := DB.Model(&models.Reaction{}).Where("service_id = ?", dropbox.ID).Update("is_active", true).Error; err != nil { return err }

    sx, err := ensureService("x", "X", "Service X (OAuth)")
    if err != nil { return err }
    if sx.IconURL == "" { sx.IconURL = "/icons/x.png" }
    sx.IsActive = true
    if err := DB.Save(sx).Error; err != nil { return err }
    if err := seedXActionsReactions(sx.ID.String()); err != nil { return err }

    linkedin, err := ensureService("linkedin", "LinkedIn", "LinkedIn professional networking platform")
    if err != nil { return err }
    if linkedin.IconURL == "" { linkedin.IconURL = "/icons/linkedin.png" }
    linkedin.IsActive = true
    if err := DB.Save(linkedin).Error; err != nil { return err }
    if err := seedLinkedInActionsReactions(linkedin.ID.String()); err != nil { return err }

    notion, err := ensureService("notion", "Notion", "Notion workspace and databases")
    if err != nil { return err }
    if notion.IconURL == "" { notion.IconURL = "/icons/notion.png" }
    notion.IsActive = true
    if err := DB.Save(notion).Error; err != nil { return err }
    if err := seedNotionActionsReactions(notion.ID.String()); err != nil { return err }
    if err := DB.Model(&models.Action{}).Where("service_id = ?", notion.ID).Update("is_active", true).Error; err != nil { return err }
    if err := DB.Model(&models.Reaction{}).Where("service_id = ?", notion.ID).Update("is_active", true).Error; err != nil { return err }

    trello, err := ensureService("trello", "Trello", "Trello boards, lists and cards")
    if err != nil { return err }
    if trello.IconURL == "" { trello.IconURL = "/icons/trello.png" }
    trello.IsActive = true
    if err := DB.Save(trello).Error; err != nil { return err }
    if err := seedTrelloActionsReactions(trello.ID.String()); err != nil { return err }
    if err := DB.Model(&models.Action{}).Where("service_id = ?", trello.ID).Update("is_active", true).Error; err != nil { return err }
    if err := DB.Model(&models.Reaction{}).Where("service_id = ?", trello.ID).Update("is_active", true).Error; err != nil { return err }

    gitlab, err := ensureService("gitlab", "GitLab", "GitLab repositories, issues and merge requests")
    if err != nil { return err }
    if gitlab.IconURL == "" { gitlab.IconURL = "/icons/gitlab.png" }
    gitlab.IsActive = true
    if err := DB.Save(gitlab).Error; err != nil { return err }
    if err := seedGitLabActionsReactions(gitlab.ID.String()); err != nil { return err }
    if err := DB.Model(&models.Action{}).Where("service_id = ?", gitlab.ID).Update("is_active", true).Error; err != nil { return err }
    if err := DB.Model(&models.Reaction{}).Where("service_id = ?", gitlab.ID).Update("is_active", true).Error; err != nil { return err }

    twitch, err := ensureService("twitch", "Twitch", "Twitch streaming platform")
    if err != nil { return err }
    if twitch.IconURL == "" { twitch.IconURL = "/icons/twitch.png" }
    twitch.IsActive = true
    if err := DB.Save(twitch).Error; err != nil { return err }
    if err := seedTwitchActionsReactions(twitch.ID.String()); err != nil { return err }

    todoist, err := ensureService("todoist", "Todoist", "Todoist task management and productivity")
    if err != nil { return err }
    if todoist.IconURL == "" { todoist.IconURL = "/icons/todoist.png" }
    todoist.IsActive = true
    if err := DB.Save(todoist).Error; err != nil { return err }
    if err := seedTodoistActionsReactions(todoist.ID.String()); err != nil { return err }
    _ = DB.Model(&models.Action{}).Where("service_id = ? AND name = ?", todoist.ID, "task_completed").Update("is_active", false).Error
    _ = DB.Where("service_id = ? AND name = ?", todoist.ID, "task_completed").Delete(&models.Action{}).Error
    if err := DB.Model(&models.Action{}).Where("service_id = ?", todoist.ID).Update("is_active", true).Error; err != nil { return err }
    if err := DB.Model(&models.Reaction{}).Where("service_id = ?", todoist.ID).Update("is_active", true).Error; err != nil { return err }

    dribbble, err := ensureService("dribbble", "Dribbble", "Dribbble design portfolio and community platform")
    if err != nil { return err }
    if dribbble.IconURL == "" { dribbble.IconURL = "/icons/dribbble.png" }
    dribbble.IsActive = true
    if err := DB.Save(dribbble).Error; err != nil { return err }
    if err := seedDribbbleActionsReactions(dribbble.ID.String()); err != nil { return err }
    if err := DB.Model(&models.Action{}).Where("service_id = ?", dribbble.ID).Update("is_active", true).Error; err != nil { return err }
    if err := DB.Model(&models.Reaction{}).Where("service_id = ?", dribbble.ID).Update("is_active", true).Error; err != nil { return err }

    reddit, err := ensureService("reddit", "Reddit", "Reddit social platform and communities")
    if err != nil { return err }
    if reddit.IconURL == "" { reddit.IconURL = "/icons/reddit.png" }
    reddit.IsActive = true
    if err := DB.Save(reddit).Error; err != nil { return err }
    if err := seedRedditActionsReactions(reddit.ID.String()); err != nil { return err }
    if err := DB.Model(&models.Action{}).Where("service_id = ?", reddit.ID).Update("is_active", true).Error; err != nil { return err }
    if err := DB.Model(&models.Reaction{}).Where("service_id = ?", reddit.ID).Update("is_active", true).Error; err != nil { return err }

	return nil
}

func seedOneDriveActionsReactions(serviceID string) error {
	serviceUUID := uuid.MustParse(serviceID)
	actions := []models.Action{
		{
			ServiceID:   serviceUUID,
			Name:        "new_file_in_directory",
			DisplayName: "New File in Directory",
			Description: "A new file is present in the specified directory",
		},
		{
			ServiceID:   serviceUUID,
			Name:        "file_shared",
			DisplayName: "File Shared",
			Description: "A user shares a file with another user",
		},
		{
			ServiceID:   serviceUUID,
			Name:        "file_modified",
			DisplayName: "File Modified",
			Description: "A file has been modified",
		},
	}

	reactions := []models.Reaction{
		{
			ServiceID:   serviceUUID,
			Name:        "upload_file",
			DisplayName: "Upload File",
			Description: "Upload a file to OneDrive",
		},
		{
			ServiceID:   serviceUUID,
			Name:        "share_file",
			DisplayName: "Share File",
			Description: "Share a file with another user",
		},
		{
			ServiceID:   serviceUUID,
			Name:        "create_folder",
			DisplayName: "Create Folder",
			Description: "Create a new folder in OneDrive",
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

func seedDiscordActionsReactions(serviceID string) error {
    serviceUUID := uuid.MustParse(serviceID)
    actions := []models.Action{
        {
            ServiceID:   serviceUUID,
            Name:        "new_message",
            DisplayName: "New Message in Channel",
            Description: "Triggers when a new message is posted in a Discord channel (requires Bot Token)",
            Parameters: json.RawMessage(`{
                "channel_id": {
                    "type": "string",
                    "label": "Channel ID",
                    "required": true,
                    "placeholder": "123456789012345678"
                }
            }`),
        },
        {
            ServiceID:   serviceUUID,
            Name:        "new_mention",
            DisplayName: "Bot Mentioned",
            Description: "Triggers when the bot is mentioned in a Discord channel (requires Bot Token)",
            Parameters: json.RawMessage(`{
                "channel_id": {
                    "type": "string",
                    "label": "Channel ID",
                    "required": true,
                    "placeholder": "123456789012345678"
                }
            }`),
        },
        {
            ServiceID:   serviceUUID,
            Name:        "user_joined_guild",
            DisplayName: "Joined New Server",
            Description: "Triggers when you join a new Discord server (works with OAuth)",
            Parameters: json.RawMessage(`{}`),
        },
    }

    reactions := []models.Reaction{
        {
            ServiceID:   serviceUUID,
            Name:        "send_message",
            DisplayName: "Send Message to Channel",
            Description: "Sends a message to a Discord channel using the bot (requires Bot Token)",
            Parameters: json.RawMessage(`{
                "channel_id": {
                    "type": "string",
                    "label": "Channel ID",
                    "required": true,
                    "placeholder": "123456789012345678"
                },
                "message": {
                    "type": "text",
                    "label": "Message",
                    "required": true,
                    "placeholder": "Hello from AREA bot!"
                }
            }`),
        },
    }

    for _, action := range actions {
        var existing models.Action
        if err := DB.Where("service_id = ? AND name = ?", action.ServiceID, action.Name).First(&existing).Error; err != nil {
            if err := DB.Create(&action).Error; err != nil {
                return err
            }
        } else {
            action.ID = existing.ID
            if err := DB.Save(&action).Error; err != nil {
                return err
            }
        }
    }

    for _, reaction := range reactions {
        var existing models.Reaction
        if err := DB.Where("service_id = ? AND name = ?", reaction.ServiceID, reaction.Name).First(&existing).Error; err != nil {
            if err := DB.Create(&reaction).Error; err != nil {
                return err
            }
        } else {
            reaction.ID = existing.ID
            if err := DB.Save(&reaction).Error; err != nil {
                return err
            }
        }
    }

    return nil
}

func seedDropboxActionsReactions(serviceID string) error {
    serviceUUID := uuid.MustParse(serviceID)

    actions := []models.Action{
        {
            ServiceID:   serviceUUID,
            Name:        "new_file_uploaded",
            DisplayName: "New File Uploaded",
            Description: "Triggers when a new file is uploaded in a path",
            Parameters:  json.RawMessage(`{"path": {"type": "string", "label": "Folder path", "required": false, "placeholder": "/"}}`),
        },
    }

    reactions := []models.Reaction{
        {
            ServiceID:   serviceUUID,
            Name:        "create_folder",
            DisplayName: "Create Folder",
            Description: "Create a new folder",
            Parameters:  json.RawMessage(`{"folder_path": {"type": "string", "label": "Folder path", "required": true, "placeholder": "/new-folder"}}`),
        },
    }

    for _, action := range actions {
        var existing models.Action
        if err := DB.Where("service_id = ? AND name = ?", action.ServiceID, action.Name).First(&existing).Error; err != nil {
            if err := DB.Create(&action).Error; err != nil { return err }
        } else {
            action.ID = existing.ID
            if err := DB.Save(&action).Error; err != nil { return err }
        }
    }

    for _, reaction := range reactions {
        var existing models.Reaction
        if err := DB.Where("service_id = ? AND name = ?", reaction.ServiceID, reaction.Name).First(&existing).Error; err != nil {
            if err := DB.Create(&reaction).Error; err != nil { return err }
        } else {
            reaction.ID = existing.ID
            if err := DB.Save(&reaction).Error; err != nil { return err }
        }
    }

    if err := DB.Where("service_id = ? AND name = ?", serviceUUID, "file_downloaded").Delete(&models.Action{}).Error; err != nil {
        return err
    }

    var allActions []models.Action
    if err := DB.Where("service_id = ?", serviceUUID).Order("created_at asc").Find(&allActions).Error; err == nil {
        seen := map[string]uuid.UUID{}
        for _, a := range allActions {
            key := a.Name
            if _, ok := seen[key]; ok {
                _ = DB.Where("id = ?", a.ID).Delete(&models.Action{}).Error
            } else {
                seen[key] = a.ID
            }
        }
    }

    _ = DB.Where("service_id = ? AND name IN ?", serviceUUID, []string{"upload_to_dropbox","create_shared_link"}).Delete(&models.Reaction{}).Error

    var allReactions []models.Reaction
    if err := DB.Where("service_id = ?", serviceUUID).Order("created_at asc").Find(&allReactions).Error; err == nil {
        seen := map[string]uuid.UUID{}
        for _, r := range allReactions {
            key := r.Name
            if _, ok := seen[key]; ok {
                _ = DB.Where("id = ?", r.ID).Delete(&models.Reaction{}).Error
            } else {
                seen[key] = r.ID
            }
        }
    }

    return nil
}

func seedOutlookActionsReactions(serviceID string) error {
    serviceUUID := uuid.MustParse(serviceID)
    actions := []models.Action{
        {ServiceID: serviceUUID, Name: "email_from_user",       DisplayName: "Email from User",       Description: "Receipt of a message from a specific user"},
        {ServiceID: serviceUUID, Name: "email_with_subject",    DisplayName: "Email with Subject",    Description: "Receipt of a message whose title contains specific words"},
        {ServiceID: serviceUUID, Name: "email_with_attachment", DisplayName: "Email with Attachment", Description: "Receipt of an email with attachment"},
        {ServiceID: serviceUUID, Name: "new_contact",           DisplayName: "New Contact Added",     Description: "A new contact is added to Outlook"},
    }
    reactions := []models.Reaction{
        {ServiceID: serviceUUID, Name: "send_outlook_email",    DisplayName: "Send Outlook Email",    Description: "Send an email via Outlook"},
        {ServiceID: serviceUUID, Name: "create_calendar_event", DisplayName: "Create Calendar Event", Description: "Create a calendar event in Outlook"},
    }

    for _, a := range actions {
        var existing models.Action
        if err := DB.Where("service_id = ? AND name = ?", a.ServiceID, a.Name).First(&existing).Error; err != nil {
            if err := DB.Create(&a).Error; err != nil {
                return err
            }
        }
    }
	for _, r := range reactions {
        var existing models.Reaction
        if err := DB.Where("service_id = ? AND name = ?", r.ServiceID, r.Name).First(&existing).Error; err != nil {
            if err := DB.Create(&r).Error; err != nil {
                return err
            }
        }
    }
    return nil
}

func seedGmailActionsReactions(serviceID string) error {
	serviceUUID := uuid.MustParse(serviceID)
	actions := []models.Action{
		{
			ServiceID:   serviceUUID,
			Name:        "new_gmail_message",
			DisplayName: "New Gmail Message",
			Description: "A new message is received in Gmail",
		},
	}

	reactions := []models.Reaction{
		{
			ServiceID:   serviceUUID,
			Name:        "send_gmail",
			DisplayName: "Send Gmail",
			Description: "Send an email via Gmail",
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
    _ = DB.Where("service_id = ? AND name IN ?", serviceUUID, []string{"email_labeled"}).Delete(&models.Action{}).Error
    _ = DB.Where("service_id = ? AND name IN ?", serviceUUID, []string{"add_gmail_label"}).Delete(&models.Reaction{}).Error
	return nil
}

func seedRSSActionsReactions(serviceID string) error {
	serviceUUID := uuid.MustParse(serviceID)
	actions := []models.Action{
		{
			ServiceID:   serviceUUID,
			Name:        "new_article",
			DisplayName: "New Article",
			Description: "A new article is available in the RSS feed",
		},
		{
			ServiceID:   serviceUUID,
			Name:        "article_added_to_favorites",
			DisplayName: "Article Added to Favorites",
			Description: "An article is added to favorites by the user",
		},
	}

	reactions := []models.Reaction{
		{
			ServiceID:   serviceUUID,
			Name:        "add_feed",
			DisplayName: "Add RSS Feed",
			Description: "Add a new RSS feed to monitor",
		},
		{
			ServiceID:   serviceUUID,
			Name:        "mark_article_read",
			DisplayName: "Mark Article as Read",
			Description: "Mark an article as read",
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

func seedScriptingActionsReactions(serviceID string) error {
	serviceUUID := uuid.MustParse(serviceID)
	actions := []models.Action{
		{
			ServiceID:   serviceUUID,
			Name:        "script_execution_completed",
			DisplayName: "Script Execution Completed",
			Description: "A script execution has completed",
		},
		{
			ServiceID:   serviceUUID,
			Name:        "file_permission_check",
			DisplayName: "File Permission Check",
			Description: "Check file permissions on a project",
		},
	}

	reactions := []models.Reaction{
		{
			ServiceID:   serviceUUID,
			Name:        "execute_script",
			DisplayName: "Execute Script",
			Description: "Execute a custom script",
		},
		{
			ServiceID:   serviceUUID,
			Name:        "check_permissions",
			DisplayName: "Check Permissions",
			Description: "Check user permissions on a project",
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

func seedTeamsActionsReactions(serviceID string) error {
	serviceUUID := uuid.MustParse(serviceID)
	actions := []models.Action{
		{
			ServiceID:   serviceUUID,
			Name:        "new_teams_message",
			DisplayName: "New Teams Message",
			Description: "A new message is posted in a Teams channel",
		},
		{
			ServiceID:   serviceUUID,
			Name:        "meeting_scheduled",
			DisplayName: "Meeting Scheduled",
			Description: "A new meeting is scheduled in Teams",
		},
	}

	reactions := []models.Reaction{
		{
			ServiceID:   serviceUUID,
			Name:        "send_teams_message",
			DisplayName: "Send Teams Message",
			Description: "Send a message to a Teams channel",
		},
		{
			ServiceID:   serviceUUID,
			Name:        "create_teams_meeting",
			DisplayName: "Create Teams Meeting",
			Description: "Create a new Teams meeting",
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

func seedGoogleCalendarActionsReactions(serviceID string) error {
	serviceUUID := uuid.MustParse(serviceID)
	actions := []models.Action{
		{
			ServiceID:   serviceUUID,
			Name:        "new_event",
			DisplayName: "New Event",
			Description: "A new event is created in the calendar",
		},
		{
			ServiceID:   serviceUUID,
			Name:        "event_reminder",
			DisplayName: "Event Reminder",
			Description: "An event is starting soon (within 1 hour)",
		},
	}

	reactions := []models.Reaction{
		{
			ServiceID:   serviceUUID,
			Name:        "create_event",
			DisplayName: "Create Event",
			Description: "Create a new calendar event",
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

func seedGoogleDriveActionsReactions(serviceID string) error {
	serviceUUID := uuid.MustParse(serviceID)
	actions := []models.Action{
		{
			ServiceID:   serviceUUID,
			Name:        "new_file",
			DisplayName: "New File",
			Description: "A new file is uploaded to Google Drive",
		},
		{
			ServiceID:   serviceUUID,
			Name:        "file_shared",
			DisplayName: "File Shared",
			Description: "A file is shared with other users",
		},
		{
			ServiceID:   serviceUUID,
			Name:        "file_modified",
			DisplayName: "File Modified",
			Description: "A file has been modified",
		},
		{
			ServiceID:   serviceUUID,
			Name:        "file_deleted",
			DisplayName: "File Deleted",
			Description: "A file has been deleted",
		},
	}

	reactions := []models.Reaction{
		{
			ServiceID:   serviceUUID,
			Name:        "upload_file",
			DisplayName: "Upload File",
			Description: "Upload a file to Google Drive",
		},
		{
			ServiceID:   serviceUUID,
			Name:        "create_folder",
			DisplayName: "Create Folder",
			Description: "Create a new folder in Google Drive",
		},
		{
			ServiceID:   serviceUUID,
			Name:        "share_file",
			DisplayName: "Share File",
			Description: "Share a file with other users",
		},
		{
			ServiceID:   serviceUUID,
			Name:        "delete_file",
			DisplayName: "Delete File",
			Description: "Delete a file from Google Drive",
		},
		{
			ServiceID:   serviceUUID,
			Name:        "move_file",
			DisplayName: "Move File",
			Description: "Move a file to a different folder",
		},
		{
			ServiceID:   serviceUUID,
			Name:        "rename_file",
			DisplayName: "Rename File",
			Description: "Rename a file",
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

func seedGoogleSheetsActionsReactions(serviceID string) error {
	serviceUUID := uuid.MustParse(serviceID)
    actions := []models.Action{
        {
            ServiceID:   serviceUUID,
            Name:        "sheet_created",
            DisplayName: "Sheet Created",
            Description: "A new sheet has been created in the spreadsheet",
        },
    }

    reactions := []models.Reaction{
        {
            ServiceID:   serviceUUID,
            Name:        "create_sheet",
            DisplayName: "Create Sheet",
            Description: "Create a new sheet in the spreadsheet",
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

    // Remove other Google Sheets actions/reactions to keep things simple
    _ = DB.Where("service_id = ? AND name IN ?", serviceUUID, []string{"cell_change","new_row","row_deleted"}).Delete(&models.Action{}).Error
    _ = DB.Where("service_id = ? AND name IN ?", serviceUUID, []string{"update_cell","append_row","delete_row","clear_range"}).Delete(&models.Reaction{}).Error

	return nil
}

func seedGoogleDocsActionsReactions(serviceID string) error {
	serviceUUID := uuid.MustParse(serviceID)
	actions := []models.Action{
		{
			ServiceID:   serviceUUID,
			Name:        "document_change",
			DisplayName: "Document Change",
			Description: "A document has been modified",
		},
	}

	reactions := []models.Reaction{
		{
			ServiceID:   serviceUUID,
			Name:        "create_document",
			DisplayName: "Create Document",
			Description: "Create a new Google Doc",
		},
		{
			ServiceID:   serviceUUID,
			Name:        "insert_text",
			DisplayName: "Insert Text",
			Description: "Insert text into a document",
		},
		{
			ServiceID:   serviceUUID,
			Name:        "update_title",
			DisplayName: "Update Title",
			Description: "Update the document title",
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

func seedGoogleTasksActionsReactions(serviceID string) error {
	serviceUUID := uuid.MustParse(serviceID)
	actions := []models.Action{
		{
			ServiceID:   serviceUUID,
			Name:        "task_created",
			DisplayName: "Task Created",
			Description: "A new task is created in Google Tasks",
		},
		{
			ServiceID:   serviceUUID,
			Name:        "task_completed",
			DisplayName: "Task Completed",
			Description: "A task is marked as completed",
		},
		{
			ServiceID:   serviceUUID,
			Name:        "task_due_soon",
			DisplayName: "Task Due Soon",
			Description: "A task is due within 24 hours",
		},
	}

	reactions := []models.Reaction{
		{
			ServiceID:   serviceUUID,
			Name:        "create_task",
			DisplayName: "Create Task",
			Description: "Create a new task in Google Tasks",
		},
		{
			ServiceID:   serviceUUID,
			Name:        "complete_task",
			DisplayName: "Complete Task",
			Description: "Mark a task as completed",
		},
		{
			ServiceID:   serviceUUID,
			Name:        "update_task",
			DisplayName: "Update Task",
			Description: "Update an existing task",
		},
		{
			ServiceID:   serviceUUID,
			Name:        "delete_task",
			DisplayName: "Delete Task",
			Description: "Delete a task from Google Tasks",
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

func seedWeatherActionsReactions(serviceID string) error {
    serviceUUID := uuid.MustParse(serviceID)

    actions := []models.Action{
        {ServiceID: serviceUUID, Name: "temperature_threshold", DisplayName: "Temperature Threshold", Description: "Triggers when temperature goes above or below a threshold"},
        {ServiceID: serviceUUID, Name: "weather_condition", DisplayName: "Weather Condition", Description: "Triggers when a specific weather condition occurs (rain, snow, clear, etc.)"},
        {ServiceID: serviceUUID, Name: "humidity_threshold", DisplayName: "Humidity Threshold", Description: "Triggers when humidity goes above or below a threshold"},
    }
    reactions := []models.Reaction{
        {ServiceID: serviceUUID, Name: "send_weather_alert", DisplayName: "Send Weather Alert", Description: "Send a weather alert with current conditions"},
        {ServiceID: serviceUUID, Name: "get_weather_info", DisplayName: "Get Weather Info", Description: "Get current weather information for a city"},
    }

    for _, a := range actions {
        var existing models.Action
        if err := DB.Where("service_id = ? AND name = ?", a.ServiceID, a.Name).First(&existing).Error; err != nil {
            if err := DB.Create(&a).Error; err != nil {
                return err
            }
        }
    }
    for _, r := range reactions {
        var existing models.Reaction
        if err := DB.Where("service_id = ? AND name = ?", r.ServiceID, r.Name).First(&existing).Error; err != nil {
            if err := DB.Create(&r).Error; err != nil {
                return err
            }
        }
    }
    return nil
}

func seedTwitchActionsReactions(serviceID string) error {
	serviceUUID := uuid.MustParse(serviceID)

	// Define parameters schemas
	newFollowerParams := json.RawMessage(`{}`)
	streamOnlineParams := json.RawMessage(`{}`)
	streamOfflineParams := json.RawMessage(`{}`)

	sendChatMessageParams := json.RawMessage(`{
		"message": {
			"type": "text",
			"label": "Message",
			"required": true,
			"placeholder": "Enter the message to send in chat"
		}
	}`)

	updateStreamTitleParams := json.RawMessage(`{
		"title": {
			"type": "string",
			"label": "New Title",
			"required": true,
			"placeholder": "Enter the new stream title"
		}
	}`)

	createClipParams := json.RawMessage(`{}`)

	actions := []models.Action{
		{
			ServiceID:   serviceUUID,
			Name:        "new_follower",
			DisplayName: "New Follower",
			Description: "Triggered when you get a new follower",
			Parameters:  newFollowerParams,
			IsActive:    true,
		},
		{
			ServiceID:   serviceUUID,
			Name:        "stream_online",
			DisplayName: "Stream Goes Online",
			Description: "Triggered when your stream goes online",
			Parameters:  streamOnlineParams,
			IsActive:    true,
		},
		{
			ServiceID:   serviceUUID,
			Name:        "stream_offline",
			DisplayName: "Stream Goes Offline",
			Description: "Triggered when your stream goes offline",
			Parameters:  streamOfflineParams,
			IsActive:    true,
		},
	}

	reactions := []models.Reaction{
		{
			ServiceID:   serviceUUID,
			Name:        "send_chat_message",
			DisplayName: "Send Chat Message",
			Description: "Send a message to your Twitch chat",
			Parameters:  sendChatMessageParams,
			IsActive:    true,
		},
		{
			ServiceID:   serviceUUID,
			Name:        "update_stream_title",
			DisplayName: "Update Stream Title",
			Description: "Update your stream title",
			Parameters:  updateStreamTitleParams,
			IsActive:    true,
		},
		{
			ServiceID:   serviceUUID,
			Name:        "create_clip",
			DisplayName: "Create Clip",
			Description: "Create a clip from your current stream",
			Parameters:  createClipParams,
			IsActive:    true,
		},
	}

	for _, action := range actions {
		var existing models.Action
		if err := DB.Where("service_id = ? AND name = ?", serviceUUID, action.Name).First(&existing).Error; err != nil {
			if err := DB.Create(&action).Error; err != nil {
				return err
			}
		} else {
			existing.Parameters = action.Parameters
			existing.IsActive = action.IsActive
			if err := DB.Save(&existing).Error; err != nil {
				return err
			}
		}
	}

	for _, reaction := range reactions {
		var existing models.Reaction
		if err := DB.Where("service_id = ? AND name = ?", serviceUUID, reaction.Name).First(&existing).Error; err != nil {
			if err := DB.Create(&reaction).Error; err != nil {
				return err
			}
		} else {
			existing.Parameters = reaction.Parameters
			existing.IsActive = reaction.IsActive
			if err := DB.Save(&existing).Error; err != nil {
				return err
			}
		}
	}

	return nil
}

func seedSpotifyActionsReactions(serviceID string) error {
	serviceUUID := uuid.MustParse(serviceID)

    actions := []models.Action{
        {
            ServiceID:   serviceUUID,
            Name:        "playlist_updated",
            DisplayName: "Playlist Updated",
            Description: "Triggers when a playlist is updated",
        },
        {
            ServiceID:   serviceUUID,
            Name:        "track_liked",
            DisplayName: "Track Liked",
            Description: "Triggers when a new track is saved to Your Library",
        },
    }

	reactions := []models.Reaction{
		{
			ServiceID:   serviceUUID,
			Name:        "play_track",
			DisplayName: "Play Track",
			Description: "Play a specific track",
		},
		{
			ServiceID:   serviceUUID,
			Name:        "add_to_playlist",
			DisplayName: "Add to Playlist",
			Description: "Add a track to a playlist",
		},
		{
			ServiceID:   serviceUUID,
			Name:        "skip_track",
			DisplayName: "Skip Track",
			Description: "Skip to the next track",
		},
		{
			ServiceID:   serviceUUID,
			Name:        "set_volume",
			DisplayName: "Set Volume",
			Description: "Set the playback volume",
		},
		{
			ServiceID:   serviceUUID,
			Name:        "play_playlist",
			DisplayName: "Play Playlist",
			Description: "Play a specific playlist",
		},
        {
            ServiceID:   serviceUUID,
            Name:        "follow_artist",
            DisplayName: "Follow Artist",
            Description: "Follow an artist",
        },
	}

	for _, action := range actions {
		if err := DB.Create(&action).Error; err != nil {
			return err
		}
	}

    _ = DB.Where("service_id = ? AND name IN ?", serviceUUID, []string{"track_started", "playback_paused"}).Delete(&models.Action{}).Error

	for _, reaction := range reactions {
		if err := DB.Create(&reaction).Error; err != nil {
			return err
		}
	}

	return nil
}

func seedXActionsReactions(serviceID string) error {
    serviceUUID := uuid.MustParse(serviceID)

    actions := []models.Action{
        {
            ServiceID:   serviceUUID,
            Name:        "new_mention",
            DisplayName: "New Mention",
            Description: "Triggers when your account is mentioned",
            Parameters:  json.RawMessage(`{}`),
        },
    }

    reactions := []models.Reaction{
        {
            ServiceID:   serviceUUID,
            Name:        "post_tweet",
            DisplayName: "Post Tweet",
            Description: "Post a new tweet",
            Parameters:  json.RawMessage(`{"text": {"type": "text", "label": "Tweet text", "required": true, "placeholder": "Hello from AREA"}}`),
        },
    }

    for _, a := range actions {
        var existing models.Action
        if err := DB.Where("service_id = ? AND name = ?", a.ServiceID, a.Name).First(&existing).Error; err != nil {
            if err := DB.Create(&a).Error; err != nil { return err }
        } else {
            a.ID = existing.ID
            a.IsActive = true
            if err := DB.Save(&a).Error; err != nil { return err }
        }
    }
    for _, r := range reactions {
        var existing models.Reaction
        if err := DB.Where("service_id = ? AND name = ?", r.ServiceID, r.Name).First(&existing).Error; err != nil {
            if err := DB.Create(&r).Error; err != nil { return err }
        } else {
            r.ID = existing.ID
            r.IsActive = true
            if err := DB.Save(&r).Error; err != nil { return err }
        }
    }
    _ = DB.Model(&models.Action{}).Where("service_id = ?", serviceUUID).Update("is_active", true).Error
    _ = DB.Model(&models.Reaction{}).Where("service_id = ?", serviceUUID).Update("is_active", true).Error
    _ = DB.Where("service_id = ? AND name = ?", serviceUUID, "new_event").Delete(&models.Action{}).Error
    _ = DB.Where("service_id = ? AND name = ?", serviceUUID, "send_message").Delete(&models.Reaction{}).Error
    return nil
}

func seedLinkedInActionsReactions(serviceID string) error {
    sid, _ := uuid.Parse(serviceID)

    actions := []models.Action{}

    reactions := []models.Reaction{
        {
            ServiceID:   sid,
            Name:        "share_post",
            DisplayName: "Share a Post",
            Description: "Share a post on your LinkedIn profile",
            IsActive:    true,
            Parameters:  json.RawMessage(`{
                "text": {
                    "type": "text",
                    "label": "Post Text",
                    "required": true,
                    "placeholder": "Enter the text you want to share on LinkedIn (max 3000 characters)"
                }
            }`),
        },
    }

    for _, a := range actions {
        var existing models.Action
        if err := DB.Where("service_id = ? AND name = ?", a.ServiceID, a.Name).First(&existing).Error; err != nil {
            if err := DB.Create(&a).Error; err != nil { return err }
        } else {
            a.ID = existing.ID
            if err := DB.Save(&a).Error; err != nil { return err }
        }
    }
    for _, r := range reactions {
        var existing models.Reaction
        if err := DB.Where("service_id = ? AND name = ?", r.ServiceID, r.Name).First(&existing).Error; err != nil {
            if err := DB.Create(&r).Error; err != nil { return err }
        } else {
            r.ID = existing.ID
            if err := DB.Save(&r).Error; err != nil { return err }
        }
    }
    _ = DB.Where("service_id = ? AND name IN ?", sid, []string{"new_post"}).Delete(&models.Action{}).Error
    _ = DB.Where("service_id = ? AND name IN ?", sid, []string{"get_profile"}).Delete(&models.Reaction{}).Error
    return nil
}

func seedNotionActionsReactions(serviceID string) error {
    serviceUUID := uuid.MustParse(serviceID)
    actions := []models.Action{
        {
            ServiceID:   serviceUUID,
            Name:        "page_updated",
            DisplayName: "Page Updated",
            Description: "Triggers when a page is updated",
            Parameters:  json.RawMessage(`{"page_id": {"type": "string", "label": "Page ID", "required": true, "placeholder": "<page_id>"}}`),
        },
    }
    reactions := []models.Reaction{
        {
            ServiceID:   serviceUUID,
            Name:        "append_paragraph_block",
            DisplayName: "Append Paragraph",
            Description: "Append a paragraph block to a page",
            Parameters:  json.RawMessage(`{"page_id": {"type": "string", "label": "Page ID", "required": true, "placeholder": "<page_id>"}, "content": {"type": "text", "label": "Content", "required": true}}`),
        },
        {
            ServiceID:   serviceUUID,
            Name:        "append_heading_block",
            DisplayName: "Append Heading",
            Description: "Append a heading (level 2) block to a page",
            Parameters:  json.RawMessage(`{"page_id": {"type": "string", "label": "Page ID", "required": true, "placeholder": "<page_id>"}, "content": {"type": "text", "label": "Content", "required": true}}`),
        },
        {
            ServiceID:   serviceUUID,
            Name:        "set_page_title",
            DisplayName: "Set Page Title",
            Description: "Update a page title",
            Parameters:  json.RawMessage(`{"page_id": {"type": "string", "label": "Page ID", "required": true, "placeholder": "<page_id>"}, "title": {"type": "string", "label": "Title", "required": true}}`),
        },
    }
    for _, a := range actions {
        var existing models.Action
        if err := DB.Where("service_id = ? AND name = ?", a.ServiceID, a.Name).First(&existing).Error; err != nil {
            if err := DB.Create(&a).Error; err != nil { return err }
        } else {
            a.ID = existing.ID
            if err := DB.Save(&a).Error; err != nil { return err }
        }
    }
    _ = DB.Where("service_id = ? AND name IN ?", serviceUUID, []string{"new_page_in_database","page_updated_in_database"}).Delete(&models.Action{}).Error
    for _, r := range reactions {
        var existing models.Reaction
        if err := DB.Where("service_id = ? AND name = ?", r.ServiceID, r.Name).First(&existing).Error; err != nil {
            if err := DB.Create(&r).Error; err != nil { return err }
        } else {
            r.ID = existing.ID
            if err := DB.Save(&r).Error; err != nil { return err }
        }
    }
    _ = DB.Model(&models.Reaction{}).Where("service_id = ? AND name IN ?", serviceUUID, []string{"create_page","update_page_property"}).Update("is_active", false).Error
    _ = DB.Where("service_id = ? AND name = ?", serviceUUID, "new_event").Delete(&models.Action{}).Error
    _ = DB.Where("service_id = ? AND name = ?", serviceUUID, "send_message").Delete(&models.Reaction{}).Error
    return nil
}

func seedGitLabActionsReactions(serviceID string) error {
    serviceUUID := uuid.MustParse(serviceID)
    actions := []models.Action{
        {
            ServiceID:   serviceUUID,
            Name:        "issue_assigned",
            DisplayName: "Issue assigned to me",
            Description: "Triggers when a new issue is assigned to you",
            Parameters:  json.RawMessage(`{"project_id": {"type":"string","label":"Project ID or path","required": false}}`),
        },
    }
    reactions := []models.Reaction{
        {
            ServiceID:   serviceUUID,
            Name:        "create_issue",
            DisplayName: "Create issue",
            Description: "Create a new issue in a project",
            Parameters:  json.RawMessage(`{"project_id": {"type":"string","label":"Project ID or path","required": true}, "title": {"type":"string","label":"Title","required": true}, "description": {"type":"text","label":"Description","required": false}}`),
        },
        {
            ServiceID:   serviceUUID,
            Name:        "comment_issue",
            DisplayName: "Comment on issue",
            Description: "Add a comment on an existing issue",
            Parameters:  json.RawMessage(`{"project_id": {"type":"string","label":"Project ID or path","required": true}, "issue_iid": {"type":"string","label":"Issue IID","required": true}, "note": {"type":"text","label":"Comment","required": true}}`),
        },
    }
    for _, a := range actions {
        var existing models.Action
        if err := DB.Where("service_id = ? AND name = ?", a.ServiceID, a.Name).First(&existing).Error; err != nil {
            if err := DB.Create(&a).Error; err != nil { return err }
        } else { a.ID = existing.ID; if err := DB.Save(&a).Error; err != nil { return err } }
    }
    for _, r := range reactions {
        var existing models.Reaction
        if err := DB.Where("service_id = ? AND name = ?", r.ServiceID, r.Name).First(&existing).Error; err != nil {
            if err := DB.Create(&r).Error; err != nil { return err }
        } else { r.ID = existing.ID; if err := DB.Save(&r).Error; err != nil { return err } }
    }
    return nil
}

func seedTrelloActionsReactions(serviceID string) error {
    serviceUUID := uuid.MustParse(serviceID)

    actions := []models.Action{
        {
            ServiceID:   serviceUUID,
            Name:        "card_created",
            DisplayName: "Card created on board",
            Description: "Triggers when a new card is created on a board",
            Parameters:  json.RawMessage(`{"board_id": {"type": "string", "label": "Board ID", "required": true}, "ignore_prefix": {"type": "string", "label": "Ignore cards with name starting (optional)", "required": false, "placeholder": "[AREA]"}}`),
        },
    }

    reactions := []models.Reaction{
        {
            ServiceID:   serviceUUID,
            Name:        "create_card",
            DisplayName: "Create card",
            Description: "Create a Trello card on a board (auto-selects first list if none provided)",
            Parameters:  json.RawMessage(`{"board_id": {"type": "string", "label": "Board ID", "required": true}, "list_name": {"type": "string", "label": "List name (optional)", "required": false}, "name": {"type": "string", "label": "Card title", "required": true}, "desc": {"type": "text", "label": "Description", "required": false}, "prefix": {"type": "string", "label": "Prefixe du nom (auto)", "required": false, "placeholder": "[AREA] "}}`),
        },
        {
            ServiceID:   serviceUUID,
            Name:        "add_comment",
            DisplayName: "Add comment to card",
            Description: "Add a comment to an existing Trello card",
            Parameters:  json.RawMessage(`{"card_id": {"type": "string", "label": "Card ID", "required": true}, "text": {"type": "text", "label": "Comment", "required": true}}`),
        },
    }

    for _, a := range actions {
        var existing models.Action
        if err := DB.Where("service_id = ? AND name = ?", a.ServiceID, a.Name).First(&existing).Error; err != nil {
            if err := DB.Create(&a).Error; err != nil { return err }
        } else {
            a.ID = existing.ID
            if err := DB.Save(&a).Error; err != nil { return err }
        }
    }
    for _, r := range reactions {
        var existing models.Reaction
        if err := DB.Where("service_id = ? AND name = ?", r.ServiceID, r.Name).First(&existing).Error; err != nil {
            if err := DB.Create(&r).Error; err != nil { return err }
        } else {
            r.ID = existing.ID
            if err := DB.Save(&r).Error; err != nil { return err }
        }
    }
    return nil
}

func seedTodoistActionsReactions(serviceID string) error {
    serviceUUID := uuid.MustParse(serviceID)

    taskCreatedParams := json.RawMessage(`{"project_id": {"type": "string", "label": "Project ID (optional)", "required": false, "placeholder": "Leave empty for all projects"}}`)
    taskDueSoonParams := json.RawMessage(`{"project_id": {"type": "string", "label": "Project ID (optional)", "required": false, "placeholder": "Leave empty for all projects"}}`)
    taskOverdueParams := json.RawMessage(`{"project_id": {"type": "string", "label": "Project ID (optional)", "required": false, "placeholder": "Leave empty for all projects"}}`)
    projectCreatedParams := json.RawMessage(`{}`)

    createTaskParams := json.RawMessage(`{
        "content": {"type": "string", "label": "Task Content", "required": true, "placeholder": "Task name"},
        "description": {"type": "text", "label": "Description", "required": false, "placeholder": "Task description"},
        "project_id": {"type": "string", "label": "Project ID", "required": false, "placeholder": "Project ID (optional)"},
        "due_date": {"type": "string", "label": "Due Date", "required": false, "placeholder": "YYYY-MM-DD"},
        "priority": {"type": "number", "label": "Priority (1-4)", "required": false, "placeholder": "1"},
        "labels": {"type": "array", "label": "Labels", "required": false}
    }`)
    completeTaskParams := json.RawMessage(`{"task_id": {"type": "string", "label": "Task ID", "required": true, "placeholder": "Task ID"}}`)
    updateTaskParams := json.RawMessage(`{
        "task_id": {"type": "string", "label": "Task ID", "required": true, "placeholder": "Task ID"},
        "content": {"type": "string", "label": "Task Content", "required": false, "placeholder": "Task name"},
        "description": {"type": "text", "label": "Description", "required": false, "placeholder": "Task description"},
        "due_date": {"type": "string", "label": "Due Date", "required": false, "placeholder": "YYYY-MM-DD"},
        "priority": {"type": "number", "label": "Priority (1-4)", "required": false, "placeholder": "1"},
        "labels": {"type": "array", "label": "Labels", "required": false}
    }`)
    deleteTaskParams := json.RawMessage(`{"task_id": {"type": "string", "label": "Task ID", "required": true, "placeholder": "Task ID"}}`)
    createProjectParams := json.RawMessage(`{
        "name": {"type": "string", "label": "Project Name", "required": true, "placeholder": "Project name"},
        "color": {"type": "string", "label": "Color", "required": false, "placeholder": "Color code"}
    }`)
    addCommentParams := json.RawMessage(`{
        "content": {"type": "text", "label": "Comment", "required": true, "placeholder": "Comment text"},
        "task_id": {"type": "string", "label": "Task ID", "required": true, "placeholder": "Task ID"}
    }`)

    actions := []models.Action{
        {
            ServiceID:   serviceUUID,
            Name:        "task_created",
            DisplayName: "Task Created",
            Description: "Triggers when a new task is created",
            Parameters:  taskCreatedParams,
            IsActive:    true,
        },
        {
            ServiceID:   serviceUUID,
            Name:        "task_due_soon",
            DisplayName: "Task Due Soon",
            Description: "Triggers when a task is due within 24 hours",
            Parameters:  taskDueSoonParams,
            IsActive:    true,
        },
        {
            ServiceID:   serviceUUID,
            Name:        "task_overdue",
            DisplayName: "Task Overdue",
            Description: "Triggers when a task is overdue",
            Parameters:  taskOverdueParams,
            IsActive:    true,
        },
        {
            ServiceID:   serviceUUID,
            Name:        "project_created",
            DisplayName: "Project Created",
            Description: "Triggers when a new project is created",
            Parameters:  projectCreatedParams,
            IsActive:    true,
        },
    }

    reactions := []models.Reaction{
        {
            ServiceID:   serviceUUID,
            Name:        "create_task",
            DisplayName: "Create Task",
            Description: "Create a new task in Todoist",
            Parameters:  createTaskParams,
            IsActive:    true,
        },
        {
            ServiceID:   serviceUUID,
            Name:        "complete_task",
            DisplayName: "Complete Task",
            Description: "Mark a task as completed",
            Parameters:  completeTaskParams,
            IsActive:    true,
        },
        {
            ServiceID:   serviceUUID,
            Name:        "update_task",
            DisplayName: "Update Task",
            Description: "Update an existing task",
            Parameters:  updateTaskParams,
            IsActive:    true,
        },
        {
            ServiceID:   serviceUUID,
            Name:        "delete_task",
            DisplayName: "Delete Task",
            Description: "Delete a task from Todoist",
            Parameters:  deleteTaskParams,
            IsActive:    true,
        },
        {
            ServiceID:   serviceUUID,
            Name:        "create_project",
            DisplayName: "Create Project",
            Description: "Create a new project in Todoist",
            Parameters:  createProjectParams,
            IsActive:    true,
        },
        {
            ServiceID:   serviceUUID,
            Name:        "add_comment",
            DisplayName: "Add Comment",
            Description: "Add a comment to a task",
            Parameters:  addCommentParams,
            IsActive:    true,
        },
    }

    for _, a := range actions {
        var existing models.Action
        if err := DB.Where("service_id = ? AND name = ?", a.ServiceID, a.Name).First(&existing).Error; err != nil {
            if err := DB.Create(&a).Error; err != nil { return err }
        } else {
            a.ID = existing.ID
            if err := DB.Save(&a).Error; err != nil { return err }
        }
    }
    for _, r := range reactions {
        var existing models.Reaction
        if err := DB.Where("service_id = ? AND name = ?", r.ServiceID, r.Name).First(&existing).Error; err != nil {
            if err := DB.Create(&r).Error; err != nil { return err }
        } else {
            r.ID = existing.ID
            if err := DB.Save(&r).Error; err != nil { return err }
        }
    }
    return nil
}

func seedDribbbleActionsReactions(serviceID string) error {
    sid := uuid.MustParse(serviceID)

    actions := []models.Action{
        {
            ServiceID:   sid,
            Name:        "new_shot",
            DisplayName: "New Shot Published",
            Description: "Triggers when you publish a new shot",
            Parameters:  json.RawMessage(`{}`),
            IsActive:    true,
        },
        {
            ServiceID:   sid,
            Name:        "likes_threshold",
            DisplayName: "Shot Reaches Likes Threshold",
            Description: "Triggers when a shot reaches a likes threshold",
            Parameters:  json.RawMessage(`{"threshold": {"type": "number", "label": "Likes threshold", "required": true, "placeholder": "100", "default": 10}}`),
            IsActive:    true,
        },
        {
            ServiceID:   sid,
            Name:        "views_threshold",
            DisplayName: "Shot Reaches Views Threshold",
            Description: "Triggers when a shot reaches a views threshold",
            Parameters:  json.RawMessage(`{"threshold": {"type": "number", "label": "Views threshold", "required": true, "placeholder": "1000", "default": 100}}`),
            IsActive:    true,
        },
        {
            ServiceID:   sid,
            Name:        "new_follower",
            DisplayName: "New Follower Detected",
            Description: "Triggers when you gain a new follower",
            Parameters:  json.RawMessage(`{}`),
            IsActive:    true,
        },
        {
            ServiceID:   sid,
            Name:        "follower_threshold",
            DisplayName: "Follower Count Threshold",
            Description: "Triggers when follower count reaches a threshold",
            Parameters:  json.RawMessage(`{"threshold": {"type": "number", "label": "Followers threshold", "required": true, "placeholder": "100", "default": 100}}`),
            IsActive:    true,
        },
    }

    for _, a := range actions {
        var existing models.Action
        if err := DB.Where("service_id = ? AND name = ?", a.ServiceID, a.Name).First(&existing).Error; err != nil {
            if err := DB.Create(&a).Error; err != nil { return err }
        } else {
            a.ID = existing.ID
            if err := DB.Save(&a).Error; err != nil { return err }
        }
    }
    _ = DB.Where("service_id = ?", sid).Delete(&models.Reaction{}).Error

    return nil
}

func seedRedditActionsReactions(serviceID string) error {
	sid, _ := uuid.Parse(serviceID)

	// Paramètres JSON pour les actions
	newPostParams, _ := json.Marshal(map[string]interface{}{
		"subreddit": map[string]interface{}{
			"type":        "string",
			"label":       "Subreddit",
			"required":    true,
			"placeholder": "e.g., programming",
		},
	})

	upvotesThresholdParams, _ := json.Marshal(map[string]interface{}{
		"threshold": map[string]interface{}{
			"type":        "number",
			"label":       "Upvotes Threshold",
			"required":    true,
			"placeholder": "e.g., 100",
		},
	})

	// Paramètres JSON pour les réactions
	submitPostParams, _ := json.Marshal(map[string]interface{}{
		"subreddit": map[string]interface{}{
			"type":        "string",
			"label":       "Subreddit",
			"required":    true,
			"placeholder": "e.g., test",
		},
		"title": map[string]interface{}{
			"type":        "string",
			"label":       "Post Title",
			"required":    true,
			"placeholder": "Your post title",
		},
		"text": map[string]interface{}{
			"type":        "text",
			"label":       "Post Content",
			"required":    false,
			"placeholder": "Your post content (optional)",
		},
	})

	submitCommentParams, _ := json.Marshal(map[string]interface{}{
		"post_id": map[string]interface{}{
			"type":        "string",
			"label":       "Post ID",
			"required":    true,
			"placeholder": "e.g., abc123",
		},
		"text": map[string]interface{}{
			"type":        "text",
			"label":       "Comment Text",
			"required":    true,
			"placeholder": "Your comment",
		},
	})

	upvotePostParams, _ := json.Marshal(map[string]interface{}{
		"post_id": map[string]interface{}{
			"type":        "string",
			"label":       "Post ID",
			"required":    true,
			"placeholder": "e.g., abc123",
		},
	})

	sendMessageParams, _ := json.Marshal(map[string]interface{}{
		"to": map[string]interface{}{
			"type":        "string",
			"label":       "Username",
			"required":    true,
			"placeholder": "e.g., reddit_user",
		},
		"subject": map[string]interface{}{
			"type":        "string",
			"label":       "Subject",
			"required":    true,
			"placeholder": "Message subject",
		},
		"text": map[string]interface{}{
			"type":        "text",
			"label":       "Message",
			"required":    true,
			"placeholder": "Your message",
		},
	})

    actions := []models.Action{
        {
            ServiceID:   sid,
            Name:        "new_post",
            DisplayName: "New Post in Subreddit",
            Description: "Triggers when a new post is created in a subreddit",
            IsActive:    true,
            Parameters:  newPostParams,
        },
        {
            ServiceID:   sid,
            Name:        "new_comment",
            DisplayName: "New Comment",
            Description: "Triggers when a new comment is posted",
            IsActive:    true,
        },
        {
            ServiceID:   sid,
            Name:        "upvotes_threshold",
            DisplayName: "Upvotes Threshold Reached",
            Description: "Triggers when one of your posts reaches a certain number of upvotes",
            IsActive:    false,
            Parameters:  upvotesThresholdParams,
        },
        {
            ServiceID:   sid,
            Name:        "new_message",
            DisplayName: "New Private Message",
            Description: "Triggers when you receive a new private message",
            IsActive:    true,
        },
    }

    reactions := []models.Reaction{
        {
            ServiceID:   sid,
            Name:        "submit_post",
            DisplayName: "Submit Post",
            Description: "Create a new post in a subreddit",
            IsActive:    true,
            Parameters:  submitPostParams,
        },
        {
            ServiceID:   sid,
            Name:        "submit_comment",
            DisplayName: "Submit Comment",
            Description: "Add a comment to a specific post",
            IsActive:    true,
            Parameters:  submitCommentParams,
        },
        {
            ServiceID:   sid,
            Name:        "upvote_post",
            DisplayName: "Upvote Post",
            Description: "Upvote a specific post",
            IsActive:    false,
            Parameters:  upvotePostParams,
        },
        {
            ServiceID:   sid,
            Name:        "send_message",
            DisplayName: "Send Private Message",
            Description: "Send a private message to a Reddit user",
            IsActive:    true,
            Parameters:  sendMessageParams,
        },
    }

	for _, a := range actions {
		var existing models.Action
		if err := DB.Where("service_id = ? AND name = ?", a.ServiceID, a.Name).First(&existing).Error; err != nil {
			if err := DB.Create(&a).Error; err != nil {
				return err
			}
		} else {
			a.ID = existing.ID
			if err := DB.Save(&a).Error; err != nil {
				return err
			}
		}
	}
    for _, r := range reactions {
        var existing models.Reaction
        if err := DB.Where("service_id = ? AND name = ?", r.ServiceID, r.Name).First(&existing).Error; err != nil {
            if err := DB.Create(&r).Error; err != nil {
                return err
            }
        } else {
            r.ID = existing.ID
            if err := DB.Save(&r).Error; err != nil {
                return err
            }
        }
    }
    _ = DB.Where("service_id = ? AND name = ?", sid, "get_user_info").Delete(&models.Reaction{}).Error
    return nil
}

package connectors

import (
    "context"
    "bytes"
    "encoding/json"
    "fmt"
    "io"
    "net/http"
    "strings"
    "time"

    "golang.org/x/oauth2"
)

const OutlookScopes = "https://graph.microsoft.com/.default https://graph.microsoft.com/Contacts.ReadWrite"

type OutlookConnector struct {
    client *http.Client
}

var outlookConnectorFactory = NewOutlookConnector

func NewOutlookConnector(token *oauth2.Token) *OutlookConnector {
    ts := oauth2.StaticTokenSource(token)
    tc := oauth2.NewClient(context.Background(), ts)
    return &OutlookConnector{client: tc}
}

func NewOutlookConnectorWithClient(client *http.Client) *OutlookConnector {
    return &OutlookConnector{client: client}
}

func (o *OutlookConnector) HasNewMail(since time.Time) (bool, error) {
    req, err := http.NewRequest("GET", "https://graph.microsoft.com/v1.0/me/mailFolders/inbox/messages?$top=1&$orderby=receivedDateTime%20desc", nil)
    if err != nil { return false, err }
    req.Header.Set("Accept", "application/json")
    resp, err := o.client.Do(req)
    if err != nil { return false, err }
    defer resp.Body.Close()
    if resp.StatusCode >= 300 {
        body, _ := io.ReadAll(resp.Body)
        return false, fmt.Errorf("graph api status %d: %s", resp.StatusCode, strings.TrimSpace(string(body)))
    }

    var data struct {
        Value []struct {
            ID string `json:"id"`
            ReceivedDateTime time.Time `json:"receivedDateTime"`
            Subject string `json:"subject"`
        } `json:"value"`
    }
    if err := json.NewDecoder(resp.Body).Decode(&data); err != nil { return false, err }
    if len(data.Value) == 0 { return false, nil }
    return data.Value[0].ReceivedDateTime.After(since), nil
}

func (o *OutlookConnector) HasNewMailWithFilters(from string, subjectContains string, requireAttachment bool, since time.Time) (bool, error) {
    req, err := http.NewRequest("GET", "https://graph.microsoft.com/v1.0/me/mailFolders/inbox/messages?$top=10&$orderby=receivedDateTime%20desc&$select=receivedDateTime,subject,from,sender,hasAttachments", nil)
    if err != nil { return false, err }
    req.Header.Set("Accept", "application/json")
    resp, err := o.client.Do(req)
    if err != nil { return false, err }
    defer resp.Body.Close()
    if resp.StatusCode >= 300 {
        body, _ := io.ReadAll(resp.Body)
        return false, fmt.Errorf("graph api status %d: %s", resp.StatusCode, strings.TrimSpace(string(body)))
    }

    var data struct {
        Value []struct {
            ID string `json:"id"`
            ReceivedDateTime time.Time `json:"receivedDateTime"`
            Subject string `json:"subject"`
            From struct { EmailAddress struct { Address string `json:"address"` } `json:"emailAddress"` } `json:"from"`
            Sender struct { EmailAddress struct { Address string `json:"address"` } `json:"emailAddress"` } `json:"sender"`
            HasAttachments bool `json:"hasAttachments"`
        } `json:"value"`
    }
    if err := json.NewDecoder(resp.Body).Decode(&data); err != nil { return false, err }
    for _, m := range data.Value {
        if !m.ReceivedDateTime.After(since) { continue }
    if requireAttachment && !m.HasAttachments { continue }
    addr := m.From.EmailAddress.Address
    if addr == "" { addr = m.Sender.EmailAddress.Address }
    if from != "" && !strings.EqualFold(addr, from) { continue }
        if subjectContains != "" && !strings.Contains(strings.ToLower(m.Subject), strings.ToLower(subjectContains)) { continue }
        return true, nil
    }
    return false, nil
}

func (o *OutlookConnector) HasDraftEmailCreated(since time.Time) (bool, error) {
    req, err := http.NewRequest("GET", "https://graph.microsoft.com/v1.0/me/mailFolders/drafts/messages?$top=1&$orderby=createdDateTime%20desc&$select=id,createdDateTime", nil)
    if err != nil { return false, err }
    req.Header.Set("Accept", "application/json")
    resp, err := o.client.Do(req)
    if err != nil { return false, err }
    defer resp.Body.Close()
    if resp.StatusCode >= 300 {
        body, _ := io.ReadAll(resp.Body)
        return false, fmt.Errorf("drafts query failed: %d: %s", resp.StatusCode, strings.TrimSpace(string(body)))
    }
    var data struct { Value []struct { Created time.Time `json:"createdDateTime"` } `json:"value"` }
    if err := json.NewDecoder(resp.Body).Decode(&data); err != nil { return false, err }
    if len(data.Value) == 0 { return false, nil }
    return data.Value[0].Created.After(since), nil
}

func (o *OutlookConnector) SendMail(to, subject, body string) error {
    payload := map[string]interface{}{
        "message": map[string]interface{}{
            "subject": subject,
            "body": map[string]string{
                "contentType": "Text",
                "content": body,
            },
            "toRecipients": []map[string]map[string]string{
                {"emailAddress": {"address": to}},
            },
        },
        "saveToSentItems": true,
    }
    b, _ := json.Marshal(payload)
    req, err := http.NewRequest("POST", "https://graph.microsoft.com/v1.0/me/sendMail", bytes.NewReader(b))
    if err != nil { return err }
    req.Header.Set("Content-Type", "application/json")
    req.Header.Set("Accept", "application/json")
    resp, err := o.client.Do(req)
    if err != nil { return err }
    defer resp.Body.Close()
    if resp.StatusCode >= 300 {
        body, _ := io.ReadAll(resp.Body)
        return fmt.Errorf("sendMail failed: %d: %s", resp.StatusCode, strings.TrimSpace(string(body)))
    }
    return nil
}

func ExecuteOutlookAction(actionName string, params map[string]interface{}, token *oauth2.Token, lastChecked *time.Time) (bool, error) {
    conn := outlookConnectorFactory(token)
    switch actionName {
    case "email_from_user":
        since := time.Now().Add(-5 * time.Minute)
        if lastChecked != nil { since = *lastChecked }
        from, _ := params["from"].(string)
        if strings.TrimSpace(from) == "" { return false, fmt.Errorf("'from' parameter required") }
        return conn.HasNewMailWithFilters(from, "", false, since)
    case "email_with_subject":
        since := time.Now().Add(-5 * time.Minute)
        if lastChecked != nil { since = *lastChecked }
        subj, _ := params["subject_contains"].(string)
        if strings.TrimSpace(subj) == "" { return false, fmt.Errorf("'subject_contains' parameter required") }
        return conn.HasNewMailWithFilters("", subj, false, since)
    case "email_with_attachment":
        since := time.Now().Add(-5 * time.Minute)
        if lastChecked != nil { since = *lastChecked }
        return conn.HasNewMailWithFilters("", "", true, since)
    case "check_calendar_event":
        subject, _ := params["subject"].(string)
        dateStr, _ := params["date"].(string)
        date, err := time.Parse(time.RFC3339, dateStr)
        if err != nil { return false, fmt.Errorf("invalid date format, use RFC3339: %v", err) }
        return conn.CheckCalendarEvent(subject, date)
    case "check_unread_emails":
        count, err := conn.CheckUnreadEmails()
        if err != nil {
            return false, err
        }
        return count > 0, nil
    case "check_email_from_domain":
        domain, _ := params["domain"].(string)
        if strings.TrimSpace(domain) == "" { return false, fmt.Errorf("'domain' parameter required") }
        return conn.CheckEmailFromDomain(domain)
    case "new_contact", "new_contact_added":
        since := time.Now().Add(-5 * time.Minute)
        if lastChecked != nil { since = *lastChecked }
        return conn.HasNewContact(since)
    case "draft_email_created":
        since := time.Now().Add(-5 * time.Minute)
        if lastChecked != nil { since = *lastChecked }
        return conn.HasDraftEmailCreated(since)
    default:
        return false, fmt.Errorf("unknown Outlook action: %s", actionName)
    }
}

func ExecuteOutlookReaction(reactionName string, params map[string]interface{}, token *oauth2.Token) error {
    conn := outlookConnectorFactory(token)
    switch reactionName {
    case "send_outlook_email":
        to, _ := params["to"].(string)
        subject, _ := params["subject"].(string)
        body, _ := params["body"].(string)
        if to == "" || subject == "" || body == "" { return fmt.Errorf("missing to/subject/body") }
        return conn.SendMail(to, subject, body)
    case "create_calendar_event":
        subject, _ := params["subject"].(string)
        body, _ := params["body"].(string)
        startDatetime, _ := params["start_datetime"].(string)
        endDatetime, _ := params["end_datetime"].(string)
        if subject == "" || startDatetime == "" || endDatetime == "" { return fmt.Errorf("missing subject/start_datetime/end_datetime") }
        return conn.CreateEvent(subject, body, startDatetime, endDatetime)
    case "forward_email":
        emailID, _ := params["email_id"].(string)
        to, _ := params["to"].(string)
        if strings.TrimSpace(emailID) == "" {
            from, _ := params["from"].(string)
            subj, _ := params["subject_contains"].(string)
            id, err := conn.FindEmailID(from, subj)
            if err != nil { return err }
            if id == "" { return fmt.Errorf("no email found matching provided criteria") }
            emailID = id
        }
        if to == "" { return fmt.Errorf("missing to") }
        return conn.ForwardEmail(emailID, to)
    case "delete_email":
        emailID, _ := params["email_id"].(string)
        if strings.TrimSpace(emailID) == "" {
            from, _ := params["from"].(string)
            subj, _ := params["subject_contains"].(string)
            id, err := conn.FindEmailID(from, subj)
            if err != nil { return err }
            if id == "" { return fmt.Errorf("no email found matching provided criteria") }
            emailID = id
        }
        return conn.DeleteEmail(emailID)
    case "update_calendar_event":
        eventID, _ := params["event_id"].(string)
        subject, _ := params["subject"].(string)
        body, _ := params["body"].(string)
        startDatetime, _ := params["start_datetime"].(string)
        endDatetime, _ := params["end_datetime"].(string)
        if strings.TrimSpace(eventID) == "" {
            if strings.TrimSpace(subject) == "" { return fmt.Errorf("missing event identifier: provide event_id or subject") }
            id, err := conn.FindEventIDBySubject(subject)
            if err != nil { return err }
            if id == "" { return fmt.Errorf("no event found for subject") }
            eventID = id
        }
        var sPtr, bPtr, stPtr, enPtr *string
        if strings.TrimSpace(subject) != "" { sPtr = &subject }
        if strings.TrimSpace(body) != "" { bPtr = &body }
        if strings.TrimSpace(startDatetime) != "" { stPtr = &startDatetime }
        if strings.TrimSpace(endDatetime) != "" { enPtr = &endDatetime }
        return conn.UpdateCalendarEventFields(eventID, sPtr, bPtr, stPtr, enPtr)
    case "send_recurring_event":
        subject, _ := params["subject"].(string)
        body, _ := params["body"].(string)
        startDatetime, _ := params["start_datetime"].(string)
        endDatetime, _ := params["end_datetime"].(string)
        recurrencePattern, _ := params["recurrence_pattern"].(string)
        if subject == "" || startDatetime == "" || endDatetime == "" || recurrencePattern == "" { return fmt.Errorf("missing subject/start_datetime/end_datetime/recurrence_pattern") }
        return conn.SendRecurringEvent(subject, body, startDatetime, endDatetime, recurrencePattern)
    case "delete_contact":
        contactID, _ := params["contact_id"].(string)
        if strings.TrimSpace(contactID) == "" {
            name, _ := params["contact_name"].(string)
            email, _ := params["email"].(string)
            id, err := conn.FindContactID(name, email)
            if err != nil { return err }
            if id == "" { return fmt.Errorf("no contact found for provided name/email") }
            contactID = id
        }
        return conn.DeleteContact(contactID)
    case "update_contact":
        contactID, _ := params["contact_id"].(string)
        if strings.TrimSpace(contactID) == "" {
            name, _ := params["contact_name"].(string)
            email, _ := params["email"].(string)
            id, err := conn.FindContactID(name, email)
            if err != nil { return err }
            if id == "" { return fmt.Errorf("no contact found for provided name/email") }
            contactID = id
        }
        newName, _ := params["new_display_name"].(string)
        newEmail, _ := params["new_email"].(string)
        var namePtr, emailPtr *string
        if strings.TrimSpace(newName) != "" { namePtr = &newName }
        if strings.TrimSpace(newEmail) != "" { emailPtr = &newEmail }
        return conn.UpdateContact(contactID, namePtr, emailPtr)
    case "delete_calendar_event":
        eventID, _ := params["event_id"].(string)
        if strings.TrimSpace(eventID) == "" {
            subject, _ := params["subject"].(string)
            if strings.TrimSpace(subject) == "" { return fmt.Errorf("missing event identifier: provide event_id or subject") }
            id, err := conn.FindEventIDBySubject(subject)
            if err != nil { return err }
            if id == "" { return fmt.Errorf("no event found for subject") }
            eventID = id
        }
        return conn.DeleteCalendarEvent(eventID)
    default:
        return fmt.Errorf("unknown Outlook reaction: %s", reactionName)
    }
}

func (o *OutlookConnector) CreateEvent(subject, body, startISO, endISO string) error {
    payload := map[string]interface{}{
        "subject": subject,
        "body": map[string]string{
            "contentType": "Text",
            "content": body,
        },
        "start": map[string]string{
            "dateTime": strings.TrimSuffix(startISO, "Z"),
            "timeZone": "UTC",
        },
        "end": map[string]string{
            "dateTime": strings.TrimSuffix(endISO, "Z"),
            "timeZone": "UTC",
        },
    }
    b, _ := json.Marshal(payload)
    req, err := http.NewRequest("POST", "https://graph.microsoft.com/v1.0/me/events", bytes.NewReader(b))
    if err != nil { return err }
    req.Header.Set("Content-Type", "application/json")
    req.Header.Set("Accept", "application/json")
    resp, err := o.client.Do(req)
    if err != nil { return err }
    defer resp.Body.Close()
    if resp.StatusCode >= 300 {
        body, _ := io.ReadAll(resp.Body)
        return fmt.Errorf("create event failed: %d: %s", resp.StatusCode, strings.TrimSpace(string(body)))
    }
    return nil
}

func (o *OutlookConnector) CheckCalendarEvent(subject string, date time.Time) (bool, error) {
    req, err := http.NewRequest("GET", "https://graph.microsoft.com/v1.0/me/events?$filter=subject eq '"+subject+"' and start/dateTime ge '"+date.Format(time.RFC3339)+"'", nil)
    if err != nil {
        return false, err
    }
    req.Header.Set("Accept", "application/json")
    resp, err := o.client.Do(req)
    if err != nil {
        return false, err
    }
    defer resp.Body.Close()
    if resp.StatusCode >= 300 {
        body, _ := io.ReadAll(resp.Body)
        return false, fmt.Errorf("graph api status %d: %s", resp.StatusCode, strings.TrimSpace(string(body)))
    }

    var data struct {
        Value []struct {
            ID string `json:"id"`
        } `json:"value"`
    }
    if err := json.NewDecoder(resp.Body).Decode(&data); err != nil {
        return false, err
    }
    return len(data.Value) > 0, nil
}

func (o *OutlookConnector) CheckUnreadEmails() (int, error) {
    req, err := http.NewRequest("GET", "https://graph.microsoft.com/v1.0/me/mailFolders/inbox/messages?$filter=isRead eq false", nil)
    if err != nil {
        return 0, err
    }
    req.Header.Set("Accept", "application/json")
    resp, err := o.client.Do(req)
    if err != nil {
        return 0, err
    }
    defer resp.Body.Close()
    if resp.StatusCode >= 300 {
        body, _ := io.ReadAll(resp.Body)
        return 0, fmt.Errorf("graph api status %d: %s", resp.StatusCode, strings.TrimSpace(string(body)))
    }

    var data struct {
        Value []struct {
            ID string `json:"id"`
        } `json:"value"`
    }
    if err := json.NewDecoder(resp.Body).Decode(&data); err != nil {
        return 0, err
    }
    return len(data.Value), nil
}

func (o *OutlookConnector) CheckEmailFromDomain(domain string) (bool, error) {
    req, err := http.NewRequest("GET", "https://graph.microsoft.com/v1.0/me/mailFolders/inbox/messages?$top=10&$orderby=receivedDateTime%20desc&$select=from", nil)
    if err != nil {
        return false, err
    }
    req.Header.Set("Accept", "application/json")
    resp, err := o.client.Do(req)
    if err != nil {
        return false, err
    }
    defer resp.Body.Close()
    if resp.StatusCode >= 300 {
        body, _ := io.ReadAll(resp.Body)
        return false, fmt.Errorf("graph api status %d: %s", resp.StatusCode, strings.TrimSpace(string(body)))
    }

    var data struct {
        Value []struct {
            From struct {
                EmailAddress struct {
                    Address string `json:"address"`
                } `json:"emailAddress"`
            } `json:"from"`
        } `json:"value"`
    }
    if err := json.NewDecoder(resp.Body).Decode(&data); err != nil {
        return false, err
    }
    for _, m := range data.Value {
        if strings.HasSuffix(m.From.EmailAddress.Address, "@"+domain) {
            return true, nil
        }
    }
    return false, nil
}


func (o *OutlookConnector) ForwardEmail(emailID, to string) error {
    payload := map[string]interface{}{
        "toRecipients": []map[string]map[string]string{
            {"emailAddress": {"address": to}},
        },
    }
    b, _ := json.Marshal(payload)
    req, err := http.NewRequest("POST", fmt.Sprintf("https://graph.microsoft.com/v1.0/me/messages/%s/forward", emailID), bytes.NewReader(b))
    if err != nil {
        return err
    }
    req.Header.Set("Content-Type", "application/json")
    req.Header.Set("Accept", "application/json")
    resp, err := o.client.Do(req)
    if err != nil {
        return err
    }
    defer resp.Body.Close()
    if resp.StatusCode >= 300 {
        body, _ := io.ReadAll(resp.Body)
        return fmt.Errorf("forward email failed: %d: %s", resp.StatusCode, strings.TrimSpace(string(body)))
    }
    return nil
}

func (o *OutlookConnector) DeleteEmail(emailID string) error {
    req, err := http.NewRequest("DELETE", fmt.Sprintf("https://graph.microsoft.com/v1.0/me/messages/%s", emailID), nil)
    if err != nil {
        return err
    }
    req.Header.Set("Accept", "application/json")
    resp, err := o.client.Do(req)
    if err != nil {
        return err
    }
    defer resp.Body.Close()
    if resp.StatusCode >= 300 {
        body, _ := io.ReadAll(resp.Body)
        return fmt.Errorf("delete email failed: %d: %s", resp.StatusCode, strings.TrimSpace(string(body)))
    }
    return nil
}

func (o *OutlookConnector) DeleteCalendarEvent(eventID string) error {
    req, err := http.NewRequest("DELETE", fmt.Sprintf("https://graph.microsoft.com/v1.0/me/events/%s", eventID), nil)
    if err != nil { return err }
    req.Header.Set("Accept", "application/json")
    resp, err := o.client.Do(req)
    if err != nil { return err }
    defer resp.Body.Close()
    if resp.StatusCode >= 300 {
        body, _ := io.ReadAll(resp.Body)
        return fmt.Errorf("delete calendar event failed: %d: %s", resp.StatusCode, strings.TrimSpace(string(body)))
    }
    return nil
}

func (o *OutlookConnector) UpdateCalendarEvent(eventID, subject, body, startISO, endISO string) error {
    payload := map[string]interface{}{
        "subject": subject,
        "body": map[string]string{
            "contentType": "Text",
            "content": body,
        },
        "start": map[string]string{
            "dateTime": strings.TrimSuffix(startISO, "Z"),
            "timeZone": "UTC",
        },
        "end": map[string]string{
            "dateTime": strings.TrimSuffix(endISO, "Z"),
            "timeZone": "UTC",
        },
    }
    b, _ := json.Marshal(payload)
    req, err := http.NewRequest("PATCH", fmt.Sprintf("https://graph.microsoft.com/v1.0/me/events/%s", eventID), bytes.NewReader(b))
    if err != nil {
        return err
    }
    req.Header.Set("Content-Type", "application/json")
    req.Header.Set("Accept", "application/json")
    resp, err := o.client.Do(req)
    if err != nil {
        return err
    }
    defer resp.Body.Close()
    if resp.StatusCode >= 300 {
        body, _ := io.ReadAll(resp.Body)
        return fmt.Errorf("update calendar event failed: %d: %s", resp.StatusCode, strings.TrimSpace(string(body)))
    }
    return nil
}

// Update specific fields of an event; only non-nil fields are patched
func (o *OutlookConnector) UpdateCalendarEventFields(eventID string, subject, body, startISO, endISO *string) error {
    payload := map[string]interface{}{}
    if subject != nil && *subject != "" {
        payload["subject"] = *subject
    }
    if body != nil && *body != "" {
        payload["body"] = map[string]string{
            "contentType": "Text",
            "content":     *body,
        }
    }
    if startISO != nil && *startISO != "" {
        payload["start"] = map[string]string{
            "dateTime": strings.TrimSuffix(*startISO, "Z"),
            "timeZone": "UTC",
        }
    }
    if endISO != nil && *endISO != "" {
        payload["end"] = map[string]string{
            "dateTime": strings.TrimSuffix(*endISO, "Z"),
            "timeZone": "UTC",
        }
    }
    if len(payload) == 0 {
        return nil
    }
    b, _ := json.Marshal(payload)
    req, err := http.NewRequest("PATCH", fmt.Sprintf("https://graph.microsoft.com/v1.0/me/events/%s", eventID), bytes.NewReader(b))
    if err != nil { return err }
    req.Header.Set("Content-Type", "application/json")
    req.Header.Set("Accept", "application/json")
    resp, err := o.client.Do(req)
    if err != nil { return err }
    defer resp.Body.Close()
    if resp.StatusCode >= 300 {
        body, _ := io.ReadAll(resp.Body)
        return fmt.Errorf("update calendar event (partial) failed: %d: %s", resp.StatusCode, strings.TrimSpace(string(body)))
    }
    return nil
}

func (o *OutlookConnector) FindEmailID(from, subjectContains string) (string, error) {
    req, err := http.NewRequest("GET", "https://graph.microsoft.com/v1.0/me/mailFolders/inbox/messages?$top=25&$orderby=receivedDateTime%20desc&$select=id,subject,from,sender", nil)
    if err != nil { return "", err }
    req.Header.Set("Accept", "application/json")
    resp, err := o.client.Do(req)
    if err != nil { return "", err }
    defer resp.Body.Close()
    if resp.StatusCode >= 300 {
        body, _ := io.ReadAll(resp.Body)
        return "", fmt.Errorf("graph api status %d: %s", resp.StatusCode, strings.TrimSpace(string(body)))
    }
    var data struct {
        Value []struct {
            ID      string `json:"id"`
            Subject string `json:"subject"`
            From    struct { EmailAddress struct { Address string `json:"address"` } `json:"emailAddress"` } `json:"from"`
            Sender  struct { EmailAddress struct { Address string `json:"address"` } `json:"emailAddress"` } `json:"sender"`
        } `json:"value"`
    }
    if err := json.NewDecoder(resp.Body).Decode(&data); err != nil { return "", err }
    for _, m := range data.Value {
        addr := m.From.EmailAddress.Address
        if addr == "" { addr = m.Sender.EmailAddress.Address }
        if strings.TrimSpace(from) != "" && !strings.EqualFold(addr, from) { continue }
        if strings.TrimSpace(subjectContains) != "" && !strings.Contains(strings.ToLower(m.Subject), strings.ToLower(subjectContains)) { continue }
        return m.ID, nil
    }
    return "", nil
}

func (o *OutlookConnector) FindEventIDBySubject(subject string) (string, error) {
    // Use contains filter to be more flexible
    // Note: URL encoding handled by net/http when using Query, but we'll embed a simple query
    req, err := http.NewRequest("GET", "https://graph.microsoft.com/v1.0/me/events?$top=10&$orderby=lastModifiedDateTime%20desc&$select=id,subject", nil)
    if err != nil { return "", err }
    req.Header.Set("Accept", "application/json")
    resp, err := o.client.Do(req)
    if err != nil { return "", err }
    defer resp.Body.Close()
    if resp.StatusCode >= 300 {
        body, _ := io.ReadAll(resp.Body)
        return "", fmt.Errorf("graph api status %d: %s", resp.StatusCode, strings.TrimSpace(string(body)))
    }
    var data struct {
        Value []struct {
            ID      string `json:"id"`
            Subject string `json:"subject"`
        } `json:"value"`
    }
    if err := json.NewDecoder(resp.Body).Decode(&data); err != nil { return "", err }
    for _, e := range data.Value {
        if strings.EqualFold(e.Subject, subject) || strings.Contains(strings.ToLower(e.Subject), strings.ToLower(subject)) {
            return e.ID, nil
        }
    }
    return "", nil
}

func (o *OutlookConnector) FindContactID(name, email string) (string, error) {
    req, err := http.NewRequest("GET", "https://graph.microsoft.com/v1.0/me/contacts?$top=50&$select=id,displayName,emailAddresses", nil)
    if err != nil { return "", err }
    req.Header.Set("Accept", "application/json")
    resp, err := o.client.Do(req)
    if err != nil { return "", err }
    defer resp.Body.Close()
    if resp.StatusCode >= 300 {
        body, _ := io.ReadAll(resp.Body)
        return "", fmt.Errorf("graph api status %d: %s", resp.StatusCode, strings.TrimSpace(string(body)))
    }
    var data struct {
        Value []struct {
            ID          string `json:"id"`
            DisplayName string `json:"displayName"`
            EmailAddrs  []struct{ Address string `json:"address"` } `json:"emailAddresses"`
        } `json:"value"`
    }
    if err := json.NewDecoder(resp.Body).Decode(&data); err != nil { return "", err }
    lowerName := strings.ToLower(strings.TrimSpace(name))
    lowerEmail := strings.ToLower(strings.TrimSpace(email))
    for _, c := range data.Value {
        if lowerName != "" && strings.Contains(strings.ToLower(c.DisplayName), lowerName) {
            return c.ID, nil
        }
        if lowerEmail != "" {
            for _, ea := range c.EmailAddrs {
                if strings.EqualFold(ea.Address, lowerEmail) { return c.ID, nil }
            }
        }
    }
    return "", nil
}

func (o *OutlookConnector) SendRecurringEvent(subject, body, startISO, endISO, recurrencePattern string) error {
    payload := map[string]interface{}{
        "subject": subject,
        "body": map[string]string{
            "contentType": "Text",
            "content": body,
        },
        "start": map[string]string{
            "dateTime": strings.TrimSuffix(startISO, "Z"),
            "timeZone": "UTC",
        },
        "end": map[string]string{
            "dateTime": strings.TrimSuffix(endISO, "Z"),
            "timeZone": "UTC",
        },
        "recurrence": map[string]interface{}{
            "pattern": map[string]string{
                "type": recurrencePattern,
            },
            "range": map[string]string{
                "type": "endDate",
                "startDate": strings.Split(startISO, "T")[0],
                "endDate": strings.Split(endISO, "T")[0],
            },
        },
    }
    b, _ := json.Marshal(payload)
    req, err := http.NewRequest("POST", "https://graph.microsoft.com/v1.0/me/events", bytes.NewReader(b))
    if err != nil {
        return err
    }
    req.Header.Set("Content-Type", "application/json")
    req.Header.Set("Accept", "application/json")
    resp, err := o.client.Do(req)
    if err != nil {
        return err
    }
    defer resp.Body.Close()
    if resp.StatusCode >= 300 {
        body, _ := io.ReadAll(resp.Body)
        return fmt.Errorf("send recurring event failed: %d: %s", resp.StatusCode, strings.TrimSpace(string(body)))
    }
    return nil
}

func (o *OutlookConnector) GetContacts() ([]map[string]interface{}, error) {
    req, err := http.NewRequest("GET", "https://graph.microsoft.com/v1.0/me/contacts", nil)
    if err != nil {
        return nil, err
    }
    req.Header.Set("Accept", "application/json")
    resp, err := o.client.Do(req)
    if err != nil {
        return nil, err
    }
    defer resp.Body.Close()
    fmt.Printf("Requesting contacts: %s\n", req.URL.String())
    fmt.Printf("Response status: %d\n", resp.StatusCode)
    if resp.StatusCode >= 300 {
        body, _ := io.ReadAll(resp.Body)
        fmt.Printf("Error response: %s\n", string(body))
    }

    var data struct {
        Value []map[string]interface{} `json:"value"`
    }
    if err := json.NewDecoder(resp.Body).Decode(&data); err != nil {
        return nil, err
    }
    return data.Value, nil
}

func (o *OutlookConnector) HasNewContact(since time.Time) (bool, error) {
    req, err := http.NewRequest("GET", "https://graph.microsoft.com/v1.0/me/contacts?$top=10&$orderby=createdDateTime%20desc&$select=id,createdDateTime", nil)
    if err != nil { return false, err }
    req.Header.Set("Accept", "application/json")
    resp, err := o.client.Do(req)
    if err != nil { return false, err }
    defer resp.Body.Close()
    if resp.StatusCode >= 300 {
        body, _ := io.ReadAll(resp.Body)
        return false, fmt.Errorf("contacts query failed: %d: %s", resp.StatusCode, strings.TrimSpace(string(body)))
    }
    var data struct {
        Value []struct {
            ID string `json:"id"`
            Created string `json:"createdDateTime"`
        } `json:"value"`
    }
    if err := json.NewDecoder(resp.Body).Decode(&data); err != nil { return false, err }
    if len(data.Value) == 0 { return false, nil }
    // Allow a small negative skew to avoid boundary misses when lastChecked is close
    margin := 2 * time.Second
    for _, it := range data.Value {
        // Try RFC3339 with fractional seconds first
        if t, err := time.Parse(time.RFC3339Nano, it.Created); err == nil {
            if t.After(since.Add(-margin)) { return true, nil }
            continue
        }
        if t, err := time.Parse(time.RFC3339, it.Created); err == nil {
            if t.After(since.Add(-margin)) { return true, nil }
        }
    }
    return false, nil
}

func (o *OutlookConnector) DeleteContact(contactID string) error {
    req, err := http.NewRequest("DELETE", fmt.Sprintf("https://graph.microsoft.com/v1.0/me/contacts/%s", contactID), nil)
    if err != nil { return err }
    req.Header.Set("Accept", "application/json")
    resp, err := o.client.Do(req)
    if err != nil { return err }
    defer resp.Body.Close()
    if resp.StatusCode >= 300 {
        body, _ := io.ReadAll(resp.Body)
        return fmt.Errorf("delete contact failed: %d: %s", resp.StatusCode, strings.TrimSpace(string(body)))
    }
    return nil
}

func (o *OutlookConnector) UpdateContact(contactID string, newDisplayName, newEmail *string) error {
    payload := map[string]interface{}{}
    if newDisplayName != nil && *newDisplayName != "" { payload["displayName"] = *newDisplayName }
    if newEmail != nil && *newEmail != "" {
        payload["emailAddresses"] = []map[string]string{{"address": *newEmail}}
    }
    if len(payload) == 0 { return nil }
    b, _ := json.Marshal(payload)
    req, err := http.NewRequest("PATCH", fmt.Sprintf("https://graph.microsoft.com/v1.0/me/contacts/%s", contactID), bytes.NewReader(b))
    if err != nil { return err }
    req.Header.Set("Content-Type", "application/json")
    req.Header.Set("Accept", "application/json")
    resp, err := o.client.Do(req)
    if err != nil { return err }
    defer resp.Body.Close()
    if resp.StatusCode >= 300 {
        body, _ := io.ReadAll(resp.Body)
        return fmt.Errorf("update contact failed: %d: %s", resp.StatusCode, strings.TrimSpace(string(body)))
    }
    return nil
}


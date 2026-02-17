package connectors

import (
    "fmt"
    "time"
)

type TimerConnector struct{}

func NewTimerConnector() *TimerConnector {
	return &TimerConnector{}
}

type TimerEvent struct {
	TriggerTime time.Time `json:"trigger_time"`
	EventType   string    `json:"event_type"`
}

func (t *TimerConnector) CheckDailyTrigger(hour, minute int, lastTrigger time.Time) bool {
	now := time.Now()
	today := time.Date(now.Year(), now.Month(), now.Day(), hour, minute, 0, 0, now.Location())
	
	if now.After(today) && lastTrigger.Before(today) {
		return true
	}
	
	return false
}

func (t *TimerConnector) CheckWeeklyTrigger(weekday time.Weekday, hour, minute int, lastTrigger time.Time) bool {
	now := time.Now()
	
	daysSince := int(now.Weekday() - weekday)
	if daysSince < 0 {
		daysSince += 7
	}
	
	targetDate := now.AddDate(0, 0, -daysSince)
	targetTime := time.Date(targetDate.Year(), targetDate.Month(), targetDate.Day(), hour, minute, 0, 0, now.Location())
	
	if now.After(targetTime) && lastTrigger.Before(targetTime) {
		return true
	}
	
	return false
}

func (t *TimerConnector) CheckMonthlyTrigger(day, hour, minute int, lastTrigger time.Time) bool {
	now := time.Now()
	
	targetTime := time.Date(now.Year(), now.Month(), day, hour, minute, 0, 0, now.Location())
	
	if targetTime.Month() != now.Month() {
		lastDay := time.Date(now.Year(), now.Month()+1, 0, hour, minute, 0, 0, now.Location()).Day()
		targetTime = time.Date(now.Year(), now.Month(), lastDay, hour, minute, 0, 0, now.Location())
	}
	
	if now.After(targetTime) && lastTrigger.Before(targetTime) {
		return true
	}
	
	return false
}

func asInt(v interface{}) (int, bool) {
    switch x := v.(type) {
    case int:
        return x, true
    case int64:
        return int(x), true
    case float64:
        return int(x), true
    case float32:
        return int(x), true
    case string:
        return 0, false
    default:
        return 0, false
    }
}

func (t *TimerConnector) CheckTimeBasedTrigger(triggerType string, params map[string]interface{}, lastTrigger time.Time) bool {
    switch triggerType {
    case "daily":
        hour, _ := asInt(params["hour"])
        minute, _ := asInt(params["minute"])
        return t.CheckDailyTrigger(hour, minute, lastTrigger)
        
    case "weekly":
        weekday, _ := asInt(params["weekday"])
        hour, _ := asInt(params["hour"])
        minute, _ := asInt(params["minute"])
        return t.CheckWeeklyTrigger(time.Weekday(weekday), hour, minute, lastTrigger)
        
    case "monthly":
        day, _ := asInt(params["day"])
        hour, _ := asInt(params["hour"])
        minute, _ := asInt(params["minute"])
        return t.CheckMonthlyTrigger(day, hour, minute, lastTrigger)
        
    default:
        return false
    }
}

func (t *TimerConnector) SendNotification(message string) error {
	fmt.Printf("Timer notification: %s\n", message)
	return nil
}

func (t *TimerConnector) LogEvent(event string) error {
	fmt.Printf("Timer event logged: %s\n", event)
	return nil
}

func ExecuteTimerAction(actionName string, params map[string]interface{}, lastTrigger time.Time) (bool, error) {
    connector := NewTimerConnector()
    
    switch actionName {
    case "daily_trigger":
        hour, _ := asInt(params["hour"])
        minute, _ := asInt(params["minute"])
        return connector.CheckDailyTrigger(hour, minute, lastTrigger), nil
        
    case "weekly_trigger":
        weekday, _ := asInt(params["weekday"])
        hour, _ := asInt(params["hour"])
        minute, _ := asInt(params["minute"])
        return connector.CheckWeeklyTrigger(time.Weekday(weekday), hour, minute, lastTrigger), nil
        
    case "monthly_trigger":
        day, _ := asInt(params["day"])
        hour, _ := asInt(params["hour"])
        minute, _ := asInt(params["minute"])
        return connector.CheckMonthlyTrigger(day, hour, minute, lastTrigger), nil
        
    default:
        return false, fmt.Errorf("unknown Timer action: %s", actionName)
    }
}

func ExecuteTimerReaction(reactionName string, params map[string]interface{}) error {
	connector := NewTimerConnector()
	
	message, _ := params["message"].(string)
	event, _ := params["event"].(string)
	
	switch reactionName {
	case "send_notification":
		if message == "" {
			message = "Timer triggered"
		}
		return connector.SendNotification(message)
		
	case "log_event":
		if event == "" {
			event = "Timer event"
		}
		return connector.LogEvent(event)
		
	default:
		return fmt.Errorf("unknown Timer reaction: %s", reactionName)
	}
}

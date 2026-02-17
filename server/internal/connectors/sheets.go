package connectors

import (
	"context"
	"fmt"
	"log"
	"strconv"
	"time"
    "strings"

	"golang.org/x/oauth2"
	"golang.org/x/oauth2/google"
	"google.golang.org/api/sheets/v4"
	"google.golang.org/api/option"
)

type SheetsConnector struct {
	service *sheets.Service
}

func NewSheetsConnector(token *oauth2.Token) (*SheetsConnector, error) {
	ctx := context.Background()
	
	config := &oauth2.Config{
		ClientID:     "YOUR_GOOGLE_CLIENT_ID",
		ClientSecret: "YOUR_GOOGLE_CLIENT_SECRET",
		RedirectURL:  "http://localhost:8082/auth/google/callback",
		Scopes: []string{
			sheets.SpreadsheetsScope,
		},
		Endpoint: google.Endpoint,
	}

	tokenSource := config.TokenSource(ctx, token)

	service, err := sheets.NewService(ctx, option.WithTokenSource(tokenSource))
	if err != nil {
		return nil, fmt.Errorf("failed to create Sheets service: %v", err)
	}

	return &SheetsConnector{
		service: service,
	}, nil
}

type SheetData struct {
	SpreadsheetID string                 `json:"spreadsheet_id"`
	SheetName     string                 `json:"sheet_name"`
	Range         string                 `json:"range"`
	Values        [][]interface{}        `json:"values"`
	LastModified  time.Time              `json:"last_modified"`
}

func (s *SheetsConnector) CheckCellChange(spreadsheetID, rangeStr, lastValue string) (*SheetData, error) {
	resp, err := s.service.Spreadsheets.Values.Get(spreadsheetID, rangeStr).Do()
	if err != nil {
		return nil, fmt.Errorf("failed to get cell value: %v", err)
	}

	if len(resp.Values) == 0 || len(resp.Values[0]) == 0 {
		return nil, nil
	}

	currentValue := fmt.Sprintf("%v", resp.Values[0][0])
	if currentValue == lastValue {
		return nil, nil
	}

	return &SheetData{
		SpreadsheetID: spreadsheetID,
		Range:         rangeStr,
		Values:        resp.Values,
		LastModified:  time.Now(),
	}, nil
}

func (s *SheetsConnector) CheckNewRow(spreadsheetID, sheetName, lastRow string) (*SheetData, error) {
	rangeStr := fmt.Sprintf("%s!A:Z", sheetName)
	resp, err := s.service.Spreadsheets.Values.Get(spreadsheetID, rangeStr).Do()
	if err != nil {
		return nil, fmt.Errorf("failed to get sheet data: %v", err)
	}

	if len(resp.Values) == 0 {
		return nil, nil
	}

	currentRowCount := len(resp.Values)
	lastRowCount, _ := strconv.Atoi(lastRow)

	if currentRowCount > lastRowCount {
		newRow := resp.Values[currentRowCount-1]
		return &SheetData{
			SpreadsheetID: spreadsheetID,
			SheetName:     sheetName,
			Range:         fmt.Sprintf("%s!%d:%d", sheetName, currentRowCount, currentRowCount),
			Values:        [][]interface{}{newRow},
			LastModified:  time.Now(),
		}, nil
	}

	return nil, nil
}

func (s *SheetsConnector) CheckSheetCreated(spreadsheetID string, lastCount int) (*SheetData, error) {
    spreadsheet, err := s.service.Spreadsheets.Get(spreadsheetID).Do()
    if err != nil {
        return nil, fmt.Errorf("failed to get spreadsheet: %v", err)
    }
    current := 0
    if spreadsheet != nil && spreadsheet.Sheets != nil {
        current = len(spreadsheet.Sheets)
    }
    if current > lastCount {
        return &SheetData{
            SpreadsheetID: spreadsheetID,
            LastModified:  time.Now(),
        }, nil
    }
    return nil, nil
}

func (s *SheetsConnector) UpdateCell(spreadsheetID, rangeStr, value string) error {
	values := [][]interface{}{
		{value},
	}

	valueRange := &sheets.ValueRange{
		Values: values,
	}

	_, err := s.service.Spreadsheets.Values.Update(spreadsheetID, rangeStr, valueRange).
		ValueInputOption("RAW").
		Do()

	if err != nil {
		return fmt.Errorf("failed to update cell: %v", err)
	}

	log.Printf("Updated cell %s in spreadsheet %s with value: %s", rangeStr, spreadsheetID, value)
	return nil
}

func (s *SheetsConnector) AppendRow(spreadsheetID, sheetName string, values []interface{}) error {
	valueRange := &sheets.ValueRange{
		Values: [][]interface{}{values},
	}

	rangeStr := fmt.Sprintf("%s!A:Z", sheetName)
	_, err := s.service.Spreadsheets.Values.Append(spreadsheetID, rangeStr, valueRange).
		ValueInputOption("RAW").
		Do()

	if err != nil {
		return fmt.Errorf("failed to append row: %v", err)
	}

	log.Printf("Appended row to sheet %s in spreadsheet %s", sheetName, spreadsheetID)
	return nil
}

func (s *SheetsConnector) DeleteRow(spreadsheetID, sheetName string, rowIndex int) error {
	spreadsheet, err := s.service.Spreadsheets.Get(spreadsheetID).Do()
	if err != nil {
		return fmt.Errorf("failed to get spreadsheet: %v", err)
	}

	var sheetID int64
	for _, sheet := range spreadsheet.Sheets {
		if sheet.Properties.Title == sheetName {
			sheetID = sheet.Properties.SheetId
			break
		}
	}

	request := &sheets.Request{
		DeleteDimension: &sheets.DeleteDimensionRequest{
			Range: &sheets.DimensionRange{
				SheetId:    sheetID,
				Dimension:  "ROWS",
				StartIndex: int64(rowIndex - 1),
				EndIndex:   int64(rowIndex),
			},
		},
	}

	batchRequest := &sheets.BatchUpdateSpreadsheetRequest{
		Requests: []*sheets.Request{request},
	}

	_, err = s.service.Spreadsheets.BatchUpdate(spreadsheetID, batchRequest).Do()
	if err != nil {
		return fmt.Errorf("failed to delete row: %v", err)
	}

	log.Printf("Deleted row %d from sheet %s in spreadsheet %s", rowIndex, sheetName, spreadsheetID)
	return nil
}

func (s *SheetsConnector) ClearRange(spreadsheetID, rangeStr string) error {
	clearRequest := &sheets.ClearValuesRequest{}

	_, err := s.service.Spreadsheets.Values.Clear(spreadsheetID, rangeStr, clearRequest).Do()
	if err != nil {
		return fmt.Errorf("failed to clear range: %v", err)
	}

	log.Printf("Cleared range %s in spreadsheet %s", rangeStr, spreadsheetID)
	return nil
}

func (s *SheetsConnector) CreateSheet(spreadsheetID, sheetName string) error {
	request := &sheets.Request{
		AddSheet: &sheets.AddSheetRequest{
			Properties: &sheets.SheetProperties{
				Title: sheetName,
			},
		},
	}

	batchUpdateRequest := &sheets.BatchUpdateSpreadsheetRequest{
		Requests: []*sheets.Request{request},
	}

	_, err := s.service.Spreadsheets.BatchUpdate(spreadsheetID, batchUpdateRequest).Do()
	if err != nil {
		return fmt.Errorf("failed to create sheet: %v", err)
	}

	log.Printf("Created sheet %s in spreadsheet %s", sheetName, spreadsheetID)
	return nil
}

type SheetsActionParams struct {
	SpreadsheetID string `json:"spreadsheet_id"`
	Range         string `json:"range"`
	LastValue     string `json:"last_value,omitempty"`
	LastRow       string `json:"last_row,omitempty"`
	SheetName     string `json:"sheet_name"`
}

type SheetsReactionParams struct {
	SpreadsheetID string        `json:"spreadsheet_id"`
	Range         string        `json:"range"`
	Value         string        `json:"value"`
	SheetName     string        `json:"sheet_name"`
	Values        []interface{} `json:"values"`
}

func ExecuteSheetsAction(actionName string, params map[string]interface{}, token *oauth2.Token) (bool, error) {
	connector, err := NewSheetsConnector(token)
	if err != nil {
		return false, fmt.Errorf("failed to create Sheets connector: %v", err)
	}

	spreadsheetID, ok := params["spreadsheet_id"].(string)
	if !ok {
		return false, fmt.Errorf("spreadsheet_id parameter required")
	}

    switch actionName {
    case "cell_change":
		rangeStr, ok := params["range"].(string)
		if !ok {
			return false, fmt.Errorf("range parameter required")
		}

		lastValue, _ := params["last_value"].(string)
		data, err := connector.CheckCellChange(spreadsheetID, rangeStr, lastValue)
		if err != nil {
			return false, err
		}
		return data != nil, nil
    
    case "sheet_created":
        // last_sheet_count can be number or string
        lastCount := 0
        if v, ok := params["last_sheet_count"].(float64); ok {
            lastCount = int(v)
        } else if sCount, ok := params["last_sheet_count"].(string); ok {
            if n, err := strconv.Atoi(sCount); err == nil { lastCount = n }
        }
        data, err := connector.CheckSheetCreated(spreadsheetID, lastCount)
        if err != nil { return false, err }
        if data != nil {
            // update last_sheet_count if map is mutable
            params["last_sheet_count"] = lastCount + 1
            return true, nil
        }
        return false, nil

	default:
		return false, fmt.Errorf("unknown Sheets action: %s", actionName)
	}
}

func ExecuteSheetsReaction(reactionName string, params map[string]interface{}, token *oauth2.Token) error {
	connector, err := NewSheetsConnector(token)
	if err != nil {
		return fmt.Errorf("failed to create Sheets connector: %v", err)
	}

	spreadsheetID, ok := params["spreadsheet_id"].(string)
	if !ok {
		return fmt.Errorf("spreadsheet_id parameter required")
	}

	switch reactionName {
	case "update_cell":
		rangeStr, ok := params["range"].(string)
		if !ok {
			return fmt.Errorf("range parameter required")
		}

		value, ok := params["value"].(string)
		if !ok {
			return fmt.Errorf("value parameter required")
		}

		return connector.UpdateCell(spreadsheetID, rangeStr, value)

    case "append_row":
		sheetName, ok := params["sheet_name"].(string)
		if !ok {
			return fmt.Errorf("sheet_name parameter required")
		}

        var valuesInterface []interface{}
        if vs, ok := params["values"].([]interface{}); ok {
            valuesInterface = vs
        } else if s, ok := params["values"].(string); ok {
            if s == "" {
                return fmt.Errorf("values parameter required")
            }
            var out []interface{}
            cur := ""
            for i := 0; i < len(s); i++ {
                if s[i] == ',' {
                    if len(cur) > 0 {
                        out = append(out, strings.TrimSpace(cur))
                        cur = ""
                    } else {
                        out = append(out, "")
                    }
                } else {
                    cur += string(s[i])
                }
            }
            if cur != "" || len(out) == 0 {
                out = append(out, strings.TrimSpace(cur))
            }
            valuesInterface = out
        } else {
            return fmt.Errorf("values parameter required")
        }

		return connector.AppendRow(spreadsheetID, sheetName, valuesInterface)

	case "create_sheet":
		sheetName, ok := params["sheet_name"].(string)
		if !ok {
			return fmt.Errorf("sheet_name parameter required")
		}

		return connector.CreateSheet(spreadsheetID, sheetName)

	case "delete_row":
		sheetName, ok := params["sheet_name"].(string)
		if !ok {
			return fmt.Errorf("sheet_name parameter required")
		}

		rowIndex, ok := params["row_index"].(float64)
		if !ok {
			return fmt.Errorf("row_index parameter required")
		}

		return connector.DeleteRow(spreadsheetID, sheetName, int(rowIndex))

	case "clear_range":
		rangeStr, ok := params["range"].(string)
		if !ok {
			return fmt.Errorf("range parameter required")
		}

		return connector.ClearRange(spreadsheetID, rangeStr)

	default:
		return fmt.Errorf("unknown Sheets reaction: %s", reactionName)
	}
}

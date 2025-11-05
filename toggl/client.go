package toggl

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"time"
)

const baseURL = "https://api.track.toggl.com/api/v9"

type Client struct {
	apiToken   string
	httpClient *http.Client
}

type TimeEntry struct {
	ID          int64     `json:"id"`
	WorkspaceID int64     `json:"workspace_id"`
	ProjectID   *int64    `json:"project_id"`
	Description string    `json:"description"`
	Start       time.Time `json:"start"`
	Stop        *time.Time `json:"stop"`
	Duration    int64     `json:"duration"`
	Tags        []string  `json:"tags"`
	At          time.Time `json:"at"`
}

type Project struct {
	ID     int64  `json:"id"`
	Name   string `json:"name"`
	Color  string `json:"color"`
	Active bool   `json:"active"`
}

func NewClient(apiToken string) *Client {
	return &Client{
		apiToken: apiToken,
		httpClient: &http.Client{
			Timeout: 10 * time.Second,
		},
	}
}

func (c *Client) doRequest(method, path string, body io.Reader) (*http.Response, error) {
	req, err := http.NewRequest(method, baseURL+path, body)
	if err != nil {
		return nil, err
	}

	req.SetBasicAuth(c.apiToken, "api_token")
	req.Header.Set("Content-Type", "application/json")

	return c.httpClient.Do(req)
}

func (c *Client) GetCurrentTimeEntry() (*TimeEntry, error) {
	resp, err := c.doRequest("GET", "/me/time_entries/current", nil)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode == 404 {
		return nil, nil // No running timer
	}

	if resp.StatusCode != 200 {
		body, _ := io.ReadAll(resp.Body)
		return nil, fmt.Errorf("API error: %d - %s", resp.StatusCode, string(body))
	}

	var entry TimeEntry
	if err := json.NewDecoder(resp.Body).Decode(&entry); err != nil {
		return nil, err
	}

	return &entry, nil
}

func (c *Client) GetTimeEntries(startDate, endDate time.Time) ([]TimeEntry, error) {
	path := fmt.Sprintf("/me/time_entries?start_date=%s&end_date=%s",
		startDate.Format(time.RFC3339),
		endDate.Format(time.RFC3339))

	resp, err := c.doRequest("GET", path, nil)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != 200 {
		body, _ := io.ReadAll(resp.Body)
		return nil, fmt.Errorf("API error: %d - %s", resp.StatusCode, string(body))
	}

	var entries []TimeEntry
	if err := json.NewDecoder(resp.Body).Decode(&entries); err != nil {
		return nil, err
	}

	return entries, nil
}

func (c *Client) GetTodayEntries() ([]TimeEntry, error) {
	now := time.Now().UTC()
	startOfDay := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, time.UTC)
	endOfDay := startOfDay.Add(24 * time.Hour)

	return c.GetTimeEntries(startOfDay, endOfDay)
}

func (c *Client) StopTimeEntry(workspaceID, timeEntryID int64) error {
	path := fmt.Sprintf("/workspaces/%d/time_entries/%d/stop", workspaceID, timeEntryID)

	resp, err := c.doRequest("PATCH", path, nil)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	if resp.StatusCode != 200 {
		body, _ := io.ReadAll(resp.Body)
		return fmt.Errorf("API error: %d - %s", resp.StatusCode, string(body))
	}

	return nil
}

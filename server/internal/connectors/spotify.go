package connectors

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
    "strconv"
	"strings"

	"golang.org/x/oauth2"
)

type SpotifyConnector struct {
	client *http.Client
	token  *oauth2.Token
}

func NewSpotifyConnector(token *oauth2.Token) (*SpotifyConnector, error) {
	ctx := context.Background()
	config := &oauth2.Config{
		ClientID:     "",
		ClientSecret: "",
		Endpoint: oauth2.Endpoint{
			TokenURL: "https://accounts.spotify.com/api/token",
		},
	}
	
	tokenSource := config.TokenSource(ctx, token)
	client := oauth2.NewClient(ctx, tokenSource)

	return &SpotifyConnector{
		client: client,
		token:  token,
	}, nil
}

type SpotifyTrack struct {
	ID       string `json:"id"`
	Name     string `json:"name"`
	Artists  []struct {
		Name string `json:"name"`
	} `json:"artists"`
	Album struct {
		Name string `json:"name"`
	} `json:"album"`
	Duration int `json:"duration_ms"`
}

type SpotifyPlaybackState struct {
	IsPlaying    bool        `json:"is_playing"`
	Item         SpotifyTrack `json:"item"`
	ProgressMs   int         `json:"progress_ms"`
	Timestamp    int64       `json:"timestamp"`
}

type SpotifyPlaylist struct {
	ID          string `json:"id"`
	Name        string `json:"name"`
	Description string `json:"description"`
	Public      bool   `json:"public"`
	Tracks      struct {
		Total int `json:"total"`
	} `json:"tracks"`
}

func (s *SpotifyConnector) CheckTrackStarted(lastTrackID string) (*SpotifyTrack, error) {
	state, err := s.getCurrentPlaybackState()
	if err != nil {
		return nil, err
	}

	if state.Item.ID != "" && state.Item.ID != lastTrackID && state.IsPlaying {
		return &state.Item, nil
	}

	return nil, nil
}

func (s *SpotifyConnector) CheckPlaybackPaused() (bool, error) {
	state, err := s.getCurrentPlaybackState()
	if err != nil {
		return false, err
	}

	return !state.IsPlaying, nil
}

func (s *SpotifyConnector) CheckPlaylistUpdated(playlistID string, lastTrackCount int) (bool, int, error) {
    playlist, err := s.getPlaylist(playlistID)
    if err != nil {
        return false, 0, err
    }

    changed := playlist.Tracks.Total != lastTrackCount
    return changed, playlist.Tracks.Total, nil
}

func (s *SpotifyConnector) CheckTrackLiked(lastTrackID string) (*SpotifyTrack, error) {
    url := "https://api.spotify.com/v1/me/tracks?limit=1"
    req, err := http.NewRequest("GET", url, nil)
    if err != nil {
        return nil, err
    }
    resp, err := s.client.Do(req)
    if err != nil {
        return nil, err
    }
    defer resp.Body.Close()
    if resp.StatusCode != 200 {
        body, _ := io.ReadAll(resp.Body)
        return nil, fmt.Errorf("spotify API error: %s", string(body))
    }

    var payload struct {
        Items []struct {
            Track SpotifyTrack `json:"track"`
        } `json:"items"`
    }
    if err := json.NewDecoder(resp.Body).Decode(&payload); err != nil {
        return nil, err
    }
    if len(payload.Items) == 0 {
        return nil, nil
    }
    top := payload.Items[0].Track
    if top.ID != "" && top.ID != lastTrackID {
        return &top, nil
    }
    return nil, nil
}

func (s *SpotifyConnector) PlayTrack(trackID string) error {
	url := "https://api.spotify.com/v1/me/player/play"
	
	body := map[string]interface{}{
		"uris": []string{fmt.Sprintf("spotify:track:%s", trackID)},
	}
	
	return s.makeRequest("PUT", url, body)
}

func (s *SpotifyConnector) AddToPlaylist(playlistID, trackID string) error {
	url := fmt.Sprintf("https://api.spotify.com/v1/playlists/%s/tracks", playlistID)
	
	body := map[string]interface{}{
		"uris": []string{fmt.Sprintf("spotify:track:%s", trackID)},
	}
	
	return s.makeRequest("POST", url, body)
}

func (s *SpotifyConnector) SkipTrack() error {
	url := "https://api.spotify.com/v1/me/player/next"
	return s.makeRequest("POST", url, nil)
}

func (s *SpotifyConnector) SetVolume(volumePercent int) error {
	if volumePercent < 0 || volumePercent > 100 {
		return fmt.Errorf("volume must be between 0 and 100")
	}
	
	url := fmt.Sprintf("https://api.spotify.com/v1/me/player/volume?volume_percent=%d", volumePercent)
	return s.makeRequest("PUT", url, nil)
}

func (s *SpotifyConnector) PlayPlaylist(playlistID string) error {
	url := "https://api.spotify.com/v1/me/player/play"
	
	body := map[string]interface{}{
		"context_uri": fmt.Sprintf("spotify:playlist:%s", playlistID),
	}
	
	return s.makeRequest("PUT", url, body)
}

func (s *SpotifyConnector) FollowArtist(artistID string) error {
    url := "https://api.spotify.com/v1/me/following?type=artist&ids=" + artistID
    return s.makeRequest("PUT", url, nil)
}

func (s *SpotifyConnector) getCurrentPlaybackState() (*SpotifyPlaybackState, error) {
	url := "https://api.spotify.com/v1/me/player"
	
	req, err := http.NewRequest("GET", url, nil)
	if err != nil {
		return nil, err
	}
	
	resp, err := s.client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	
	if resp.StatusCode == 204 {
		return &SpotifyPlaybackState{}, nil
	}
	
	if resp.StatusCode != 200 {
		body, _ := io.ReadAll(resp.Body)
		return nil, fmt.Errorf("spotify API error: %s", string(body))
	}
	
	var state SpotifyPlaybackState
	if err := json.NewDecoder(resp.Body).Decode(&state); err != nil {
		return nil, err
	}
	
	return &state, nil
}

func (s *SpotifyConnector) getPlaylist(playlistID string) (*SpotifyPlaylist, error) {
	url := fmt.Sprintf("https://api.spotify.com/v1/playlists/%s", playlistID)
	
	req, err := http.NewRequest("GET", url, nil)
	if err != nil {
		return nil, err
	}
	
	resp, err := s.client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	
	if resp.StatusCode != 200 {
		body, _ := io.ReadAll(resp.Body)
		return nil, fmt.Errorf("spotify API error: %s", string(body))
	}
	
	var playlist SpotifyPlaylist
	if err := json.NewDecoder(resp.Body).Decode(&playlist); err != nil {
		return nil, err
	}
	
	return &playlist, nil
}

func (s *SpotifyConnector) makeRequest(method, url string, body interface{}) error {
	var reqBody io.Reader
	
	if body != nil {
		jsonBody, err := json.Marshal(body)
		if err != nil {
			return err
		}
		reqBody = strings.NewReader(string(jsonBody))
	}
	
	req, err := http.NewRequest(method, url, reqBody)
	if err != nil {
		return err
	}
	
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	
	resp, err := s.client.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	
	if resp.StatusCode >= 400 {
		body, _ := io.ReadAll(resp.Body)
		return fmt.Errorf("spotify API error: %s", string(body))
	}
	
	return nil
}

func ExecuteSpotifyAction(actionName string, params map[string]interface{}, token *oauth2.Token) (interface{}, error) {
	connector, err := NewSpotifyConnector(token)
	if err != nil {
		return nil, fmt.Errorf("failed to create Spotify connector: %v", err)
	}

	switch actionName {
	case "track_started":
		lastTrackID, _ := params["last_track_id"].(string)
		return connector.CheckTrackStarted(lastTrackID)
	case "playback_paused":
		return connector.CheckPlaybackPaused()
    case "playlist_updated":
        playlistID, _ := params["playlist_id"].(string)
        var lastTrackCount int
        if v, ok := params["last_track_count"]; ok {
            switch vv := v.(type) {
            case float64:
                lastTrackCount = int(vv)
            case int:
                lastTrackCount = vv
            }
        }
        changed, newCount, err := connector.CheckPlaylistUpdated(playlistID, lastTrackCount)
        if err != nil {
            return nil, err
        }
        return map[string]interface{}{"triggered": changed, "new_count": newCount}, nil
    case "track_liked":
        lastTrackID, _ := params["last_track_id"].(string)
        return connector.CheckTrackLiked(lastTrackID)
	default:
		return nil, fmt.Errorf("unknown Spotify action: %s", actionName)
	}
}

func ExecuteSpotifyReaction(reactionName string, params map[string]interface{}, token *oauth2.Token) error {
	connector, err := NewSpotifyConnector(token)
	if err != nil {
		return fmt.Errorf("failed to create Spotify connector: %v", err)
	}

	switch reactionName {
	case "play_track":
		trackID, _ := params["track_id"].(string)
		return connector.PlayTrack(trackID)
	case "add_to_playlist":
		playlistID, _ := params["playlist_id"].(string)
		trackID, _ := params["track_id"].(string)
		return connector.AddToPlaylist(playlistID, trackID)
	case "skip_track":
		return connector.SkipTrack()
	case "set_volume":
        var volumeInt int
        if v, ok := params["volume"]; ok {
            switch vv := v.(type) {
            case float64:
                volumeInt = int(vv)
            case int:
                volumeInt = vv
            case string:
                if n, err := strconv.Atoi(vv); err == nil {
                    volumeInt = n
                }
            }
        }
        return connector.SetVolume(volumeInt)
		
	case "play_playlist":
		playlistID, _ := params["playlist_id"].(string)
		return connector.PlayPlaylist(playlistID)
    case "follow_artist":
        artistID, _ := params["artist_id"].(string)
        return connector.FollowArtist(artistID)
	default:
		return fmt.Errorf("unknown Spotify reaction: %s", reactionName)
	}
}

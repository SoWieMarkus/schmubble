package push

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"

	"golang.org/x/oauth2"
	"golang.org/x/oauth2/google"
)

const (
	fcmScope   = "https://www.googleapis.com/auth/firebase.messaging"
	fcmBaseURL = "https://fcm.googleapis.com"
)

// FCM sends messages to the Android app through Firebase Cloud Messaging.
type FCM struct {
	client *http.Client
	url    string
}

// NewFCM reads the key of a Firebase service account (a JSON file).
func NewFCM(credentialsFile string) (*FCM, error) {
	raw, err := os.ReadFile(credentialsFile)
	if err != nil {
		return nil, fmt.Errorf("read firebase credentials: %w", err)
	}
	var account struct {
		ProjectID string `json:"project_id"`
	}
	if err := json.Unmarshal(raw, &account); err != nil {
		return nil, fmt.Errorf("parse firebase credentials: %w", err)
	}
	if account.ProjectID == "" {
		return nil, errors.New("firebase credentials have no project_id")
	}
	cfg, err := google.JWTConfigFromJSON(raw, fcmScope)
	if err != nil {
		return nil, fmt.Errorf("parse firebase credentials: %w", err)
	}
	// The context is the one of token requests, which live as long as the server.
	base := context.WithValue(context.Background(), oauth2.HTTPClient, &http.Client{Timeout: sendTimeout})
	return newFCM(cfg.Client(base), fcmBaseURL, account.ProjectID), nil
}

func newFCM(client *http.Client, baseURL, projectID string) *FCM {
	return &FCM{client: client, url: baseURL + "/v1/projects/" + url.PathEscape(projectID) + "/messages:send"}
}

type fcmRequest struct {
	Message fcmMessage `json:"message"`
}

type fcmMessage struct {
	// FID is the Firebase installation id of the app.
	FID string `json:"fid"`
	// Only data: the app builds the notification itself, so it can drop it
	// while it is open.
	Data    map[string]string `json:"data"`
	Android fcmAndroid        `json:"android"`
}

type fcmAndroid struct {
	Priority string `json:"priority"`
	TTL      string `json:"ttl"`
}

type fcmError struct {
	Error struct {
		Status  string `json:"status"`
		Details []struct {
			ErrorCode string `json:"errorCode"`
		} `json:"details"`
	} `json:"error"`
}

// Send implements Sender.
func (f *FCM) Send(ctx context.Context, t Target, m Message) error {
	priority := "NORMAL"
	if m.Urgent {
		priority = "HIGH"
	}
	body, err := json.Marshal(fcmRequest{Message: fcmMessage{
		FID:     t.Endpoint,
		Data:    map[string]string{"topic": m.Topic, "title": m.Title, "body": m.Body, "tag": m.Tag, "path": m.Path},
		Android: fcmAndroid{Priority: priority, TTL: fmt.Sprintf("%ds", int(m.TTL.Seconds()))},
	}})
	if err != nil {
		return fmt.Errorf("encode fcm message: %w", err)
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, f.url, bytes.NewReader(body))
	if err != nil {
		return fmt.Errorf("create fcm request: %w", err)
	}
	req.Header.Set("Content-Type", "application/json")
	res, err := f.client.Do(req)
	if err != nil {
		return fmt.Errorf("fcm: %w", err)
	}
	defer res.Body.Close() //nolint:errcheck
	raw, _ := io.ReadAll(io.LimitReader(res.Body, 64<<10))
	if res.StatusCode == http.StatusOK {
		return nil
	}
	var problem fcmError
	_ = json.Unmarshal(raw, &problem)
	code := problem.Error.Status
	for _, d := range problem.Error.Details {
		if d.ErrorCode != "" {
			code = d.ErrorCode
		}
	}
	// A bare 404 may also be a wrong project, only the code is certain.
	if code == "UNREGISTERED" || code == "SENDER_ID_MISMATCH" {
		return ErrGone
	}
	return fmt.Errorf("fcm answered %d %s", res.StatusCode, code)
}

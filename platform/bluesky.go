package platform

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"
)

type BlueskyClient struct {
	handle   string
	password string
}

func NewBlueskyClient(handle, password string) *BlueskyClient {
	return &BlueskyClient{handle: handle, password: password}
}

func (c *BlueskyClient) Name() string  { return "Bluesky" }
func (c *BlueskyClient) Enabled() bool { return c.handle != "" && c.password != "" }

func (c *BlueskyClient) Post(ctx context.Context, req PostRequest) PostResult {
	if !c.Enabled() {
		return PostResult{Platform: c.Name(), Success: false, Error: "not configured"}
	}

	// Create session
	session, err := c.createSession(ctx)
	if err != nil {
		return PostResult{Platform: c.Name(), Success: false, Error: fmt.Sprintf("auth failed: %v", err)}
	}

	// Upload image if present
	var embed map[string]any
	if len(req.ImageData) > 0 {
		blob, err := c.uploadBlob(ctx, session, req.ImageData, req.ImageMIME)
		if err != nil {
			return PostResult{Platform: c.Name(), Success: false, Error: fmt.Sprintf("image upload failed: %v", err)}
		}
		embed = map[string]any{
			"$type": "app.bsky.embed.images",
			"images": []map[string]any{
				{
					"alt":   req.ImageName,
					"image": blob,
				},
			},
		}
	}

	// Create post
	record := map[string]any{
		"$type":     "app.bsky.feed.post",
		"text":      req.Text,
		"createdAt": time.Now().UTC().Format(time.RFC3339),
	}
	if embed != nil {
		record["embed"] = embed
	}

	body := map[string]any{
		"repo":       session.DID,
		"collection": "app.bsky.feed.post",
		"record":     record,
	}

	jsonBody, _ := json.Marshal(body)
	httpReq, _ := http.NewRequestWithContext(ctx, "POST", "https://bsky.social/xrpc/com.atproto.repo.createRecord", bytes.NewReader(jsonBody))
	httpReq.Header.Set("Content-Type", "application/json")
	httpReq.Header.Set("Authorization", "Bearer "+session.AccessJWT)

	resp, err := http.DefaultClient.Do(httpReq)
	if err != nil {
		return PostResult{Platform: c.Name(), Success: false, Error: fmt.Sprintf("post failed: %v", err)}
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		respBody, _ := io.ReadAll(resp.Body)
		return PostResult{Platform: c.Name(), Success: false, Error: fmt.Sprintf("post failed (%d): %s", resp.StatusCode, respBody)}
	}

	var result struct {
		URI string `json:"uri"`
	}
	json.NewDecoder(resp.Body).Decode(&result)

	postURL := fmt.Sprintf("https://bsky.app/profile/%s", c.handle)
	if result.URI != "" {
		parts := strings.Split(result.URI, "/")
		if len(parts) >= 5 {
			rkey := parts[len(parts)-1]
			postURL = fmt.Sprintf("https://bsky.app/profile/%s/post/%s", c.handle, rkey)
		}
	}
	return PostResult{Platform: c.Name(), Success: true, PostURL: postURL}
}

type bskySession struct {
	DID       string `json:"did"`
	AccessJWT string `json:"accessJwt"`
}

func (c *BlueskyClient) createSession(ctx context.Context) (*bskySession, error) {
	body, _ := json.Marshal(map[string]string{
		"identifier": c.handle,
		"password":   c.password,
	})

	req, _ := http.NewRequestWithContext(ctx, "POST", "https://bsky.social/xrpc/com.atproto.server.createSession", bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")

	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		respBody, _ := io.ReadAll(resp.Body)
		return nil, fmt.Errorf("status %d: %s", resp.StatusCode, respBody)
	}

	var session bskySession
	if err := json.NewDecoder(resp.Body).Decode(&session); err != nil {
		return nil, err
	}
	return &session, nil
}

func (c *BlueskyClient) uploadBlob(ctx context.Context, session *bskySession, data []byte, mime string) (map[string]any, error) {
	req, _ := http.NewRequestWithContext(ctx, "POST", "https://bsky.social/xrpc/com.atproto.repo.uploadBlob", bytes.NewReader(data))
	req.Header.Set("Content-Type", mime)
	req.Header.Set("Authorization", "Bearer "+session.AccessJWT)

	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		respBody, _ := io.ReadAll(resp.Body)
		return nil, fmt.Errorf("status %d: %s", resp.StatusCode, respBody)
	}

	var result struct {
		Blob map[string]any `json:"blob"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return nil, err
	}
	return result.Blob, nil
}

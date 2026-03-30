package platform

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"mime/multipart"
	"net/http"
)

type MastodonClient struct {
	server      string
	accessToken string
}

func NewMastodonClient(server, accessToken string) *MastodonClient {
	return &MastodonClient{server: server, accessToken: accessToken}
}

func (c *MastodonClient) Name() string  { return "Mastodon" }
func (c *MastodonClient) Enabled() bool { return c.server != "" && c.accessToken != "" }

func (c *MastodonClient) Post(ctx context.Context, req PostRequest) PostResult {
	if !c.Enabled() {
		return PostResult{Platform: c.Name(), Success: false, Error: "not configured"}
	}

	var mediaID string
	if len(req.ImageData) > 0 {
		id, err := c.uploadMedia(ctx, req.ImageData, req.ImageName, req.ImageMIME)
		if err != nil {
			return PostResult{Platform: c.Name(), Success: false, Error: fmt.Sprintf("image upload failed: %v", err)}
		}
		mediaID = id
	}

	// Create status
	var body bytes.Buffer
	w := multipart.NewWriter(&body)
	w.WriteField("status", req.Text)
	if mediaID != "" {
		w.WriteField("media_ids[]", mediaID)
	}
	w.Close()

	url := fmt.Sprintf("%s/api/v1/statuses", c.server)
	httpReq, _ := http.NewRequestWithContext(ctx, "POST", url, &body)
	httpReq.Header.Set("Content-Type", w.FormDataContentType())
	httpReq.Header.Set("Authorization", "Bearer "+c.accessToken)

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
		URL string `json:"url"`
	}
	json.NewDecoder(resp.Body).Decode(&result)

	return PostResult{Platform: c.Name(), Success: true, PostURL: result.URL}
}

func (c *MastodonClient) uploadMedia(ctx context.Context, data []byte, name, mime string) (string, error) {
	var body bytes.Buffer
	w := multipart.NewWriter(&body)
	part, err := w.CreateFormFile("file", name)
	if err != nil {
		return "", err
	}
	part.Write(data)
	w.Close()

	url := fmt.Sprintf("%s/api/v2/media", c.server)
	req, _ := http.NewRequestWithContext(ctx, "POST", url, &body)
	req.Header.Set("Content-Type", w.FormDataContentType())
	req.Header.Set("Authorization", "Bearer "+c.accessToken)

	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK && resp.StatusCode != http.StatusAccepted {
		respBody, _ := io.ReadAll(resp.Body)
		return "", fmt.Errorf("status %d: %s", resp.StatusCode, respBody)
	}

	var result struct {
		ID string `json:"id"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return "", err
	}
	return result.ID, nil
}

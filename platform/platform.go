package platform

import "context"

type PostRequest struct {
	Text      string
	ImageData []byte
	ImageName string
	ImageMIME string
}

type PostResult struct {
	Platform string `json:"platform"`
	Success  bool   `json:"success"`
	PostURL  string `json:"post_url,omitempty"`
	Error    string `json:"error,omitempty"`
}

type Platform interface {
	Name() string
	Enabled() bool
	Post(ctx context.Context, req PostRequest) PostResult
}

package platform

import "context"

type TwitterClient struct {
	apiKey       string
	apiSecret    string
	accessToken  string
	accessSecret string
}

func NewTwitterClient(apiKey, apiSecret, accessToken, accessSecret string) *TwitterClient {
	return &TwitterClient{
		apiKey:       apiKey,
		apiSecret:    apiSecret,
		accessToken:  accessToken,
		accessSecret: accessSecret,
	}
}

func (c *TwitterClient) Name() string { return "Twitter/X" }
func (c *TwitterClient) Enabled() bool {
	return c.apiKey != "" && c.apiSecret != "" && c.accessToken != "" && c.accessSecret != ""
}

func (c *TwitterClient) Post(ctx context.Context, req PostRequest) PostResult {
	if !c.Enabled() {
		return PostResult{Platform: c.Name(), Success: false, Error: "not configured"}
	}
	// TODO: Implement Twitter API v2 with OAuth 1.0a signing
	return PostResult{Platform: c.Name(), Success: false, Error: "Twitter API integration not yet implemented"}
}

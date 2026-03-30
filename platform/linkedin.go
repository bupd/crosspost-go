package platform

import "context"

type LinkedInClient struct {
	accessToken string
}

func NewLinkedInClient(accessToken string) *LinkedInClient {
	return &LinkedInClient{accessToken: accessToken}
}

func (c *LinkedInClient) Name() string  { return "LinkedIn" }
func (c *LinkedInClient) Enabled() bool { return c.accessToken != "" }

func (c *LinkedInClient) Post(ctx context.Context, req PostRequest) PostResult {
	if !c.Enabled() {
		return PostResult{Platform: c.Name(), Success: false, Error: "not configured"}
	}
	// TODO: Implement LinkedIn API
	return PostResult{Platform: c.Name(), Success: false, Error: "LinkedIn API integration not yet implemented"}
}

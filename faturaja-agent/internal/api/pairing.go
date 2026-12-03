package api

type PairRequest struct {
	Code         string         `json:"code"`
	Name         string         `json:"name"`
	Hostname     string         `json:"hostname,omitempty"`
	Platform     string         `json:"platform"`
	Architecture string         `json:"architecture,omitempty"`
	AgentVersion string         `json:"agent_version,omitempty"`
	Capabilities []string       `json:"capabilities,omitempty"`
	Metadata     map[string]any `json:"metadata,omitempty"`
}

type PairResponse struct {
	Message    string `json:"message"`
	Credential string `json:"credential"`
	Agent      struct {
		ID       string `json:"id"`
		Name     string `json:"name"`
		Platform string `json:"platform"`
		PairedAt string `json:"paired_at"`
	} `json:"agent"`
}

func (c *Client) Pair(data PairRequest) (*PairResponse, error) {
	var result PairResponse

	err := c.doJSON(
		"POST",
		"/api/print-agent/pair",
		data,
		&result,
	)
	if err != nil {
		return nil, err
	}

	return &result, nil
}

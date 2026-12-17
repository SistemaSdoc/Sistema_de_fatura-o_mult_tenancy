package api

type HeartbeatRequest struct {
	AgentVersion string `json:"agent_version"`
}

type HeartbeatResponse struct {
	Status     string `json:"status"`
	AgentID    string `json:"agent_id"`
	ServerTime string `json:"server_time"`
}

type Printer struct {
	Name               string `json:"name"`
	Queue              string `json:"queue"`
	Type               string `json:"type"`
	URI                string `json:"uri,omitempty"`
	Status             string `json:"status"`
	IsDefault          bool   `json:"is_default"`
	Source             string `json:"source"`
	QueueStatus        string `json:"queue_status"`
	Enabled            bool   `json:"enabled"`
	Accepting          bool   `json:"accepting"`
	StatusMessage      string `json:"status_message,omitempty"`
	DeviceReachability string `json:"device_reachability"`
	PhysicalDeviceID   string `json:"physical_device_id"`
}

type SyncPrintersRequest struct {
	Printers []Printer `json:"printers"`
}

type ConfiguredPrinter struct {
	ID        string `json:"id"`
	Name      string `json:"nome"`
	Queue     string `json:"queue"`
	Type      string `json:"tipo"`
	IsDefault bool   `json:"is_default"`
}

type SyncPrintersResponse struct {
	Success         bool                `json:"success"`
	AgentID         string              `json:"agent_id"`
	DiscoveredCount int                 `json:"discovered_count"`
	Configured      []ConfiguredPrinter `json:"configured_printers"`
	SyncedAt        string              `json:"synced_at"`
}

func (c *Client) Heartbeat(version string) (*HeartbeatResponse, error) {
	var result HeartbeatResponse

	err := c.doJSON(
		"POST",
		"/api/print-agent/heartbeat",
		HeartbeatRequest{AgentVersion: version},
		&result,
	)
	if err != nil {
		return nil, err
	}

	return &result, nil
}

func (c *Client) SyncPrinters(printers []Printer) (*SyncPrintersResponse, error) {
	var result SyncPrintersResponse

	err := c.doJSON(
		"POST",
		"/api/print-agent/printers/sync",
		SyncPrintersRequest{Printers: printers},
		&result,
	)
	if err != nil {
		return nil, err
	}

	return &result, nil
}

package api

import (
	"context"
	"fmt"
	"net/url"
)

type PrintJob struct {
	ID            string `json:"id"`
	PrinterID     string `json:"printer_id"`
	DocumentType  string `json:"document_type"`
	DocumentID    string `json:"document_id"`
	Attempt       int    `json:"attempt"`
	LeaseToken    string `json:"lease_token"`
	LeaseExpires  string `json:"lease_expires_at"`
	PayloadBase64 string `json:"payload_base64"`
}

type ClaimJobResponse struct {
	Success bool      `json:"success"`
	Job     *PrintJob `json:"job"`
}

type CompleteJobRequest struct {
	LeaseToken string         `json:"lease_token"`
	Metadata   map[string]any `json:"metadata,omitempty"`
}

type FailJobRequest struct {
	LeaseToken   string `json:"lease_token"`
	Certainty    string `json:"certainty"`
	ErrorCode    string `json:"error_code,omitempty"`
	ErrorMessage string `json:"error_message,omitempty"`
}

// Métodos antigos mantidos para compatibilidade.
func (c *Client) ClaimJob() (*PrintJob, error) {
	return c.ClaimJobContext(context.Background())
}

func (c *Client) StartJob(jobID, leaseToken string) error {
	return c.StartJobContext(context.Background(), jobID, leaseToken)
}

func (c *Client) CompleteJob(jobID, leaseToken string, metadata map[string]any) error {
	return c.CompleteJobContext(context.Background(), jobID, leaseToken, metadata)
}

func (c *Client) FailJob(jobID, leaseToken, certainty, errorCode, errorMessage string) error {
	return c.FailJobContext(
		context.Background(),
		jobID,
		leaseToken,
		certainty,
		errorCode,
		errorMessage,
	)
}

// Novos métodos propagam o cancelamento e o prazo da operação.
func (c *Client) ClaimJobContext(ctx context.Context) (*PrintJob, error) {
	var result ClaimJobResponse

	err := c.doJSONContext(
		ctx,
		"POST",
		"/api/print-agent/jobs/claim",
		map[string]any{},
		&result,
	)
	if err != nil {
		return nil, err
	}

	if !result.Success {
		return nil, fmt.Errorf("Laravel não confirmou o claim do trabalho")
	}

	return result.Job, nil
}

func (c *Client) StartJobContext(ctx context.Context, jobID, leaseToken string) error {
	path := "/api/print-agent/jobs/" + url.PathEscape(jobID) + "/start"

	return c.doJSONContext(
		ctx,
		"POST",
		path,
		map[string]string{"lease_token": leaseToken},
		nil,
	)
}

func (c *Client) CompleteJobContext(
	ctx context.Context,
	jobID string,
	leaseToken string,
	metadata map[string]any,
) error {
	path := "/api/print-agent/jobs/" + url.PathEscape(jobID) + "/complete"

	return c.doJSONContext(
		ctx,
		"POST",
		path,
		CompleteJobRequest{
			LeaseToken: leaseToken,
			Metadata:   metadata,
		},
		nil,
	)
}

func (c *Client) FailJobContext(
	ctx context.Context,
	jobID string,
	leaseToken string,
	certainty string,
	errorCode string,
	errorMessage string,
) error {
	path := "/api/print-agent/jobs/" + url.PathEscape(jobID) + "/fail"

	return c.doJSONContext(
		ctx,
		"POST",
		path,
		FailJobRequest{
			LeaseToken:   leaseToken,
			Certainty:    certainty,
			ErrorCode:    errorCode,
			ErrorMessage: errorMessage,
		},
		nil,
	)
}

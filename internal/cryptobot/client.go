package cryptobot

import (
	"encoding/json"
	"fmt"
	"net/http"
	"time"
)

const CryptoBotAPIURL = "https://pay.crypt.bot/api"

// APIResponse is a generic API response from CryptoBot.
type APIResponse struct {
	Error  interface{}     `json:"error,omitempty"`
	Result json.RawMessage `json:"result"`
	OK     bool            `json:"ok"`
}

// CreateInvoiceRequest is a request to create an invoice.
type CreateInvoiceRequest struct {
	Description string  `json:"description"`
	Asset       string  `json:"asset"`
	Amount      float64 `json:"amount"`
	Payload     string  `json:"payload"`
}

// Invoice represents a CryptoBot invoice.
type Invoice struct {
	InvoiceID   int64  `json:"invoice_id"`
	Status      string `json:"status"`
	Amount      string `json:"amount"`
	PayURL      string `json:"pay_url"`
	Hash        string `json:"hash"`
	Description string `json:"description"`
}

// Client is a CryptoBot API client.
type Client struct {
	client *http.Client
	token  string
}

// NewClient creates a new CryptoBot client.
func NewClient(token string) *Client {
	return &Client{client: &http.Client{Timeout: 10 * time.Second}, token: token}
}

// CreateInvoice creates a new invoice. This is a simple stub implementation.
func (c *Client) CreateInvoice(req CreateInvoiceRequest) (*Invoice, error) {
	// TODO: implement actual API call. Return not implemented error for now.
	return nil, fmt.Errorf("CreateInvoice: not implemented")
}

// GetInvoices retrieves invoices by their IDs. Stub implementation.
func (c *Client) GetInvoices(invoiceIDs []int64) ([]Invoice, error) {
	return nil, fmt.Errorf("GetInvoices: not implemented")
}

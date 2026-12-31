package btcpay

import (
	"bytes"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"time"
)

type Client struct {
	Host     string
	APIKey   string
	StoreID  string
	HTTP     *http.Client
}

func NewClient(host, apiKey, storeID string) *Client {
	return &Client{
		Host:   host,
		APIKey: apiKey,
		StoreID: storeID,
		HTTP:   &http.Client{Timeout: 30 * time.Second},
	}
}

type CreateInvoiceRequest struct {
	Amount       float64 `json:"amount"`
	Currency     string  `json:"currency"`
	OrderId      string  `json:"orderId"`
	Checkout     *Checkout `json:"checkout,omitempty"`
	Buyer        *Buyer  `json:"buyer,omitempty"`
	RedirectURL  string  `json:"redirectUrl,omitempty"`
	NotificationURL string `json:"notificationUrl,omitempty"`
}

type Checkout struct {
	SpeedPolicy      string `json:"speedPolicy,omitempty"`
	ExpirationMinutes int   `json:"expirationMinutes,omitempty"`
}

type Buyer struct {
	Name  string `json:"name,omitempty"`
	Email string `json:"email,omitempty"`
}

type CreateInvoiceResponse struct {
	ID          string `json:"id"`
	InvoiceURL  string `json:"invoiceUrl"`
	Status      string `json:"status"`
	Amount      float64 `json:"amount"`
	Currency    string `json:"currency"`
	OrderId     string `json:"orderId"`
	CreatedAt   string `json:"createdDate"`
	ExpirationDate string `json:"expirationDate"`
}

type WebhookInvoice struct {
	ID        string `json:"id"`
	Status    string `json:"status"`
	OrderId   string `json:"orderId"`
	Amount    float64 `json:"amount"`
	Currency  string `json:"currency"`
	PaidAmount float64 `json:"paidAmount"`
}

func (c *Client) CreateInvoice(req CreateInvoiceRequest) (*CreateInvoiceResponse, error) {
	body, err := json.Marshal(req)
	if err != nil {
		return nil, err
	}

	url := fmt.Sprintf("%s/api/v1/stores/%s/invoices", c.Host, c.StoreID)
	httpReq, err := http.NewRequest("POST", url, bytes.NewReader(body))
	if err != nil {
		return nil, err
	}
	httpReq.Header.Set("Content-Type", "application/json")
	httpReq.Header.Set("BTCPay-Api-Key", c.APIKey)

	resp, err := c.HTTP.Do(httpReq)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	respBody, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, err
	}

	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return nil, fmt.Errorf("btcpay api error: %d %s", resp.StatusCode, string(respBody))
	}

	var invoice CreateInvoiceResponse
	if err := json.Unmarshal(respBody, &invoice); err != nil {
		return nil, err
	}
	return &invoice, nil
}

func VerifyWebhookSignature(body []byte, signature string, secret string) bool {
	mac := hmac.New(sha256.New, []byte(secret))
	mac.Write(body)
	expected := hex.EncodeToString(mac.Sum(nil))
	return hmac.Equal([]byte(signature), []byte(expected))
}

func ParseWebhookInvoice(body []byte) (*WebhookInvoice, error) {
	var inv WebhookInvoice
	if err := json.Unmarshal(body, &inv); err != nil {
		return nil, err
	}
	return &inv, nil
}

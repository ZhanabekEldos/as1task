package httpclient

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"net/http"

	"order-service/internal/usecase"
)

type PaymentClient struct {
	baseURL string
	client  *http.Client
}

func NewPaymentClient(baseURL string, client *http.Client) *PaymentClient {
	return &PaymentClient{
		baseURL: baseURL,
		client:  client,
	}
}

type authorizeRequest struct {
	OrderID string `json:"order_id"`
	Amount  int64  `json:"amount"`
}

type authorizeResponse struct {
	Status        string `json:"status"`
	TransactionID string `json:"transaction_id"`
}

func (p *PaymentClient) Authorize(ctx context.Context, orderID string, amount int64) (*usecase.PaymentAuthorizationResult, error) {
	payload := authorizeRequest{
		OrderID: orderID,
		Amount:  amount,
	}

	body, err := json.Marshal(payload)
	if err != nil {
		return nil, err
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, p.baseURL+"/payments", bytes.NewBuffer(body))
	if err != nil {
		return nil, err
	}
	req.Header.Set("Content-Type", "application/json")

	resp, err := p.client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode >= 500 {
		return nil, errors.New("payment service server error")
	}
	if resp.StatusCode != http.StatusCreated {
		return nil, errors.New("unexpected payment service response")
	}

	var result authorizeResponse
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return nil, err
	}

	return &usecase.PaymentAuthorizationResult{
		Status:        result.Status,
		TransactionID: result.TransactionID,
	}, nil
}

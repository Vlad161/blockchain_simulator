package clients_test

import (
	"blocks/internal/clients"
	"blocks/internal/entities"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestBlocksClient_GetCurrentPrice(t *testing.T) {
	tests := []struct {
		name           string
		serverResponse func(w http.ResponseWriter, r *http.Request)
		expectedPrice  entities.Price
		expectedError  bool
	}{
		{
			name: "success",
			serverResponse: func(w http.ResponseWriter, r *http.Request) {
				assert.Equal(t, "/getCurrentPrice", r.URL.Path)
				w.WriteHeader(http.StatusOK)
				json.NewEncoder(w).Encode(map[string]interface{}{
					"gasPrice": 100,
					"fee":      10,
				})
			},
			expectedPrice: entities.Price{GasPrice: 100, Fee: 10},
			expectedError: false,
		},
		{
			name: "server error",
			serverResponse: func(w http.ResponseWriter, r *http.Request) {
				w.WriteHeader(http.StatusInternalServerError)
			},
			expectedError: true,
		},
		{
			name: "invalid json",
			serverResponse: func(w http.ResponseWriter, r *http.Request) {
				w.WriteHeader(http.StatusOK)
				w.Write([]byte("invalid-json"))
			},
			expectedError: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			server := httptest.NewServer(http.HandlerFunc(tt.serverResponse))
			defer server.Close()

			client := clients.NewBlocksClient(server.URL)
			price, err := client.GetCurrentPrice()

			if tt.expectedError {
				assert.Error(t, err)
			} else {
				assert.NoError(t, err)
				assert.Equal(t, tt.expectedPrice, price)
			}
		})
	}
}

func TestBlocksClient_SimulateBlock(t *testing.T) {
	tests := []struct {
		name           string
		transactions   []entities.Transaction
		serverResponse func(w http.ResponseWriter, r *http.Request)
		expectedResult entities.BlockResult
		expectedError  bool
	}{
		{
			name: "success",
			transactions: []entities.Transaction{
				{ID: "tx1", GasPrice: 100, Fee: 10},
			},
			serverResponse: func(w http.ResponseWriter, r *http.Request) {
				assert.Equal(t, "/simulateBlock", r.URL.Path)
				var req struct {
					Transactions []entities.Transaction `json:"transactions"`
				}
				json.NewDecoder(r.Body).Decode(&req)
				assert.Len(t, req.Transactions, 1)
				assert.Equal(t, "tx1", req.Transactions[0].ID)

				w.WriteHeader(http.StatusOK)
				json.NewEncoder(w).Encode(map[string]interface{}{
					"transactions": []map[string]interface{}{
						{"id": "tx1", "gasPrice": 100, "fee": 10},
					},
					"totalGas":              100,
					"totalFees":             10,
					"gasLimit":              1000,
					"processingTimeSeconds": 0.5,
				})
			},
			expectedResult: entities.BlockResult{
				Transactions: []entities.Transaction{
					{ID: "tx1", GasPrice: 100, Fee: 10},
				},
				TotalGas:              100,
				TotalFees:             10,
				GasLimit:              1000,
				ProcessingTimeSeconds: 0.5,
			},
			expectedError: false,
		},
		{
			name:         "server error",
			transactions: []entities.Transaction{},
			serverResponse: func(w http.ResponseWriter, r *http.Request) {
				w.WriteHeader(http.StatusInternalServerError)
			},
			expectedError: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			server := httptest.NewServer(http.HandlerFunc(tt.serverResponse))
			defer server.Close()

			client := clients.NewBlocksClient(server.URL)
			result, err := client.SimulateBlock(entities.Block{Transactions: tt.transactions})

			if tt.expectedError {
				assert.Error(t, err)
			} else {
				assert.NoError(t, err)
				assert.Equal(t, tt.expectedResult, result)
			}
		})
	}
}

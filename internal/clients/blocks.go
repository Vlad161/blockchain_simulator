package clients

import (
	"blocks/internal/entities"
	"bytes"
	"encoding/json"
	"net/http"
	"time"
)

type (
	priceResponse struct {
		GasPrice int `json:"gasPrice"`
		Fee      int `json:"fee"`
	}

	blockTransactionResponse struct {
		ID       string `json:"id"`
		GasPrice int    `json:"gasPrice"`
		Fee      int    `json:"fee"`
	}

	blockResponse struct {
		Transactions          []blockTransactionResponse `json:"transactions"`
		TotalGas              int                        `json:"totalGas"`
		TotalFees             int                        `json:"totalFees"`
		GasLimit              int                        `json:"gasLimit"`
		ProcessingTimeSeconds float64                    `json:"processingTimeSeconds"`
	}

	blocksClient struct {
		addr       string
		httpClient *http.Client
	}
)

func NewBlocksClient(addr string) *blocksClient {
	return &blocksClient{
		addr: addr,
		httpClient: &http.Client{
			Timeout: 5 * time.Second,
		},
	}
}

func (c *blocksClient) GetCurrentPrice() (entities.Price, error) {
	response, err := c.httpClient.Get(c.addr + "/getCurrentPrice")
	if err != nil {
		return entities.Price{}, err
	}
	defer response.Body.Close()

	var resp priceResponse
	if err := json.NewDecoder(response.Body).Decode(&resp); err != nil {
		return entities.Price{}, err
	}
	return entities.Price{
		GasPrice: resp.GasPrice,
		Fee:      resp.Fee,
	}, nil
}

func (c *blocksClient) SimulateBlock(block entities.Block) (entities.BlockResult, error) {
	bb, err := json.Marshal(block)
	if err != nil {
		return entities.BlockResult{}, err
	}
	response, err := c.httpClient.Post(c.addr+"/simulateBlock", "application/json", bytes.NewBuffer(bb))
	if err != nil {
		return entities.BlockResult{}, err
	}
	defer response.Body.Close()

	var resp blockResponse
	if err := json.NewDecoder(response.Body).Decode(&resp); err != nil {
		return entities.BlockResult{}, err
	}

	resultTrx := make([]entities.Transaction, 0, len(resp.Transactions))
	for _, tx := range resp.Transactions {
		resultTrx = append(resultTrx, entities.Transaction{
			ID:       tx.ID,
			GasPrice: tx.GasPrice,
			Fee:      tx.Fee,
		})
	}

	return entities.BlockResult{
		Transactions:          resultTrx,
		TotalGas:              resp.TotalGas,
		TotalFees:             resp.TotalFees,
		GasLimit:              resp.GasLimit,
		ProcessingTimeSeconds: resp.ProcessingTimeSeconds,
	}, nil
}

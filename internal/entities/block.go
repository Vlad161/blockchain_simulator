package entities

type Block struct {
	Transactions []Transaction `json:"transactions"`
}

type BlockResult struct {
	Transactions          []Transaction `json:"transactions"`
	TotalGas              int           `json:"totalGas"`
	TotalFees             int           `json:"totalFees"`
	GasLimit              int           `json:"gasLimit"`
	ProcessingTimeSeconds float64       `json:"processingTimeSeconds"`
}

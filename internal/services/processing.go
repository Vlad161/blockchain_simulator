package services

import (
	"blocks/internal/entities"
	"context"
	"fmt"
	"log"
	"time"
)

const (
	maxTransactionGas = 10_000
	emptyQueueSleep   = 100 * time.Millisecond
)

type (
	//go:generate mockery --name Storage --outpkg mocks --output mocks
	Storage interface {
		GetFirst() *entities.Transaction
		GetLast() *entities.Transaction
		First() *entities.Transaction
		Last() *entities.Transaction
		Put(...entities.Transaction)
		SortByFees()
		Len() int
	}

	//go:generate mockery --name BlockClient --outpkg mocks --output mocks
	BlockClient interface {
		GetCurrentPrice() (entities.Price, error)
		SimulateBlock(block entities.Block) (entities.BlockResult, error)
	}

	ProcessingService interface {
		Run(ctx context.Context) error
		ProcessTransaction(id string) error
	}

	processingService struct {
		trx         Storage
		blockClient BlockClient
	}
)

func NewProcessing(blockCl BlockClient, storage Storage) *processingService {
	return &processingService{
		trx:         storage,
		blockClient: blockCl,
	}
}

func (s *processingService) Run(ctx context.Context) error {
	go func() {
		for {
			select {
			case <-ctx.Done():
				return
			default:
				// Sorting here is better way for this case, because we sorting once per 1-3 sec.
				// For real high-load production we can use true priority queue (Heap) for O(1) retrieval.
				s.trx.SortByFees()

				gasCount := 0
				blockTrx := make([]entities.Transaction, 0)

				for range s.trx.Len() {
					// Should we recall GetPrice here to receive last price?
					// Should we waiting here when `blockTrx` is not full, but trx queue in storage is empty.

					trxFirst := s.trx.GetFirst()
					trxLast := s.trx.GetLast()

					if trxFirst != nil && gasCount+trxFirst.GasPrice <= maxTransactionGas { // Firstly try to put most expensive transactions to the block
						gasCount += trxFirst.GasPrice
						blockTrx = append(blockTrx, *s.trx.First())
					} else if trxLast != nil && gasCount+trxLast.GasPrice <= maxTransactionGas { // Try to put cheapest transaction when block close to be fill
						gasCount += trxLast.GasPrice
						blockTrx = append(blockTrx, *s.trx.Last())
					} else {
						break
					}
				}
				if len(blockTrx) == 0 {
					time.Sleep(emptyQueueSleep)
					continue
				}

				result, err := s.blockClient.SimulateBlock(entities.Block{Transactions: blockTrx})
				if err != nil {
					log.Printf("block request error: %s", err)
					s.trx.Put(blockTrx...)
					continue
				}

				_ = result
				// log.Printf("block request result: %v", result)
			}
		}
	}()
	return nil
}

func (s *processingService) ProcessTransaction(id string) error {
	price, err := s.blockClient.GetCurrentPrice()
	if err != nil {
		return fmt.Errorf("failed to get current price: %w", err)
	}

	s.trx.Put(entities.Transaction{
		ID:       id,
		GasPrice: price.GasPrice,
		Fee:      price.Fee,
	})
	return nil
}

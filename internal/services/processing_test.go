package services_test

import (
	"blocks/internal/entities"
	"blocks/internal/services"
	"blocks/internal/services/mocks"
	"context"
	"errors"
	"sync"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
)

func TestProcessingService_ProcessTransaction(t *testing.T) {
	tests := []struct {
		name          string
		id            string
		mockSetup     func(*mocks.MockBlockClient, *mocks.MockStorage)
		expectedError string
	}{
		{
			name: "success",
			id:   "tx1",
			mockSetup: func(c *mocks.MockBlockClient, s *mocks.MockStorage) {
				c.On("GetCurrentPrice").Return(entities.Price{GasPrice: 100, Fee: 10}, nil)
				// Put is variadic, so it receives a slice
				s.On("Put", mock.MatchedBy(func(txs []entities.Transaction) bool {
					return len(txs) == 1 && txs[0].ID == "tx1" && txs[0].GasPrice == 100 && txs[0].Fee == 10
				})).Return()
			},
			expectedError: "",
		},
		{
			name: "client error",
			id:   "tx2",
			mockSetup: func(c *mocks.MockBlockClient, s *mocks.MockStorage) {
				c.On("GetCurrentPrice").Return(entities.Price{}, errors.New("client error"))
			},
			expectedError: "failed to get current price: client error",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			mockClient := mocks.NewMockBlockClient(t)
			mockStorage := mocks.NewMockStorage(t)

			tt.mockSetup(mockClient, mockStorage)

			srv := services.NewProcessing(mockClient, mockStorage)
			err := srv.ProcessTransaction(tt.id)

			if tt.expectedError != "" {
				assert.EqualError(t, err, tt.expectedError)
			} else {
				assert.NoError(t, err)
			}
		})
	}
}

func TestProcessingService_Run(t *testing.T) {
	tests := []struct {
		name      string
		mockSetup func(*mocks.MockBlockClient, *mocks.MockStorage)
	}{
		{
			name: "process block success",
			mockSetup: func(c *mocks.MockBlockClient, s *mocks.MockStorage) {
				s.On("SortByFees").Return().Maybe()
				s.On("Len").Return(2).Once()
				s.On("Len").Return(0).Maybe()

				tx1 := entities.Transaction{ID: "1", GasPrice: 5000}
				tx2 := entities.Transaction{ID: "2", GasPrice: 5000}

				s.On("GetFirst").Return(&tx1).Once()
				s.On("GetLast").Return(&tx2).Once()
				s.On("First").Return(&tx1).Once()

				s.On("GetFirst").Return(&tx2).Once()
				s.On("GetLast").Return(&tx2).Once()
				s.On("First").Return(&tx2).Once()

				c.On("SimulateBlock", mock.MatchedBy(func(b entities.Block) bool {
					return len(b.Transactions) == 2 && b.Transactions[0].ID == "1" && b.Transactions[1].ID == "2"
				})).Return(entities.BlockResult{}, nil).Maybe()

				c.On("SimulateBlock", mock.MatchedBy(func(b entities.Block) bool {
					return len(b.Transactions) == 0
				})).Return(entities.BlockResult{}, nil).Maybe()
			},
		},
		{
			name: "skip transaction exceeding max gas",
			mockSetup: func(c *mocks.MockBlockClient, s *mocks.MockStorage) {
				s.On("SortByFees").Return().Maybe()
				s.On("Len").Return(1).Once()
				s.On("Len").Return(0).Maybe()

				// Gas limit is 10,000.
				// This transaction costs 10,001 (GasPrice).
				expensiveTx := entities.Transaction{ID: "expensive", GasPrice: 10001}

				s.On("GetFirst").Return(&expensiveTx).Once()
				s.On("GetLast").Return(&expensiveTx).Once()

				// Neither First nor Last should be called to *consume* it because check fails.
				// But wait, if it's not consumed, it stays in storage.
				// The loop checks:
				// if trxFirst != nil && gasCount+trxFirst.GasPrice <= maxTransactionGas
				// It fails.
				// Then elif trxLast != nil ... <= maxTransactionGas
				// It fails.
				// Else break.

				// So SimulateBlock is called with empty list.
				c.On("SimulateBlock", mock.MatchedBy(func(b entities.Block) bool {
					return len(b.Transactions) == 0
				})).Return(entities.BlockResult{}, nil).Maybe()
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			mockClient := mocks.NewMockBlockClient(t)
			mockStorage := mocks.NewMockStorage(t)

			tt.mockSetup(mockClient, mockStorage)

			srv := services.NewProcessing(mockClient, mockStorage)

			ctx, cancel := context.WithCancel(context.Background())
			go srv.Run(ctx)

			time.Sleep(50 * time.Millisecond)
			cancel()
		})
	}
}

func TestProcessingService_Concurrency(t *testing.T) {
	mockClient := mocks.NewMockBlockClient(t)
	mockStorage := mocks.NewMockStorage(t)

	// Setup generic mocks for concurrent run
	mockClient.On("GetCurrentPrice").Return(entities.Price{GasPrice: 100, Fee: 10}, nil).Maybe()

	// Allow Put calls from concurrent ProcessTransaction
	mockStorage.On("Put", mock.Anything).Return().Maybe()

	// Allow Run loop calls
	mockStorage.On("SortByFees").Return().Maybe()
	mockStorage.On("Len").Return(0).Maybe() // Simulate empty queue mostly to avoid complexity

	// Handle occasional non-empty check if race wins
	mockClient.On("SimulateBlock", mock.Anything).Return(entities.BlockResult{}, nil).Maybe()

	srv := services.NewProcessing(mockClient, mockStorage)
	ctx, cancel := context.WithCancel(context.Background())

	var wg sync.WaitGroup
	wg.Add(1)
	go func() {
		defer wg.Done()
		srv.Run(ctx)
	}()

	// Simulate concurrent requests
	for i := 0; i < 50; i++ {
		go func() {
			srv.ProcessTransaction("tx-concurrent")
		}()
	}

	time.Sleep(50 * time.Millisecond)
	cancel()
	wg.Wait()
}

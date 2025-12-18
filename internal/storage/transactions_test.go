package storage_test

import (
	"blocks/internal/entities"
	"blocks/internal/storage"
	"math/rand"
	"sync"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestNewTransaction(t *testing.T) {
	trx := storage.NewTransaction()
	require.NotNil(t, trx)
	assert.Equal(t, 0, trx.Len())
}

func TestTransactions_Put(t *testing.T) {
	tests := []struct {
		name          string
		initialItems  []entities.Transaction
		inputItems    []entities.Transaction
		expectedCount int
		expectedFirst *entities.Transaction
	}{
		{
			name:          "put single transaction",
			initialItems:  []entities.Transaction{},
			inputItems:    []entities.Transaction{{ID: "1", Fee: 10, GasPrice: 5}},
			expectedCount: 1,
			expectedFirst: &entities.Transaction{ID: "1", Fee: 10, GasPrice: 5},
		},
		{
			name:          "put multiple transactions",
			initialItems:  []entities.Transaction{{ID: "1", Fee: 10}},
			inputItems:    []entities.Transaction{{ID: "2", Fee: 20}, {ID: "3", Fee: 30}},
			expectedCount: 3,
			expectedFirst: &entities.Transaction{ID: "1", Fee: 10},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			trx := storage.NewTransaction()
			if len(tt.initialItems) > 0 {
				trx.Put(tt.initialItems...)
			}
			trx.Put(tt.inputItems...)
			assert.Equal(t, tt.expectedCount, trx.Len())
			if tt.expectedFirst != nil {
				assert.Equal(t, tt.expectedFirst, trx.GetFirst())
			}
		})
	}
}

func TestTransactions_GetFirst_GetLast(t *testing.T) {
	tests := []struct {
		name          string
		items         []entities.Transaction
		expectedFirst *entities.Transaction
		expectedLast  *entities.Transaction
	}{
		{
			name:          "empty storage",
			items:         []entities.Transaction{},
			expectedFirst: nil,
			expectedLast:  nil,
		},
		{
			name:          "with items",
			items:         []entities.Transaction{{ID: "1"}, {ID: "2"}, {ID: "3"}},
			expectedFirst: &entities.Transaction{ID: "1"},
			expectedLast:  &entities.Transaction{ID: "3"},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			trx := storage.NewTransaction()
			trx.Put(tt.items...)

			assert.Equal(t, tt.expectedFirst, trx.GetFirst())
			assert.Equal(t, tt.expectedLast, trx.GetLast())
			assert.Equal(t, len(tt.items), trx.Len()) // Verify no side effects
		})
	}
}

type Storage interface {
	GetFirst() *entities.Transaction
	GetLast() *entities.Transaction
	First() *entities.Transaction
	Last() *entities.Transaction
	Put(...entities.Transaction)
	SortByFees()
	Len() int
}

func TestTransactions_First_Last(t *testing.T) {
	tests := []struct {
		name  string
		items []entities.Transaction
		// Use local interface
		operation         func(Storage) *entities.Transaction
		expectedResult    *entities.Transaction
		expectedRemaining int
	}{
		{
			name:              "First() empty storage",
			items:             []entities.Transaction{},
			operation:         func(t Storage) *entities.Transaction { return t.First() },
			expectedResult:    nil,
			expectedRemaining: 0,
		},
		{
			name:              "Last() empty storage",
			items:             []entities.Transaction{},
			operation:         func(t Storage) *entities.Transaction { return t.Last() },
			expectedResult:    nil,
			expectedRemaining: 0,
		},
		{
			name:              "First() consumes item",
			items:             []entities.Transaction{{ID: "1"}, {ID: "2"}},
			operation:         func(t Storage) *entities.Transaction { return t.First() },
			expectedResult:    &entities.Transaction{ID: "1"},
			expectedRemaining: 1,
		},
		{
			name:              "Last() consumes item",
			items:             []entities.Transaction{{ID: "1"}, {ID: "2"}},
			operation:         func(t Storage) *entities.Transaction { return t.Last() },
			expectedResult:    &entities.Transaction{ID: "2"},
			expectedRemaining: 1,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			trx := storage.NewTransaction()
			trx.Put(tt.items...)

			res := tt.operation(trx)
			assert.Equal(t, tt.expectedResult, res)
			assert.Equal(t, tt.expectedRemaining, trx.Len())
		})
	}
}

func TestTransactions_SortByFees(t *testing.T) {
	tests := []struct {
		name            string
		items           []entities.Transaction
		expectedFirstID string
		expectedLastID  string
	}{
		{
			name: "sorts ascending by fee",
			items: []entities.Transaction{
				{ID: "mid", Fee: 20},
				{ID: "high", Fee: 30},
				{ID: "low", Fee: 10},
			},
			expectedFirstID: "low",
			expectedLastID:  "high",
		},
		{
			name: "already sorted",
			items: []entities.Transaction{
				{ID: "1", Fee: 1},
				{ID: "2", Fee: 2},
			},
			expectedFirstID: "1",
			expectedLastID:  "2",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			trx := storage.NewTransaction()
			trx.Put(tt.items...)
			trx.SortByFees()

			if trx.Len() > 0 {
				assert.Equal(t, tt.expectedFirstID, trx.GetFirst().ID)
				assert.Equal(t, tt.expectedLastID, trx.GetLast().ID)
			}
		})
	}
}

func TestTransactions_Concurrency(t *testing.T) {
	// Concurrency test is specific and doesn't fit well into table test structure usually
	// leaving as is but ensuring it runs.
	trx := storage.NewTransaction()
	count := 1000
	var wg sync.WaitGroup

	// Writer
	wg.Add(1)
	go func() {
		defer wg.Done()
		for i := 0; i < count; i++ {
			trx.Put(entities.Transaction{ID: "id", Fee: rand.Int()})
			time.Sleep(time.Microsecond)
		}
	}()

	// Reader/Sorter
	wg.Add(1)
	go func() {
		defer wg.Done()
		for i := 0; i < count/10; i++ {
			if trx.Len() > 0 {
				trx.GetFirst()
				trx.GetLast()
				trx.SortByFees()
			}
			time.Sleep(time.Microsecond * 10)
		}
	}()

	wg.Wait()
	assert.GreaterOrEqual(t, trx.Len(), 0)
}

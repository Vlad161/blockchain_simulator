package storage

import (
	"slices"
	"sync"

	"blocks/internal/entities"
)

type Storage interface {
	GetFirst() *entities.Transaction
	GetLast() *entities.Transaction
	First() *entities.Transaction
	Last() *entities.Transaction
	Put(v ...entities.Transaction)
	SortByFees()
	Len() int
}

type transactions struct {
	mux sync.RWMutex
	trx []entities.Transaction
}

func NewTransaction() *transactions {
	return &transactions{
		trx: make([]entities.Transaction, 0),
	}
}

func (s *transactions) GetFirst() *entities.Transaction {
	s.mux.RLock()
	defer s.mux.RUnlock()

	if len(s.trx) == 0 {
		return nil
	}

	return &s.trx[0]
}

func (s *transactions) GetLast() *entities.Transaction {
	s.mux.RLock()
	defer s.mux.RUnlock()

	if len(s.trx) == 0 {
		return nil
	}

	return &s.trx[len(s.trx)-1]
}

func (s *transactions) First() *entities.Transaction {
	s.mux.Lock()
	defer s.mux.Unlock()

	if len(s.trx) == 0 {
		return nil
	}

	v := s.trx[0]
	s.trx = s.trx[1:]
	return &v
}

func (s *transactions) Last() *entities.Transaction {
	s.mux.Lock()
	defer s.mux.Unlock()

	if len(s.trx) == 0 {
		return nil
	}

	v := s.trx[len(s.trx)-1]
	s.trx = s.trx[:len(s.trx)-1]
	return &v
}

func (s *transactions) Put(v ...entities.Transaction) {
	s.mux.Lock()
	defer s.mux.Unlock()

	s.trx = append(s.trx, v...)
}

func (s *transactions) SortByFees() {
	s.mux.Lock()
	defer s.mux.Unlock()

	slices.SortFunc(s.trx, func(a, b entities.Transaction) int {
		if a.Fee < b.Fee {
			return -1
		} else if a.Fee > b.Fee {
			return 1
		}
		return 0
	})
}

func (s *transactions) Len() int {
	return len(s.trx)
}

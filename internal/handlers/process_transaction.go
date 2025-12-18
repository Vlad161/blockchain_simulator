package handlers

import (
	"encoding/json"
	"log"
	"net/http"
)

type (
	//go:generate mockery --name ProcessingService --outpkg mocks --output mocks
	ProcessingService interface {
		ProcessTransaction(id string) error
	}

	processTransactionRequest struct {
		ID string `json:"id"`
	}
)

func ProcessTransaction(srv ProcessingService) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var req processTransactionRequest
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			log.Println("Error decoding request:", err)
			w.WriteHeader(http.StatusBadRequest)
			w.Write([]byte(err.Error()))
			return
		}

		if err := srv.ProcessTransaction(req.ID); err != nil {
			log.Println("Process transaction error:", err)
			w.WriteHeader(http.StatusInternalServerError)
			w.Write([]byte(err.Error()))
			return
		}

		w.WriteHeader(http.StatusOK)
	}
}

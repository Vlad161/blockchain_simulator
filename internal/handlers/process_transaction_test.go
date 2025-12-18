package handlers_test

import (
	"blocks/internal/handlers"
	"blocks/internal/handlers/mocks"
	"bytes"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestProcessTransaction(t *testing.T) {
	tests := []struct {
		name           string
		requestBody    interface{}
		mockSetup      func(s *mocks.MockProcessingService)
		expectedStatus int
	}{
		{
			name: "success",
			requestBody: map[string]string{
				"id": "tx1",
			},
			mockSetup: func(s *mocks.MockProcessingService) {
				s.On("ProcessTransaction", "tx1").Return(nil)
			},
			expectedStatus: http.StatusOK,
		},
		{
			name:           "bad request - invalid json",
			requestBody:    "invalid-json",
			mockSetup:      func(s *mocks.MockProcessingService) {},
			expectedStatus: http.StatusBadRequest,
		},
		{
			name: "internal server error",
			requestBody: map[string]string{
				"id": "tx2",
			},
			mockSetup: func(s *mocks.MockProcessingService) {
				s.On("ProcessTransaction", "tx2").Return(errors.New("service error"))
			},
			expectedStatus: http.StatusInternalServerError,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			mockService := mocks.NewMockProcessingService(t)
			tt.mockSetup(mockService)

			handler := handlers.ProcessTransaction(mockService)

			var body []byte
			if s, ok := tt.requestBody.(string); ok {
				body = []byte(s)
			} else {
				body, _ = json.Marshal(tt.requestBody)
			}

			req := httptest.NewRequest(http.MethodPost, "/processTransaction", bytes.NewBuffer(body))
			w := httptest.NewRecorder()

			handler(w, req)

			assert.Equal(t, tt.expectedStatus, w.Code)
		})
	}
}

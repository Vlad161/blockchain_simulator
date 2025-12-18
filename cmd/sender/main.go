package main

import (
	"bytes"
	"encoding/json"
	"log"
	"net/http"
	"os"
	"time"

	"github.com/google/uuid"
)

func main() {
	addr := os.Getenv("CORE_ADDR")
	if len(addr) == 0 {
		addr = "http://localhost:8081"
	}
	type req struct {
		ID string `json:"id"`
	}

	cl := &http.Client{
		Timeout: 1 * time.Second,
	}

	for range 1_000 {
		time.Sleep(100 * time.Millisecond)

		bb, err := json.Marshal(req{ID: uuid.New().String()})
		if err != nil {
			log.Println(err)
			continue
		}

		resp, err := cl.Post(
			addr+"/processTransaction",
			"application/json",
			bytes.NewBuffer(bb),
		)
		if err != nil || (resp != nil && resp.StatusCode != http.StatusOK) {
			log.Println(err)
			continue
		}
		resp.Body.Close()
	}

	log.Println("Sender is Done")
}

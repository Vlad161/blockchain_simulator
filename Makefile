.PHONY: gen up test

gen:
	go generate ./...

up:
	docker compose up --build

test:
	go test --count=1 -v ./...
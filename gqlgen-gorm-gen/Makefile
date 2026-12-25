run:
	go run cmd/api/main.go

generate:
	@go run cmd/gen/main.go
	@go generate ./...

seed:
	@go run script/seed.go

reset-and-seed:
	@rm -rf dev.db
	@make seed

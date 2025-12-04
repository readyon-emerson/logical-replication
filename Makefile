.PHONY: up down migrate replication setup clean logs web

up:
	docker compose up -d

down:
	docker compose down

clean:
	docker compose down -v

migrate:
	go run ./cmd/migrate

replication:
	./scripts/setup-replication.sh

logs:
	docker compose logs -f

web:
	go run ./cmd/web

setup: up
	@echo "Waiting for databases..."
	@sleep 3
	@$(MAKE) migrate
	@$(MAKE) replication
	@echo "Setup complete"
	@$(MAKE) web


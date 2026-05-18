.PHONY: up down logs psql db-status db-reset migrate-up migrate-down sqlc-gen run-back run-front e2e-step3 e2e-step4 e2e-step5 e2e-final

DB_URL ?= postgres://postgres:postgres@localhost:15432/vpn_admin?sslmode=disable

up:
	docker compose up -d

down:
	docker compose down

logs:
	docker compose logs -f

psql:
	docker compose exec postgres psql -U postgres -d vpn_admin

db-status:
	docker compose exec backend goose -dir migrations postgres "$$DATABASE_URL" status

db-reset:
	docker compose down -v && docker compose up -d

migrate-up:
	goose -dir migrations postgres "$(DB_URL)" up

migrate-down:
	goose -dir migrations postgres "$(DB_URL)" down

sqlc-gen:
	docker run --rm -v "$$PWD:/src" -w /src sqlc/sqlc generate

run-back:
	go run ./cmd/server

run-front:
	cd frontend && npm run dev

e2e-step3:
	bash scripts/e2e-step3.sh

e2e-step4:
	bash scripts/e2e-step4.sh

e2e-step5:
	bash scripts/e2e-step5.sh

e2e-final:
	bash scripts/e2e-final.sh

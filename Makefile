# PostgreSQL for local development, on its own port and container.
DB_PORT ?= 5460
DB_URL = postgres://postinone:postinone-local@127.0.0.1:$(DB_PORT)/postinone?sslmode=disable
TEST_URL = postgres://postinone:postinone-local@127.0.0.1:$(DB_PORT)/postinone_test?sslmode=disable

.PHONY: db test run web

db:
	docker start postinone-db 2>/dev/null || docker run -d --name postinone-db -p 127.0.0.1:$(DB_PORT):5432 \
		-e POSTGRES_USER=postinone -e POSTGRES_PASSWORD=postinone-local -e POSTGRES_DB=postinone \
		-v postinone-db:/var/lib/postgresql/data postgres:17-alpine
	until docker exec postinone-db pg_isready -q -h 127.0.0.1 -U postinone; do sleep 1; done
	docker exec postinone-db psql -qtc "SELECT 1 FROM pg_database WHERE datname='postinone_test'" -U postinone -d postinone | grep -q 1 || \
		docker exec postinone-db createdb -U postinone postinone_test

web:
	cd web && pnpm install --frozen-lockfile && pnpm build

test: db
	go vet ./...
	TEST_DATABASE_URL="$(TEST_URL)" go test -race -count=1 ./...
	cd web && pnpm install --frozen-lockfile && pnpm test && pnpm build

# Loads .env if present. DATABASE_URL defaults to the local container.
run: db web
	set -a; [ ! -f .env ] || . ./.env; set +a; DATABASE_URL="$${DATABASE_URL:-$(DB_URL)}" go run ./cmd/server

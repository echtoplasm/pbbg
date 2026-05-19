.PHONY: dev dev-down staging staging-down logs ps shell-app shell-db shell-redis clean

COMPOSE_BASE := docker-compose.yml

# ─── Dev ──────────────────────────────────────────────────────────────────────
dev:
	docker compose \
		--env-file .env.dev \
		-f docker-compose.yml \
		-f docker-compose.dev.yml \
		up --build

dev-down:
	PBBG_ENV=dev docker compose \
		-f $(COMPOSE_BASE) \
		-f docker-compose.dev.yml \
		down

# ─── Staging ──────────────────────────────────────────────────────────────────
staging:
	PBBG_ENV=staging docker compose \
		-f $(COMPOSE_BASE) \
		-f docker-compose.staging.yml \
		up --build -d

staging-down:
	PBBG_ENV=staging docker compose \
		-f $(COMPOSE_BASE) \
		-f docker-compose.staging.yml \
		down

# ─── Utilities ────────────────────────────────────────────────────────────────
logs:
	PBBG_ENV=dev docker compose -f $(COMPOSE_BASE) -f docker-compose.dev.yml logs -f

ps:
	PBBG_ENV=dev docker compose -f $(COMPOSE_BASE) -f docker-compose.dev.yml ps

shell-app:
	PBBG_ENV=dev docker compose -f $(COMPOSE_BASE) -f docker-compose.dev.yml \
		exec app sh

shell-db:
	PBBG_ENV=dev docker compose -f $(COMPOSE_BASE) -f docker-compose.dev.yml \
		exec postgres psql -U pbbg -d pbbg

shell-redis:
	PBBG_ENV=dev docker compose -f $(COMPOSE_BASE) -f docker-compose.dev.yml \
		exec redis redis-cli -a $${REDIS_PASSWORD}

clean:
	PBBG_ENV=dev docker compose -f $(COMPOSE_BASE) -f docker-compose.dev.yml \
		down -v --remove-orphans

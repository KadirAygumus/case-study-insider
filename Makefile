TEST_COMPOSE = docker compose -f docker-compose.test.yml

.PHONY: test eval
# Runs both parts even if the first one fails, always removes the containers, and
# fails if one of the parts did.
test:
	@$(TEST_COMPOSE) run --rm -T test; backend=$$?; \
	$(TEST_COMPOSE) run --rm -T --build web-test; frontend=$$?; \
	$(TEST_COMPOSE) down; \
	exit $$((backend || frontend))

# Asks the real Claude, so it costs money. CASE=shorter runs only that example.
# The build writes to stderr, so that only the report can be saved in a file.
eval:
	@docker compose build eval >&2
	@docker compose run --rm -T eval eval $(CASE)

TEST_COMPOSE = docker compose -f docker-compose.test.yml

.PHONY: test eval
# Always removes the containers, then exits with the result of the tests.
test:
	@$(TEST_COMPOSE) run --rm -T test; status=$$?; \
	$(TEST_COMPOSE) down; \
	exit $$status

# Asks the real Claude, so it costs money. CASE=shorter runs only that example.
# The build writes to stderr, so that only the report can be saved in a file.
eval:
	@docker compose build eval >&2
	@docker compose run --rm -T eval eval $(CASE)

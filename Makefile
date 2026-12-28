TEST_COMPOSE = docker compose -f docker-compose.test.yml

.PHONY: test eval
# Always removes the containers, then exits with the result of the tests.
test:
	@$(TEST_COMPOSE) run --rm -T test; status=$$?; \
	$(TEST_COMPOSE) down; \
	exit $$status

# Asks the real Claude, so it costs money. CASE=shorter runs only that example.
eval:
	@docker compose run --rm --build -T eval eval $(CASE)

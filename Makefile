TEST_COMPOSE = docker compose -f docker-compose.test.yml

.PHONY: test
# Always removes the containers, then exits with the result of the tests.
test:
	@$(TEST_COMPOSE) run --rm -T test; status=$$?; \
	$(TEST_COMPOSE) down; \
	exit $$status

# The DEFAULT_GOAL variable specifies the default target that will be built
# when you run the make command without any arguments.
.DEFAULT_GOAL := all

RED = \033[0;31m
YELLOW = \033[1;33m
BLUE = \033[0;34m
GREEN = \033[0;32m
NC = \033[0m

.PHONY: check_mise
check_mise:
	@echo "$(YELLOW)Checking if mise is installed...$(NC)"
	@if ! command -v mise > /dev/null; then \
		echo "$(RED)Error: mise is not installed. Please install it and try again.$(NC)"; \
		echo "$(RED)Consult the docs here: https://mise.jdx.dev/getting-started.html$(NC)"; \
		echo "$(BLUE)The easiest way to install is with:$(NC)"; \
		echo "$(BLUE)curl https://mise.run | sh$(NC)"; \
		exit 1; \
	fi
	@echo "mise is installed."
	mise install

.PHONY: all
all: stop
	mise exec -- temporal server start-dev &
	@for i in $$(seq 1 60); do \
		mise exec -- temporal operator cluster health > /dev/null 2>&1 && exit 0; \
		sleep 1; \
	done; \
	echo "$(RED)Error: Temporal did not become healthy in time.$(NC)"; \
	exit 1
	mise exec -- task run:all

.PHONY: stop
stop: check_mise
	mise exec -- killport --no-fail 7233
	sleep 1
	docker compose stop

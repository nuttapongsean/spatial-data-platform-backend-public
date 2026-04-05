# Variables
BINARY_NAME=spatial-backend
DOCS_DIR=docs
API_ENTRY=api/openapi.yaml
API_BUNDLED=$(DOCS_DIR)/swagger.yaml
MODULE_PATH=github.com/nuttapongsaen/spatial-data-platform-backend

.PHONY: all build run test clean generate docs tidy check-tools codegen

all: generate build

# --- Setup & Tools ---
check-tools:
	@npx --version > /dev/null 2>&1 || (echo "Error: npx not found" && exit 1)
	@go version > /dev/null 2>&1 || (echo "Error: go not found" && exit 1)

# Generate code and documentation
generate: codegen docs

# Dynamic API generation for all domains in /api (Standardized structure)
# ใช้ Bash loop เพื่อความชัวร์บน make (รองรับ Git Bash / MinGW)
codegen: check-tools
	@echo "Starting generation for all modules..."
	@for dir in api/*/; do \
		if [ -f "$$dir/openapi.yaml" ]; then \
			module=$$(basename "$$dir"); \
			echo "--- Processing module: $$module ---"; \
			mkdir -p "internal/$$module/api"; \
			npx @redocly/cli lint "$$dir/openapi.yaml" || true; \
			npx @redocly/cli bundle "$$dir/openapi.yaml" --output "$$dir/openapi.bundled.yaml"; \
			go run github.com/oapi-codegen/oapi-codegen/v2/cmd/oapi-codegen@v2.6.0 \
				-package "$${module}api" \
				-generate models,echo-server,embedded-spec \
				-o "internal/$$module/api/openapi_gen.go" \
				"$$dir/openapi.bundled.yaml"; \
			rm "$$dir/openapi.bundled.yaml"; \
		fi; \
	done
	@echo "Generation complete!"

# Generate Documentation using Redocly (Bundle & Build HTML)
docs:
	@echo "Bundling and generating API documentation..."
	@mkdir -p $(DOCS_DIR)
	npx @redocly/cli bundle $(API_ENTRY) --output $(API_BUNDLED)
	npx @redocly/cli build-docs $(API_BUNDLED) --output $(DOCS_DIR)/index.html --title "Spatial Data Platform API"
	@echo "Documentation complete! Check '$(DOCS_DIR)/index.html'"

# Build the application
build:
	@echo Building binary...
	go build -o bin\$(BINARY_NAME) cmd\main.go

# Run the application
run:
	@echo Running application...
	air

# Run tests
test:
	@echo Running tests...
	go test -v ./...

# Clean build artifacts
clean:
	@echo Cleaning up...
	@if exist bin rmdir /s /q bin
	@if exist docs rmdir /s /q docs
	@echo Cleaned.

# Tidy go modules
tidy:
	@echo Tidying go modules...
	go mod tidy

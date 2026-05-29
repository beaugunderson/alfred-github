BINARY := gh-alfred
WORKFLOW := GitHub-Repo-Jump.alfredworkflow
BUILD_DIR := build

.PHONY: build bundle install clean test

build:
	go build -ldflags="-s -w" -o $(BINARY) .

bundle: build
	@rm -rf $(BUILD_DIR)
	@mkdir -p $(BUILD_DIR)/workflow
	@cp workflow/info.plist $(BUILD_DIR)/workflow/
	@[ -f workflow/icon.png ] && cp workflow/icon.png $(BUILD_DIR)/workflow/ || true
	@cp $(BINARY) $(BUILD_DIR)/workflow/
	@cd $(BUILD_DIR)/workflow && zip -qr ../$(WORKFLOW) .
	@echo "Built $(BUILD_DIR)/$(WORKFLOW) — double-click to install in Alfred"

# Install directly into Alfred's workflows directory (skip the .alfredworkflow round-trip).
# Looks for an existing install by bundleid, otherwise creates a new directory.
install: build
	@bash scripts/install.sh

test:
	go test ./...

clean:
	@rm -rf $(BUILD_DIR) $(BINARY)

BINARY_NAME=sauriApp
ENTRY_DIR=cmd/server

build:
	@echo "Building Sauri..."
	@go build -o tmp/${BINARY_NAME} ./${ENTRY_DIR}
	@echo "Sauri built!"

run: build
	@echo "Starting Sauri..."
	@./tmp/${BINARY_NAME} &
	@echo "Sauri started!"

clean:
	@echo "Cleaning..."
	@go clean
	@rm tmp/${BINARY_NAME}
	@echo "Cleaned!"

start_compose:
	docker compose up -d

stop_compose:
	docker compose down

test:
	@echo "Testing..."
	@go test ./...
	@echo "Done!"

start: run

stop:
	@echo "Stopping Sauri..."
	@-pkill -SIGTERM -f "./tmp/${BINARY_NAME}"
	@echo "Stopped Sauri!"

restart: stop start
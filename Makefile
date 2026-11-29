# Author: Utku Koca, xkocaut00
# Author: Mohamed Abdrabou, xabdram00

.PHONY: help run test

BIN_NAME = fvs
ifeq ($(OS),Windows_NT)
	BIN_NAME = fvs.exe
endif

help: pre
	@echo "Specify a command: run, test, build"

pre:
	@echo "Detected OS: $(OS)"

run: pre
	go run .

bench: pre
	go test -run '^$$' -bench '^BenchmarkFVS$$' -benchmem -benchtime=50ms -count=1 -cpu=1

build: pre
	rm -rf ./dist/
	mkdir -p ./dist/
	go build -v -o ./dist/$(BIN_NAME) .

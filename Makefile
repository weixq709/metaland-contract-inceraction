.PHONY: abi run

# 加载env文件
-include .env
export

SOURCE_DIR ?= ./contracts/abi
BIN_DIR ?= ./contracts/bin
OUTPUT_DIR ?= ./src/sol

abi:
	go run ./cmd/abi/main.go --source-dir=$(SOURCE_DIR) --output-dir=$(OUTPUT_DIR) --bin-dir=$(BIN_DIR)

run:
	go run ./src/main.go --contract-address=$(CONTRACT_ADDRESS)
.PHONY: build test coverage clean deploy-local deploy-sepolia
# 加载env文件
-include .env
export

build:
	forge build

test:
	forge test

coverage:
	forge coverage --exclude-tests --no-match-coverage "deploy/"

clean:
	forge clean

deploy-local:
	@echo "Deploying to anvil..."
	forge script deploy/Counter.s.sol:CounterScript \
			--rpc-url $(RPC_URL) \
			--private-key $(PRIVATE_KEY) \
    		--broadcast \
    		--legacy \

deploy-sepolia:
	@echo "Deploying to sepolia..."
	forge script deploy/Counter.s.sol:CounterScript \
			--rpc-url $(RPC_URL) \
			--private-key $(PRIVATE_KEY) \
			--broadcast \
			--verify \
			--etherscan-api-key $(ETH_API_KEY) \
			--verifier etherscan \
			--slow

generate-bin:
	node ./script/generate-bin.js --source=$(OUT_PATH) --target=$(ABI_OUTPUT) --filter=$(FILTERS)

generate-abi:
	node ./script/generate-abi.js


package main

import (
	"context"
	"flag"
	"fmt"
	"log"
	"metaland-contract-interaction/src/sol"
	"os"
	"path"
	"strings"

	"github.com/ethereum/go-ethereum/accounts/abi/bind"
	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/crypto"
	"github.com/ethereum/go-ethereum/ethclient"
	"github.com/joho/godotenv"
)

var (
	workspace string
	envPath   string
)

func init() {
	workspace, _ = os.Getwd()
	envPath = path.Join(workspace, ".env")
}

func main() {
	// 合约地址
	contractAddressArg := flag.String("contract-address", "", "")
	flag.Parse()

	err := godotenv.Load(envPath)
	if err != nil {
		log.Fatal("Error loading .env file")
		return
	}

	client, err := ethclient.Dial(os.Getenv("ETH_RPC_URL"))
	if err != nil {
		log.Fatal(err)
		return
	}

	privateKey, err := crypto.HexToECDSA(strings.TrimPrefix(os.Getenv("PRIVATE_KEY"), "0x"))
	chainID, err := client.ChainID(context.Background())
	if err != nil {
		log.Fatal(err)
		return
	}

	auth, err := bind.NewKeyedTransactorWithChainID(privateKey, chainID)
	if err != nil {
		log.Fatal(err)
		return
	}

	var contractAddress common.Address
	if *contractAddressArg == "" {
		var instanceAddress *common.Address
		// 未传入合约地址，需要手动部署
		instanceAddress, err = deployContract(client, auth)
		if err != nil {
			log.Fatal(err)
			return
		}
		contractAddress = *instanceAddress
		fmt.Printf("Contract deployed at: %s\n", contractAddress.Hex())
	} else {
		contractAddress = common.HexToAddress(*contractAddressArg)
	}

	// 创建合约对象
	counter, err := sol.NewCounter(contractAddress, client)
	if err != nil {
		log.Fatal(err)
		return
	}

	sender := crypto.PubkeyToAddress(privateKey.PublicKey)

	// 先读取初始值
	initialNum, err := counter.Number(&bind.CallOpts{From: sender})
	if err != nil {
		log.Fatal(err)
		return
	}
	fmt.Printf("Initial num = %d\n", initialNum)

	// 调用合约方法
	tx, err := counter.Increment(auth)
	if err != nil {
		log.Fatal(err)
		return
	}

	fmt.Println("Transaction hash:", tx.Hash().Hex())
	fmt.Println("Waiting for transaction to be mined...")

	// 等待交易被确认
	receipt, err := bind.WaitMined(context.Background(), client, tx)
	if err != nil {
		log.Fatal("Failed to wait for transaction:", err)
		return
	}

	fmt.Printf("Transaction confirmed in block %d\n", receipt.BlockNumber.Int64())

	// 等待交易确认后读取状态
	num, err := counter.Number(&bind.CallOpts{From: sender})
	if err != nil {
		log.Fatal(err)
		return
	}
	fmt.Printf("num = %d\n", num)
}

func deployContract(client *ethclient.Client, auth *bind.TransactOpts) (*common.Address, error) {
	address, _, _, err := sol.DeployCounter(auth, client)
	if err != nil {
		return nil, fmt.Errorf("failed to deploy contract: %v", err)
	}
	return &address, nil
}

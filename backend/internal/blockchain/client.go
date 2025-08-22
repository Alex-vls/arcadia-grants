package blockchain

import (
	"context"
	"crypto/ecdsa"
	"fmt"
	"math/big"
	"strings"

	"arcadia-grants/internal/config"

	"github.com/ethereum/go-ethereum"
	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/core/types"
	"github.com/ethereum/go-ethereum/crypto"
	"github.com/ethereum/go-ethereum/ethclient"
)

// Client represents the blockchain client
type Client struct {
	client      *ethclient.Client
	config      config.BlockchainConfig
	privateKey  *ecdsa.PrivateKey
	fromAddress common.Address
}

// NewClient creates a new blockchain client
func NewClient(cfg config.BlockchainConfig) (*Client, error) {
	client, err := ethclient.Dial(cfg.RPCURL)
	if err != nil {
		return nil, fmt.Errorf("failed to connect to blockchain: %w", err)
	}

	var privateKey *ecdsa.PrivateKey
	var fromAddress common.Address

	if cfg.PrivateKey != "" {
		privateKey, err = crypto.HexToECDSA(strings.TrimPrefix(cfg.PrivateKey, "0x"))
		if err != nil {
			return nil, fmt.Errorf("invalid private key: %w", err)
		}

		publicKey := privateKey.Public()
		publicKeyECDSA, ok := publicKey.(*ecdsa.PublicKey)
		if !ok {
			return nil, fmt.Errorf("error casting public key to ECDSA")
		}

		fromAddress = crypto.PubkeyToAddress(*publicKeyECDSA)
	}

	return &Client{
		client:      client,
		config:      cfg,
		privateKey:  privateKey,
		fromAddress: fromAddress,
	}, nil
}

// GetBalance returns the balance of an address
func (c *Client) GetBalance(ctx context.Context, address common.Address) (*big.Int, error) {
	return c.client.BalanceAt(ctx, address, nil)
}

// GetBlockNumber returns the latest block number
func (c *Client) GetBlockNumber(ctx context.Context) (uint64, error) {
	return c.client.BlockNumber(ctx)
}

// GetTransactionReceipt returns the receipt of a transaction
func (c *Client) GetTransactionReceipt(ctx context.Context, txHash common.Hash) (*types.Receipt, error) {
	return c.client.TransactionReceipt(ctx, txHash)
}

// SendTransaction sends a transaction
func (c *Client) SendTransaction(ctx context.Context, to common.Address, value *big.Int, data []byte) (*types.Transaction, error) {
	if c.privateKey == nil {
		return nil, fmt.Errorf("private key not configured")
	}

	// Get the nonce
	nonce, err := c.client.PendingNonceAt(ctx, c.fromAddress)
	if err != nil {
		return nil, fmt.Errorf("failed to get nonce: %w", err)
	}

	// Get gas price
	gasPrice, err := c.client.SuggestGasPrice(ctx)
	if err != nil {
		return nil, fmt.Errorf("failed to get gas price: %w", err)
	}

	// Estimate gas limit
	msg := ethereum.CallMsg{
		From:  c.fromAddress,
		To:    &to,
		Value: value,
		Data:  data,
	}
	gasLimit, err := c.client.EstimateGas(ctx, msg)
	if err != nil {
		return nil, fmt.Errorf("failed to estimate gas: %w", err)
	}

	// Create transaction
	tx := types.NewTransaction(nonce, to, value, gasLimit, gasPrice, data)

	// Sign transaction
	chainID, err := c.client.NetworkID(ctx)
	if err != nil {
		return nil, fmt.Errorf("failed to get chain ID: %w", err)
	}

	signedTx, err := types.SignTx(tx, types.NewEIP155Signer(chainID), c.privateKey)
	if err != nil {
		return nil, fmt.Errorf("failed to sign transaction: %w", err)
	}

	// Send transaction
	err = c.client.SendTransaction(ctx, signedTx)
	if err != nil {
		return nil, fmt.Errorf("failed to send transaction: %w", err)
	}

	return signedTx, nil
}

// WaitForTransaction waits for a transaction to be mined
func (c *Client) WaitForTransaction(ctx context.Context, tx *types.Transaction) (*types.Receipt, error) {
	return c.client.TransactionReceipt(ctx, tx.Hash())
}

// CallContract calls a contract method (read-only)
func (c *Client) CallContract(ctx context.Context, to common.Address, data []byte) ([]byte, error) {
	msg := ethereum.CallMsg{
		To:   &to,
		Data: data,
	}
	return c.client.CallContract(ctx, msg, nil)
}

// GetContractAddress returns the contract address from config
func (c *Client) GetContractAddress(contractType string) (common.Address, error) {
	var address string
	switch contractType {
	case "grants":
		address = c.config.GrantsContract
	case "voting":
		address = c.config.VotingContract
	case "distribution":
		address = c.config.DistributionContract
	case "charity":
		address = c.config.CharityContract
	default:
		return common.Address{}, fmt.Errorf("unknown contract type: %s", contractType)
	}

	if address == "" {
		return common.Address{}, fmt.Errorf("contract address not configured for %s", contractType)
	}

	if !common.IsHexAddress(address) {
		return common.Address{}, fmt.Errorf("invalid contract address: %s", address)
	}

	return common.HexToAddress(address), nil
}

// Close closes the blockchain client
func (c *Client) Close() {
	if c.client != nil {
		c.client.Close()
	}
}

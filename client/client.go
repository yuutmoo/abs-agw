package agw

import (
	"abs-agw/constants"
	"abs-agw/types"
	"context"
	"crypto/ecdsa"
	"encoding/hex"
	"fmt"
	"math/big"
	"strings"

	"github.com/ethereum/go-ethereum"
	"github.com/ethereum/go-ethereum/accounts/abi"
	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/common/math"
	"github.com/ethereum/go-ethereum/crypto"
	"github.com/ethereum/go-ethereum/ethclient"
	"github.com/ethereum/go-ethereum/rlp"
	"github.com/ethereum/go-ethereum/signer/core/apitypes"
)

// Client represents an Abstract Global Wallet client
type Client struct {
	rpcURL           string
	privateKey       *ecdsa.PrivateKey
	client           *ethclient.Client
	eoaAddress       common.Address
	agwAddress       common.Address
	validatorAddress common.Address
	chainID          int64
}

// Config contains AGW client configuration
type Config struct {
	RPCURL        string
	PrivateKeyHex string
	AGWAddress    string
	ChainID       int64
}

// NewClient creates a new AGW client
func NewClient(config Config) (*Client, error) {
	client, err := ethclient.Dial(config.RPCURL)
	if err != nil {
		return nil, fmt.Errorf("failed to connect to RPC: %w", err)
	}

	privateKey, err := crypto.HexToECDSA(strings.TrimSpace(config.PrivateKeyHex))
	if err != nil {
		return nil, fmt.Errorf("failed to parse private key: %w", err)
	}

	publicKey := privateKey.Public().(*ecdsa.PublicKey)
	eoaAddress := crypto.PubkeyToAddress(*publicKey)

	if config.ChainID == 0 {
		config.ChainID = 2741 // Abstract mainnet
	}
	salt := crypto.Keccak256Hash(eoaAddress.Bytes())
	fAbi, _ := abi.JSON(strings.NewReader(constants.FactoryABI))
	data, _ := fAbi.Pack("getAddressForSalt", salt)
	factoryAddress := constants.SmartAccountFactoryAddress
	res, _ := client.CallContract(context.Background(), ethereum.CallMsg{To: &factoryAddress, Data: data}, nil)
	out, _ := fAbi.Unpack("getAddressForSalt", res)
	agw := out[0].(common.Address)

	return &Client{
		rpcURL:           config.RPCURL,
		privateKey:       privateKey,
		client:           client,
		eoaAddress:       eoaAddress,
		agwAddress:       agw,
		validatorAddress: constants.EOAValidatorAddress,
		chainID:          config.ChainID,
	}, nil
}

func (c *Client) GetEOAAddress() common.Address {
	return c.eoaAddress
}

func (c *Client) GetAGWAddress() common.Address {
	return c.agwAddress
}

func (c *Client) GetNonce() (uint64, error) {
	return c.client.PendingNonceAt(context.Background(), c.agwAddress)
}

// SendTransaction sends an AGW transaction
func (c *Client) SendTransaction(txData types.TxData) (string, error) {
	nonce, err := c.GetNonce()
	if err != nil {
		return "", fmt.Errorf("failed to get nonce: %w", err)
	}

	txData.SetDefaults()

	tx := txData.ToTransaction(c.agwAddress, big.NewInt(int64(nonce)), big.NewInt(c.chainID))

	signature, err := c.signEIP712Transaction(tx)
	if err != nil {
		return "", fmt.Errorf("failed to sign EIP-712: %w", err)
	}

	agwSignature := c.encodeAGWSignature(signature)

	return c.sendTransaction(tx, agwSignature)
}

// sendTransactionWithTypes sends transaction using new type system
func (c *Client) sendTransaction(tx *types.Transaction, signature []byte) (string, error) {
	var txHash string
	var err error

	rawTxHex := c.serializeTransaction(tx, signature)
	err = c.client.Client().CallContext(context.Background(), &txHash, "eth_sendRawTransaction", rawTxHex)
	if err == nil {
		return txHash, nil
	}
	return "", err
}

// signEIP712Transaction performs EIP-712 signing using new types structure
func (c *Client) signEIP712Transaction(tx *types.Transaction) ([]byte, error) {
	eip712Tx := tx.ToEIP712Transaction()

	typedData := apitypes.TypedData{
		Types: apitypes.Types{
			"EIP712Domain": []apitypes.Type{
				{Name: "name", Type: "string"},
				{Name: "version", Type: "string"},
				{Name: "chainId", Type: "uint256"},
			},
			"Transaction": []apitypes.Type{
				{Name: "txType", Type: "uint256"},
				{Name: "from", Type: "uint256"},
				{Name: "to", Type: "uint256"},
				{Name: "gasLimit", Type: "uint256"},
				{Name: "gasPerPubdataByteLimit", Type: "uint256"},
				{Name: "maxFeePerGas", Type: "uint256"},
				{Name: "maxPriorityFeePerGas", Type: "uint256"},
				{Name: "paymaster", Type: "uint256"},
				{Name: "nonce", Type: "uint256"},
				{Name: "value", Type: "uint256"},
				{Name: "data", Type: "bytes"},
				{Name: "factoryDeps", Type: "bytes32[]"},
				{Name: "paymasterInput", Type: "bytes"},
			},
		},
		PrimaryType: "Transaction",
		Domain: apitypes.TypedDataDomain{
			Name:    "zkSync",
			Version: "2",
			ChainId: math.NewHexOrDecimal256(c.chainID),
		},
		Message: map[string]interface{}{
			"txType":                 eip712Tx.TxType,
			"from":                   eip712Tx.From,
			"to":                     eip712Tx.To,
			"gasLimit":               eip712Tx.GasLimit,
			"gasPerPubdataByteLimit": eip712Tx.GasPerPubdataByteLimit,
			"maxFeePerGas":           eip712Tx.MaxFeePerGas,
			"maxPriorityFeePerGas":   eip712Tx.MaxPriorityFeePerGas,
			"paymaster":              eip712Tx.Paymaster,
			"nonce":                  eip712Tx.Nonce,
			"value":                  eip712Tx.Value,
			"data":                   eip712Tx.Data,
			"factoryDeps":            eip712Tx.FactoryDeps,
			"paymasterInput":         eip712Tx.PaymasterInput,
		},
	}

	domainSeparator, err := typedData.HashStruct("EIP712Domain", typedData.Domain.Map())
	if err != nil {
		return nil, fmt.Errorf("failed to generate domain hash: %w", err)
	}

	typedHash, err := typedData.HashStruct(typedData.PrimaryType, typedData.Message)
	if err != nil {
		return nil, fmt.Errorf("failed to generate message hash: %w", err)
	}

	rawData := crypto.Keccak256([]byte("\x19\x01"), domainSeparator, typedHash)

	signature, err := crypto.Sign(rawData, c.privateKey)
	if err != nil {
		return nil, fmt.Errorf("failed to sign: %w", err)
	}

	// Adjust V value
	if signature[64] < 27 {
		signature[64] += 27
	}

	return signature, nil
}

// encodeAGWSignature encodes AGW signature
func (c *Client) encodeAGWSignature(rawSignature []byte) []byte {
	// encodeAbiParameters(['bytes', 'address', 'bytes[]'], [rawSignature, validator, hookData])
	bytesType, _ := abi.NewType("bytes", "", nil)
	addressType, _ := abi.NewType("address", "", nil)
	bytesArrayType, _ := abi.NewType("bytes[]", "", nil)

	arguments := abi.Arguments{
		{Type: bytesType},
		{Type: addressType},
		{Type: bytesArrayType},
	}

	hookData := [][]byte{}
	packed, err := arguments.Pack(rawSignature, c.validatorAddress, hookData)
	if err != nil {
		panic(fmt.Sprintf("failed to encode AGW signature: %v", err))
	}

	return packed
}

// serializeTransactionWithTypes serializes transaction using new type system
func (c *Client) serializeTransaction(tx *types.Transaction, signature []byte) string {
	rawTx := tx.ToRawTransaction(signature)

	encoded, err := rlp.EncodeToBytes(rawTx.AsSlice())
	if err != nil {
		panic(fmt.Sprintf("failed to RLP encode: %v", err))
	}

	// concatHex(['0x71', toRlp(serializedTransaction)])
	result := append([]byte{0x71}, encoded...)
	return "0x" + hex.EncodeToString(result)
}

// serializeToRawTransaction serializes to RLP format (backward compatibility)
func (c *Client) serializeToRawTransaction(originalTx map[string]interface{}, signature []byte) string {
	to := originalTx["to"].(string)
	from := originalTx["from"].(string)

	serializedTransaction := []interface{}{
		big.NewInt(int64(originalTx["nonce"].(int))),           // nonce
		big.NewInt(originalTx["maxPriorityFeePerGas"].(int64)), // maxPriorityFeePerGas
		big.NewInt(originalTx["maxFeePerGas"].(int64)),         // maxFeePerGas
		big.NewInt(originalTx["gas"].(int64)),                  // gas
		common.HexToAddress(to),                                // to
		big.NewInt(0),                                          // value
		[]byte{},                                               // data
		big.NewInt(c.chainID),                                  // chainId
		[]byte{},                                               // empty string
		[]byte{},                                               // empty string
		big.NewInt(c.chainID),                                  // chainId
		common.HexToAddress(from),                              // from
		big.NewInt(50000),                                      // gasPerPubdataDefault
		[]interface{}{},                                        // factoryDeps
		signature,                                              // customSignature
		[]interface{}{},                                        // paymaster && paymasterInput
	}

	encoded, err := rlp.EncodeToBytes(serializedTransaction)
	if err != nil {
		panic(fmt.Sprintf("failed to RLP encode: %v", err))
	}

	result := append([]byte{0x71}, encoded...)
	return "0x" + hex.EncodeToString(result)
}

func (c *Client) Close() {
	if c.client != nil {
		c.client.Close()
	}
}

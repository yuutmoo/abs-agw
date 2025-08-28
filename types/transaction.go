package types

import (
	"math/big"

	"github.com/ethereum/go-ethereum/common"
)

// Transaction represents a complete AGW transaction
type Transaction struct {
	To                   *common.Address `json:"to"`
	From                 *common.Address `json:"from"`
	Nonce                *big.Int        `json:"nonce"`
	Value                *big.Int        `json:"value"`
	Data                 []byte          `json:"data"`
	GasLimit             *big.Int        `json:"gasLimit"`
	MaxFeePerGas         *big.Int        `json:"maxFeePerGas"`
	MaxPriorityFeePerGas *big.Int        `json:"maxPriorityFeePerGas"`
	ChainID              *big.Int        `json:"chainId"`
	Type                 string          `json:"type"`
}

// TxData contains transaction data for user to construct transaction requests
type TxData struct {
	To                   *common.Address `json:"to"`
	Value                *big.Int        `json:"value,omitempty"`
	Data                 []byte          `json:"data,omitempty"`
	GasLimit             *big.Int        `json:"gasLimit,omitempty"`
	MaxFeePerGas         *big.Int        `json:"maxFeePerGas,omitempty"`
	MaxPriorityFeePerGas *big.Int        `json:"maxPriorityFeePerGas,omitempty"`
}

// EIP712Transaction represents transaction structure for EIP-712 signing
type EIP712Transaction struct {
	TxType                 *big.Int      `json:"txType"`
	From                   *big.Int      `json:"from"`
	To                     *big.Int      `json:"to"`
	GasLimit               *big.Int      `json:"gasLimit"`
	GasPerPubdataByteLimit *big.Int      `json:"gasPerPubdataByteLimit"`
	MaxFeePerGas           *big.Int      `json:"maxFeePerGas"`
	MaxPriorityFeePerGas   *big.Int      `json:"maxPriorityFeePerGas"`
	Paymaster              *big.Int      `json:"paymaster"`
	Nonce                  *big.Int      `json:"nonce"`
	Value                  *big.Int      `json:"value"`
	Data                   []byte        `json:"data"`
	FactoryDeps            []common.Hash `json:"factoryDeps"`
	PaymasterInput         []byte        `json:"paymasterInput"`
}

// RawTransaction represents raw transaction structure for RLP serialization
type RawTransaction struct {
	Nonce                *big.Int
	MaxPriorityFeePerGas *big.Int
	MaxFeePerGas         *big.Int
	GasLimit             *big.Int
	To                   common.Address
	Value                *big.Int
	Data                 []byte
	ChainID              *big.Int
	Reserved1            []byte
	Reserved2            []byte
	ChainID2             *big.Int
	From                 common.Address
	GasPerPubdata        *big.Int
	FactoryDeps          []interface{}
	Signature            []byte
	PaymasterData        []interface{}
}

// ToTransaction converts TxData to complete Transaction
func (td *TxData) ToTransaction(from common.Address, nonce, chainID *big.Int) *Transaction {
	return &Transaction{
		To:                   td.To,
		From:                 &from,
		Nonce:                nonce,
		Value:                td.Value,
		Data:                 td.Data,
		GasLimit:             td.GasLimit,
		MaxFeePerGas:         td.MaxFeePerGas,
		MaxPriorityFeePerGas: td.MaxPriorityFeePerGas,
		ChainID:              chainID,
		Type:                 "eip712",
	}
}

// ToEIP712Transaction converts to EIP712 signing format
func (tx *Transaction) ToEIP712Transaction() *EIP712Transaction {
	return &EIP712Transaction{
		TxType:                 big.NewInt(113),
		From:                   new(big.Int).SetBytes(tx.From.Bytes()),
		To:                     new(big.Int).SetBytes(tx.To.Bytes()),
		GasLimit:               tx.GasLimit,
		GasPerPubdataByteLimit: big.NewInt(50000),
		MaxFeePerGas:           tx.MaxFeePerGas,
		MaxPriorityFeePerGas:   tx.MaxPriorityFeePerGas,
		Paymaster:              big.NewInt(0),
		Nonce:                  tx.Nonce,
		Value:                  tx.Value,
		Data:                   tx.Data,
		FactoryDeps:            []common.Hash{},
		PaymasterInput:         []byte{},
	}
}

// ToRawTransaction converts to RLP serialization format
func (tx *Transaction) ToRawTransaction(signature []byte) *RawTransaction {
	return &RawTransaction{
		Nonce:                tx.Nonce,
		MaxPriorityFeePerGas: tx.MaxPriorityFeePerGas,
		MaxFeePerGas:         tx.MaxFeePerGas,
		GasLimit:             tx.GasLimit,
		To:                   *tx.To,
		Value:                big.NewInt(0), // Fixed to 0, actual value handled in Data
		Data:                 []byte{},      // Fixed to empty, actual data handled in signature
		ChainID:              tx.ChainID,
		Reserved1:            []byte{},
		Reserved2:            []byte{},
		ChainID2:             tx.ChainID,
		From:                 *tx.From,
		GasPerPubdata:        big.NewInt(50000),
		FactoryDeps:          []interface{}{},
		Signature:            signature,
		PaymasterData:        []interface{}{},
	}
}

// AsSlice returns slice format needed for RLP serialization
func (rt *RawTransaction) AsSlice() []interface{} {
	return []interface{}{
		rt.Nonce,
		rt.MaxPriorityFeePerGas,
		rt.MaxFeePerGas,
		rt.GasLimit,
		rt.To,
		rt.Value,
		rt.Data,
		rt.ChainID,
		rt.Reserved1,
		rt.Reserved2,
		rt.ChainID2,
		rt.From,
		rt.GasPerPubdata,
		rt.FactoryDeps,
		rt.Signature,
		rt.PaymasterData,
	}
}

// SetDefaults sets default values for TxData
func (td *TxData) SetDefaults() {
	if td.Value == nil {
		td.Value = big.NewInt(0)
	}
	if td.Data == nil {
		td.Data = []byte{}
	}
	if td.MaxFeePerGas == nil {
		td.MaxFeePerGas = big.NewInt(45250000)
	}
	if td.MaxPriorityFeePerGas == nil {
		td.MaxPriorityFeePerGas = big.NewInt(0)
	}
	if td.GasLimit == nil {
		td.GasLimit = big.NewInt(181622)
	}
}

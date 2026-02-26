package main

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"time"
)

// Block represents a single block in the blockchain
type Block struct {
	Index        int      `json:"index"`
	Timestamp    string   `json:"timestamp"`
	Transactions []string `json:"transactions"`
	PrevHash     string   `json:"prevHash"`
	Hash         string   `json:"hash"`
	Nonce        int      `json:"nonce"`
	MerkleRoot   string   `json:"merkleRoot"`
}

// NewBlock creates a new block with the given parameters
func NewBlock(index int, transactions []string, prevHash string) *Block {
	block := &Block{
		Index:        index,
		Timestamp:    time.Now().Format(time.RFC3339),
		Transactions: transactions,
		PrevHash:     prevHash,
		Nonce:        0,
	}

	// Calculate Merkle Root from transactions
	block.MerkleRoot = NewMerkleTree(transactions).RootHash()

	return block
}

// CalculateHash computes the SHA-256 hash of the block
func (b *Block) CalculateHash() string {
	record := fmt.Sprintf("%d%s%s%s%s%d",
		b.Index,
		b.Timestamp,
		b.MerkleRoot,
		b.PrevHash,
		b.transactionsString(),
		b.Nonce,
	)
	hash := sha256.Sum256([]byte(record))
	return hex.EncodeToString(hash[:])
}

// transactionsString returns a concatenated string of all transactions
func (b *Block) transactionsString() string {
	result := ""
	for _, tx := range b.Transactions {
		result += tx
	}
	return result
}

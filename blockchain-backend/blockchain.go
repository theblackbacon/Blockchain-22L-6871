package main

import (
	"fmt"
	"strings"
	"sync"
)

// Blockchain represents the Hassan Mustafa Blockchain
type Blockchain struct {
	Chain              []*Block `json:"chain"`
	PendingTransactions []string `json:"pendingTransactions"`
	mu                 sync.Mutex
}

// NewBlockchain creates a new blockchain with the genesis block
// The first transaction contains the roll number 22L-6871
func NewBlockchain() *Blockchain {
	bc := &Blockchain{
		Chain:              make([]*Block, 0),
		PendingTransactions: make([]string, 0),
	}

	// Create Genesis Block with roll number as first transaction
	genesisTransactions := []string{"22L-6871"}
	genesisBlock := NewBlock(0, genesisTransactions, "0")
	ProofOfWork(genesisBlock)
	bc.Chain = append(bc.Chain, genesisBlock)

	fmt.Println("Hassan Mustafa Blockchain initialized!")
	fmt.Printf("Genesis Block created with transaction: 22L-6871\n")

	return bc
}

// AddTransaction adds a transaction string to the pending transactions pool
func (bc *Blockchain) AddTransaction(transaction string) {
	bc.mu.Lock()
	defer bc.mu.Unlock()
	bc.PendingTransactions = append(bc.PendingTransactions, transaction)
	fmt.Printf("Transaction added: %s\n", transaction)
}

// MineBlock mines a new block with all pending transactions
func (bc *Blockchain) MineBlock() *Block {
	bc.mu.Lock()
	defer bc.mu.Unlock()

	if len(bc.PendingTransactions) == 0 {
		fmt.Println("No pending transactions to mine")
		return nil
	}

	lastBlock := bc.Chain[len(bc.Chain)-1]
	newBlock := NewBlock(lastBlock.Index+1, bc.PendingTransactions, lastBlock.Hash)

	// Mine the block using Proof of Work
	ProofOfWork(newBlock)

	bc.Chain = append(bc.Chain, newBlock)
	bc.PendingTransactions = make([]string, 0) // Clear pending transactions

	fmt.Printf("Block %d has been mined and added to the chain!\n", newBlock.Index)
	return newBlock
}

// GetChain returns the full blockchain
func (bc *Blockchain) GetChain() []*Block {
	bc.mu.Lock()
	defer bc.mu.Unlock()
	return bc.Chain
}

// SearchBlockchain searches for data in the blockchain
// Returns all blocks that contain the search query in their transactions
func (bc *Blockchain) SearchBlockchain(query string) []*Block {
	bc.mu.Lock()
	defer bc.mu.Unlock()

	var results []*Block
	queryLower := strings.ToLower(query)

	for _, block := range bc.Chain {
		for _, tx := range block.Transactions {
			if strings.Contains(strings.ToLower(tx), queryLower) {
				results = append(results, block)
				break // Don't add the same block multiple times
			}
		}
	}

	return results
}

// GetPendingTransactions returns the current pending transactions
func (bc *Blockchain) GetPendingTransactions() []string {
	bc.mu.Lock()
	defer bc.mu.Unlock()
	return bc.PendingTransactions
}

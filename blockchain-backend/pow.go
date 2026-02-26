package main

import (
	"fmt"
	"strings"
)

// Difficulty defines the number of leading zeros required in the hash
const Difficulty = 2

// ProofOfWork mines a block by finding a nonce that produces a hash with the required difficulty
func ProofOfWork(block *Block) {
	target := strings.Repeat("0", Difficulty)
	block.Nonce = 0

	for {
		block.Hash = block.CalculateHash()
		if strings.HasPrefix(block.Hash, target) {
			fmt.Printf("Block %d mined! Nonce: %d, Hash: %s\n", block.Index, block.Nonce, block.Hash)
			return
		}
		block.Nonce++
	}
}

// ValidateBlock checks if a block's hash satisfies the proof of work difficulty
func ValidateBlock(block *Block) bool {
	target := strings.Repeat("0", Difficulty)
	hash := block.CalculateHash()
	return strings.HasPrefix(hash, target) && hash == block.Hash
}

package main

import (
	"crypto/sha256"
	"encoding/hex"
)

// MerkleNode represents a node in the Merkle tree
type MerkleNode struct {
	Left  *MerkleNode
	Right *MerkleNode
	Hash  string
}

// MerkleTree represents the Merkle tree
type MerkleTree struct {
	Root *MerkleNode
}

// hashData computes the SHA-256 hash of the given data string
func hashData(data string) string {
	hash := sha256.Sum256([]byte(data))
	return hex.EncodeToString(hash[:])
}

// combineHashes combines two hashes and returns the SHA-256 hash of the combination
func combineHashes(left, right string) string {
	combined := left + right
	hash := sha256.Sum256([]byte(combined))
	return hex.EncodeToString(hash[:])
}

// NewMerkleTree builds a Merkle tree from a list of transaction strings
func NewMerkleTree(transactions []string) *MerkleTree {
	if len(transactions) == 0 {
		return &MerkleTree{Root: &MerkleNode{Hash: hashData("")}}
	}

	// Create leaf nodes
	var nodes []*MerkleNode
	for _, tx := range transactions {
		nodes = append(nodes, &MerkleNode{Hash: hashData(tx)})
	}

	// If odd number of nodes, duplicate the last one
	if len(nodes)%2 != 0 {
		nodes = append(nodes, nodes[len(nodes)-1])
	}

	// Build tree bottom-up
	for len(nodes) > 1 {
		var newLevel []*MerkleNode

		for i := 0; i < len(nodes); i += 2 {
			left := nodes[i]
			right := nodes[i]
			if i+1 < len(nodes) {
				right = nodes[i+1]
			}

			parentHash := combineHashes(left.Hash, right.Hash)
			parent := &MerkleNode{
				Left:  left,
				Right: right,
				Hash:  parentHash,
			}
			newLevel = append(newLevel, parent)
		}

		// If odd number of nodes at this level, duplicate the last one
		if len(newLevel) > 1 && len(newLevel)%2 != 0 {
			newLevel = append(newLevel, newLevel[len(newLevel)-1])
		}

		nodes = newLevel
	}

	return &MerkleTree{Root: nodes[0]}
}

// RootHash returns the root hash of the Merkle tree
func (mt *MerkleTree) RootHash() string {
	if mt.Root == nil {
		return ""
	}
	return mt.Root.Hash
}

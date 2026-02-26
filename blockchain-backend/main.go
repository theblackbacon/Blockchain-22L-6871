package main

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"
)

var blockchain *Blockchain

// enableCORS adds CORS headers for the React frontend
func enableCORS(w http.ResponseWriter) {
	w.Header().Set("Access-Control-Allow-Origin", "*")
	w.Header().Set("Access-Control-Allow-Methods", "GET, POST, OPTIONS")
	w.Header().Set("Access-Control-Allow-Headers", "Content-Type")
}

// handleGetBlockchain returns the full blockchain as JSON
func handleGetBlockchain(w http.ResponseWriter, r *http.Request) {
	enableCORS(w)
	if r.Method == "OPTIONS" {
		w.WriteHeader(http.StatusOK)
		return
	}

	w.Header().Set("Content-Type", "application/json")

	response := map[string]interface{}{
		"name":  "Hassan Mustafa Blockchain",
		"chain": blockchain.GetChain(),
	}
	json.NewEncoder(w).Encode(response)
}

// handleAddTransaction adds a new transaction to pending pool
func handleAddTransaction(w http.ResponseWriter, r *http.Request) {
	enableCORS(w)
	if r.Method == "OPTIONS" {
		w.WriteHeader(http.StatusOK)
		return
	}

	if r.Method != "POST" {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	var body struct {
		Transaction string `json:"transaction"`
	}

	err := json.NewDecoder(r.Body).Decode(&body)
	if err != nil || body.Transaction == "" {
		http.Error(w, "Invalid transaction data. Please provide a 'transaction' field.", http.StatusBadRequest)
		return
	}

	blockchain.AddTransaction(body.Transaction)

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{
		"message":             "Transaction added successfully",
		"transaction":         body.Transaction,
		"pendingTransactions": blockchain.GetPendingTransactions(),
	})
}

// handleMineBlock mines a new block with pending transactions
func handleMineBlock(w http.ResponseWriter, r *http.Request) {
	enableCORS(w)
	if r.Method == "OPTIONS" {
		w.WriteHeader(http.StatusOK)
		return
	}

	if r.Method != "POST" {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	block := blockchain.MineBlock()
	if block == nil {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(map[string]string{
			"error": "No pending transactions to mine. Please add transactions first.",
		})
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{
		"message": fmt.Sprintf("Block %d mined successfully!", block.Index),
		"block":   block,
	})
}

// handleSearch searches for data in the blockchain
func handleSearch(w http.ResponseWriter, r *http.Request) {
	enableCORS(w)
	if r.Method == "OPTIONS" {
		w.WriteHeader(http.StatusOK)
		return
	}

	query := r.URL.Query().Get("q")
	if query == "" {
		http.Error(w, "Please provide a search query using the 'q' parameter.", http.StatusBadRequest)
		return
	}

	results := blockchain.SearchBlockchain(query)

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{
		"query":   query,
		"results": results,
		"count":   len(results),
	})
}

// handlePendingTransactions returns the pending transactions
func handlePendingTransactions(w http.ResponseWriter, r *http.Request) {
	enableCORS(w)
	if r.Method == "OPTIONS" {
		w.WriteHeader(http.StatusOK)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{
		"pendingTransactions": blockchain.GetPendingTransactions(),
	})
}

func main() {
	// Initialize Hassan Mustafa Blockchain
	blockchain = NewBlockchain()

	// API Routes
	http.HandleFunc("/api/blockchain", handleGetBlockchain)
	http.HandleFunc("/api/transaction", handleAddTransaction)
	http.HandleFunc("/api/mine", handleMineBlock)
	http.HandleFunc("/api/search", handleSearch)
	http.HandleFunc("/api/pending", handlePendingTransactions)

	port := ":8080"
	fmt.Println("============================================")
	fmt.Println("  Hassan Mustafa Blockchain - API Server")
	fmt.Println("  Roll Number: 22L-6871")
	fmt.Println("============================================")
	fmt.Printf("Server running on http://localhost%s\n", port)
	fmt.Println("API Endpoints:")
	fmt.Println("  GET  /api/blockchain   - View full blockchain")
	fmt.Println("  POST /api/transaction  - Add a transaction")
	fmt.Println("  POST /api/mine         - Mine a new block")
	fmt.Println("  GET  /api/search?q=    - Search blockchain")
	fmt.Println("  GET  /api/pending      - View pending transactions")
	fmt.Println("============================================")

	log.Fatal(http.ListenAndServe(port, nil))
}

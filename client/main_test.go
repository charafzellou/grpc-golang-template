package main

import "testing"

func TestTransactionUsesTheGivenClients(t *testing.T) {
	tx := newTransaction("alice", "bob")
	if tx.Uuid != "alice" || tx.Sender != "alice" || tx.Receiver != "bob" {
		t.Errorf("transaction = %v, want sender alice and receiver bob", tx)
	}
}

package main

import (
	"context"
	"testing"

	pb "github.com/charafzellou/grpc-golang-template/proto"
)

func newTestServer() *server {
	return &server{
		clients:      map[string]int32{"alice": 100, "bob": 100},
		clientsFunds: map[string]int32{"alice": 250, "bob": 250},
		blocks:       []*Block{{BlockHash: "genesis"}},
	}
}

func TestConfirmBakeRejectsUnregisteredClient(t *testing.T) {
	for _, id := range []string{"", "mallory"} {
		s := newTestServer()
		if _, err := s.ConfirmBake(context.Background(), &pb.ConfirmRequest{Uuid: id}); err == nil {
			t.Errorf("ConfirmBake(%q) returned no error", id)
		}
		if len(s.blocks) != 1 || len(s.clients) != 2 || len(s.clientsFunds) != 2 {
			t.Errorf("ConfirmBake(%q) changed the chain or the clients", id)
		}
	}
}

func TestMinedBlockRecordsTransactionCount(t *testing.T) {
	s := newTestServer()
	for i := 0; i < 12; i++ {
		s.transactions = append(s.transactions, &pb.Transaction{})
	}
	s.mineBlock()
	if got := s.blocks[1].Data; got != "12" {
		t.Errorf("Data = %q, want %q", got, "12")
	}
}

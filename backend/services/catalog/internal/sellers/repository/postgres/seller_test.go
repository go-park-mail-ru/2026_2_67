package postgres

import "testing"

func TestNewSellerRepo(t *testing.T) {
	if NewSellerRepo(nil) == nil {
		t.Fatal("NewSellerRepo returned nil")
	}
}

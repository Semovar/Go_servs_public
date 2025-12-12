package integration

import (
	"testing"
)

func TestTransactionService_Integration(t *testing.T) {
	if testing.Short() {
		t.Skip("Skipping integration test in short mode")
	}

	t.Skip("Integration test requires PostgreSQL setup. See README.md for instructions")
}

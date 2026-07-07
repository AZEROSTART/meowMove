package reward

import (
	"context"
	"testing"

	"github.com/meowmove/backend/pkg/testdb"
)

func TestIntegration_EnsureWallet_Idempotent(t *testing.T) {
	if testing.Short() {
		t.Skip("skipping integration test in short mode")
	}
	db := testdb.Open(t)
	testdb.SeedCurrency(t, db)
	userID := testdb.SeedUser(t, db)
	t.Cleanup(func() { testdb.Truncate(t, db, "wallets") })

	repo := NewRepository(db)
	ctx := context.Background()

	id1, err := repo.EnsureWallet(ctx, userID)
	if err != nil {
		t.Fatalf("EnsureWallet first call: %v", err)
	}
	id2, err := repo.EnsureWallet(ctx, userID)
	if err != nil {
		t.Fatalf("EnsureWallet second call: %v", err)
	}
	if id1 != id2 {
		t.Errorf("EnsureWallet not idempotent: got %q then %q", id1, id2)
	}
}

func TestIntegration_InsertTransaction_And_Balance(t *testing.T) {
	if testing.Short() {
		t.Skip("skipping integration test in short mode")
	}
	db := testdb.Open(t)
	testdb.SeedCurrency(t, db)
	userID := testdb.SeedUser(t, db)
	t.Cleanup(func() { testdb.Truncate(t, db, "transactions", "wallets") })

	repo := NewRepository(db)
	ctx := context.Background()

	walletID, err := repo.EnsureWallet(ctx, userID)
	if err != nil {
		t.Fatalf("EnsureWallet: %v", err)
	}

	// Credit 50 fish treats
	_, err = repo.InsertTransaction(ctx, Transaction{
		WalletID:    walletID,
		CurrencyKey: CurrencyFishTreat,
		Amount:      50,
		Reason:      "activity_reward",
	})
	if err != nil {
		t.Fatalf("InsertTransaction +50: %v", err)
	}

	// Debit 20 fish treats
	_, err = repo.InsertTransaction(ctx, Transaction{
		WalletID:    walletID,
		CurrencyKey: CurrencyFishTreat,
		Amount:      -20,
		Reason:      "purchase_cat_food_basic",
	})
	if err != nil {
		t.Fatalf("InsertTransaction -20: %v", err)
	}

	bal, err := repo.Balance(ctx, walletID, CurrencyFishTreat)
	if err != nil {
		t.Fatalf("Balance: %v", err)
	}
	if bal != 30 {
		t.Errorf("balance = %d; want 30", bal)
	}
}

package generator

import (
	"errors"
	"math"
	"slices"
	"testing"

	"github.com/alessandrobessi/meridian/internal/transaction"
)

func TestGenerateLength(t *testing.T) {
	for _, n := range []int{1, 10, 100, 1000, 10000} {
		txs := Generate(n, 42)

		if len(txs) != n {
			t.Errorf("expected %d, got %d", n, len(txs))
		}
	}
}

func TestGenerateEmpty(t *testing.T) {
	for _, n := range []int{0, -1, -100} {
		txs := Generate(n, 42)

		if len(txs) != 0 {
			t.Errorf("expected empty slice for n=%d", n)
		}
	}
}

func TestGenerateDeterminism(t *testing.T) {
	a := Generate(10000, 42)
	b := Generate(10000, 42)

	if !slices.Equal(a, b) {
		t.Fatal("identical seeds produced different datasets")
	}
}

func TestGenerateDifferentSeeds(t *testing.T) {
	a := Generate(10000, 42)
	b := Generate(10000, 43)

	if slices.Equal(a, b) {
		t.Fatal("different seeds produced identical datasets")
	}
}

func TestGenerateSequentialIDs(t *testing.T) {
	txs := Generate(10000, 42)

	for i, tx := range txs {
		expected := uint64(i + 1)

		if tx.TransactionID != expected {
			t.Fatalf(
				"index %d: expected ID %d, got %d",
				i, expected, tx.TransactionID,
			)
		}
	}
}

func TestGenerateTimestamps(t *testing.T) {
	txs := Generate(10000, 42)

	for i, tx := range txs {
		expected := int64(1798761600000) + int64(i)

		if tx.Timestamp != expected {
			t.Fatalf("invalid timestamp at index %d", i)
		}
	}
}

func TestGenerateInvalidTransactions(t *testing.T) {
	const n = 100000

	txs := Generate(n, 42)
	invalid := 0

	for _, tx := range txs {
		err := tx.Validate()

		if tx.TransactionID%100 == 0 {
			if !errors.Is(err, transaction.ErrInvalidVersion) {
				t.Fatalf(
					"expected invalid version for ID %d",
					tx.TransactionID,
				)
			}

			invalid++
		} else if err != nil {
			t.Fatalf(
				"unexpected error for ID %d: %v",
				tx.TransactionID, err,
			)
		}
	}

	if invalid != n/100 {
		t.Fatalf("expected %d invalid, got %d", n/100, invalid)
	}
}

func TestGenerateFieldRanges(t *testing.T) {
	txs := Generate(100000, 42)

	for _, tx := range txs {
		if tx.MerchantID == 0 || tx.MerchantID > 10000 {
			t.Fatal("merchant ID outside permitted range")
		}

		if tx.TerminalID == 0 || tx.TerminalID > 100000 {
			t.Fatal("terminal ID outside permitted range")
		}

		if tx.AcquirerID == 0 || tx.AcquirerID > 100 {
			t.Fatal("acquirer ID outside permitted range")
		}

		if tx.Flags > 31 {
			t.Fatal("invalid flags")
		}

		if tx.Currency != 978 {
			t.Fatal("invalid currency")
		}

		if tx.Type == transaction.BalanceInquiry {
			if tx.Amount != 0 {
				t.Fatal("balance inquiry with nonzero amount")
			}
		} else if tx.Amount < 1 || tx.Amount > 1000000 {
			t.Fatal("amount outside permitted range")
		}
	}
}

func TestGenerateDistribution(t *testing.T) {
	const n = 1000000

	txs := Generate(n, 42)

	counts := make(map[transaction.TransactionType]int)

	for _, tx := range txs {
		counts[tx.Type]++
	}

	expected := map[transaction.TransactionType]float64{
		transaction.Purchase:       0.70,
		transaction.Authorization:  0.15,
		transaction.Refund:         0.08,
		transaction.Reversal:       0.05,
		transaction.BalanceInquiry: 0.02,
	}

	for typ, probability := range expected {
		observed := float64(counts[typ]) / float64(n)

		t.Logf(
			"type=%d expected=%.4f observed=%.4f",
			typ, probability, observed,
		)

		if math.Abs(observed-probability) > 0.002 {
			t.Errorf(
				"type %d: unexpected frequency %.4f",
				typ, observed,
			)
		}
	}
}

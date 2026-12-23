package processor

import (
	"slices"
	"testing"

	"github.com/alessandrobessi/meridian/internal/generator"
	"github.com/alessandrobessi/meridian/internal/transaction"
)

func validTransaction(
	id uint64,
	typ transaction.TransactionType,
	amount int64,
) transaction.Transaction {
	return transaction.Transaction{
		Version:       transaction.ProtocolVersion,
		Type:          typ,
		Flags:         0,
		TransactionID: id,
		Timestamp:     1798761600000,
		Amount:        amount,
		Currency:      transaction.CurrencyEUR,
		MerchantID:    1,
		TerminalID:    1,
		AcquirerID:    1,
	}
}

func TestProcessEmpty(t *testing.T) {
	inputs := [][]transaction.Transaction{
		nil,
		{},
	}

	for _, input := range inputs {
		result := Process(input)

		if result != (Result{}) {
			t.Errorf("expected zero result, got %+v", result)
		}
	}
}

func TestProcessSinglePurchase(t *testing.T) {
	txs := []transaction.Transaction{
		validTransaction(1, transaction.Purchase, 12599),
	}

	want := Result{
		Total:          1,
		Accepted:       1,
		Rejected:       0,
		Purchases:      1,
		PurchaseAmount: 12599,
	}

	got := Process(txs)

	if got != want {
		t.Errorf("got %+v, want %+v", got, want)
	}
}

func TestProcessMixedTransactions(t *testing.T) {
	txs := []transaction.Transaction{
		validTransaction(1, transaction.Purchase, 10000),
		validTransaction(2, transaction.Purchase, 5000),
		validTransaction(3, transaction.Refund, 2000),
		validTransaction(4, transaction.Purchase, 7500),
		validTransaction(5, transaction.Authorization, 20000),
		validTransaction(6, transaction.BalanceInquiry, 0),
	}

	txs[3].Version = 0

	want := Result{
		Total:          6,
		Accepted:       5,
		Rejected:       1,
		Purchases:      2,
		PurchaseAmount: 15000,
	}

	got := Process(txs)

	if got != want {
		t.Errorf("got %+v, want %+v", got, want)
	}
}

func TestProcessAllInvalid(t *testing.T) {
	txs := []transaction.Transaction{
		{},
		{},
		{},
	}

	want := Result{
		Total:    3,
		Rejected: 3,
	}

	got := Process(txs)

	if got != want {
		t.Errorf("got %+v, want %+v", got, want)
	}
}

func TestProcessNoPurchases(t *testing.T) {
	txs := []transaction.Transaction{
		validTransaction(1, transaction.Refund, 1000),
		validTransaction(2, transaction.Authorization, 5000),
		validTransaction(3, transaction.Reversal, 2500),
		validTransaction(4, transaction.BalanceInquiry, 0),
	}

	want := Result{
		Total:    4,
		Accepted: 4,
	}

	got := Process(txs)

	if got != want {
		t.Errorf("got %+v, want %+v", got, want)
	}
}

func TestProcessInvalidAmounts(t *testing.T) {
	txs := []transaction.Transaction{
		validTransaction(1, transaction.Purchase, -100),
		validTransaction(2, transaction.Purchase, 0),
		validTransaction(3, transaction.Purchase, 500),
	}

	want := Result{
		Total:          3,
		Accepted:       1,
		Rejected:       2,
		Purchases:      1,
		PurchaseAmount: 500,
	}

	got := Process(txs)

	if got != want {
		t.Errorf("got %+v, want %+v", got, want)
	}
}

func TestProcessImmutability(t *testing.T) {
	txs := generator.Generate(10000, 42)

	original := slices.Clone(txs)

	Process(txs)

	if !slices.Equal(txs, original) {
		t.Fatal("processor modified the input")
	}
}

func TestProcessDeterminism(t *testing.T) {
	txs := generator.Generate(10000, 42)

	a := Process(txs)
	b := Process(txs)

	if a != b {
		t.Fatalf("inconsistent results: %+v %+v", a, b)
	}
}

func TestProcessInvariants(t *testing.T) {
	for _, n := range []int{1, 99, 100, 101, 10000, 100000} {
		txs := generator.Generate(n, 42)

		result := Process(txs)

		if result.Total != uint64(n) {
			t.Errorf("n=%d: incorrect total", n)
		}

		if result.Total != result.Accepted+result.Rejected {
			t.Errorf("n=%d: conservation violated", n)
		}

		if result.Purchases > result.Accepted {
			t.Errorf("n=%d: too many purchases", n)
		}

		if result.Rejected != uint64(n/100) {
			t.Errorf("n=%d: incorrect rejection count", n)
		}
	}
}

func TestProcessMillionTransactions(t *testing.T) {
	txs := generator.Generate(1_000_000, 42)

	result := Process(txs)

	t.Logf("Total:           %d", result.Total)
	t.Logf("Accepted:        %d", result.Accepted)
	t.Logf("Rejected:        %d", result.Rejected)
	t.Logf("Purchases:       %d", result.Purchases)
	t.Logf("Purchase amount: %d", result.PurchaseAmount)

	if result.Total != 1_000_000 {
		t.Fatal("incorrect total")
	}

	if result.Accepted != 990_000 {
		t.Fatal("incorrect accepted count")
	}

	if result.Rejected != 10_000 {
		t.Fatal("incorrect rejected count")
	}

	var expectedAmount int64
	var expectedPurchases uint64

	for _, tx := range txs {
		if tx.TransactionID%100 != 0 &&
			tx.Type == transaction.Purchase {
			expectedAmount += tx.Amount
			expectedPurchases++
		}
	}

	if result.Purchases != expectedPurchases {
		t.Fatal("incorrect purchase count")
	}

	if result.PurchaseAmount != expectedAmount {
		t.Fatal("incorrect purchase amount")
	}
}

var sink Result

func TestProcessAllocations(t *testing.T) {
	txs := generator.Generate(10000, 42)

	allocs := testing.AllocsPerRun(100, func() {
		sink = Process(txs)
	})

	t.Logf("Allocations per run: %.2f", allocs)

	if allocs != 0 {
		t.Errorf("expected zero allocations, got %.2f", allocs)
	}
}

func TestProcessorEquivalence(t *testing.T) {
	sizes := []int{
		0,
		1,
		99,
		100,
		101,
		10_000,
		1_000_000,
	}

	seeds := []uint64{42, 123, 999}

	for _, n := range sizes {
		for _, seed := range seeds {
			txs := generator.Generate(n, seed)

			value := Process(txs)
			index := processByIndex(txs)
			pointer := processByPointer(txs)

			if value != index || value != pointer {
				t.Fatalf(
					"n=%d seed=%d: value=%+v index=%+v pointer=%+v",
					n, seed, value, index, pointer,
				)
			}
		}
	}
}

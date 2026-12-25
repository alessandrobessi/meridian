package processor

import "testing"

func TestMerge(t *testing.T) {
	a := Result{
		Total:          100,
		Accepted:       90,
		Rejected:       10,
		Purchases:      70,
		PurchaseAmount: 10000,
	}

	b := Result{
		Total:          200,
		Accepted:       180,
		Rejected:       20,
		Purchases:      120,
		PurchaseAmount: 25000,
	}

	before := b

	a.Merge(b)

	want := Result{
		Total:          300,
		Accepted:       270,
		Rejected:       30,
		Purchases:      190,
		PurchaseAmount: 35000,
	}

	if a != want {
		t.Fatalf("got %+v, want %+v", a, want)
	}

	if b != before {
		t.Fatal("Merge modified its argument")
	}
}

func TestMergeZeroValue(t *testing.T) {
	var result Result

	other := Result{
		Total:          10,
		Accepted:       8,
		Rejected:       2,
		Purchases:      5,
		PurchaseAmount: 1000,
	}

	result.Merge(other)

	if result != other {
		t.Fatalf("got %+v, want %+v", result, other)
	}
}

func TestMergeIdentity(t *testing.T) {
	result := Result{
		Total:          100,
		Accepted:       90,
		Rejected:       10,
		Purchases:      70,
		PurchaseAmount: 5000,
	}

	before := result

	result.Merge(Result{})

	if result != before {
		t.Fatalf("got %+v, want %+v", result, before)
	}
}

func TestMergeCommutativity(t *testing.T) {
	a := Result{
		Total: 100, Accepted: 90, Rejected: 10,
		Purchases: 60, PurchaseAmount: 1000,
	}

	b := Result{
		Total: 200, Accepted: 180, Rejected: 20,
		Purchases: 120, PurchaseAmount: 3000,
	}

	left := a
	left.Merge(b)

	right := b
	right.Merge(a)

	if left != right {
		t.Fatalf("a+b=%+v, b+a=%+v", left, right)
	}
}

func TestMergeAllocations(t *testing.T) {
	var result Result
	other := Result{Total: 1, Accepted: 1}

	allocs := testing.AllocsPerRun(1000, func() {
		result.Merge(other)
	})

	if allocs != 0 {
		t.Fatalf("got %f allocations, want 0", allocs)
	}
}

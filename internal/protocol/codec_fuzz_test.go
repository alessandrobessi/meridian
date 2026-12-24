package protocol

import (
	"bytes"
	"math"
	"testing"

	"github.com/alessandrobessi/meridian/internal/transaction"
)

// addTransactionSeeds registers representative transactions
// and integer boundary values in the seed corpus.
func addTransactionSeeds(f *testing.F) {
	// Standard purchase.
	f.Add(
		uint8(1), uint8(1), uint16(0),
		uint64(1), int64(1798761600000), int64(12599),
		uint16(978), uint32(78231), uint32(1024), uint16(42),
	)

	// Zero values.
	f.Add(
		uint8(0), uint8(0), uint16(0),
		uint64(0), int64(0), int64(0),
		uint16(0), uint32(0), uint32(0), uint16(0),
	)

	// Maximum integer values.
	f.Add(
		uint8(math.MaxUint8),
		uint8(math.MaxUint8),
		uint16(math.MaxUint16),
		uint64(math.MaxUint64),
		int64(math.MaxInt64),
		int64(math.MaxInt64),
		uint16(math.MaxUint16),
		uint32(math.MaxUint32),
		uint32(math.MaxUint32),
		uint16(math.MaxUint16),
	)

	// Minimum signed integer values.
	f.Add(
		uint8(1), uint8(1), uint16(0),
		uint64(42), int64(math.MinInt64), int64(math.MinInt64),
		uint16(978), uint32(1), uint32(1), uint16(1),
	)

	// Negative amount.
	f.Add(
		uint8(1), uint8(3), uint16(1),
		uint64(100), int64(1798761600000), int64(-12599),
		uint16(978), uint32(100), uint32(200), uint16(3),
	)

	// Balance inquiry.
	f.Add(
		uint8(1), uint8(5), uint16(0),
		uint64(200), int64(1798761600000), int64(0),
		uint16(978), uint32(10), uint32(20), uint16(2),
	)

	// Unsupported version, transaction type and reserved flags.
	f.Add(
		uint8(255), uint8(255), uint16(0xFFFF),
		uint64(999), int64(-1), int64(-1),
		uint16(840), uint32(10), uint32(20), uint16(5),
	)
}

// fuzzTransaction constructs a transaction from primitive fuzz inputs.
func fuzzTransaction(
	version uint8,
	typ uint8,
	flags uint16,
	id uint64,
	timestamp int64,
	amount int64,
	currency uint16,
	merchantID uint32,
	terminalID uint32,
	acquirerID uint16,
) transaction.Transaction {
	return transaction.Transaction{
		Version:       version,
		Type:          transaction.TransactionType(typ),
		Flags:         flags,
		TransactionID: id,
		Timestamp:     timestamp,
		Amount:        amount,
		Currency:      currency,
		MerchantID:    merchantID,
		TerminalID:    terminalID,
		AcquirerID:    acquirerID,
	}
}

// FuzzTransactionRoundTrip verifies that serialization and
// deserialization preserve every transaction field.
func FuzzTransactionRoundTrip(f *testing.F) {
	addTransactionSeeds(f)

	f.Fuzz(func(
		t *testing.T,
		version uint8,
		typ uint8,
		flags uint16,
		id uint64,
		timestamp int64,
		amount int64,
		currency uint16,
		merchantID uint32,
		terminalID uint32,
		acquirerID uint16,
	) {
		tx := fuzzTransaction(
			version, typ, flags, id, timestamp, amount,
			currency, merchantID, terminalID, acquirerID,
		)

		encoded := Encode(tx)

		if len(encoded) != FrameSize {
			t.Fatalf(
				"incorrect frame size: got %d, want %d",
				len(encoded), FrameSize,
			)
		}

		decoded, err := Decode(encoded)
		if err != nil {
			t.Fatalf("unexpected decoding error: %v", err)
		}

		if decoded != tx {
			t.Fatalf(
				"round-trip mismatch\ngot:  %+v\nwant: %+v\nframe: % X",
				decoded, tx, encoded,
			)
		}
	})
}

// FuzzEncoderEquivalence verifies that all three encoding APIs
// produce identical MBP v1 frames.
func FuzzEncoderEquivalence(f *testing.F) {
	addTransactionSeeds(f)

	f.Fuzz(func(
		t *testing.T,
		version uint8,
		typ uint8,
		flags uint16,
		id uint64,
		timestamp int64,
		amount int64,
		currency uint16,
		merchantID uint32,
		terminalID uint32,
		acquirerID uint16,
	) {
		tx := fuzzTransaction(
			version, typ, flags, id, timestamp, amount,
			currency, merchantID, terminalID, acquirerID,
		)

		reference := Encode(tx)

		if len(reference) != FrameSize {
			t.Fatalf(
				"incorrect reference size: got %d, want %d",
				len(reference), FrameSize,
			)
		}

		// Encode into a caller-owned buffer.
		dst := make([]byte, FrameSize)

		if err := EncodeInto(dst, tx); err != nil {
			t.Fatalf("EncodeInto failed: %v", err)
		}

		if !bytes.Equal(reference, dst) {
			t.Fatalf(
				"EncodeInto mismatch\ngot:  % X\nwant: % X",
				dst, reference,
			)
		}

		// Append to a nil slice.
		appended := AppendEncode(nil, tx)

		if !bytes.Equal(reference, appended) {
			t.Fatalf(
				"AppendEncode mismatch\ngot:  % X\nwant: % X",
				appended, reference,
			)
		}

		// Append to a preallocated slice.
		preallocated := make([]byte, 0, FrameSize)
		preallocated = AppendEncode(preallocated, tx)

		if !bytes.Equal(reference, preallocated) {
			t.Fatalf(
				"preallocated AppendEncode mismatch\ngot:  % X\nwant: % X",
				preallocated, reference,
			)
		}
	})
}

// FuzzAppendComposition verifies that appending consecutive
// transactions preserves frame boundaries and transaction order.
func FuzzAppendComposition(f *testing.F) {
	// Two distinct purchases.
	f.Add(
		uint64(1), int64(100),
		uint64(2), int64(200),
	)

	// Zero values.
	f.Add(
		uint64(0), int64(0),
		uint64(0), int64(0),
	)

	// Integer boundaries.
	f.Add(
		uint64(math.MaxUint64), int64(math.MaxInt64),
		uint64(0), int64(math.MinInt64),
	)

	// Negative amounts.
	f.Add(
		uint64(42), int64(-100),
		uint64(43), int64(-200),
	)

	// Identical transactions.
	f.Add(
		uint64(100), int64(12599),
		uint64(100), int64(12599),
	)

	f.Fuzz(func(
		t *testing.T,
		id1 uint64,
		amount1 int64,
		id2 uint64,
		amount2 int64,
	) {
		tx1 := sampleTransaction()
		tx1.TransactionID = id1
		tx1.Amount = amount1

		tx2 := sampleTransaction()
		tx2.TransactionID = id2
		tx2.Amount = amount2

		// Append the first transaction.
		buf := AppendEncode(nil, tx1)

		if len(buf) != FrameSize {
			t.Fatalf(
				"incorrect first frame size: got %d, want %d",
				len(buf), FrameSize,
			)
		}

		// Preserve the first frame for comparison.
		firstFrame := bytes.Clone(buf)

		// Append the second transaction.
		buf = AppendEncode(buf, tx2)

		if len(buf) != 2*FrameSize {
			t.Fatalf(
				"incorrect combined size: got %d, want %d",
				len(buf), 2*FrameSize,
			)
		}

		// Verify that the first frame was preserved.
		if !bytes.Equal(buf[:FrameSize], firstFrame) {
			t.Fatalf(
				"first frame modified\ngot:  % X\nwant: % X",
				buf[:FrameSize], firstFrame,
			)
		}

		// Decode the first transaction.
		dec1, err := Decode(buf[:FrameSize])
		if err != nil {
			t.Fatalf("first frame decoding failed: %v", err)
		}

		// Decode the second transaction.
		dec2, err := Decode(buf[FrameSize:])
		if err != nil {
			t.Fatalf("second frame decoding failed: %v", err)
		}

		if dec1 != tx1 {
			t.Fatalf(
				"first transaction mismatch\ngot:  %+v\nwant: %+v",
				dec1, tx1,
			)
		}

		if dec2 != tx2 {
			t.Fatalf(
				"second transaction mismatch\ngot:  %+v\nwant: %+v",
				dec2, tx2,
			)
		}
	})
}

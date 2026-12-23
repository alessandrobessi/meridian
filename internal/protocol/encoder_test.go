package protocol

import (
	"bytes"
	"encoding/binary"
	"math"
	"testing"

	"github.com/alessandrobessi/meridian/internal/generator"
	"github.com/alessandrobessi/meridian/internal/transaction"
)

func sampleTransaction() transaction.Transaction {
	return transaction.Transaction{
		Version:       1,
		Type:          transaction.Purchase,
		Flags:         0,
		TransactionID: 1,
		Timestamp:     1,
		Amount:        12599,
		Currency:      978,
		MerchantID:    1,
		TerminalID:    1,
		AcquirerID:    1,
	}
}

func TestProtocolConstants(t *testing.T) {
	if LengthSize != 4 {
		t.Errorf("expected length size 4, got %d", LengthSize)
	}

	if PayloadSize != 40 {
		t.Errorf("expected payload size 40, got %d", PayloadSize)
	}

	if FrameSize != 44 {
		t.Errorf("expected frame size 44, got %d", FrameSize)
	}
}

func TestEncodeLength(t *testing.T) {
	tx := sampleTransaction()

	frame := Encode(tx)

	if len(frame) != 44 {
		t.Fatalf("expected 44 bytes, got %d", len(frame))
	}
}

func TestEncodeLengthPrefix(t *testing.T) {
	frame := Encode(sampleTransaction())

	length := binary.BigEndian.Uint32(frame[0:4])

	if length != 40 {
		t.Errorf("expected payload length 40, got %d", length)
	}
}

func TestEncodeGoldenVector(t *testing.T) {
	tx := sampleTransaction()

	expected := []byte{
		// Length
		0x00, 0x00, 0x00, 0x28,

		// Version and type
		0x01, 0x01,

		// Flags
		0x00, 0x00,

		// Transaction ID
		0x00, 0x00, 0x00, 0x00,
		0x00, 0x00, 0x00, 0x01,

		// Timestamp
		0x00, 0x00, 0x00, 0x00,
		0x00, 0x00, 0x00, 0x01,

		// Amount
		0x00, 0x00, 0x00, 0x00,
		0x00, 0x00, 0x31, 0x37,

		// Currency
		0x03, 0xD2,

		// Merchant ID
		0x00, 0x00, 0x00, 0x01,

		// Terminal ID
		0x00, 0x00, 0x00, 0x01,

		// Acquirer ID
		0x00, 0x01,
	}

	got := Encode(tx)

	if !bytes.Equal(got, expected) {
		t.Fatalf(
			"unexpected binary frame\nwant: % X\ngot:  % X",
			expected,
			got,
		)
	}

	t.Logf("Encoded frame: % X", got)
}

func TestEncodeFieldOffsets(t *testing.T) {
	tx := transaction.Transaction{
		Version:       2,
		Type:          transaction.Refund,
		Flags:         0x1234,
		TransactionID: 0x0102030405060708,
		Timestamp:     0x1122334455667788,
		Amount:        123456789,
		Currency:      978,
		MerchantID:    0xAABBCCDD,
		TerminalID:    0x11223344,
		AcquirerID:    0xABCD,
	}

	buf := Encode(tx)

	if buf[4] != tx.Version {
		t.Error("incorrect version")
	}

	if buf[5] != byte(tx.Type) {
		t.Error("incorrect transaction type")
	}

	if binary.BigEndian.Uint16(buf[6:8]) != tx.Flags {
		t.Error("incorrect flags")
	}

	if binary.BigEndian.Uint64(buf[8:16]) != tx.TransactionID {
		t.Error("incorrect transaction ID")
	}

	if int64(binary.BigEndian.Uint64(buf[16:24])) != tx.Timestamp {
		t.Error("incorrect timestamp")
	}

	if int64(binary.BigEndian.Uint64(buf[24:32])) != tx.Amount {
		t.Error("incorrect amount")
	}

	if binary.BigEndian.Uint16(buf[32:34]) != tx.Currency {
		t.Error("incorrect currency")
	}

	if binary.BigEndian.Uint32(buf[34:38]) != tx.MerchantID {
		t.Error("incorrect merchant ID")
	}

	if binary.BigEndian.Uint32(buf[38:42]) != tx.TerminalID {
		t.Error("incorrect terminal ID")
	}

	if binary.BigEndian.Uint16(buf[42:44]) != tx.AcquirerID {
		t.Error("incorrect acquirer ID")
	}
}

func TestEncodeBigEndian(t *testing.T) {
	tx := sampleTransaction()

	tx.TransactionID = 0x0102030405060708

	expected := []byte{
		0x01, 0x02, 0x03, 0x04,
		0x05, 0x06, 0x07, 0x08,
	}

	frame := Encode(tx)

	if !bytes.Equal(frame[8:16], expected) {
		t.Fatalf("incorrect byte order: % X", frame[8:16])
	}
}

func TestEncodeZeroTransaction(t *testing.T) {
	frame := Encode(transaction.Transaction{})

	expected := make([]byte, 44)
	expected[3] = 40

	if !bytes.Equal(frame, expected) {
		t.Errorf("unexpected zero transaction: % X", frame)
	}
}

func TestEncodeNegativeAmount(t *testing.T) {
	tx := sampleTransaction()
	tx.Amount = -1

	frame := Encode(tx)

	expected := []byte{
		0xFF, 0xFF, 0xFF, 0xFF,
		0xFF, 0xFF, 0xFF, 0xFF,
	}

	if !bytes.Equal(frame[24:32], expected) {
		t.Errorf("incorrect negative amount encoding")
	}
}

func TestEncodeIntegerBoundaries(t *testing.T) {
	tx := sampleTransaction()

	tx.TransactionID = math.MaxUint64
	tx.Timestamp = math.MaxInt64
	tx.Amount = math.MinInt64
	tx.MerchantID = math.MaxUint32
	tx.TerminalID = math.MaxUint32
	tx.AcquirerID = math.MaxUint16

	frame := Encode(tx)

	if binary.BigEndian.Uint64(frame[8:16]) != math.MaxUint64 {
		t.Error("incorrect maximum transaction ID")
	}

	if int64(binary.BigEndian.Uint64(frame[16:24])) != math.MaxInt64 {
		t.Error("incorrect maximum timestamp")
	}

	if int64(binary.BigEndian.Uint64(frame[24:32])) != math.MinInt64 {
		t.Error("incorrect minimum amount")
	}

	if binary.BigEndian.Uint32(frame[34:38]) != math.MaxUint32 {
		t.Error("incorrect maximum merchant ID")
	}

	if binary.BigEndian.Uint32(frame[38:42]) != math.MaxUint32 {
		t.Error("incorrect maximum terminal ID")
	}

	if binary.BigEndian.Uint16(frame[42:44]) != math.MaxUint16 {
		t.Error("incorrect maximum acquirer ID")
	}
}

func TestEncodeIndependentBuffers(t *testing.T) {
	tx := sampleTransaction()

	a := Encode(tx)
	b := Encode(tx)

	original := bytes.Clone(b)

	for i := range a {
		a[i] = 0xFF
	}

	if !bytes.Equal(b, original) {
		t.Fatal("encoded frames share underlying memory")
	}
}

func TestEncodeDeterminism(t *testing.T) {
	txs := generator.Generate(10_000, 42)

	for _, tx := range txs {
		a := Encode(tx)
		b := Encode(tx)

		if !bytes.Equal(a, b) {
			t.Fatalf(
				"non-deterministic encoding for ID %d",
				tx.TransactionID,
			)
		}
	}
}

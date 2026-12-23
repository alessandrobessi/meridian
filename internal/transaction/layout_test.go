package transaction

import (
	"reflect"
	"testing"
	"unsafe"
)

func TestMemoryLayout(t *testing.T) {
	tx := Transaction{}
	typ := reflect.TypeOf(tx)

	t.Logf("Size: %d bytes", unsafe.Sizeof(tx))
	t.Logf("Alignment: %d bytes", unsafe.Alignof(tx))

	for i := 0; i < typ.NumField(); i++ {
		field := typ.Field(i)

		t.Logf(
			"%-16s offset=%2d size=%d",
			field.Name,
			field.Offset,
			field.Type.Size(),
		)
	}

	if size := unsafe.Sizeof(tx); size != 40 {
		t.Errorf("expected 40 bytes, got %d", size)
	}
}

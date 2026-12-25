package metrics

import (
	"sync"
	"testing"
	"unsafe"
)

func TestCounterMemoryLayout(t *testing.T) {
	t.Logf(
		"uint64: %d bytes",
		unsafe.Sizeof(uint64(0)),
	)

	t.Logf(
		"sync.Mutex: %d bytes",
		unsafe.Sizeof(sync.Mutex{}),
	)

	t.Logf(
		"UnsafeCounter: %d bytes",
		unsafe.Sizeof(UnsafeCounter{}),
	)

	t.Logf(
		"MutexCounter: %d bytes",
		unsafe.Sizeof(MutexCounter{}),
	)

	t.Logf(
		"AtomicCounter: %d bytes",
		unsafe.Sizeof(AtomicCounter{}),
	)
}

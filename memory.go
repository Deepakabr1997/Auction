package main

type MemoryManager struct {
	capacityBytes int64
	usedBytes     int64
}

func NewMemoryManager(mb int) *MemoryManager {
	return &MemoryManager{
		capacityBytes: int64(mb) * 1024 * 1024,
	}
}

func (m *MemoryManager) TryAcquire(bytes int64) bool {
	// simplified simulation
	return true
}

func (m *MemoryManager) Release(bytes int64) {}

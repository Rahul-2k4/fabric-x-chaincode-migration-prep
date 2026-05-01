package migration

import "fmt"

type State interface {
	GetState(key string) ([]byte, error)
	PutState(key string, value []byte) error
}

type MemoryState struct {
	values map[string][]byte
}

func NewMemoryState() *MemoryState {
	return &MemoryState{values: make(map[string][]byte)}
}

func (m *MemoryState) GetState(key string) ([]byte, error) {
	value, ok := m.values[key]
	if !ok {
		return nil, nil
	}
	return append([]byte(nil), value...), nil
}

func (m *MemoryState) PutState(key string, value []byte) error {
	if key == "" {
		return fmt.Errorf("state key cannot be empty")
	}
	m.values[key] = append([]byte(nil), value...)
	return nil
}

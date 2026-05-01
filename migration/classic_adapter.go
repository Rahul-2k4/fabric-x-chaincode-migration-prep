package migration

type ClassicShimStub struct {
	state *MemoryState
}

func NewClassicShimStub() *ClassicShimStub {
	return &ClassicShimStub{state: NewMemoryState()}
}

func (s *ClassicShimStub) GetState(key string) ([]byte, error) {
	return s.state.GetState(key)
}

func (s *ClassicShimStub) PutState(key string, value []byte) error {
	return s.state.PutState(key, value)
}

func (s *ClassicShimStub) Writes() map[string]string {
	writes := make(map[string]string, len(s.state.values))
	for key, value := range s.state.values {
		writes[key] = string(value)
	}
	return writes
}

type ClassicShimAdapter struct {
	stub *ClassicShimStub
}

func NewClassicShimAdapter(stub *ClassicShimStub) *ClassicShimAdapter {
	return &ClassicShimAdapter{stub: stub}
}

func (a *ClassicShimAdapter) State() State {
	return a.stub
}

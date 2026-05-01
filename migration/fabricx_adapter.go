package migration

type Write struct {
	Key   string
	Value []byte
}

type ReadWriteSet struct {
	Writes []Write
}

type FabricXProposalAdapter struct {
	state *proposalState
}

func NewFabricXProposalAdapter() *FabricXProposalAdapter {
	return &FabricXProposalAdapter{
		state: &proposalState{memory: NewMemoryState()},
	}
}

func (a *FabricXProposalAdapter) State() State {
	return a.state
}

func (a *FabricXProposalAdapter) ReadWriteSet() ReadWriteSet {
	return ReadWriteSet{Writes: append([]Write(nil), a.state.writes...)}
}

type proposalState struct {
	memory *MemoryState
	writes []Write
}

func (s *proposalState) GetState(key string) ([]byte, error) {
	return s.memory.GetState(key)
}

func (s *proposalState) PutState(key string, value []byte) error {
	if err := s.memory.PutState(key, value); err != nil {
		return err
	}
	s.writes = append(s.writes, Write{
		Key:   key,
		Value: append([]byte(nil), value...),
	})
	return nil
}

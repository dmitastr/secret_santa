package service

import "sync"

type UserState struct {
	Step        Step
	Title       string
	Description string
}

type Sessions struct {
	mu     sync.Mutex
	states map[int64]*UserState
}

func (s *Sessions) GetState(userID int64) (*UserState, bool) {
	s.mu.Lock()
	defer s.mu.Unlock()

	state, ok := s.states[userID]
	return state, ok
}

func (s *Sessions) ResetState(userID int64) {
	s.mu.Lock()
	defer s.mu.Unlock()

	delete(s.states, userID)
}

func (s *Sessions) SetState(userID int64, state *UserState) {
	s.mu.Lock()
	defer s.mu.Unlock()

	s.states[userID] = state
}

package terminal

import "github.com/SwampPear/brood/brood/src/lib/utils/failure"

// Opens a shell no page asked for, and returns what says once how it ended. A page may still come to watch it, by its session.
func (s *Shells) Start(session string, opening Opening) (<-chan Departure, error) {
	s.lock.Lock()
	defer s.lock.Unlock()

	// refuse a session that is running
	if _, running := s.held[session]; running {
		return nil, failure.Taken("%s is already running", session)
	}

	// open it at no size, since it is not on show
	shell, err := openShell(session, opening, Size{})
	if err != nil {
		return nil, err
	}
	ended := make(chan Departure, 1)
	shell.ended = ended
	s.held[session] = shell
	go s.follow(shell)
	s.tellPages()

	return ended, nil
}

// Returns what a session's shell is doing, and whether the shell is running.
func (s *Shells) StateOf(session string) (State, bool) {
	shell := s.shellOf(session)
	if shell == nil {
		return "", false
	}

	return shell.state(), true
}

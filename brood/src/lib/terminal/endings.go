package terminal

import "sync"

// Ends a shell somebody is done with, and reports whether there was one: it may have exited a moment before.
func (s *Shells) Finish(session string) bool {
	shell := s.shellOf(session)

	return shell != nil && s.end(shell, Departure{Reason: ReasonEnded})
}

// Ends every shell of a project.
func (s *Shells) FinishProject(project string) {
	s.endAll(func(shell *Shell) bool { return shell.projectFolder() == project }, Departure{Reason: ReasonEnded})
}

// Ends every shell opened in a folder that is going, or under it.
func (s *Shells) FinishIn(folder string) {
	s.endAll(func(shell *Shell) bool { return shell.wasOpenedIn(folder) }, Departure{Reason: ReasonEnded})
}

// Follows a project to its new folder.
func (s *Shells) ProjectMoved(from, to string) {
	for _, shell := range s.all() {
		if shell.projectFolder() == from {
			shell.movedTo(to)
		}
	}
}

// Ends every shell because brood is stopping, so each page comes back to the next one. A shell is in a session of its own, so it would be left running.
func (s *Shells) Close() {
	close(s.stopped)
	s.endAll(func(*Shell) bool { return true }, Departure{Reason: ReasonStopping})
}

// Takes a shell off the list and says so, and reports whether it did: the shell may be off it already, or another may have taken its name since.
func (s *Shells) forget(shell *Shell) bool {
	s.lock.Lock()
	defer s.lock.Unlock()

	if s.held[shell.Session] != shell {
		return false
	}
	delete(s.held, shell.Session)
	s.tellPages()

	return true
}

// Ends a shell, and reports whether it was still running. The watcher is let go before the shell is killed, so it is not told of an exit.
func (s *Shells) end(shell *Shell, why Departure) bool {
	if !s.forget(shell) {
		return false
	}
	shell.letGo(why)
	shell.pty.kill()

	return true
}

// Ends every shell the test picks, side by side, since a shell that ignores the hang-up is given a moment before it is killed.
func (s *Shells) endAll(isToEnd func(*Shell) bool, why Departure) {
	var ending sync.WaitGroup
	for _, shell := range s.all() {
		if isToEnd(shell) {
			ending.Go(func() { s.end(shell, why) })
		}
	}
	ending.Wait()
}

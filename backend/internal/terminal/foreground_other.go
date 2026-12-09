//go:build !unix

package terminal

// agentInFront cannot be asked of the terminal here, so no nudge is typed.
func (one *shell) agentInFront() bool { return false }

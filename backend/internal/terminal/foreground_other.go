//go:build !unix

package terminal

// foreground cannot be asked of the terminal here, so no agent is ever seen in front and no nudge is typed.
func (one *shell) foreground() int { return 0 }

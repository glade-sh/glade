package cliui

// ENABLE_VIRTUAL_TERMINAL_PROCESSING in a Windows console mode.
const virtualTerminalProcessing uint32 = 0x0004

// virtualTerminal reports whether a console obeys the ANSI sequences that the
// renderers write, and turns that on when the console leaves it off. A handle
// with no console mode, or a console that refuses, gets plain output.
func virtualTerminal(get func() (uint32, error), set func(uint32) error) bool {
	mode, err := get()
	if err != nil {
		return false
	}
	if mode&virtualTerminalProcessing != 0 {
		return true
	}
	return set(mode|virtualTerminalProcessing) == nil
}

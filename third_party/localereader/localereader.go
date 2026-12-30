// Package localereader is Glade's replacement for the module of the same path,
// which the terminal interface imports on Windows. It is Glade's own code and
// copies nothing from that module.
package localereader

import "io"

// NewReader returns r. The interface reads a console through key events; this
// reader serves input that is not a console, such as a pipe or a terminal
// emulator's pseudo terminal, which send UTF-8. The published module decoded
// such input from the system code page instead.
func NewReader(r io.Reader) io.Reader { return r }

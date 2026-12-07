package gladecli

import "io"

// jsonErrorWriter fails every write. It is shared by tests built with and
// without the JSON v2 experiment, so it lives in an untagged file.
type jsonErrorWriter struct {
	writes int
}

func (w *jsonErrorWriter) Write(p []byte) (int, error) {
	w.writes++
	return 0, io.ErrClosedPipe
}

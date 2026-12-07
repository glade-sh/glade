package gladecli

import (
	"fmt"
	"strings"

	"github.com/glade-sh/glade/internal/diagnostic"
)

func anonymousDiagnosticMessage(d diagnostic.Diagnostic) string {
	message := d.Message
	if d.NativeMessage != "" {
		message = d.NativeMessage
	}
	if d.Range == nil {
		return message
	}
	position := d.Range.Start
	if d.NativePosition != nil {
		position = *d.NativePosition
	}
	line := position.Line
	if d.NativeLine != nil {
		line = *d.NativeLine
	}
	if line < 1 || position.Column < 1 {
		return message
	}
	separator := " "
	if strings.Contains(message, "\nERROR at Row:") {
		// Query excerpts begin on the line after the Apex coordinate.
		separator = "\n"
		message = strings.TrimPrefix(message, "\n")
	}
	return fmt.Sprintf("%d:%d%s%s", line, position.Column, separator, message)
}

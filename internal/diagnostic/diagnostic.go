package diagnostic

import (
	"encoding/json"
	"fmt"
	"io"
)

type Severity string

const (
	Error   Severity = "error"
	Warning Severity = "warning"
	Info    Severity = "info"
)

type Position struct {
	Line   int `json:"line,omitempty"`
	Column int `json:"column,omitempty"`
	Offset int `json:"offset,omitempty"`
}

// WithOrigin maps a position in a source fragment into the enclosing source.
func (p Position) WithOrigin(origin Position) Position {
	if p.Line == 1 {
		p.Column += origin.Column - 1
	}
	p.Line += origin.Line - 1
	p.Offset += origin.Offset
	return p
}

type Range struct {
	Start Position `json:"start"`
	End   Position `json:"end"`
}

// SourceMethod identifies a resolved method on a project Apex class.
type SourceMethod struct {
	Owner     string
	Name      string
	Signature string
}

type Diagnostic struct {
	Severity Severity `json:"severity"`
	Code     string   `json:"code,omitempty"`
	Message  string   `json:"message"`
	File     string   `json:"file,omitempty"`
	// Component names the metadata component when File holds several of them.
	Component string `json:"component,omitempty"`
	// Effect says what a part of a flow that Glade does not run means for the flow:
	// see automation.DropEffect. It is empty for every other diagnostic.
	Effect  string `json:"effect,omitempty"`
	Range   *Range `json:"range,omitempty"`
	Excerpt string `json:"excerpt,omitempty"`
	// NativeMessage retains a measured Apex compiler diagnostic while Message
	// keeps the richer local explanation for editors and existing consumers.
	NativeMessage string `json:"nativeMessage,omitempty"`
	NativeLine    *int   `json:"nativeLine,omitempty"`
	// SavedCallRange retains the ordinary saved-source span when a dependent diagnostic uses the method token.
	SavedCallRange *Range `json:"-"`
	// HasNativeTokenRange marks a Range set to the token reported by the native compiler.
	HasNativeTokenRange bool `json:"hasNativeTokenRange,omitempty"`
	// NativeRow marks one row of the native deployment. The compiler repeats
	// some rows, so an identical row is another error and not a duplicate.
	NativeRow bool `json:"-"`
	// UndeclaredPackage marks an error of a file that is only wrong because the
	// project does not declare a managed package, or because the loaded source
	// of a package lacks a type. A deployment without the package reports it. A
	// test run of the project keeps the class.
	UndeclaredPackage bool `json:"-"`
	// CallTokenEnd identifies a body call independently of its displayed range.
	CallTokenEnd int `json:"-"`
	// NativeLineAbsolute marks a native line override in request coordinates.
	NativeLineAbsolute bool `json:"-"`
	// NativePosition identifies the Apex compiler's caret when it points
	// at a different token from the local diagnostic.
	NativePosition *Position `json:"nativePosition,omitempty"`
	// RecoveryAnchor keeps a follow-on error in source order with its primary error.
	RecoveryAnchor *Position `json:"-"`
	// HistoricalQueryField marks a query field rejection for the saved-source
	// check used by anonymous execution. The diagnostic keeps its query code.
	HistoricalQueryField bool `json:"-"`
	// StringJoinSetUnavailable marks the source API rejection for VM routes
	// that opt into this check without applying all anonymous diagnostics.
	StringJoinSetUnavailable bool `json:"-"`
	// RequiredBy names the supertype that declares a method a class must
	// implement, on a missing-implementation diagnostic. The test compile
	// gate uses it to tell an error caused by an invalid supertype from the
	// class's own error.
	RequiredBy string `json:"requiredBy,omitempty"`
	// IncompatibleMethodOwner identifies the resolved source type of a method
	// call with incompatible arguments or a proven incompatible return.
	// The compile gate consumes this metadata from semantic cache snapshots.
	IncompatibleMethodOwner string `json:"-"`
	// ReturnValueMethod identifies the source of a rejected receiver or
	// argument during saved class validity analysis. Ordinary semantic results
	// leave it empty.
	ReturnValueMethod SourceMethod `json:"-"`
	// SchemaObject identifies a missing object or one with invalid metadata. Consumers
	// can attribute static dependencies even when the schema has no source file.
	SchemaObject string `json:"schemaObject,omitempty"`
}

type Report struct {
	Diagnostics []Diagnostic `json:"diagnostics"`
}

func (r Report) HasErrors() bool {
	for _, diag := range r.Diagnostics {
		if diag.Severity == Error {
			return true
		}
	}
	return false
}

func (r Report) WriteJSON(w io.Writer) error {
	enc := json.NewEncoder(w)
	enc.SetIndent("", "  ")
	return enc.Encode(r)
}

func (r Report) WriteText(w io.Writer) error {
	for i, diag := range r.Diagnostics {
		if i > 0 {
			if _, err := fmt.Fprintln(w); err != nil {
				return err
			}
		}
		if diag.File != "" {
			if diag.Range != nil && diag.Range.Start.Line > 0 {
				_, _ = fmt.Fprintf(w, "%s:%d:%d: ", diag.File, diag.Range.Start.Line, diag.Range.Start.Column)
			} else {
				_, _ = fmt.Fprintf(w, "%s: ", diag.File)
			}
		}
		if diag.Code != "" {
			_, _ = fmt.Fprintf(w, "%s[%s]: %s", diag.Severity, diag.Code, diag.Message)
		} else {
			_, _ = fmt.Fprintf(w, "%s: %s", diag.Severity, diag.Message)
		}
	}
	return nil
}

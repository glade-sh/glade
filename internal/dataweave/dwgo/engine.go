package dwgo

import (
	"context"
	"errors"
	"fmt"
	"mime"
	"slices"
	"strings"
	"unicode/utf8"

	"github.com/glade-sh/glade/internal/dataweave"
)

const maxDepth = 64

// Keep room for temporary buffers as collections grow in the 256 MiB worker.
const maxNodes = 175_000
const maxSourceCharacters = 100000

// Execute interprets one project resource and its explicitly provided inputs.
func Execute(ctx context.Context, request dataweave.Request) (dataweave.Result, error) {
	var result dataweave.Result
	main, err := parseResource(request.Source, request.APIVersion)
	if err != nil {
		return result, engineDiagnostic("compile", err)
	}
	modules := make(map[string]*program)
	if err := loadModules(main, request.Modules, modules, 0); err != nil {
		return result, engineDiagnostic("compile", err)
	}
	if err := checkReferences(main, modules); err != nil {
		return result, engineDiagnostic("compile", err)
	}
	inputs := make(map[string]value, len(request.Inputs))
	inputNames := make([]string, 0, len(request.Inputs))
	for name := range request.Inputs {
		inputNames = append(inputNames, name)
	}
	slices.Sort(inputNames)
	for _, name := range inputNames {
		decoded, err := readBoundInput(request.Inputs[name], main.inputs[name])
		if err != nil {
			return result, engineDiagnostic("execute", fmt.Errorf("read DataWeave input %s: %w", name, err))
		}
		inputs[name] = decoded
	}
	output := main.output
	if output.mime == "" {
		output.mime = "application/json"
	}
	mediaType, err := formatMediaType(output)
	if err != nil {
		return result, engineDiagnostic("execute", err)
	}
	if mediaType == "application/x-ndjson" || mediaType == "application/ndjson" {
		return result, engineDiagnostic("execute", unknownOutputDiagnostic(request.Source, main.outputAt, mediaType))
	}
	if mediaType == "application/java" {
		return result, unsupportedOutput()
	}
	evaluated, err := evaluate(ctx, main, inputs, modules)
	if err != nil {
		return result, engineDiagnostic("execute", err)
	}
	result.MIMEType = mediaType
	if mediaType == "application/apex" {
		path := "root"
		if main.body != nil && main.body.kind == exprName {
			path = main.body.text
		}
		nodes := 0
		typed, err := toTyped(evaluated, path, 0, &nodes)
		if errors.Is(err, errApexClassRequired) {
			err = apexClassDiagnostic(request.Source, main.body.at)
		}
		if err != nil {
			return dataweave.Result{}, engineDiagnostic("execute", err)
		}
		result.Typed = &typed
	} else {
		if mediaType == "multipart/form-data" {
			output, err = multipartFormat(output, true)
			if err != nil {
				return dataweave.Result{}, engineDiagnostic("execute", err)
			}
			result.MIMEType = mime.FormatMediaType(mediaType, map[string]string{"boundary": output.options["boundary"].text})
		}
		result.Data, err = writeFormat(evaluated, output)
		if err != nil {
			return dataweave.Result{}, engineDiagnostic("execute", err)
		}
		result.Charset = "UTF-8"
	}
	return result, nil
}

func parseResource(source, apiVersion string) (*program, error) {
	if !utf8.ValidString(source) || utf8.RuneCountInString(source) > maxSourceCharacters {
		return nil, gapf("DataWeave resource requires UTF-8 source with at most %d characters", maxSourceCharacters)
	}
	return parse(source, apiVersion)
}

func loadModules(p *program, available map[string]dataweave.Module, loaded map[string]*program, depth int) error {
	if depth > maxDepth {
		return gapf("DataWeave import depth exceeds %d", maxDepth)
	}
	for _, entry := range p.imports {
		if strings.HasPrefix(entry.module, "dw::") || loaded[entry.module] != nil {
			continue
		}
		resource, found := available[entry.module]
		if !found {
			return gapf("unknown DataWeave module %s", entry.module)
		}
		module, err := parseResource(resource.Source, resource.APIVersion)
		if err != nil {
			return fmt.Errorf("DataWeave module %s: %w", entry.module, err)
		}
		if module.hasTypeAliases {
			return unsupportedDataWeaveFeature("type aliases in imported modules")
		}
		loaded[entry.module] = module
		if err := loadModules(module, available, loaded, depth+1); err != nil {
			return err
		}
		if err := checkReferences(module, loaded); err != nil {
			return fmt.Errorf("DataWeave module %s: %w", entry.module, err)
		}
	}
	return nil
}

// Evaluation can discover a compile diagnostic when it resolves a call.
type compileDiagnostic string

func (d compileDiagnostic) Error() string { return string(d) }

func engineDiagnostic(phase string, err error) error {
	var host *dataweave.HostError
	if errors.As(err, &host) {
		return host
	}
	if errors.Is(err, context.Canceled) || errors.Is(err, context.DeadlineExceeded) {
		return err
	}
	var native apexTypeError
	if errors.As(err, &native) {
		return &dataweave.EngineError{Phase: phase, Type: "System.TypeException", Message: native.Error()}
	}
	var compile compileDiagnostic
	if errors.As(err, &compile) {
		phase = "compile"
	}
	var unsupported unsupportedCoreFeature
	if errors.As(err, &unsupported) {
		return &dataweave.EngineError{Phase: phase, Type: "UnsupportedFeature", Message: err.Error(), Unsupported: true}
	}
	errorType := "DataWeaveExecutionError"
	if phase == "compile" {
		errorType = "DataWeaveCompileError"
	}
	var gap *gapError
	return &dataweave.EngineError{Phase: phase, Type: errorType, Message: err.Error(), Unsupported: errors.As(err, &gap)}
}

func diagnosticLine(source string, at position) (string, bool) {
	if at.line < 1 || at.column < 1 {
		return "", false
	}
	for line := range strings.SplitSeq(source, "\n") {
		at.line--
		if at.line == 0 {
			return strings.TrimRight(line, "\t "), true
		}
	}
	return "", false
}

// Use the expression's source location for the Apex writer diagnostic.
func apexClassDiagnostic(source string, at position) error {
	line, ok := diagnosticLine(source, at)
	if !ok {
		return errApexClassRequired
	}
	width := max(1, utf8.RuneCountInString(strings.TrimSuffix(line, "\r"))-at.column+1)
	number := fmt.Sprintf("%d| ", at.line)
	marker := strings.Repeat(" ", len(number)+at.column-1) + strings.Repeat("^", width)
	snippet := number + line + "\n" + marker
	return fmt.Errorf("%w, while writing application/apex at \n%s.\n\n%s\nTrace:\n  at anonymous::main (line: %d, column: %d)", errApexClassRequired, snippet, snippet, at.line, at.column)
}

func unknownOutputDiagnostic(source string, at position, media string) error {
	const formats = "`application/dw`, `application/json`, `application/xml`, `application/csv`, `application/octet-stream`, `text/plain`, `application/x-www-form-urlencoded`, `multipart/form-data`, `text/x-java-properties`, `application/java`, `application/yaml`, `application/apex`"
	line, ok := diagnosticLine(source, at)
	if !ok {
		return fmt.Errorf("Unknown content type %s. Supported content types are: %s", media, formats)
	}
	number := fmt.Sprintf("%d| ", at.line)
	marker := strings.Repeat(" ", len(number)+at.column-1) + strings.Repeat("^", len(media))
	return fmt.Errorf("Unknown content type `%s`. Supported content types are: %s\n\n%s%s\n%s\nTrace:\n  at anonymous::main (line: %d, column: %d)", media, formats, number, line, marker, at.line, at.column)
}

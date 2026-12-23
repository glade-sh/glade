package project

import (
	"bytes"
	"encoding/xml"
	"math"
	"regexp"
	"strconv"
	"strings"
	"unicode/utf8"

	"github.com/glade-sh/glade/internal/diagnostic"
)

// FlowAPIVersionCode marks a flow whose apiVersion is a number that names
// no flow version. The deployment reports the flow's missing actions instead
// when it has any.
const FlowAPIVersionCode = "GLADEFLOWVERSION001"

// A flow runs at a whole API version in this range, whatever version deploys
// it. NATIVE internal/apextest/testdata/conformance/flow_api_version/deploy.tsv
// (flow versions 0 to 71, deployed at 50.0, 55.0, 62.0, 66.0, 67.0 and 68.0).
const (
	firstFlowAPIVersion = 49
	lastFlowAPIVersion  = 68
)

// javaDouble is the text that Java's Double.parseDouble reads, apart from its
// words for infinity and not-a-number. A deployment reads xsd:double with it.
var javaDouble = regexp.MustCompile(`^[+-]?(?:(?:[0-9]+\.?[0-9]*|\.[0-9]+)(?:[eE][+-]?[0-9]+)?|0[xX](?:[0-9a-fA-F]+\.?[0-9a-fA-F]*|\.[0-9a-fA-F]+)[pP][+-]?[0-9]+)[fFdD]?$`)

// readXSDDouble reads the text of an xsd:double metadata element. The problem
// is the deployment's own message.
func readXSDDouble(text string) (value float64, problem string) {
	trimmed := strings.TrimFunc(text, func(r rune) bool { return r <= ' ' })
	switch trimmed {
	case "INF":
		return math.Inf(1), ""
	case "-INF":
		return math.Inf(-1), ""
	case "NaN", "+NaN", "-NaN":
		return math.NaN(), ""
	case "Infinity", "+Infinity", "-Infinity":
		return 0, "Error parsing file: '" + text + "' is too large for the type xsd:double"
	}
	if !javaDouble.MatchString(trimmed) {
		return 0, "Error parsing file: '" + text + "' is not valid for the type xsd:double"
	}
	value, _ = strconv.ParseFloat(strings.TrimRight(trimmed, "fFdD"), 64)
	if math.IsInf(value, 0) {
		return 0, "Error parsing file: '" + text + "' is too large for the type xsd:double"
	}
	return value, ""
}

// formatDeployedNumber prints a number the way a deployment message does:
// grouped, with at most three decimals.
func formatDeployedNumber(value float64) string {
	switch {
	case math.IsNaN(value):
		return "\uFFFD"
	case math.IsInf(value, 1):
		return "\u221E"
	case math.IsInf(value, -1):
		return "-\u221E"
	}
	precision := 3
	if math.Abs(value) >= 1<<53 {
		precision = -1
	}
	digits, sign := strconv.FormatFloat(math.Abs(value), 'f', precision, 64), ""
	if math.Signbit(value) {
		sign = "-"
	}
	whole, fraction, _ := strings.Cut(digits, ".")
	for at := len(whole) - 3; at > 0; at -= 3 {
		whole = whole[:at] + "," + whole[at:]
	}
	if fraction = strings.TrimRight(fraction, "0"); fraction != "" {
		whole += "." + fraction
	}
	return sign + whole
}

func flowAPIVersionTextProblem(text string) (problem string, unreadable bool) {
	value, problem := readXSDDouble(text)
	if problem != "" {
		return problem, true
	}
	if value == math.Trunc(value) && value >= firstFlowAPIVersion && value <= lastFlowAPIVersion {
		return "", false
	}
	return `The field apiVersion can't be "` + formatDeployedNumber(value) + `". Enter a different value and try again.`, false
}

// mayRefuseFlowAPIVersion skips the XML walk for the usual flow file: one plain
// apiVersion element with an accepted version, or none.
func mayRefuseFlowAPIVersion(data []byte) bool {
	name := []byte("apiVersion")
	_, rest, found := bytes.Cut(data, name)
	if !found {
		return false
	}
	text, after, closed := bytes.Cut(rest, []byte("</apiVersion>"))
	if !closed || len(text) == 0 || text[0] != '>' || bytes.ContainsAny(text[1:], "<&") || bytes.Contains(after, name) {
		return true
	}
	problem, _ := flowAPIVersionTextProblem(string(text[1:]))
	return problem != ""
}

// flowAPIVersionProblem returns the deployment's refusal of a flow's
// apiVersion. Text that is no number is reported where its element ends, a
// number that is no flow version without a position.
func flowAPIVersionProblem(data []byte) (string, diagnostic.Position) {
	decoder := xml.NewDecoder(bytes.NewReader(data))
	var text strings.Builder
	depth, reading, refused := 0, false, ""
	for {
		token, err := decoder.Token()
		if err != nil {
			return refused, diagnostic.Position{}
		}
		switch node := token.(type) {
		case xml.StartElement:
			if depth++; depth == 2 && node.Name.Local == "apiVersion" {
				reading = true
				text.Reset()
			}
		case xml.CharData:
			if reading && depth == 2 {
				text.Write(node)
			}
		case xml.EndElement:
			if depth--; depth != 1 || !reading {
				continue
			}
			reading = false
			problem, unreadable := flowAPIVersionTextProblem(text.String())
			if unreadable {
				offset := int(decoder.InputOffset())
				position := xmlPosition{data: data, line: 1, column: 1}
				line, column := position.at(offset)
				return problem, diagnostic.Position{Line: line, Column: column, Offset: offset}
			}
			refused = problem
		}
	}
}

// xmlPosition turns offsets in a file, asked for in rising order, into the line
// and column the deployment reports. Its columns count UTF-16 units.
type xmlPosition struct {
	data                 []byte
	offset, line, column int
}

func (p *xmlPosition) at(offset int) (line, column int) {
	for p.offset < offset {
		char, size := utf8.DecodeRune(p.data[p.offset:])
		p.offset += size
		if p.column++; char == '\n' {
			p.line, p.column = p.line+1, 1
		} else if char > 0xFFFF {
			p.column++
		}
	}
	return p.line, p.column
}

package apexversion

import (
	"fmt"
	"slices"
	"strconv"
	"strings"
)

type Range struct {
	Since int `json:"since,omitempty"`
	Until int `json:"until,omitempty"`
}

func (r Range) Allows(raw string) bool {
	major, ok := Major(raw)
	if !ok || major < r.Since {
		return false
	}
	return r.Until == 0 || major < r.Until
}

type Feature uint8

const (
	LegacySiteURLHelpers Feature = iota
	LegacyCacheValueSize
	LegacyCacheValidateKeys
	SecureDefaults
)

func Major(raw string) (int, bool) {
	majorText, minorText, hasMinor := strings.Cut(strings.TrimSpace(raw), ".")
	major, ok := unsignedComponent(majorText)
	if !ok || major < 1 {
		return 0, false
	}
	if hasMinor {
		if _, ok := unsignedComponent(minorText); !ok {
			return 0, false
		}
	}
	return major, true
}

func unsignedComponent(raw string) (int, bool) {
	if raw == "" {
		return 0, false
	}
	for _, char := range raw {
		if char < '0' || char > '9' {
			return 0, false
		}
	}
	value, err := strconv.Atoi(raw)
	return value, err == nil
}

func ResolveSource(raw string) (string, error) {
	requested := strings.TrimSpace(raw)
	normalized, err := PreserveSource(requested)
	if err != nil {
		return "", unsupportedSourceVersion(requested)
	}
	if !slices.Contains(SupportedSourceAPIVersions, normalized) {
		return "", unsupportedSourceVersion(requested)
	}
	return normalized, nil
}

// MinSourceMajor is the floor of Glade's checked Salesforce parity window
// (Apex 50.0-68.0, LWC and Visualforce the same). Source versions below the
// floor are not parity-checked and receive an advisory diagnostic.
const MinSourceMajor = 50

// CheckedWindow names that window, from the floor to the latest known source
// version.
func CheckedWindow() string {
	return fmt.Sprintf("%d.0 to %s", MinSourceMajor, SupportedSourceAPIVersions[len(SupportedSourceAPIVersions)-1])
}

// NormalizeSource canonicalizes a source version without applying the floor.
func NormalizeSource(raw string) (string, error) {
	requested := strings.TrimSpace(raw)
	if requested == "" {
		requested = DefaultSourceAPIVersion
	}
	if len(SupportedSourceAPIVersions) == 0 {
		return "", unsupportedHistoricalSourceVersion(requested)
	}
	numeric := strings.TrimPrefix(requested, "v")
	parts := strings.Split(numeric, ".")
	if len(parts) != 2 {
		return "", unsupportedHistoricalSourceVersion(requested)
	}
	major, majorOK := unsignedComponent(parts[0])
	minor, minorOK := unsignedComponent(parts[1])
	if !majorOK || !minorOK || major < 1 || minor != 0 {
		return "", unsupportedHistoricalSourceVersion(requested)
	}
	normalized := fmt.Sprintf("%d.0", major)
	latest := SupportedSourceAPIVersions[len(SupportedSourceAPIVersions)-1]
	latestMajor, _ := Major(latest)
	if major > latestMajor {
		return "", unsupportedHistoricalSourceVersion(requested)
	}
	return normalized, nil
}

// PreserveSource applies the checked-window floor to a valid source version.
func PreserveSource(raw string) (string, error) {
	normalized, err := NormalizeSource(raw)
	if err != nil {
		return "", err
	}
	major, _ := Major(normalized)
	if major < MinSourceMajor {
		return fmt.Sprintf("%d.0", MinSourceMajor), nil
	}
	return normalized, nil
}

// Execution returns the version that source saved at raw runs as: the saved
// version, or the floor for a well-formed version below it. The type index and
// every runtime entrance use it, so the checker and the VM agree on a class.
// Text that is not a whole version keeps its number; the checker refuses it.
// Rules about the saved number itself read the saved version instead.
func Execution(raw string) string {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return ""
	}
	if version, err := PreserveSource(raw); err == nil {
		return version
	}
	if _, ok := Major(raw); ok {
		return raw
	}
	return ""
}

// SourceFloorNotice returns the advisory for a historical source version, and ""
// when the request is at or above the floor (or malformed, which
// PreserveSource rejects separately).
func SourceFloorNotice(requested, normalized string) string {
	requested = strings.TrimSpace(requested)
	canonical, err := NormalizeSource(requested)
	if err != nil {
		return ""
	}
	major, ok := Major(canonical)
	if !ok || major >= MinSourceMajor {
		return ""
	}
	return fmt.Sprintf("Source API version %s is below the checked window floor %d.0; running at %d.0 behavior. Salesforce behavior below %d.0 is not parity-checked.", requested, MinSourceMajor, MinSourceMajor, MinSourceMajor)
}

func unsupportedSourceVersion(requested string) error {
	return fmt.Errorf("unsupported source API version %q; supported versions: %s", requested, strings.Join(SupportedSourceAPIVersions, ", "))
}

func unsupportedHistoricalSourceVersion(requested string) error {
	if len(SupportedSourceAPIVersions) == 0 {
		return fmt.Errorf("unsupported source API version %q for Apex; no checked source API versions configured", requested)
	}
	return fmt.Errorf("unsupported source API version %q for Apex; expected a whole version no later than %s", requested, SupportedSourceAPIVersions[len(SupportedSourceAPIVersions)-1])
}

// FlowWithoutElement is the API version of a flow whose file has no apiVersion
// element, whatever version deploys it.
// NATIVE flow_without_api_version/org.tsv.
const FlowWithoutElement = "49.0"

// Flow gives the API version at which a flow runs, from its apiVersion element.
func Flow(element string) string {
	if element = strings.TrimSpace(element); element != "" {
		return element
	}
	return FlowWithoutElement
}

func AtLeast(raw string, minimum int) bool {
	major, ok := Major(raw)
	return ok && major >= minimum
}

func Before(raw string, minimum int) bool {
	major, ok := Major(raw)
	return ok && major < minimum
}

func Enabled(raw string, feature Feature) bool {
	major, ok := Major(raw)
	if !ok {
		return false
	}
	switch feature {
	case LegacySiteURLHelpers:
		return major <= 29
	case LegacyCacheValueSize:
		return major <= 49
	case LegacyCacheValidateKeys:
		return major <= 54
	case SecureDefaults:
		return major >= 67
	default:
		return false
	}
}

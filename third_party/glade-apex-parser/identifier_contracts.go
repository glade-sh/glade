package apexast

import (
	"fmt"
	"unicode"
)

// MaxApexSourceIdentifierLength is the Salesforce Apex identifier length limit.
const MaxApexSourceIdentifierLength = 255

// ValidateSourceIdentifier reports whether name is a legal Apex source
// identifier. Schema and API reference names are not validated here; callers
// must only apply this to Apex declaration/rename targets.
func ValidateSourceIdentifier(name string) error {
	if len(name) > MaxApexSourceIdentifierLength {
		return fmt.Errorf("%s", sourceIdentifierErrorMessage(name))
	}
	if !hasIdentifierShape(name) {
		return fmt.Errorf("%s", sourceIdentifierErrorMessage(name))
	}
	return nil
}

// hasIdentifierShape reports a name of ASCII letters, digits and single
// underscores that starts with a letter and ends without an underscore.
func hasIdentifierShape(name string) bool {
	runes := []rune(name)
	if len(runes) == 0 || !unicode.IsLetter(runes[0]) || runes[0] > unicode.MaxASCII || runes[len(runes)-1] == '_' {
		return false
	}
	for i, r := range runes {
		if r > unicode.MaxASCII || !(unicode.IsLetter(r) || unicode.IsDigit(r) || r == '_') {
			return false
		}
		if r == '_' && runes[i+1] == '_' {
			return false
		}
	}
	return true
}

// sourceIdentifierErrorMessage is the deployed compiler's text for a declared
// name that is not a legal identifier.
func sourceIdentifierErrorMessage(name string) string {
	if hasIdentifierShape(name) {
		return "Identifier name is too long: " + name
	}
	return "Invalid character in identifier: " + name
}

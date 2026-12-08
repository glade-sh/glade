package dml

import (
	"net/mail"
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/glade-sh/glade/internal/storage"
)

var emailAddressRoles = [...]string{"FromAddress", "ToAddress", "CcAddress", "BccAddress"}

const emailRelationAddressLimit = 255

type emailRelationAddress struct {
	role string
	text string
}

func emailAddressDelimiter(r rune) bool {
	return r == ';' || r == ','
}

// Messaging joins its recipient list into an address field. Preserve
// delimiters inside quoted strings or parenthesized mailbox comments.
func splitEmailAddresses(input string, lenient bool) []string {
	if !lenient || !strings.ContainsAny(input, `"(`) {
		return strings.FieldsFunc(input, emailAddressDelimiter)
	}
	var parts []string
	for {
		i := firstUnquotedEmailChar(input, ",;")
		if i < 0 {
			return append(parts, input)
		}
		parts = append(parts, input[:i])
		input = input[i+1:]
	}
}

// EmailUsesAngleAddress reports angle-addr syntax in a parsed mailbox.
// Quoted characters in the local part and trailing comments are literal.
func EmailUsesAngleAddress(input string) bool {
	return strings.Contains(input, "<") && firstUnquotedEmailChar(input, "<") >= 0
}

func firstUnquotedEmailChar(input, chars string) int {
	var quoted bool
	commentDepth := 0
	for i := 0; i < len(input); i++ {
		switch c := input[i]; {
		case c == '\\' && (quoted || commentDepth > 0):
			i++ // The escaped byte is literal.
		case c == '"' && commentDepth == 0:
			quoted = !quoted
		case c == '(' && !quoted:
			commentDepth++
		case c == ')' && !quoted && commentDepth > 0:
			commentDepth--
		case !quoted && commentDepth == 0 && strings.IndexByte(chars, c) >= 0:
			return i
		}
	}
	return -1
}

func emailMessageHasAddresses(message storage.Record) bool {
	for _, role := range emailAddressRoles {
		input, _ := message.GetField(role)
		if input.Kind == storage.ValueString && strings.IndexFunc(input.String, func(r rune) bool {
			return !unicode.IsSpace(r) && !emailAddressDelimiter(r)
		}) >= 0 {
			return true
		}
	}
	return false
}

// ToIds supplies no automatic RelationId. The address lists determine the
// initial rows, including when no recipient IDs were supplied.
// lenient skips address-format validation for host-generated messages such as
// Messaging.sendEmail, whose recipients may be record IDs.
func emailMessageAddresses(message storage.Record, lenient bool) ([]emailRelationAddress, error) {
	var addresses []emailRelationAddress
	for _, role := range emailAddressRoles {
		input, _ := message.GetField(role)
		if input.Kind != storage.ValueString {
			continue
		}
		parts := splitEmailAddresses(input.String, lenient)
		seen := make(map[string]int)
		for _, part := range parts {
			text := strings.TrimSpace(part)
			if text == "" {
				continue
			}
			parsed, err := mail.ParseAddress(text)
			if lenient {
				if err != nil {
					parsed = &mail.Address{Address: text}
				}
				err = nil
			}
			if !lenient && (err != nil || InvalidEmailValue(storage.StringValue(parsed.Address)) ||
				(role == "FromAddress" && strings.ContainsAny(input.String, ";,"))) {
				if role == "FromAddress" {
					return nil, dmlErrorf("INVALID_EMAIL_ADDRESS", []string{role}, "From Address: invalid email address: %s", input.String)
				}
				return nil, dmlErrorf("INVALID_EMAIL_ADDRESS", []string{role}, "%s is not a valid email address.", text)
			}
			key := strings.ToLower(parsed.Address)
			if i, exists := seen[key]; exists {
				// Case-only repetitions retain the first spelling. A different
				// display expression for this mailbox replaces the earlier one.
				if !strings.EqualFold(addresses[i].text, text) {
					addresses[i].text = text
				}
				continue
			}
			seen[key] = len(addresses)
			addresses = append(addresses, emailRelationAddress{role: role, text: text})
		}
	}
	return addresses, nil
}

func emailRelationAddressError(addresses []emailRelationAddress) error {
	for _, address := range addresses {
		if utf8.RuneCountInString(address.text) > emailRelationAddressLimit {
			return dmlErrorf("STRING_TOO_LONG", []string{"RelationAddress"},
				"Relation Address: data value too large: %s (max length=%d)", address.text, emailRelationAddressLimit)
		}
	}
	return nil
}

func (e *Engine) afterInsertEmailMessage(message storage.Record) error {
	addresses, err := emailMessageAddresses(message, e.SkipEmailAddressValidation)
	if err != nil || len(addresses) == 0 {
		return err
	}
	if err := emailRelationAddressError(addresses); err != nil {
		return &emailMessageGroupError{error: err}
	}
	storage.EnsureStandardObject(e.Org, "EmailMessageRelation")
	for _, address := range addresses {
		relation := storage.Record{
			Object: "EmailMessageRelation",
			Fields: map[string]storage.Value{
				"EmailMessageId":  storage.IDValue(message.ID),
				"RelationAddress": storage.StringValue(address.text),
				"RelationType":    storage.StringValue(address.role),
			},
		}
		if _, err := e.insertPlatformRecord(relation); err != nil {
			return err
		}
	}
	return nil
}

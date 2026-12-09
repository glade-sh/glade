package vm

import (
	"fmt"
	"strconv"
	"strings"
)

// A null argument list leaves validated argument slots unfilled. Quoting and
// invalid-pattern messages follow the caller's String.format version.
func stringFormatNullList(pattern, arguments Value, legacy bool) (Value, bool, error) {
	if pattern.Kind != ValueString || arguments.Kind != ValueNull {
		return Null, false, nil
	}
	var out strings.Builder
	quoted := false
	for i := 0; i < len(pattern.Text); i++ {
		ch := pattern.Text[i]
		if ch == '\'' {
			if legacy {
				if i+1 < len(pattern.Text) && pattern.Text[i+1] == '\'' {
					out.WriteByte(ch)
					i++
				} else {
					quoted = !quoted
				}
				continue
			}
			// NATIVE null-args quote handling g2p_vmcore/org.tsv:375 anonymous 62.0
			// matches the non-null path: doubled quotes collapse, a quote opens
			// a literal span only before a brace.
			if i+1 < len(pattern.Text) && pattern.Text[i+1] == '\'' {
				out.WriteByte(ch)
				i++
				continue
			}
			if quoted {
				quoted = false
			} else if i+1 < len(pattern.Text) && (pattern.Text[i+1] == '{' || pattern.Text[i+1] == '}') {
				quoted = true
			} else {
				out.WriteByte(ch)
			}
			continue
		}
		if ch != '{' || quoted {
			out.WriteByte(ch)
			continue
		}
		end, depth := i+1, 1
		for ; end < len(pattern.Text); end++ {
			if pattern.Text[end] == '{' {
				depth++
			}
			if pattern.Text[end] == '}' {
				depth--
			}
			if depth == 0 {
				break
			}
		}
		if depth != 0 {
			if legacy {
				return Null, true, newExceptionError("StringException", "Unmatched braces in the pattern.")
			}
			return Null, true, newExceptionError("StringException", fmt.Sprintf("Unmatched '{' braces in message %q", pattern.Text))
		}
		token := pattern.Text[i+1 : end]
		indexText := strings.TrimSpace(strings.SplitN(token, ",", 2)[0])
		index, err := strconv.Atoi(indexText)
		if err != nil || index < 0 {
			if legacy {
				// NATIVE API 50 g2p_vmcore/org.tsv:363 anonymous 50.0: a parseable
				// negative index is "negative argument number"; a padded one is unparsed.
				rawIndex := strings.SplitN(token, ",", 2)[0]
				if err == nil && rawIndex == indexText {
					return Null, true, newExceptionError("StringException", "negative argument number: "+indexText)
				}
				return Null, true, newExceptionError("StringException", "can't parse argument number: "+rawIndex)
			}
			if err == nil {
				raw := pattern.Text[i+1 : end]
				start := i + 1 + strings.Index(raw, indexText)
				return Null, true, newExceptionError("StringException", fmt.Sprintf("Bad argument syntax: [at pattern index %d] \"%s}\"", start, indexText))
			}
			return Null, true, newExceptionError("StringException", "This method is not available in MessageFormat objects that use alphanumeric argument names.")
		}
		if _, _, typed, err := formatStringTypedTokenParts(token); typed && err != nil {
			return Null, true, err
		}
		out.WriteByte('{')
		out.WriteString(strconv.Itoa(index))
		out.WriteByte('}')
		i = end
	}
	return String(out.String()), true, nil
}

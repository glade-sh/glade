package redact

import (
	"net/url"
	"regexp"
	"strings"
)

// registerURLCredentials examines only values supplied by credential sources.
// Keep the spelling from the original URL as well as the decoded credential:
// parsing and re-encoding alone would discard noncanonical percent escapes.
func registerURLCredentials(value string, add, short func(string)) {
	scheme, rest, ok := strings.Cut(value, "://")
	if !ok {
		return
	}
	authority, tail := rest, ""
	if i := strings.IndexAny(rest, "/?#"); i >= 0 {
		authority, tail = rest[:i], rest[i:]
	}
	pg := strings.EqualFold(scheme, "postgres") || strings.EqualFold(scheme, "postgresql")
	address := value
	if pg {
		// net/url requires one HTTP-style host. libpq accepts a comma-separated
		// host list and encoded socket directories. Only userinfo and query
		// fields carry passwords, so parse those independently of the hosts.
		host := strings.LastIndexByte(authority, '@') + 1
		address = scheme + "://" + authority[:host] + "localhost" + tail
	}
	u, err := url.Parse(address)
	if err != nil || u.Host == "" && !pg || u.Scheme == "" || !strings.EqualFold(u.Scheme, scheme) {
		return
	}
	component := func(raw, decoded string) {
		if !registrable(decoded) {
			// A short or common password is ambiguous on its own. The
			// complete configured URL is still an unambiguous credential.
			if decoded != "" {
				add(value)
				if short != nil {
					short(decoded)
					short(raw)
				}
			}
			return
		}
		add(decoded)
		add(raw)
		escaped := url.QueryEscape(decoded)
		add(escaped)
		add(strings.ReplaceAll(escaped, "+", "%20"))
	}
	if u.User != nil {
		userinfo := authority[:strings.LastIndexByte(authority, '@')]
		_, password, hasPassword := strings.Cut(userinfo, ":")
		registerUserPart := func(raw string) {
			// url.Parse validated all escapes in userinfo.
			decoded, _ := url.PathUnescape(raw)
			component(raw, decoded)
		}
		if u.Scheme == "force" {
			// Salesforce accepts a refresh token alone or
			// clientID:clientSecret:refreshToken. Split before decoding.
			if !hasPassword {
				registerUserPart(userinfo)
			} else if secret, refresh, ok := strings.Cut(password, ":"); ok {
				registerUserPart(secret)
				password = refresh
			}
		}
		if hasPassword {
			registerUserPart(password)
		}
	}
	for _, params := range []string{u.RawQuery, u.EscapedFragment()} {
		for field := range strings.SplitSeq(params, "&") {
			key, raw, ok := strings.Cut(field, "=")
			if !ok {
				continue
			}
			key, err := url.QueryUnescape(key)
			if err != nil || !isCredentialKey(key) {
				continue
			}
			unescape := url.QueryUnescape
			if pg {
				unescape = url.PathUnescape
			}
			if decoded, err := unescape(raw); err == nil {
				component(raw, decoded)
			}
		}
	}
}

// Consume whole keyword/value fields so credential-like text inside another
// field (for example application_name) cannot register an unrelated value.
var keywordField = regexp.MustCompile(`(?s)^\s*(\w+)\s*=\s*(?:'((?:\\.|[^'\\])*)'|((?:\\.|[^\\\s])*))(?:\s+|$)`)
var attributeField = regexp.MustCompile(`(?s)^[\s;]*([\w ]+?)\s*=\s*(?:\{((?:[^}]|}})*)\}|'((?:[^']|'')*)'|"((?:[^"]|"")*)"|([^;'"{\s][^;]*?|))\s*(?:;[\s;]*|$)`)

// libpq uses a fixed, case-sensitive set of connection option names. Some
// have the same spelling in semicolon-delimited connection strings.
const libpqOptions = " service dbname hostaddr passfile channel_binding connect_timeout client_encoding options application_name fallback_application_name " +
	"keepalives keepalives_idle keepalives_interval keepalives_count tcp_user_timeout sslnegotiation sslcompression sslcertmode sslrootcert sslcrldir sslsni " +
	"requirepeer require_auth ssl_min_protocol_version ssl_max_protocol_version gssencmode krbsrvname gssdelegation target_session_attrs load_balance_hosts "
const sharedOptions = " host port user password sslmode sslcert sslkey sslpassword sslcrl gsslib replication "

var keywordEscape = regexp.MustCompile(`(?s)\\(.)`)

func registerConnectionCredentials(value string, add, short func(string)) {
	registerURLCredentials(value, add, short)
	value = strings.TrimSpace(value)
	// A complete libpq option list owns its values, including embedded
	// semicolons. Otherwise recognize semicolon-separated connection attributes.
	var secrets []string
	var keywordSecrets []string
nextSyntax:
	for _, field := range []*regexp.Regexp{keywordField, attributeField} {
		libpq := field == keywordField
		hasLibpqOption := false
		var candidates []string
		fields, hasShort := 0, false
		for remaining := value; remaining != ""; {
			match := field.FindStringSubmatch(remaining)
			if match == nil {
				continue nextSyntax
			}
			fields++
			if libpq {
				name := " " + match[1] + " "
				specific := strings.Contains(libpqOptions, name)
				libpq = specific || strings.Contains(sharedOptions, name)
				hasLibpqOption = hasLibpqOption || specific
			}
			remaining = remaining[len(match[0]):]
			if !isCredentialKey(match[1]) {
				continue
			}
			raw := strings.Join(match[2:], "")
			decoded := raw
			switch {
			case field == keywordField:
				decoded = keywordEscape.ReplaceAllString(raw, "$1")
			case match[2] != "":
				decoded = strings.ReplaceAll(raw, "}}", "}")
			case match[3] != "":
				decoded = strings.ReplaceAll(raw, "''", "'")
			case match[4] != "":
				decoded = strings.ReplaceAll(raw, `""`, `"`)
			}
			if registrable(decoded) {
				candidates = append(candidates, raw, decoded)
			} else if decoded != "" {
				candidates = append(candidates, raw, decoded)
				hasShort = true
			}
		}
		if hasShort && fields > 1 {
			candidates = append(candidates, value)
		}
		if field == keywordField {
			if libpq && (hasLibpqOption || fields > 1) {
				secrets = candidates
				break
			}
			keywordSecrets = candidates
		} else {
			secrets = candidates
		}
	}
	if secrets == nil {
		secrets = keywordSecrets
	}
	for _, secret := range secrets {
		if registrable(secret) {
			add(secret)
		} else {
			short(secret)
		}
	}
}

// Only a password assignment gives an otherwise ambiguous short value enough context.
var passwordLabel = regexp.MustCompile(`(?i)(?:^|[;,{\s])(?:"(?:sslpassword|password|passwd|pwd)"[ \t]*:|(?:--)?(?:sslpassword|password|passwd|pwd)[ \t]*[:=])[ \t]*(["'{]?)`)
var labelPadding = regexp.MustCompile(`[ \t]+`)

func (r Redactor) labelledPasswords(text, prior string, final bool, spans []textSpan) ([]textSpan, int) {
	cut := len(text)
	if len(r.short) == 0 {
		return spans, cut
	}
	input := prior + text
	for _, label := range passwordLabel.FindAllStringSubmatchIndex(input, -1) {
		start := label[1] - len(prior)
		if start < 0 {
			continue
		}
		rest := text[start:]
		quote := input[label[2]:label[3]]
		for _, value := range r.short {
			if !final && strings.HasPrefix(value, rest) {
				cut = min(cut, start)
				continue
			}
			after, ok := strings.CutPrefix(rest, value)
			if !ok {
				continue
			}
			ends := after == "" || strings.ContainsRune(" ;\t\r\n", rune(after[0]))
			if quote != "" {
				closing := quote
				if quote == "{" {
					closing = "}"
				}
				ends = strings.HasPrefix(after, closing)
			}
			if ends {
				spans = append(spans, textSpan{start, start + len(value)})
			}
		}
	}
	return mergeSpans(spans), cut
}

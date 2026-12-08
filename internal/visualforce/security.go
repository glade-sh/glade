package visualforce

import (
	"fmt"
	"html"
	"net/http"
	"strconv"
	"strings"
	"time"
)

func EscapeVisualforceOutput(raw string, escape bool) string {
	if !escape {
		return raw
	}
	return html.EscapeString(raw)
}

func RenderVisualforceText(raw string, ctx *ExpressionContext) (string, error) {
	return renderVisualforceText(raw, ctx, true, true, true, nil)
}

func RenderVisualforceRawText(raw string, ctx *ExpressionContext) (string, error) {
	return renderVisualforceText(raw, ctx, false, false, false, nil)
}

func renderVisualforceText(raw string, ctx *ExpressionContext, displayText, escapeExpressions, escapeLiterals bool, cdataEdits []cdataTextEdit) (string, error) {
	literal := func(start, end int) string {
		if len(cdataEdits) == 0 || cdataEdits[0].offset > end {
			return renderVisualforceLiteralText(raw[start:end], ctx, escapeLiterals)
		}
		var out strings.Builder
		for len(cdataEdits) > 0 {
			edit := cdataEdits[0]
			if edit.offset+edit.width > end {
				break
			}
			cdataEdits = cdataEdits[1:]
			if edit.offset < start && edit.width != 0 {
				continue // This angle was part of an evaluated expression.
			}
			pos := max(start, edit.offset)
			out.WriteString(renderVisualforceLiteralText(raw[start:pos], ctx, escapeLiterals))
			out.WriteString(edit.replacement)
			start = pos + edit.width
		}
		out.WriteString(renderVisualforceLiteralText(raw[start:end], ctx, escapeLiterals))
		return out.String()
	}
	if !strings.Contains(raw, "{!") {
		return literal(0, len(raw)), nil
	}
	var out strings.Builder
	for pos := 0; ; {
		next := strings.Index(raw[pos:], "{!")
		if next < 0 {
			out.WriteString(literal(pos, len(raw)))
			break
		}
		start := pos + next
		out.WriteString(literal(pos, start))
		end := findExpressionTemplateEnd(raw, start+2)
		if end < 0 {
			out.WriteString(literal(start, len(raw)))
			break
		}
		text, err := evaluateExpressionText(raw[start+2:end], ctx, displayText)
		if err != nil {
			return "", err
		}
		out.WriteString(EscapeVisualforceOutput(text.display(), escapeExpressions))
		pos = end + 1
	}
	return out.String(), nil
}

func renderVisualforceLiteralText(raw string, ctx *ExpressionContext, escape bool) string {
	// The HTML parser decodes entities in text nodes. Restore literal ampersands
	// for the HTML page profile, separately from expression escaping. Raw script
	// and style text, attribute values and non-HTML profiles use their own paths.
	if escape && ctx != nil && ctx.escapeLiteralAmpersands {
		return strings.ReplaceAll(raw, "&", "&amp;")
	}
	return raw
}

func EscapeVisualforceJavaScriptString(raw string) string {
	var builder strings.Builder
	for _, r := range raw {
		switch r {
		case '\\':
			builder.WriteString(`\\`)
		case '"':
			builder.WriteString(`\"`)
		case '\'':
			builder.WriteString(`\'`)
		case '\n':
			builder.WriteString(`\n`)
		case '\r':
			builder.WriteString(`\r`)
		case '\t':
			builder.WriteString(`\t`)
		case '\b':
			builder.WriteString(`\b`)
		case '\f':
			builder.WriteString(`\f`)
		case '\u2028':
			builder.WriteString(`\u2028`)
		case '\u2029':
			builder.WriteString(`\u2029`)
		default:
			if r < 0x20 {
				builder.WriteString(fmt.Sprintf(`\u%04x`, r))
				continue
			}
			builder.WriteRune(r)
		}
	}
	return strings.ReplaceAll(builder.String(), "</", `<\/`)
}

func VisualforceCSPHeaderValue() string {
	// Native authorization and request context controls capture policy keywords, omitting Salesforce hosts.
	// The local policy uses its own origin for each captured self directive.
	// Preserve the combined baseline and explicit policy header shape.
	return "upgrade-insecure-requests, default-src 'self'; script-src 'self' 'unsafe-inline' 'unsafe-eval'; style-src 'self' 'unsafe-inline'; img-src 'self'; connect-src 'self'; font-src 'self'; frame-src 'self'; media-src 'none'; object-src 'none'"
}

type VisualforcePageHeaderOptions struct {
	ContentType    string
	FileName       string
	Cache          bool
	CacheSet       bool
	ExpiresSeconds int
	ExpiresSet     bool
	CSPHeader      bool
}

func VisualforcePageHeaderOptionsFromMarkup(source string) (VisualforcePageHeaderOptions, error) {
	root, err := ParseMarkupTree(source)
	if err != nil {
		return VisualforcePageHeaderOptions{}, err
	}
	return VisualforcePageHeaderOptionsFromNode(root), nil
}

func VisualforcePageHeaderOptionsFromNode(node *MarkupNode) VisualforcePageHeaderOptions {
	page := firstVisualforcePageNode(node)
	if page == nil {
		return VisualforcePageHeaderOptions{}
	}
	options := VisualforcePageHeaderOptions{}
	if raw := strings.TrimSpace(page.Attribute("cspHeader")); raw != "" {
		options.CSPHeader = truthyVisualforceAttribute(raw)
	}
	if raw := strings.TrimSpace(page.Attribute("contentType")); raw != "" {
		options.ContentType, options.FileName = splitVisualforceContentType(raw)
	}
	if raw := strings.TrimSpace(page.Attribute("cache")); raw != "" {
		options.CacheSet = true
		options.Cache = truthyVisualforceAttribute(raw)
	}
	if raw := strings.TrimSpace(page.Attribute("expires")); raw != "" {
		if seconds, err := strconv.Atoi(raw); err == nil && seconds >= 0 {
			options.ExpiresSet = true
			options.ExpiresSeconds = seconds
		}
	}
	return options
}

// EvaluateVisualforcePageHeaderOptions resolves contentType with the same
// controller state used for the page body. A null or empty value leaves the
// response on its default HTML/PDF profile. Other header attributes retain their
// existing handling.
func EvaluateVisualforcePageHeaderOptions(node *MarkupNode, ctx *ExpressionContext) (VisualforcePageHeaderOptions, error) {
	options := VisualforcePageHeaderOptionsFromNode(node)
	page := firstVisualforcePageNode(node)
	if page == nil {
		return options, nil
	}
	value, err := RenderVisualforceRawText(page.Attribute("contentType"), ctx)
	if err != nil {
		return VisualforcePageHeaderOptions{}, err
	}
	options.ContentType, options.FileName = splitVisualforceContentType(value)
	// These text profiles supply UTF-8 when the attribute does not specify a
	// charset. Preserve explicitly supplied parameters and other MIME profiles.
	switch strings.ToLower(options.ContentType) {
	case "text/html", "text/plain", "application/json", "application/xml":
		options.ContentType += "; charset=utf-8"
	}
	return options, nil
}

func (o VisualforcePageHeaderOptions) Apply(header http.Header, now time.Time) {
	if header == nil {
		return
	}
	if o.CSPHeader {
		header.Set("Content-Security-Policy", VisualforceCSPHeaderValue())
	} else {
		// Both absent and false cspHeader retain the native baseline policy.
		header.Set("Content-Security-Policy", "upgrade-insecure-requests")
	}
	if strings.TrimSpace(o.ContentType) != "" {
		header.Set("Content-Type", strings.TrimSpace(o.ContentType))
	}
	if strings.TrimSpace(o.FileName) != "" {
		header.Set("Content-Disposition", `attachment; filename="`+escapeHeaderQuotedString(o.FileName)+`"`)
	}
	if o.CacheSet && !o.Cache {
		header.Set("Cache-Control", "no-store, no-cache, must-revalidate, max-age=0")
		header.Set("Pragma", "no-cache")
		header.Set("Expires", "0")
		return
	}
	if o.ExpiresSet {
		header.Set("Cache-Control", fmt.Sprintf("public, max-age=%d", o.ExpiresSeconds))
		header.Set("Expires", now.UTC().Add(time.Duration(o.ExpiresSeconds)*time.Second).Format(http.TimeFormat))
	}
}

func firstVisualforcePageNode(node *MarkupNode) *MarkupNode {
	if node == nil {
		return nil
	}
	if node.Type == MarkupNodeElement && strings.EqualFold(node.Namespace, "apex") && strings.EqualFold(node.Name, "page") {
		return node
	}
	for _, child := range node.Children {
		if page := firstVisualforcePageNode(child); page != nil {
			return page
		}
	}
	return nil
}

func splitVisualforceContentType(raw string) (string, string) {
	contentType, fileName, _ := strings.Cut(strings.TrimSpace(raw), "#")
	return strings.TrimSpace(contentType), strings.TrimSpace(fileName)
}

func truthyVisualforceAttribute(raw string) bool {
	raw = strings.TrimSpace(raw)
	return raw == "" || strings.EqualFold(raw, "true") || raw == "1" || strings.EqualFold(raw, "yes")
}

func escapeHeaderQuotedString(raw string) string {
	escaped := strings.ReplaceAll(raw, `\`, `\\`)
	return strings.ReplaceAll(escaped, `"`, `\"`)
}

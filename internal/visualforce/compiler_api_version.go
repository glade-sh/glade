package visualforce

import (
	"encoding/xml"
	"fmt"
	"io"
	"strings"

	"github.com/glade-sh/glade/internal/apexversion"
	"github.com/glade-sh/glade/internal/project"
	"golang.org/x/net/html"
)

type pageAPIFeatureError string

func (e pageAPIFeatureError) Error() string { return string(e) }

// validatePageAPIFeatures applies only version boundaries observed in native
// deployments. Other component attributes retain their existing behavior.
func validatePageAPIFeatures(p project.Project, path, api string) error {
	source, err := p.ReadFile(path)
	if err != nil {
		return err
	}
	lower := strings.ToLower(string(source))
	if !strings.Contains(lower, "<apex:slds") && !(strings.Contains(lower, "<apex:inputfield") && strings.Contains(lower, "ignoreeditpermissionforrendering")) {
		return nil
	}
	// Preserve a declared historical sidecar version for captured feature
	// boundaries. The general project source parser intentionally clamps it.
	declaredAPI := api
	if data, err := p.ReadFile(path + "-meta.xml"); err == nil {
		var metadata struct {
			APIVersion string `xml:"apiVersion"`
		}
		if xml.Unmarshal(data, &metadata) == nil {
			raw := strings.TrimPrefix(strings.TrimSpace(metadata.APIVersion), "v")
			if _, ok := apexversion.Major(raw); ok {
				declaredAPI = raw
			}
		}
	}
	name := nameFromPath(path, ".page")
	var quoteOffsets []int
	markup := normalizeExpressionQuotesWithOffsets(string(source), &quoteOffsets)
	positions := sourcePositionCursor{source: markup, line: 1, column: 1, quoteOffsets: quoteOffsets}
	// The HTML fragment tree can interpret part of a CDATA section as markup.
	// Read the original opening tags with CDATA enabled for source-level gates.
	z := html.NewTokenizer(strings.NewReader(markup))
	z.AllowCDATA(true)
	offset := 0
	var noTerminator bool
	for {
		kind := z.Next()
		offset += len(z.Raw())
		switch kind {
		case html.ErrorToken:
			if z.Err() == io.EOF {
				return nil
			}
			return z.Err()
		case html.SelfClosingTagToken:
			z.NextIsNotRawText()
		case html.StartTagToken:
		case html.CommentToken:
			offset = skipMarkupProcessingInstruction(&z, markup, offset, &noTerminator)
			continue
		default:
			continue
		}
		tag, moreAttrs := z.TagName()
		switch string(tag) {
		case "apex:slds":
			value, found := sourceSLDSMode(z, moreAttrs)
			if !found {
				continue
			}
			if apexversion.Before(api, 65) {
				line, column := positions.at(offset)
				return pageAPIFeatureError(fmt.Sprintf("Attribute 'lightningStyleMode' on component <apex:slds> requires API version 65 or higher in %s at line %d column %d", name, line, column))
			}
			if !strings.EqualFold(value, "Auto") && !strings.EqualFold(value, "SLDS1") {
				return pageAPIFeatureError("Invalid value for attribute lightningStyleMode. Valid values are Auto or SLDS1.")
			}
		case "apex:inputfield":
			if !apexversion.Before(declaredAPI, 49) {
				continue
			}
			for moreAttrs {
				var key []byte
				key, _, moreAttrs = z.TagAttr()
				if string(key) == "ignoreeditpermissionforrendering" {
					line, column := positions.at(offset)
					return pageAPIFeatureError(fmt.Sprintf("Attribute 'ignoreEditPermissionForRendering' on component <apex:inputField> requires API version 49 or higher in %s at line %d column %d", name, line, column))
				}
			}
		}
	}
}

func sourceSLDSMode(z *html.Tokenizer, moreAttrs bool) (string, bool) {
	// Match the markup tree's attribute decoding while keeping source offsets
	// tied to the original token stream.
	raw := string(z.Raw())
	if protected := protectNativeEntities(raw); protected != raw {
		z = html.NewTokenizer(strings.NewReader(protected))
		z.Next()
		_, moreAttrs = z.TagName()
	}
	var value string
	var found bool
	for moreAttrs {
		var key, attr []byte
		key, attr, moreAttrs = z.TagAttr()
		if string(key) == "lightningstylemode" {
			value, found = strings.TrimSpace(string(attr)), true
		}
	}
	return value, found
}

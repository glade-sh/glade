package visualforce

import (
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestParseMarkupTreePreservesScriptStyleAndRawAttributes(t *testing.T) {
	source := `<apex:page>
<script>if (a < b) { console.log("{!Name}"); }</script>
<style>.x::before { content: "{!Name} < ok"; }</style>
<apex:outputText styleClass="x" value="{!Name}"/>
</apex:page>`
	root, err := ParseMarkupTree(source)
	if err != nil {
		t.Fatal(err)
	}
	page := root.Children[0]
	if page.RawName != "apex:page" {
		t.Fatalf("raw page name = %q", page.RawName)
	}
	if page.Line != 1 || page.Column != 1 {
		t.Fatalf("page position = %d:%d, want 1:1", page.Line, page.Column)
	}
	out := findFirstSourceNode(page, "apex", "outputtext")
	if out == nil {
		t.Fatal("missing apex:outputText node")
	}
	if out.RawName != "apex:outputText" {
		t.Fatalf("raw output name = %q", out.RawName)
	}
	if out.RawAttributes["styleClass"] != "x" || out.RawAttributes["value"] != "{!Name}" {
		t.Fatalf("raw attributes = %#v", out.RawAttributes)
	}
	script := findFirstSourceNode(page, "", "script")
	if script == nil {
		t.Fatal("missing script node")
	}
	scriptText := sourceTextChildren(script)
	if !strings.Contains(scriptText, "a < b") || !strings.Contains(scriptText, `{!Name}`) {
		t.Fatalf("script text = %q", scriptText)
	}
	style := findFirstSourceNode(page, "", "style")
	if style == nil {
		t.Fatal("missing style node")
	}
	styleText := sourceTextChildren(style)
	if !strings.Contains(styleText, `{!Name} < ok`) {
		t.Fatalf("style text = %q", styleText)
	}
}

func TestParseMarkupTreePreservesSourceAfterCDATA(t *testing.T) {
	source := `<apex:page>
<![CDATA[<!--]]>
<apex:outputText styleClass="x" value="{!Name}"/>
</apex:page>`
	root, err := ParseMarkupTree(source)
	if err != nil {
		t.Fatal(err)
	}
	out := findFirstSourceNode(root, "apex", "outputtext")
	if out == nil {
		t.Fatal("missing apex:outputText node")
	}
	if out.Line != 3 || out.Column != 1 {
		t.Errorf("output position = %d:%d, want 3:1", out.Line, out.Column)
	}
	if out.RawAttributes["styleClass"] != "x" || out.RawAttributes["value"] != "{!Name}" {
		t.Errorf("raw attributes = %#v, want styleClass=x and value={!Name}", out.RawAttributes)
	}
}

func TestParseMarkupTreeFacetDiagnosticAfterCDATA(t *testing.T) {
	source := `<apex:page>
<![CDATA[<!--]]>
<apex:facet/>
</apex:page>`
	_, err := ParseMarkupTree(source)
	want := "Missing required attribute name in <apex:facet> at line 3 column 14"
	if err == nil || err.Error() != want {
		t.Fatalf("ParseMarkupTree error = %v, want %q", err, want)
	}
}

func TestParseMarkupTreeKeepsCDATAFacetAsText(t *testing.T) {
	source := `<apex:page>
<![CDATA[> <apex:facet name="fake"/>]]>
<apex:facet name="real"/>
</apex:page>`
	root, err := ParseMarkupTree(source)
	if err != nil {
		t.Fatal(err)
	}
	page := root.Children[0]
	if text := sourceTextChildren(page); !strings.Contains(text, `> <apex:facet name="fake"/>`) {
		t.Errorf("page text = %q, want the literal facet", text)
	}
	facets := collectSourceNodes(page, "apex", "facet")
	if len(facets) != 1 || facets[0].RawAttributes["name"] != "real" || facets[0].Line != 3 || facets[0].Column != 1 {
		t.Errorf("expected a single facet named real at 3:1, got %+v", facets)
	}

	_, err = ParseMarkupTree(strings.Replace(source, ` name="real"`, "", 1))
	want := "Missing required attribute name in <apex:facet> at line 3 column 14"
	if err == nil || err.Error() != want {
		t.Fatalf("ParseMarkupTree error = %v, want %q", err, want)
	}
}

func TestParseMarkupTreePreservesSourceAfterProcessingInstruction(t *testing.T) {
	for _, tc := range []struct {
		name, instruction string
	}{
		{"empty payload", "<?probe?>"},
		{"greater than in payload", "<?probe > keep ?>"},
		{"tag-like text in SVG script instruction", `<svg><script><?probe > <apex:outputText styleClass="fake"/> ?></script></svg>`},
	} {
		t.Run(tc.name, func(t *testing.T) {
			source := "<apex:page>\n" + tc.instruction + "\n" +
				`  <apex:outputText styleClass="x"/>` + "\n</apex:page>"
			root, err := ParseMarkupTree(source)
			if err != nil {
				t.Fatal(err)
			}
			out := findFirstSourceNode(root, "apex", "outputtext")
			if out == nil {
				t.Fatal("missing apex:outputText node")
			}
			if out.Line != 3 || out.Column != 3 {
				t.Errorf("output position = %d:%d, want 3:3", out.Line, out.Column)
			}
			if out.RawAttributes["styleClass"] != "x" {
				t.Errorf("raw attributes = %#v, want styleClass=x", out.RawAttributes)
			}
		})
	}
}

func TestParseMarkupTreePreservesProcessingInstructionLiteralInAttribute(t *testing.T) {
	source := `<apex:page><div title="{!"a>b"}" data-text="<?probe > keep ?>"/><?real > keep ?></apex:page>`
	root, err := ParseMarkupTree(source)
	if err != nil {
		t.Fatal(err)
	}
	div := findFirstSourceNode(root, "", "div")
	if div == nil {
		t.Fatal("missing div")
	}
	if got := div.Attribute("data-text"); got != "<?probe > keep ?>" {
		t.Errorf("data-text = %q, want literal processing instruction text", got)
	}
	if got := div.Attribute("title"); got != `{!"a>b"}` {
		t.Errorf("title = %q, want original expression", got)
	}
	if got := div.RawAttributes["data-text"]; got != "<?probe > keep ?>" {
		t.Errorf("raw data-text = %q, want literal processing instruction text", got)
	}
}

func TestParseMarkupTreeFacetDiagnosticAfterProcessingInstruction(t *testing.T) {
	source := `<apex:page><?probe > <apex:facet name="fake"/> ?>
<apex:facet/></apex:page>`
	_, err := ParseMarkupTree(source)
	want := "Missing required attribute name in <apex:facet> at line 2 column 14"
	if err == nil || err.Error() != want {
		t.Fatalf("ParseMarkupTree error = %v, want %q", err, want)
	}
}

func TestParseMarkupTreePreservesSourceAfterTextarea(t *testing.T) {
	for _, tc := range []struct {
		name, textarea string
	}{
		{"processing instruction opener", `<textarea><?</textarea>`},
		{"comment opener", `<textarea><!--</textarea>`},
		{"CDATA opener", `<textarea><![CDATA[</textarea>`},
		{"end tag prefix", `<textarea></textarea-extra><?</TEXTAREA>`},
		{"self-closing", `<textarea/>`},
	} {
		t.Run(tc.name, func(t *testing.T) {
			source := "<apex:page>" + tc.textarea + "\n" +
				`<apex:outputText styleClass="x"/></apex:page>`
			root, err := ParseMarkupTree(source)
			if err != nil {
				t.Fatal(err)
			}
			out := findFirstSourceNode(root, "apex", "outputtext")
			if out == nil {
				t.Fatal("missing apex:outputText node")
			}
			if out.Line != 2 || out.Column != 1 || out.RawAttributes["styleClass"] != "x" {
				t.Errorf("output position = %d:%d, attributes = %#v, want 2:1 and styleClass=x", out.Line, out.Column, out.RawAttributes)
			}

			_, err = ParseMarkupTree(strings.Replace(source, `<apex:outputText styleClass="x"/>`, "<apex:facet/>", 1))
			want := "Missing required attribute name in <apex:facet> at line 2 column 14"
			if err == nil || err.Error() != want {
				t.Errorf("ParseMarkupTree error = %v, want %q", err, want)
			}
		})
	}
}

func TestParseMarkupTreeFacetDiagnosticAfterRawText(t *testing.T) {
	for _, tc := range []struct {
		name, markup string
	}{
		{"script", `<script><![CDATA[const x = "</script-x><!--";]]></script>`},
		{"style", `<style>.x { content: "</style-x><!--"; }</style>`},
		{"title", `<title><?</title>`},
		{"iframe", `<iframe><?literal></iframe>`},
	} {
		t.Run(tc.name, func(t *testing.T) {
			source := "<apex:page>" + tc.markup + "\n<apex:facet/></apex:page>"
			_, err := ParseMarkupTree(source)
			want := "Missing required attribute name in <apex:facet> at line 2 column 14"
			if err == nil || err.Error() != want {
				t.Errorf("ParseMarkupTree error = %v, want %q", err, want)
			}
		})
	}
}

func TestParseMarkupTreeFacetDiagnosticInsideSVGTitle(t *testing.T) {
	for _, tc := range []struct {
		name, markup, want string
	}{
		{"SVG title", "<svg><title><apex:facet/></title></svg>", "2 column 26"},
		{"HTML title within SVG", "<svg><foreignObject><title><apex:facet/></title></foreignObject></svg>\n<apex:facet/>", "3 column 14"},
		{"HTML title after SVG", "<svg/> <title><apex:facet/></title>\n<apex:facet/>", "3 column 14"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			_, err := ParseMarkupTree("<apex:page>\n" + tc.markup + "</apex:page>")
			want := "Missing required attribute name in <apex:facet> at line " + tc.want
			if err == nil || err.Error() != want {
				t.Fatalf("ParseMarkupTree error = %v, want %q", err, want)
			}
		})
	}
}

func TestParseMarkupTreeFacetDiagnosticAfterSVGTitleProcessingInstruction(t *testing.T) {
	source := `<apex:page>
<svg><title><?probe > <apex:facet name="fake"/> ?></title></svg>
<apex:facet/>
</apex:page>`
	_, err := ParseMarkupTree(source)
	want := "Missing required attribute name in <apex:facet> at line 3 column 14"
	if err == nil || err.Error() != want {
		t.Fatalf("ParseMarkupTree error = %v, want %q", err, want)
	}
}

func TestParseMarkupTreeProcessingInstructionContexts(t *testing.T) {
	const instruction = `<?probe > <apex:facet name="fake"></apex:facet> ?>`
	for _, tc := range []struct {
		name, markup, textNode, want string
	}{
		{"SVG title", "<svg><title><?probe > literal ?>keep?></title></svg>", "title", "<?probe > literal ?>keep?>"},
		{"script", "<script>" + instruction + "</script>", "script", instruction},
		{"CDATA", "<![CDATA[" + instruction + "]]>", "", instruction},
	} {
		t.Run(tc.name, func(t *testing.T) {
			source := "<apex:page>\n" + tc.markup + "\n" +
				`<apex:facet name="real"/></apex:page>`
			root, err := ParseMarkupTree(source)
			if err != nil {
				t.Fatal(err)
			}
			page := root.Children[0]
			facets := collectSourceNodes(page, "apex", "facet")
			if len(facets) != 1 || facets[0].RawAttributes["name"] != "real" || facets[0].Line != 3 || facets[0].Column != 1 {
				t.Fatalf("expected a single facet named real at 3:1, got %+v", facets)
			}

			node := page
			if tc.textNode != "" {
				node = findFirstSourceNode(page, "", tc.textNode)
				if node == nil {
					t.Fatalf("missing %s node", tc.textNode)
				}
			}
			if got := strings.TrimSpace(sourceTextChildren(node)); got != tc.want {
				t.Errorf("context text = %q, want %q", got, tc.want)
			}
		})
	}
}

func TestParsePageFileRejectsMarkupInOrdinaryProcessingInstructions(t *testing.T) {
	const instruction = `<?p > <apex:outputText value="AFTERPI"/> ?>`
	const svg = `<svg xmlns="http://www.w3.org/2000/svg">`
	const svgInstruction = `BEFORE<?p > <apex:outputText value="INSIDE"/> ?>AFTER`
	const marker = `<apex:outputText value="MARK"/>`
	const diagnostic = `Error Parsing /apex/Probe: Error Traced[line: 1] The value of attribute "text" associated with an element type "apex:relaxedContent" must not contain the '<' character.`
	for _, api := range []string{"50.0", "59.0", "62.0", "67.0"} {
		t.Run(api, func(t *testing.T) {
			path := filepath.Join(t.TempDir(), "Probe.page")
			writeFile(t, path+"-meta.xml", `<ApexPage><apiVersion>`+api+`</apiVersion></ApexPage>`)
			for _, tc := range []struct{ name, body string }{
				{"HTML", instruction},
				{"SVG text", svg + "<text>" + svgInstruction + "</text></svg>" + marker},
				{"SVG desc", svg + "<desc>" + svgInstruction + "</desc></svg>" + marker},
			} {
				t.Run(tc.name, func(t *testing.T) {
					writeFile(t, path, "<apex:page>"+tc.body+"</apex:page>")
					_, err := ParsePageFile(path)
					if err == nil || err.Error() != diagnostic {
						t.Fatalf("ParsePageFile error = %v, want %q", err, diagnostic)
					}
				})
			}
		})
	}
}

func TestParsePageFileProcessingInstructionDiagnostics(t *testing.T) {
	for _, tc := range []struct{ name, body, diagnostic string }{
		{"overlapping delimiters", "\n<?>",
			`Error Parsing /apex/Probe: Error Traced[line: 2] Malformed processing instruction.`},
		{"bare ampersand", `BEFORE<?p A&B ?>AFTER`,
			`Error Parsing /apex/Probe: Error Traced[line: 1] The reference to entity "B" must end with the ';' delimiter.`},
		{"reserved target", `BEFORE<?xml version="1.0"?>AFTER`,
			`The processing instruction target matching "[xX][mM][lL]" is not allowed.`},
		{"multiline payload", "BEFORE\n<?p >\n <apex:outputText value=\"INSIDE\"/> ?>AFTER",
			`Error Parsing /apex/Probe: Error Traced[line: 2] The value of attribute "text" associated with an element type "apex:relaxedContent" must not contain the '<' character.`},
	} {
		t.Run(tc.name, func(t *testing.T) {
			path := filepath.Join(t.TempDir(), "Probe.page")
			writeFile(t, path+"-meta.xml", `<ApexPage><apiVersion>62.0</apiVersion></ApexPage>`)
			writeFile(t, path, "<apex:page>"+tc.body+"</apex:page>")
			_, err := ParsePageFile(path)
			if err == nil || err.Error() != tc.diagnostic {
				t.Fatalf("ParsePageFile error = %v, want %q", err, tc.diagnostic)
			}
		})
	}
}

func TestParsePageFileCapturedProcessingInstructionDiagnostics(t *testing.T) {
	const instruction = `<?probe > <apex:facet name="fake"/> ?>`
	for _, api := range []string{"59.0", "67.0"} {
		t.Run(api, func(t *testing.T) {
			path := filepath.Join(t.TempDir(), "Probe.page")
			writeFile(t, path+"-meta.xml", `<ApexPage><apiVersion>`+api+`</apiVersion></ApexPage>`)
			for _, tc := range []struct {
				name, body, diagnostic string
			}{
				{"facet", "<svg><title>" + instruction + "</title></svg>\n<apex:facet/>",
					"Missing required attribute name in <apex:facet> in Probe at line 3 column 14"},
				{"style", "<style>" + instruction + "</style>",
					`Error Parsing /apex/Probe: Error Traced[line: 2] The value of attribute "text" associated with an element type "apex:relaxedContent" must not contain the '<' character.`},
				{"style comparison", "<style>.x { width: {!IF(1 < 2, 1, 2)}px; }</style>", ""},
			} {
				t.Run(tc.name, func(t *testing.T) {
					writeFile(t, path, "<apex:page>\n"+tc.body+"\n</apex:page>")
					_, err := ParsePageFile(path)
					if tc.diagnostic == "" {
						if err != nil {
							t.Fatal(err)
						}
					} else if err == nil || err.Error() != tc.diagnostic {
						t.Fatalf("ParsePageFile error = %v, want %q", err, tc.diagnostic)
					}
				})
			}
		})
	}
}

func TestRenderMarkupTreePreservesCDATAInScript(t *testing.T) {
	tree, err := ParseMarkupTree(`<apex:page><script type="text/plain"><![CDATA[A&B]]></script></apex:page>`)
	if err != nil {
		t.Fatal(err)
	}
	output, err := RenderMarkupTree(tree, &RenderContext{})
	if err != nil {
		t.Fatal(err)
	}
	want := `<script type="text/plain"><![CDATA[A&B]]></script>`
	if !strings.Contains(output, want) {
		_, body, _ := strings.Cut(output, "<body>")
		t.Errorf("rendered page body = %q, want %q", body, want)
	}
}

func TestRenderMarkupTreePreservesAdjacentCDATASections(t *testing.T) {
	tree, err := ParseMarkupTree(`<apex:page><![CDATA[<b]]><![CDATA[>literal</b>]]></apex:page>`)
	if err != nil {
		t.Fatal(err)
	}
	output, err := RenderMarkupTree(tree, &RenderContext{})
	if err != nil {
		t.Fatal(err)
	}
	want := `<![CDATA[<b]]><![CDATA[>literal</b>]]>`
	if !strings.Contains(output, want) {
		_, body, _ := strings.Cut(output, "<body>")
		t.Errorf("rendered page body = %q, want literal CDATA sections %q", body, want)
	}
}

func TestRenderMarkupTreePreservesCapturedCDATAControls(t *testing.T) {
	for _, tc := range []struct {
		name, prefix, cdata string
	}{
		{"paired void tag", "<br></br>", `<![CDATA[<b>literal</b>]]>`},
		{"literal table prefix", "", `<![CDATA[<vftable-example>literal</vftable-example>]]>`},
	} {
		t.Run(tc.name, func(t *testing.T) {
			tree, err := ParseMarkupTree(`<apex:page>` + tc.prefix + tc.cdata + `<apex:outputText value="AFTER"/></apex:page>`)
			if err != nil {
				t.Fatal(err)
			}
			output, err := RenderMarkupTree(tree, &RenderContext{})
			if err != nil {
				t.Fatal(err)
			}
			if want := tc.cdata + "AFTER"; !strings.Contains(output, want) {
				_, body, _ := strings.Cut(output, "<body>")
				t.Fatalf("rendered page body = %q, want %q", body, want)
			}
		})
	}
}

func TestParseMarkupTreeKeepsAdjacentCDATATextTogether(t *testing.T) {
	tree, err := ParseMarkupTree(`<apex:page><![CDATA[{! 1 <]]><![CDATA[ 2 }]]></apex:page>`)
	if err != nil {
		t.Fatal(err)
	}
	children := tree.Children[0].Children
	if len(children) != 1 || children[0].Type != MarkupNodeText || children[0].Text != "{! 1 < 2 }" {
		t.Fatalf("page children = %#v, want one text node containing the whole expression", children)
	}
}

func TestParseMarkupTreeKeepsCDATAInHTMLTextContext(t *testing.T) {
	source := "<apex:page><pre><![CDATA[\n<b>literal</b>]]>&#57344;:L</pre></apex:page>"
	tree, err := ParseMarkupTree(source)
	if err != nil {
		t.Fatal(err)
	}
	pre := findFirstSourceNode(tree, "", "pre")
	if got, want := sourceTextChildren(pre), "<b>literal</b>\ue000:L"; got != want {
		t.Fatalf("pre text = %q, want %q", got, want)
	}
}

func TestParseMarkupTreePositionsUseOriginalSourceBeforeSelfClosingExpansion(t *testing.T) {
	source := `<apex:page><apex:outputText value="{!First}"/><apex:outputText value="{!Second}"/></apex:page>`
	root, err := ParseMarkupTree(source)
	if err != nil {
		t.Fatal(err)
	}
	page := root.Children[0]
	outputs := collectSourceNodes(page, "apex", "outputtext")
	if len(outputs) != 2 {
		t.Fatalf("outputs = %d", len(outputs))
	}
	wantSecondColumn := strings.Index(source, `<apex:outputText value="{!Second}"`) + 1
	if outputs[1].Column != wantSecondColumn {
		t.Fatalf("second output column = %d, want original column %d", outputs[1].Column, wantSecondColumn)
	}
}

func TestParseMarkupTreeSelfClosingTagToleratesGreaterThanInAttribute(t *testing.T) {
	source := `<apex:page><apex:outputText rendered="{!amount > 10}" value="{!Name}"/><apex:outputText value="{!Second}"/></apex:page>`
	root, err := ParseMarkupTree(source)
	if err != nil {
		t.Fatal(err)
	}
	page := root.Children[0]
	outputs := collectSourceNodes(page, "apex", "outputtext")
	if len(outputs) != 2 {
		t.Fatalf("outputs = %d, want 2", len(outputs))
	}
	if outputs[0].RawAttributes["rendered"] != "{!amount > 10}" || outputs[0].RawAttributes["value"] != "{!Name}" {
		t.Fatalf("first output attributes = %#v", outputs[0].RawAttributes)
	}
	if outputs[1].RawAttributes["value"] != "{!Second}" {
		t.Fatalf("second output attributes = %#v", outputs[1].RawAttributes)
	}
}

func TestParseMarkupTreeSourceTagsSkipParserInsertedElements(t *testing.T) {
	source := `<apex:page><table><tr><td><apex:outputText value="{!Name}"/></td></tr></table></apex:page>`
	root, err := ParseMarkupTree(source)
	if err != nil {
		t.Fatal(err)
	}
	output := findFirstSourceNode(root, "apex", "outputtext")
	if output == nil {
		t.Fatal("missing apex:outputText")
	}
	wantColumn := strings.Index(source, `<apex:outputText`) + 1
	if output.RawName != "apex:outputText" || output.Column != wantColumn {
		t.Fatalf("output source = %q %d:%d, want apex:outputText column %d", output.RawName, output.Line, output.Column, wantColumn)
	}
}

func findFirstSourceNode(node *MarkupNode, namespace, name string) *MarkupNode {
	if node == nil {
		return nil
	}
	if node.Type == MarkupNodeElement && node.Namespace == namespace && node.Name == name {
		return node
	}
	for _, child := range node.Children {
		if found := findFirstSourceNode(child, namespace, name); found != nil {
			return found
		}
	}
	return nil
}

func sourceTextChildren(node *MarkupNode) string {
	var b strings.Builder
	for _, child := range node.Children {
		if child.Type == MarkupNodeText {
			b.WriteString(child.Text)
		}
	}
	return b.String()
}

func collectSourceNodes(node *MarkupNode, namespace, name string) []*MarkupNode {
	if node == nil {
		return nil
	}
	var out []*MarkupNode
	if node.Type == MarkupNodeElement && node.Namespace == namespace && node.Name == name {
		out = append(out, node)
	}
	for _, child := range node.Children {
		out = append(out, collectSourceNodes(child, namespace, name)...)
	}
	return out
}

func TestIncompleteProcessingInstructionScanBudget(t *testing.T) {
	source := "<apex:page>" + strings.Repeat("<?probe >", 1<<16) + "<span>kept</span></apex:page>"
	start := time.Now()
	root, err := ParseMarkupTree(source)
	elapsed := time.Since(start)
	if err != nil {
		t.Fatal(err)
	}
	if elapsed > time.Second {
		t.Errorf("scanned 65,536 incomplete instructions in %s, budget is 1s", elapsed)
	}
	t.Logf("scanned 65,536 incomplete instructions in %s", elapsed)
	page := root.Children[0]
	if len(page.Children) != 1 || page.Children[0].Name != "span" {
		t.Fatalf("markup after incomplete instructions was lost: %v", page.Children)
	}
}

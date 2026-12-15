package visualforce

import (
	"fmt"
	"path/filepath"
	"slices"
	"strings"

	"github.com/glade-sh/glade/internal/project"
)

// validateMarkupStructure enforces the local structural rules that can be
// checked from the shared Visualforce tree. ParseMarkupTree supplies the
// HTML-aware tree, so text inside script/style raw-text elements is not treated
// as nested Visualforce markup.
func validateMarkupStructure(root *MarkupNode, sourceName string) error {
	if root == nil {
		return nil
	}
	if err := validateDocumentRootWhenPresent(root, sourceName); err != nil {
		return err
	}
	// Native child_pageBlock{SectionItem,Buttons,Table}_attribute reports
	// declaration placement before the containing component's parent rule.
	if err := validateAttributeDeclarations(root, nil); err != nil {
		return err
	}
	return validateMarkupStructureChildren(root, nil, markupStructureContext{sourceName: sourceName})
}

func validateVisualforceDocumentRoot(root *MarkupNode, expected string) error {
	if root == nil || len(root.Children) != 1 || !isApexStructureTag(root.Children[0], expected) {
		return fmt.Errorf("<apex:%s> is required and must be the outermost tag in the markup at line 1 column 1", expected)
	}
	return nil
}

func validatedVisualforceRoot(path, expected string, projects ...project.Project) (*MarkupNode, error) {
	source, err := inputProject(projects).ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("read Visualforce source for structure validation: %w", err)
	}
	original := string(source)
	name := nameFromPath(path, filepath.Ext(path))
	normalized := normalizeExpressionQuotes(original)
	if err := validateSourceTagBalance(normalized); err != nil {
		return nil, err
	}
	prevalidation, _ := maskMarkupProcessingInstructions(normalized, true)
	prevalidation = rewriteMarkupCDATA(prevalidation, func(raw string, _, _ bool) string {
		return hideOpaqueMarkup(raw)
	})
	if err := validateFormSource(prevalidation, name); err != nil {
		return nil, err
	}
	if err := validateInputValueSource(prevalidation, name); err != nil {
		return nil, err
	}
	if err := validateSelectSource(prevalidation, name); err != nil {
		return nil, err
	}
	if err := validatePresentationSource(prevalidation, name); err != nil {
		return nil, err
	}
	if err := validateRemoteObjectsSource(prevalidation, name); err != nil {
		return nil, err
	}
	if err := validateAjaxSource(prevalidation, name); err != nil {
		return nil, err
	}
	// parseMarkupTree normalizes quotes itself and needs the original text to
	// tell a written entity from a rewritten quote.
	root, err := parseMarkupTree(original, name)
	if err != nil {
		return nil, err
	}
	if err := validateVisualforceDocumentRoot(root, expected); err != nil {
		return nil, err
	}
	if err := validateFormPlacement(root); err != nil {
		return nil, err
	}
	if err := validateAjaxPlacement(root); err != nil {
		return nil, err
	}
	if err := validateComponentClientIDs(root); err != nil {
		return nil, err
	}
	if err := validateMarkupComponents(root, nil, ""); err != nil {
		return nil, err
	}
	return root.Children[0], nil
}

func cyclicPageReferenceError(name string) error {
	return fmt.Errorf("Cyclic page or component references '/apex/%s' are not allowed", name)
}

func validateDocumentRootWhenPresent(root *MarkupNode, sourceName string) error {
	var documentRoots []*MarkupNode
	var visit func(*MarkupNode)
	visit = func(node *MarkupNode) {
		if node == nil || node.Type != MarkupNodeElement {
			return
		}
		if isApexStructureTag(node, "page") || isApexStructureTag(node, "component") {
			documentRoots = append(documentRoots, node)
		}
		for _, child := range node.Children {
			visit(child)
		}
	}
	for _, child := range root.Children {
		visit(child)
	}
	if len(documentRoots) == 0 {
		return nil // ParseMarkupTree is also used for standalone component fragments.
	}
	if len(root.Children) != 1 || root.Children[0] != documentRoots[0] {
		if root.Children[0].Type == MarkupNodeText {
			return fmt.Errorf("Content is not allowed in prolog.")
		}
		if root.Children[0] == documentRoots[0] && len(root.Children) > 1 && root.Children[1].Type == MarkupNodeText {
			return fmt.Errorf("Content is not allowed in trailing section.")
		}
		return fmt.Errorf("The markup in the document following the root element must be well-formed.")
	}
	for _, nested := range documentRoots[1:] {
		if !isApexStructureTag(documentRoots[0], "component") || !isApexStructureTag(nested, "component") {
			if isApexStructureTag(documentRoots[0], "page") && isApexStructureTag(nested, "page") {
				return cyclicPageReferenceError(sourceName)
			}
			return fmt.Errorf("<apex:%s> cannot be used inside <apex:%s> in the markup%s", nested.Name, documentRoots[0].Name, markupDiagnosticLocation(nested, sourceName))
		}
	}
	return nil
}

func validateAttributeDeclarations(node, parent *MarkupNode) error {
	if node == nil || node.Type != MarkupNodeElement {
		return nil
	}
	if isApexStructureTag(node, "attribute") && !isApexStructureTag(parent, "component") {
		return fmt.Errorf("<apex:attribute> must be the direct child of <apex:component>")
	}
	for _, child := range node.Children {
		if err := validateAttributeDeclarations(child, node); err != nil {
			return err
		}
	}
	return nil
}

func markupDiagnosticLocation(node *MarkupNode, sourceName string) string {
	return markupSourceLocation(sourceName, node.NameEndLine, node.NameEndColumn)
}

func markupSourceLocation(sourceName string, line, column int) string {
	location := ""
	if sourceName != "" {
		location = " in " + sourceName
	}
	return fmt.Sprintf("%s at line %d column %d", location, line, column)
}

type markupStructureContext struct {
	sourceName      string
	insideComponent bool
	sections        int
	blocks          int
	forms           int
	repeatParent    *MarkupNode
}

const relaxedContentAngleError = "The value of attribute \"text\" associated with an element type \"apex:relaxedContent\" must not contain the '<' character."

func relaxedContentParsingError(sourceName string, line int, reason string) error {
	prefix := ""
	if sourceName != "" {
		prefix = "Error Parsing /apex/" + sourceName + ": "
	}
	return fmt.Errorf("%sError Traced[line: %d] %s", prefix, line, reason)
}

// Visualforce lowers style body text to an apex:relaxedContent text
// attribute. An instruction containing '<' cannot go into that attribute.
func validateStyleProcessingInstructions(node *MarkupNode, sourceName string) error {
	for _, child := range node.Children {
		if child.Type != MarkupNodeText {
			continue
		}
		for offset := 0; offset < len(child.Text); {
			start, end := nextRawTextProcessingInstruction(child.Text[offset:])
			if start < 0 {
				break
			}
			if strings.Contains(child.Text[offset+start+len("<?"):offset+end-len("?>")], "<") {
				line := node.tagEndLine + strings.Count(child.Text[:offset+start], "\n")
				return processingInstructionError{relaxedContentParsingError(sourceName, line, relaxedContentAngleError)}
			}
			offset += end
		}
	}
	return nil
}

func validateMarkupStructureChildren(node, parent *MarkupNode, context markupStructureContext) error {
	if node == nil || node.Type != MarkupNodeElement {
		return nil
	}
	if node.Namespace == "" && node.Name == "style" {
		if err := validateStyleProcessingInstructions(node, context.sourceName); err != nil {
			return err
		}
	}
	if isApexStructureTag(node, "componentBody") && !context.insideComponent {
		return &componentBodyOutsideError{node: node, sourceName: context.sourceName}
	}
	columnParent := parent
	if isApexStructureTag(parent, "repeat") {
		columnParent = context.repeatParent
	}
	if isApexStructureTag(node, "column") && !isApexStructureTag(columnParent, "dataTable") && !isApexStructureTag(columnParent, "pageBlockTable") {
		return fmt.Errorf("<apex:column> must be the direct child of either <apex:dataTable> or <apex:pageBlockTable>")
	}
	if isApexStructureTag(node, "pageBlockSectionItem") && context.sections == 0 {
		return fmt.Errorf("<apex:pageBlockSectionItem> tag must be between <apex:pageBlockSection>")
	}
	if isApexStructureTag(node, "pageBlockButtons") && !isApexStructureTag(parent, "pageBlock") {
		return fmt.Errorf("<apex:pageBlock> must be the direct parent of <apex:pageBlockButtons>")
	}
	if isApexStructureTag(node, "pageBlockTable") && context.blocks == 0 && context.sections == 0 {
		return fmt.Errorf("<apex:pageBlockTable> must be contained in <apex:pageBlock> or <apex:pageBlockSection>")
	}
	if isApexStructureTag(node, "form") && context.forms != 0 {
		return fmt.Errorf("'apex:form' component cannot be nested within form tags")
	}
	if isApexStructureTag(node, "facet") {
		if _, declared := node.Attributes["name"]; !declared {
			line, column := node.NameEndLine, node.NameEndColumn
			if node.selfClosing {
				line, column = node.tagEndLine, node.tagEndColumn
			}
			return fmt.Errorf("Missing required attribute name in <apex:facet>%s", markupSourceLocation(context.sourceName, line, column))
		}
	}
	if (isApexStructureTag(node, "selectOption") || isApexStructureTag(node, "selectOptions")) && !validSelectOptionStructureParent(parent) {
		return structureViolation(node, fmt.Sprintf("apex:%s must be a direct child of apex:selectCheckboxes, apex:selectRadio, or apex:selectList", strings.ToLower(node.Name)))
	}
	if isApexStructureTag(node, "pageBlockSectionItem") && visibleMarkupChildCount(node) > 2 {
		return fmt.Errorf("<apex:pageBlockSectionItem> may have no more than 2 child components")
	}
	if isApexStructureTag(node, "component") && componentBodyDefinitionCount(node) > 1 {
		directBodies := 0
		for _, child := range node.Children {
			if isApexStructureTag(child, "componentBody") {
				directBodies++
			}
		}
		// Native diagnostic_body_duplicate permits repeated direct body slots.
		// Preserve the existing rejection of nested/indirect duplicate slots.
		if directBodies != componentBodyDefinitionCount(node) {
			return structureViolation(node, "apex:component allows at most one apex:componentBody")
		}
	}
	context.insideComponent = context.insideComponent || isApexStructureTag(node, "component")
	if isApexStructureTag(node, "pageBlockSection") {
		context.sections++
	}
	if isApexStructureTag(node, "pageBlock") {
		context.blocks++
	}
	if isApexStructureTag(node, "form") {
		context.forms++
	}
	// Native repeat_column_* controls permit consecutive repeats to generate
	// table columns, but reject a non-table parent or an outputPanel barrier.
	if !isApexStructureTag(node, "repeat") {
		context.repeatParent = node
	}
	for _, child := range node.Children {
		if err := validateMarkupStructureChildren(child, node, context); err != nil {
			return err
		}
	}
	return nil
}

func validateMarkupComponents(node *MarkupNode, index *Index, namespace string) error {
	if node == nil || node.Type != MarkupNodeElement {
		return nil
	}
	if node.Namespace != "" {
		if _, builtIn := StandardComponentSpec(node.Namespace, node.Name); !builtIn {
			if node.Namespace == "apex" {
				return fmt.Errorf("Unknown component %s:%s", node.Namespace, node.Name)
			}
			if index != nil {
				name := node.Namespace + "__" + node.Name
				if node.Namespace == "c" || strings.EqualFold(node.Namespace, namespace) {
					name = node.Name
				}
				if _, ok := index.Component(name); !ok {
					if node.Namespace == "c" {
						return fmt.Errorf("Component c:%s does not exist", node.Name)
					}
					return fmt.Errorf("Component /apexcomponent/%s__%s does not exist", node.Namespace, node.Name)
				}
			}
		}
	}
	for _, child := range node.Children {
		if err := validateMarkupComponents(child, index, namespace); err != nil {
			return err
		}
	}
	return nil
}

func validSelectOptionStructureParent(parent *MarkupNode) bool {
	return isApexStructureTag(parent, "selectCheckboxes") ||
		isApexStructureTag(parent, "selectRadio") ||
		isApexStructureTag(parent, "selectList")
}

func visibleMarkupChildCount(node *MarkupNode) int {
	count := 0
	for _, child := range node.Children {
		if child == nil {
			continue
		}
		if child.Type == MarkupNodeElement || (child.Type == MarkupNodeText && strings.TrimSpace(child.Text) != "") {
			count++
		}
	}
	return count
}

func componentBodyDefinitionCount(node *MarkupNode) int {
	count := 0
	var visit func(*MarkupNode)
	visit = func(parent *MarkupNode) {
		for _, child := range parent.Children {
			if isApexStructureTag(child, "componentBody") {
				count++
			}
			visit(child)
		}
	}
	visit(node)
	return count
}

func isApexStructureTag(node *MarkupNode, name string) bool {
	return node != nil && node.Type == MarkupNodeElement && node.Namespace == "apex" && strings.EqualFold(node.Name, name)
}

func structureViolation(node *MarkupNode, message string) error {
	if node != nil && node.Line > 0 {
		return fmt.Errorf("%s (line %d)", message, node.Line)
	}
	return fmt.Errorf("%s", message)
}

// A declared qualifier keeps the existing include lookup. Diagnose a missing
// qualifier when the rooted include would otherwise fall back to a local page.
func unresolvedRootedLocalInclude(page *MarkupNode, p project.Project) string {
	for _, node := range page.Children {
		if !isApexStructureTag(node, "include") {
			continue
		}
		raw := strings.TrimSpace(node.Attribute("pagename"))
		target, rooted := literalIncludeName(raw)
		prefix, local, qualified := strings.Cut(target, "__")
		if !rooted || !qualified || prefix == "" || local == "" || slices.Contains(pageQualifierNamespaces(p), strings.ToLower(prefix)) {
			continue
		}
		var foundLocal, foundTarget bool
		for _, path := range p.VisualforcePageFiles {
			name := nameFromPath(path, ".page")
			foundLocal = foundLocal || strings.EqualFold(name, local)
			foundTarget = foundTarget || strings.EqualFold(name, target)
		}
		if foundLocal && !foundTarget {
			return raw
		}
	}
	return ""
}

func pageQualifierNamespaces(p project.Project) []string {
	namespaces := []string{strings.ToLower(p.Namespace)}
	for _, ns := range p.SourceNamespaces {
		namespaces = append(namespaces, strings.ToLower(ns))
	}
	for _, ns := range p.SourceNamespaceRoots {
		namespaces = append(namespaces, strings.ToLower(ns))
	}
	for _, dep := range p.ManagedPackageDependencies {
		namespaces = append(namespaces, strings.ToLower(dep.Namespace))
	}
	slices.Sort(namespaces)
	return slices.Compact(namespaces)
}

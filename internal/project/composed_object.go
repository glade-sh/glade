package project

import (
	"bytes"
	"encoding/xml"
	"io"
	"path/filepath"
	"regexp"
	"slices"
	"sort"
	"strings"
)

// MetadataNode is one element of a metadata file.
type MetadataNode struct {
	Name string
	Text string
	// Comment marks a comment; Text holds its content.
	Comment bool
	// Nil marks an element with xsi:nil="true".
	Nil bool
	// Typed marks an element with an xsi:type.
	Typed    bool
	Children []*MetadataNode
	// Line and Column are the 1-based position after the opening tag.
	Line, Column int
	mark         int
}

// Child returns the first child element with the name.
func (n *MetadataNode) Child(name string) *MetadataNode {
	if n != nil {
		for _, child := range n.Children {
			if !child.Comment && child.Name == name {
				return child
			}
		}
	}
	return nil
}

// Value returns the text of the first child element with the name.
func (n *MetadataNode) Value(name string) string {
	if child := n.Child(name); child != nil {
		return child.Text
	}
	return ""
}

// ParseMetadata reads a metadata file into its root element.
func ParseMetadata(data []byte) (*MetadataNode, error) {
	decoder := xml.NewDecoder(bytes.NewReader(data))
	root := &MetadataNode{}
	stack := []*MetadataNode{root}
	position := xmlPosition{data: data, line: 1, column: 1}
	for {
		token, err := decoder.Token()
		if err == io.EOF {
			break
		}
		if err != nil {
			return nil, err
		}
		top := stack[len(stack)-1]
		switch token := token.(type) {
		case xml.StartElement:
			node := &MetadataNode{Name: token.Name.Local}
			node.Line, node.Column = position.at(int(decoder.InputOffset()))
			for _, attribute := range token.Attr {
				if attribute.Name.Space != "" {
					node.Nil = node.Nil || attribute.Name.Local == "nil" && attribute.Value == "true"
					node.Typed = node.Typed || attribute.Name.Local == "type"
				}
			}
			top.Children = append(top.Children, node)
			stack = append(stack, node)
		case xml.EndElement:
			top.Text = strings.TrimSpace(top.Text)
			stack = stack[:len(stack)-1]
		case xml.CharData:
			top.Text += string(token)
		case xml.Comment:
			if len(stack) > 1 {
				top.Children = append(top.Children, &MetadataNode{Comment: true, Text: string(token)})
			}
		}
	}
	if len(root.Children) == 0 {
		return nil, io.ErrUnexpectedEOF
	}
	return root.Children[0], nil
}

// objectChildKinds are the parts of a custom object that source format keeps in
// files of their own. The directory name is also the element name in the
// composed object. The slice is in composed order.
var objectChildKinds = []struct{ element, suffix string }{
	{"businessProcesses", "businessProcess"},
	{"compactLayouts", "compactLayout"},
	{"fieldSets", "fieldSet"},
	{"fields", "field"},
	{"indexes", "index"},
	{"listViews", "listView"},
	{"recordTypes", "recordType"},
	{"sharingReasons", "sharingReason"},
	{"validationRules", "validationRule"},
	{"webLinks", "webLink"},
}

// ObjectFolder returns the folder of the custom object that a part such as a
// field file belongs to: the parent of the folder of its kind (fields,
// recordTypes), at any depth above the file, or else the file's own folder.
// Object folders can be grouped in other folders. It is empty for a path that
// is not below an objects folder.
//
// NATIVE object_folder internal/apextest/testdata/conformance/deployed_components/deploy.tsv deploy 50.0, 62.0, 68.0
func ObjectFolder(path string) string {
	folder, found := filepath.Dir(path), false
	for dir := folder; ; dir = filepath.Dir(dir) {
		base, parent := filepath.Base(dir), filepath.Dir(dir)
		if strings.EqualFold(base, "objects") {
			if folder == dir {
				return ""
			}
			return folder
		}
		if parent == dir {
			return ""
		}
		if !found && isObjectChildFolder(base) && !strings.EqualFold(filepath.Base(parent), "objects") && !strings.EqualFold(filepath.Base(parent), base) {
			folder, found = parent, true
		}
	}
}

// ComposedChild is one part of a custom object, with its position in the
// object file a deployment sends.
type ComposedChild struct {
	Element, Name, File string
	Node                *MetadataNode
	Line, Column        int
}

// ComposedObject is a custom object as a source deployment sends it: one file
// holding the object metadata followed by every child file.
type ComposedObject struct {
	Name string
	// File is the object metadata file, empty when the project has none.
	File string
	// OwnMetadata reports that the object metadata file holds something besides
	// parts that can have files of their own.
	OwnMetadata bool
	Children    []ComposedChild
}

// ComposeObjects returns the custom objects a source deployment of p sends,
// sorted by name. An org reports a problem in a child at the child's position
// in the composed file: just after its opening tag.
//
// NATIVE composed_object_positions internal/apextest/testdata/conformance/deployed_components/deploy.tsv deploy 50.0, 62.0, 68.0
func ComposeObjects(p Project) []ComposedObject {
	return ComposeNamedObjects(p, func(string) bool { return true })
}

// ComposeNamedObjects is ComposeObjects for the objects with a wanted name.
func ComposeNamedObjects(p Project, wanted func(name string) bool) []ComposedObject {
	const objectSuffix = ".object-meta.xml"
	ignored := make(map[string]bool, len(p.ForceIgnored))
	for _, path := range p.ForceIgnored {
		ignored[filepath.Clean(path)] = true
	}
	roots := make(map[string]bool)
	add := func(path string) {
		if folder := ObjectFolder(path); folder != "" {
			dir := filepath.Dir(folder)
			for !strings.EqualFold(filepath.Base(dir), "objects") {
				dir = filepath.Dir(dir)
			}
			roots[dir] = true
		}
	}
	objects := make(map[string]*ComposedObject)
	object := func(name string) *ComposedObject {
		key := strings.ToLower(name)
		if objects[key] == nil {
			objects[key] = &ComposedObject{Name: name}
		}
		return objects[key]
	}
	for _, path := range p.ObjectFiles {
		name, ok := strings.CutSuffix(filepath.Base(path), objectSuffix)
		if !ok {
			// A metadata-format object file is already composed.
			if name, ok = strings.CutSuffix(filepath.Base(path), ".object"); !ok {
				continue
			}
			if !wanted(name) {
				continue
			}
			if entry := object(name); entry.File == "" {
				entry.File = path
			}
			continue
		}
		if folder := ObjectFolder(path); folder == "" || wanted(filepath.Base(folder)) || wanted(name) {
			if entry := object(name); entry.File == "" {
				entry.File = path
			}
		}
		add(path)
	}
	for _, files := range [][]string{p.FieldFiles, p.FieldSetFiles, p.RecordTypeFiles, p.ValidationRuleFiles, p.ListViewFiles, p.CompactLayoutFiles, p.WebLinkFiles} {
		for _, path := range files {
			add(path)
		}
	}
	var files []string
	var walk func(dir string)
	walk = func(dir string) {
		entries, err := p.ReadDir(dir)
		if err != nil {
			return
		}
		for _, entry := range entries {
			path := filepath.Join(dir, entry.Name())
			switch {
			case strings.HasPrefix(entry.Name(), "."):
			case entry.IsDir():
				walk(path)
			case !ignored[filepath.Clean(path)]:
				files = append(files, path)
			}
		}
	}
	for root := range roots {
		walk(root)
	}
	slices.Sort(files)
	for _, path := range slices.Compact(files) {
		for _, kind := range objectChildKinds {
			name, ok := strings.CutSuffix(filepath.Base(path), "."+kind.suffix+"-meta.xml")
			folder := ObjectFolder(path)
			if !ok || folder == "" || !wanted(filepath.Base(folder)) {
				continue
			}
			target := object(filepath.Base(folder))
			if slices.ContainsFunc(target.Children, func(child ComposedChild) bool {
				return child.Element == kind.element && child.Name == name
			}) {
				continue
			}
			data, err := p.ReadFile(path)
			if err != nil {
				continue
			}
			node, err := ParseMetadata(data)
			if err != nil {
				continue
			}
			target.Children = append(target.Children, ComposedChild{Element: kind.element, Name: name, File: path, Node: node})
		}
	}
	out := make([]ComposedObject, 0, len(objects))
	for _, entry := range objects {
		var meta *MetadataNode
		if entry.File != "" {
			if data, err := p.ReadFile(entry.File); err == nil {
				meta, _ = ParseMetadata(data)
			}
		}
		entry.OwnMetadata = meta != nil && slices.ContainsFunc(meta.Children, func(node *MetadataNode) bool {
			return !node.Comment && !isObjectChildElement(node.Name)
		})
		if meta != nil && strings.HasSuffix(entry.File, ".object") {
			for _, node := range meta.Children {
				if name := node.Value("fullName"); name != "" && isObjectChildElement(node.Name) {
					entry.Children = append(entry.Children, ComposedChild{Element: node.Name, Name: name, File: entry.File, Node: node, Line: node.Line, Column: node.Column})
				}
			}
		} else {
			entry.compose(meta)
		}
		out = append(out, *entry)
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Name < out[j].Name })
	return out
}

// compose orders the children as the composed file does and positions them.
// Child files replace the elements of the same name in the object metadata.
func (o *ComposedObject) compose(meta *MetadataNode) {
	sort.SliceStable(o.Children, func(i, j int) bool {
		a, b := o.Children[i], o.Children[j]
		if a.Element != b.Element {
			return a.Element < b.Element
		}
		return localeLess(a.Node.Value("fullName"), b.Node.Value("fullName"))
	})
	groups := make(map[string][]*MetadataNode)
	for i, child := range o.Children {
		groups[child.Element] = append(groups[child.Element], &MetadataNode{Name: child.Element, Children: child.Node.Children, mark: i + 1})
	}
	root := &MetadataNode{Name: "CustomObject"}
	placed := make(map[string]bool)
	if meta != nil {
		for _, node := range meta.Children {
			replacement, replaced := groups[node.Name]
			switch {
			case node.Comment || !replaced:
				copied := *node
				if name := node.Value("fullName"); name != "" && isObjectChildElement(node.Name) {
					o.Children = append(o.Children, ComposedChild{Element: node.Name, Name: name, File: o.File, Node: node})
					copied.mark = len(o.Children)
				}
				root.Children = append(root.Children, &copied)
			case !placed[node.Name]:
				placed[node.Name] = true
				root.Children = append(root.Children, replacement...)
			}
		}
	}
	for _, kind := range objectChildKinds {
		if !placed[kind.element] {
			root.Children = append(root.Children, groups[kind.element]...)
		}
	}
	positionMarked(root, o.Children)
}

// ComposeLabels returns the custom labels a source deployment of p sends. All
// label files become one CustomLabels.labels file, sorted by label name.
//
// NATIVE composed_labels internal/apextest/testdata/conformance/deployed_metadata_values/deploy.tsv deploy 50.0, 62.0, 68.0
func ComposeLabels(p Project) []ComposedChild {
	var labels []ComposedChild
	for _, path := range p.LabelFiles {
		data, err := p.ReadFile(path)
		if err != nil {
			continue
		}
		meta, err := ParseMetadata(data)
		if err != nil || meta.Name != "CustomLabels" {
			continue
		}
		for _, node := range meta.Children {
			if !node.Comment && node.Name == "labels" {
				labels = append(labels, ComposedChild{Element: node.Name, Name: node.Value("fullName"), File: path, Node: node})
			}
		}
	}
	sort.SliceStable(labels, func(i, j int) bool { return localeLess(labels[i].Name, labels[j].Name) })
	root := &MetadataNode{Name: "CustomLabels"}
	for i, label := range labels {
		root.Children = append(root.Children, &MetadataNode{Name: label.Element, Children: label.Node.Children, mark: i + 1})
	}
	positionMarked(root, labels)
	return labels
}

// positionMarked gives each child the position after the opening tag of the
// element that carries its number.
func positionMarked(root *MetadataNode, children []ComposedChild) {
	var text strings.Builder
	text.WriteString("\n") // the XML declaration line
	renderMetadata(&text, root, 0)
	line, column := 1, 1
	marked := 0
	for _, r := range metadataCommentSpace.ReplaceAllString(text.String(), "<!--$1-->") {
		switch r {
		case '\n':
			line, column = line+1, 1
		case metadataMark:
			marked++
		default:
			if marked > 0 && r == '|' {
				child := &children[marked-1]
				child.Line, child.Column = line, column
				marked = 0
				continue
			}
			column++
		}
	}
}

const metadataMark = '\x00'

// The deployment tool drops the white space around a comment.
var metadataCommentSpace = regexp.MustCompile(`\s+<!--(.*?)-->\s+`)

// isObjectChildFolder ignores case, unlike an element name.
func isObjectChildFolder(name string) bool {
	return slices.ContainsFunc(objectChildKinds, func(kind struct{ element, suffix string }) bool { return strings.EqualFold(kind.element, name) })
}

func isObjectChildElement(name string) bool {
	return slices.ContainsFunc(objectChildKinds, func(kind struct{ element, suffix string }) bool { return kind.element == name })
}

// renderMetadata writes the element as the deployment tool does: one line for
// each leaf, four spaces for each level, and same-named siblings (and
// comments) together at the first of them. A marked element is followed by its
// number in NUL characters and a bar.
func renderMetadata(out *strings.Builder, node *MetadataNode, depth int) {
	indent := strings.Repeat("    ", depth)
	if node.Comment {
		out.WriteString(indent + "<!--" + node.Text + "-->\n")
		return
	}
	attributes := ""
	if depth == 0 {
		attributes = ` xmlns="http://soap.sforce.com/2006/04/metadata"`
	}
	out.WriteString(indent + "<" + node.Name + attributes + ">")
	if node.mark > 0 {
		out.WriteString(strings.Repeat(string(metadataMark), node.mark) + "|")
	}
	if len(node.Children) == 0 {
		out.WriteString(node.Text + "</" + node.Name + ">\n")
		return
	}
	out.WriteString("\n")
	type group struct {
		name    string
		comment bool
	}
	var order []group
	members := make(map[group][]*MetadataNode)
	for _, child := range node.Children {
		key := group{child.Name, child.Comment}
		if members[key] == nil {
			order = append(order, key)
		}
		members[key] = append(members[key], child)
	}
	for _, key := range order {
		for _, child := range members[key] {
			renderMetadata(out, child, depth+1)
		}
	}
	out.WriteString(indent + "</" + node.Name + ">\n")
}

// localeLess orders names as the deployment tool's locale comparison does:
// underscore, digits, then letters without regard to case, and lower case
// first between names that differ only in case.
func localeLess(a, b string) bool {
	weight := func(r rune) int {
		switch {
		case r >= '0' && r <= '9':
			return 1<<8 + int(r)
		case r >= 'a' && r <= 'z':
			return 2<<8 + int(r)
		case r >= 'A' && r <= 'Z':
			return 2<<8 + int(r-'A'+'a')
		}
		return int(r) & 0xff
	}
	x, y := []rune(a), []rune(b)
	for i := 0; i < len(x) && i < len(y); i++ {
		if wx, wy := weight(x[i]), weight(y[i]); wx != wy {
			return wx < wy
		}
	}
	if len(x) != len(y) {
		return len(x) < len(y)
	}
	return a > b
}

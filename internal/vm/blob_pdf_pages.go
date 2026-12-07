package vm

import (
	"fmt"
	"strconv"
	"strings"
)

type pdfPageRef struct {
	content, page, parent int
}

type pdfPagesNode struct {
	number, parent, count int
	children              []int
}

func (node pdfPagesNode) dictionary() []byte {
	var kids strings.Builder
	for i, child := range node.children {
		if i > 0 {
			kids.WriteByte(' ')
		}
		kids.WriteString(strconv.Itoa(child))
		kids.WriteString(" 0 R")
	}
	parent := ""
	if node.parent != 0 {
		parent = fmt.Sprintf("/Parent %d 0 R", node.parent)
	}
	return []byte(fmt.Sprintf("<</Kids[%s]/Type/Pages/Count %d%s>>", kids.String(), node.count, parent))
}

// Reserve indirect references in page order. A Pages node's Count includes
// all descendant pages; its Kids array contains only its direct children.
func pdfPageReferences(count int, hasText, savedBlob bool) ([]pdfPageRef, []pdfPagesNode, int) {
	firstContent := 2
	if hasText {
		firstContent++
	}
	fanout := count
	if savedBlob {
		fanout = 10
	}
	pages := make([]pdfPageRef, count)
	var nodes []pdfPagesNode
	next := firstContent + 1
	for i := range pages {
		content := firstContent
		if i > 0 {
			content = next
			next++
		}
		if i%fanout == 0 {
			nodes = append(nodes, pdfPagesNode{number: next})
			next++
		}
		page := 1
		if i > 0 {
			page = next
			next++
		}
		parent := &nodes[len(nodes)-1]
		parent.children = append(parent.children, page)
		parent.count++
		pages[i] = pdfPageRef{content: content, page: page, parent: parent.number}
	}
	for start, end := 0, len(nodes); end-start > 1; start, end = end, len(nodes) {
		for j := start; j < end; j += fanout {
			parent := pdfPagesNode{number: next}
			next++
			for k := j; k < min(j+fanout, end); k++ {
				nodes[k].parent = parent.number
				parent.children = append(parent.children, nodes[k].number)
				parent.count += nodes[k].count
			}
			nodes = append(nodes, parent)
		}
	}
	return pages, nodes, next
}

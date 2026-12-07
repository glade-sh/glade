//go:build ignore

// Print the project feature signature for each capture used by
// generate-standard-field-order.py.
package main

import (
	"fmt"
	"os"
	"slices"
	"strings"

	"github.com/glade-sh/glade/internal/project"
)

func main() {
	for _, root := range os.Args[1:] {
		features := project.StandardFieldPolicyFeatures(project.Project{Root: root})
		slices.Sort(features)
		fmt.Println(strings.Join(slices.Compact(features), ","))
	}
}

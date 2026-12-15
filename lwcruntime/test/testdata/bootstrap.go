package main

import (
	"fmt"

	"github.com/glade-sh/glade/internal/lwcbrowser"
)

func main() {
	fmt.Print(lwcbrowser.BootstrapHTML(lwcbrowser.PageConfig{}))
}

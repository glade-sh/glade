package visualforce

import (
	"runtime"
	"slices"
	"strings"
	"sync"
	"sync/atomic"

	"github.com/glade-sh/glade/internal/apexast"
	"github.com/glade-sh/glade/internal/project"
)

// apexClasses finds the classes, interfaces and enums of a project by name.
// Pages name a few controllers and a project can hold thousands of classes, so
// a source is parsed when a name is asked for that it may declare. What it does
// declare is for the parser to say. scanApexTypeNames only picks the sources
// to parse, and picks too many rather than too few.
type apexClasses struct {
	files   []string
	sources []string
	byName  map[string][]int // lowercased name -> sources, in file order
	unsure  []int            // sources that may declare any name

	mu     sync.Mutex
	parsed [][]apexast.Declaration
	done   []bool
	// hasClass is the answer of empty, turned round, once counted is set.
	hasClass, counted bool
}

// newApexClasses reads every Apex file of p, on all processors. If files cannot
// be read, the error is the one of the first such file.
func newApexClasses(p project.Project) (*apexClasses, error) {
	c := &apexClasses{
		files:   p.ApexFiles,
		sources: make([]string, len(p.ApexFiles)),
		byName:  make(map[string][]int),
		parsed:  make([][]apexast.Declaration, len(p.ApexFiles)),
		done:    make([]bool, len(p.ApexFiles)),
	}
	names := make([][]string, len(c.files))
	unsure := make([]bool, len(c.files))
	failures := make([]error, len(c.files))
	var failed atomic.Bool
	onAllProcessors(len(c.files), func(i int) bool {
		source, err := p.ReadFile(c.files[i])
		if err != nil {
			failures[i] = err
			failed.Store(true)
			return false
		}
		c.sources[i] = string(source)
		names[i], unsure[i] = scanApexTypeNames(c.sources[i])
		return !failed.Load()
	})
	for i, err := range failures {
		if err != nil { // Files are taken in order: all before this one were read.
			return nil, err
		}
		for _, name := range names[i] {
			c.byName[name] = append(c.byName[name], i)
		}
		if unsure[i] {
			c.unsure = append(c.unsure, i)
		}
	}
	return c, nil
}

// onAllProcessors calls visit for 0 to n-1, taken in order by one goroutine
// per processor. A goroutine stops when visit returns false.
func onAllProcessors(n int, visit func(i int) bool) {
	var next atomic.Int64
	var group sync.WaitGroup
	for range min(runtime.GOMAXPROCS(0), n) {
		group.Go(func() {
			for i := int(next.Add(1)) - 1; i < n && visit(i); i = int(next.Add(1)) - 1 {
			}
		})
	}
	group.Wait()
}

// class returns the project's class of that lowercased name. If two files
// declare it, the later one counts.
func (c *apexClasses) class(name string) (apexast.Declaration, bool) {
	return c.declared(name, apexast.DeclarationClass)
}

// hasInterfaceOrEnum reports an interface or enum of that lowercased name,
// which a component attribute may name like a class.
func (c *apexClasses) hasInterfaceOrEnum(name string) bool {
	_, ok := c.declared(name, apexast.DeclarationInterface, apexast.DeclarationEnum)
	return ok
}

// sure reports that no source declares or may declare a class of that
// lowercased name, and that every source was simple enough to tell.
func (c *apexClasses) sure(absent string) bool {
	return c == nil || len(c.unsure) == 0 && len(c.byName[absent]) == 0
}

func (c *apexClasses) declared(name string, kinds ...apexast.DeclarationKind) (apexast.Declaration, bool) {
	if c == nil {
		return apexast.Declaration{}, false
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	candidates := c.byName[name]
	if len(c.unsure) != 0 {
		candidates = slices.Concat(candidates, c.unsure)
		slices.Sort(candidates)
	}
	for _, i := range slices.Backward(candidates) {
		for _, declaration := range slices.Backward(c.declarationsLocked(i)) {
			if slices.Contains(kinds, declaration.Kind) && strings.ToLower(declaration.Name) == name {
				return declaration, true
			}
		}
	}
	return apexast.Declaration{}, false
}

func (c *apexClasses) declarationsLocked(i int) []apexast.Declaration {
	if !c.done[i] {
		parser := apexast.NewParser()
		c.parsed[i], c.done[i] = parseApexDeclarations(parser, c.files[i], c.sources[i]), true
		parser.Close()
	}
	return c.parsed[i]
}

// empty reports that no file declares a class.
func (c *apexClasses) empty() bool {
	if c == nil {
		return true
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	for i := 0; i < len(c.files) && !c.counted; i++ {
		c.hasClass = slices.ContainsFunc(c.declarationsLocked(i), func(d apexast.Declaration) bool { return d.Kind == apexast.DeclarationClass })
		c.counted = c.hasClass
	}
	c.counted = true
	return !c.hasClass
}

// all returns every class of the project. It parses the sources that are left,
// on all processors.
func (c *apexClasses) all() map[string]apexast.Declaration {
	classes := make(map[string]apexast.Declaration)
	if c == nil {
		return classes
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	onAllProcessors(len(c.files), func(i int) bool {
		c.declarationsLocked(i) // Each call has its own i.
		return true
	})
	for _, declarations := range c.parsed {
		for _, declaration := range declarations {
			if declaration.Kind == apexast.DeclarationClass {
				classes[strings.ToLower(declaration.Name)] = declaration
			}
		}
	}
	return classes
}

// scanApexTypeNames returns, lowercased, the names a source may declare: every
// word that follows class, interface or enum, in comments and strings too. That
// covers every source that parses. In a broken one the parser may still find a
// declaration, under a name it recovers. unsure reports a source that is broken
// where declarations are: such a keyword is not followed by a plain name and
// the start of a body, or braces do not match.
func scanApexTypeNames(source string) (names []string, unsure bool) {
	hidden := 0           // source up to here is a comment or a string
	previous := byte(' ') // the last character of code before i that is not space
	depth := 0            // of braces
	for i := 0; i < len(source); {
		if i >= hidden {
			if end, ok := apexCommentOrString(source, i); ok {
				if end < 0 {
					end, unsure = len(source), true
				}
				hidden = end
			}
		}
		start := i
		i = apexWord(source, i)
		if i == start {
			if i >= hidden && source[i] > ' ' {
				previous = source[i]
				switch previous {
				case '{':
					depth++
				case '}':
					depth--
					unsure = unsure || depth < 0
				}
			}
			i++
			continue
		}
		dotted := previous == '.'
		if start >= hidden {
			previous = 'a'
		}
		if keyword := source[start:i]; !strings.EqualFold(keyword, "class") && !strings.EqualFold(keyword, "interface") && !strings.EqualFold(keyword, "enum") {
			continue
		}
		at := skipApexSpaceAndComments(source, i)
		end := apexWord(source, at)
		if at > i && end > at {
			if name := strings.ToLower(source[at:end]); !slices.Contains(names, name) {
				names = append(names, name)
			}
		}
		// Type.class is an expression, which has its place in a body.
		if start >= hidden && !(dotted && depth > 0) && (at == i || end == at || !apexBodyFollows(source, end)) {
			unsure = true
		}
	}
	return names, unsure || depth != 0
}

// apexWord returns the end of the word that starts at i, or i.
func apexWord(source string, i int) int {
	for start := i; i < len(source); i++ {
		c := source[i]
		if (c|0x20 < 'a' || c|0x20 > 'z') && c != '_' && (i == start || c < '0' || c > '9') {
			break
		}
	}
	return i
}

func apexBodyFollows(source string, i int) bool {
	i = skipApexSpaceAndComments(source, i)
	if strings.HasPrefix(source[i:], "{") {
		return true
	}
	word := source[i:apexWord(source, i)]
	return strings.EqualFold(word, "extends") || strings.EqualFold(word, "implements")
}

func skipApexSpaceAndComments(source string, i int) int {
	for i < len(source) {
		if end, ok := apexCommentOrString(source, i); ok && source[i] == '/' {
			if end < 0 {
				return len(source)
			}
			i = end
		} else if source[i] <= ' ' {
			i++
		} else {
			break
		}
	}
	return i
}

// apexCommentOrString returns the end of the comment or string that starts at
// i, or -1 if it does not end.
func apexCommentOrString(source string, i int) (end int, ok bool) {
	rest := source[i:]
	switch {
	case strings.HasPrefix(rest, "//"):
		if length := strings.IndexAny(rest, "\r\n"); length >= 0 {
			return i + length, true
		}
		return len(source), true
	case strings.HasPrefix(rest, "/*"):
		if length := strings.Index(rest[2:], "*/"); length >= 0 {
			return i + length + 4, true
		}
		return -1, true
	case strings.HasPrefix(rest, "'''"):
		if length := strings.Index(rest[3:], "'''"); length >= 0 {
			return i + length + 6, true
		}
		return -1, true
	case strings.HasPrefix(rest, "'"):
		for at := 1; at < len(rest); at++ {
			switch rest[at] {
			case '\\':
				at++
			case '\'':
				return i + at + 1, true
			case '\n':
				return -1, true
			}
		}
		return -1, true
	}
	return 0, false
}

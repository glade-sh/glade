package connectapifixture

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"regexp"
	"slices"
	"strings"

	"github.com/glade-sh/glade/internal/apexversion"
)

const (
	einsteinMethod       = "ConnectApi.EinsteinLLM.generateMessagesForPromptTemplate"
	cmsMethod            = "ConnectApi.ManagedContent.getManagedContentByContentKeys"
	einsteinInput        = "ConnectApi.EinsteinPromptTemplateGenerationsInput"
	cmsLegacyChannels    = "ConnectApi.ManagedContent.getAllDeliveryChannels"
	cmsChannels          = "ConnectApi.ManagedContentDelivery.getChannels"
	cmsContentForChannel = "ConnectApi.ManagedContentDelivery.getManagedContentForChannel"
	cmsContentForSite    = "ConnectApi.ManagedContentDelivery.getManagedContentForSite"

	// CMSByTopicsMethod is the catalog's exact-argument topic replay method.
	CMSByTopicsMethod = "ConnectApi.ManagedContent.getManagedContentByTopics"
)

type fixtureMethod struct {
	parameterLists []string
	sourceAPIs     apexversion.Range
	overloadAPIs   map[string]apexversion.Range
	voidResult     bool
}

var cmsContentParameterLists = []string{
	"string,string,boolean",
	"string,string,string,boolean",
	"string,string,string,boolean,integer,boolean,boolean",
}

var fixtureMethods = map[string]fixtureMethod{
	strings.ToLower(einsteinMethod): {parameterLists: []string{
		"string," + strings.ToLower(einsteinInput),
		"string,string," + strings.ToLower(einsteinInput),
	}},
	strings.ToLower(cmsMethod): {parameterLists: []string{"string,list<string>,integer,integer,string,string,boolean"}},
	strings.ToLower(CMSByTopicsMethod): {
		parameterLists: []string{"string,list<string>,integer,integer,string,string"},
		sourceAPIs:     apexversion.Range{Since: 50, Until: 69},
	},
	strings.ToLower(cmsLegacyChannels): {
		parameterLists: []string{"integer,integer"},
		sourceAPIs:     apexversion.Range{Since: 48, Until: 62},
	},
	strings.ToLower(cmsChannels): {
		parameterLists: []string{"integer,integer"},
		sourceAPIs:     apexversion.Range{Since: 62},
	},
	strings.ToLower(cmsContentForChannel): {
		parameterLists: cmsContentParameterLists,
		sourceAPIs:     apexversion.Range{Since: 54},
	},
	strings.ToLower(cmsContentForSite): {
		parameterLists: cmsContentParameterLists,
		sourceAPIs:     apexversion.Range{Since: 54},
	},
	"connectapi.commercecart.createcart": {
		parameterLists: []string{"string,connectapi.cartinput"},
		sourceAPIs:     apexversion.Range{Since: 49},
	},
	"connectapi.commercecart.getcartsummary": {
		parameterLists: []string{"string,string,string"},
		sourceAPIs:     apexversion.Range{Since: 49},
	},
	"connectapi.commercecart.getcartitems": {
		parameterLists: []string{"string,string,string", "string,string,string,string", "string,string,string,string,connectapi.cartitemsortorder"},
		sourceAPIs:     apexversion.Range{Since: 49},
	},
	"connectapi.commercecart.additemtocart": {
		parameterLists: []string{"string,string,string,connectapi.cartiteminput"},
		sourceAPIs:     apexversion.Range{Since: 49},
	},
	"connectapi.commercecart.updatecartitem": {
		parameterLists: []string{"string,string,string,string,connectapi.cartiteminput"},
		sourceAPIs:     apexversion.Range{Since: 49},
	},
	"connectapi.commercecart.deletecart": {
		parameterLists: []string{"string,string,string"},
		sourceAPIs:     apexversion.Range{Since: 49},
		voidResult:     true,
	},
	"connectapi.commercecart.deletecartitem": {
		parameterLists: []string{"string,string,string,string"},
		sourceAPIs:     apexversion.Range{Since: 49},
		voidResult:     true,
	},
	"connectapi.commercecatalog.getproduct": {
		sourceAPIs: apexversion.Range{Since: 49},
		overloadAPIs: map[string]apexversion.Range{
			"string,string,string,list<string>,boolean,list<string>,boolean,boolean,boolean":                                        {Since: 49, Until: 64},
			"string,string,string,list<string>,list<string>,boolean,boolean,boolean,boolean,boolean,boolean,boolean":                {Since: 57, Until: 65},
			"string,string,string,list<string>,list<string>,boolean,boolean,boolean,boolean,boolean,boolean,boolean,string":         {Since: 64, Until: 66},
			"string,string,string,list<string>,list<string>,boolean,boolean,boolean,boolean,boolean,boolean,boolean,boolean,string": {Since: 65},
		},
	},
	"connectapi.commercestorepricing.getproductprice": {
		parameterLists: []string{"string,string,string"},
		sourceAPIs:     apexversion.Range{Since: 49},
	},
}

var fixtureIDPattern = regexp.MustCompile(`^[A-Za-z0-9][A-Za-z0-9._-]*$`)

type Fixture struct {
	ID        string         `json:"id"`
	Signature string         `json:"signature"`
	Args      []any          `json:"args"`
	Result    map[string]any `json:"result,omitempty"`
	Error     string         `json:"error,omitempty"`
}

type Catalog struct {
	byRequest map[requestKey]Fixture
}

type requestKey struct {
	signature string
	args      string
}

func SupportsVersion(callee, sourceAPI string) bool {
	method, ok := fixtureMethods[strings.ToLower(callee)]
	return ok && method.sourceAPIs.Allows(sourceAPI)
}

func SupportsOverload(callee string, parameterTypes []string, sourceAPI string) bool {
	method, ok := fixtureMethods[strings.ToLower(callee)]
	if !ok {
		return false
	}
	sourceAPIs, ok := method.parameterAPIs(parameterTypes)
	return ok && sourceAPIs.Allows(sourceAPI)
}

func (m fixtureMethod) parameterAPIs(types []string) (apexversion.Range, bool) {
	key := strings.ToLower(strings.Join(types, ","))
	if sourceAPIs, ok := m.overloadAPIs[key]; ok {
		return sourceAPIs, true
	}
	return m.sourceAPIs, slices.Contains(m.parameterLists, key)
}

func Signature(callee string, parameterTypes []string) string {
	return callee + "(" + strings.Join(parameterTypes, ", ") + ")"
}

func Read(paths []string) (*Catalog, error) {
	if len(paths) == 0 {
		return nil, nil
	}
	catalog := &Catalog{byRequest: make(map[requestKey]Fixture)}
	ids := make(map[string]bool)
	for _, path := range paths {
		fixtures, err := readFile(path)
		if err != nil {
			return nil, fmt.Errorf("ConnectApi fixture %s: %w", path, err)
		}
		for _, fixture := range fixtures {
			key, err := validateFixture(fixture.Fixture, fixture.Result != nil)
			if err != nil {
				return nil, fmt.Errorf("ConnectApi fixture %s: %w", path, err)
			}
			if ids[fixture.ID] {
				return nil, fmt.Errorf("duplicate ConnectApi fixture id %q", fixture.ID)
			}
			if existing, found := catalog.byRequest[key]; found {
				return nil, fmt.Errorf("ConnectApi fixtures %q and %q match the same request", existing.ID, fixture.ID)
			}
			ids[fixture.ID] = true
			catalog.byRequest[key] = fixture.Fixture
		}
	}
	return catalog, nil
}

func (c *Catalog) Match(signature string, args []any) (Fixture, bool, error) {
	// The VM's JSON converter preserves Apex map insertion order. Decode its
	// output into ordinary JSON objects so object member order cannot affect
	// matches, while nulls, array order and omitted members remain distinct.
	data, err := json.Marshal(args)
	if err != nil {
		return Fixture{}, false, err
	}
	var canonical []any
	dec := json.NewDecoder(bytes.NewReader(data))
	dec.UseNumber()
	if err := dec.Decode(&canonical); err != nil {
		return Fixture{}, false, err
	}
	key, err := makeRequestKey(signature, canonical)
	if err != nil {
		return Fixture{}, false, err
	}
	fixture, found := c.byRequest[key]
	return fixture, found, nil
}

type fixtureJSON struct {
	Fixture
	Result json.RawMessage `json:"result"`
}

func readFile(path string) ([]fixtureJSON, error) {
	file, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer file.Close()
	dec := json.NewDecoder(file)
	dec.DisallowUnknownFields()
	dec.UseNumber()
	var fixtures []fixtureJSON
	if err := dec.Decode(&fixtures); err != nil {
		return nil, err
	}
	if len(fixtures) == 0 {
		return nil, fmt.Errorf("expected a nonempty JSON array")
	}
	if err := dec.Decode(new(any)); err != io.EOF {
		return nil, fmt.Errorf("expected exactly one JSON document")
	}
	for i := range fixtures {
		fixture := &fixtures[i]
		if fixture.Result == nil {
			continue
		}
		result := json.NewDecoder(bytes.NewReader(fixture.Result))
		result.UseNumber()
		if err := result.Decode(&fixture.Fixture.Result); err != nil {
			return nil, fmt.Errorf("%s: invalid result: %w", fixture.ID, err)
		}
	}
	return fixtures, nil
}

func validateFixture(f Fixture, hasResult bool) (requestKey, error) {
	if !fixtureIDPattern.MatchString(f.ID) {
		return requestKey{}, fmt.Errorf("expected an id using letters, digits, dots, underscores or hyphens")
	}
	method, rawTypes, ok := strings.Cut(strings.TrimSuffix(f.Signature, ")"), "(")
	spec, supported := fixtureMethods[strings.ToLower(strings.TrimSpace(method))]
	if !ok || !strings.HasSuffix(f.Signature, ")") || !supported {
		return requestKey{}, fmt.Errorf("%s: unsupported signature %q", f.ID, f.Signature)
	}
	types := strings.Split(rawTypes, ",")
	for i, typ := range types {
		types[i] = strings.ToLower(strings.TrimSpace(typ))
	}
	if _, supported := spec.parameterAPIs(types); !supported {
		return requestKey{}, fmt.Errorf("%s: unsupported signature %q", f.ID, f.Signature)
	}
	if len(f.Args) != len(types) {
		return requestKey{}, fmt.Errorf("%s: expected %d fixture arguments", f.ID, len(types))
	}
	for i, arg := range f.Args {
		if !validArgument(types[i], arg) {
			return requestKey{}, fmt.Errorf("%s: argument %d does not match %s", f.ID, i+1, types[i])
		}
	}
	if spec.voidResult {
		validResult := hasResult && f.Result == nil && f.Error == ""
		validError := !hasResult && strings.TrimSpace(f.Error) != ""
		if !validResult && !validError {
			return requestKey{}, fmt.Errorf("%s: specify exactly one result null or nonempty error", f.ID)
		}
	} else if (f.Result != nil) == (f.Error != "") || (f.Error != "" && strings.TrimSpace(f.Error) == "") {
		return requestKey{}, fmt.Errorf("%s: specify exactly one result object or nonempty error", f.ID)
	}
	return makeRequestKey(f.Signature, f.Args)
}

func validArgument(typeName string, arg any) bool {
	if arg == nil {
		return true
	}
	switch typeName {
	case "string", "connectapi.cartitemsortorder":
		_, ok := arg.(string)
		return ok
	case "integer":
		num, ok := arg.(json.Number)
		if !ok {
			return false
		}
		n, err := num.Int64()
		return err == nil && n >= -2147483648 && n <= 2147483647
	case "boolean":
		_, ok := arg.(bool)
		return ok
	case "list<string>":
		values, ok := arg.([]any)
		if !ok {
			return false
		}
		for _, value := range values {
			if !validArgument("string", value) {
				return false
			}
		}
		return true
	default:
		_, ok := arg.(map[string]any)
		return ok
	}
}

func makeRequestKey(signature string, args []any) (requestKey, error) {
	data, err := json.Marshal(args)
	if err != nil {
		return requestKey{}, err
	}
	return requestKey{
		signature: strings.ToLower(strings.Join(strings.Fields(signature), "")),
		args:      string(data),
	}, nil
}

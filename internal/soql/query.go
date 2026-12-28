package soql

import (
	"maps"
	"slices"
	"strings"
	"sync"

	"github.com/glade-sh/glade/internal/storage"
)

type Query struct {
	Fields       []string
	ChildQueries []ChildQuery
	Typeofs      []TypeofSpec
	Object       string
	Where        *Condition
	Having       *Condition
	OrderBy      string
	OrderDesc    bool
	Order        []OrderSpec
	Limit        int
	HasLimit     bool
	LimitBind    string
	Offset       int
	HasOffset    bool
	OffsetBind   string
	Count        bool
	ForUpdate    bool
	ForView      bool
	ForReference bool
	AllRows      bool
	UsingScope   string
	// OptionsBind names the SET OPTIONS bind (api68_native queryoptions).
	OptionsBind          string
	SecurityMode         string
	DataCategoryGroup    string
	DataCategoryOperator string
	DataCategoryName     string
	Aggregates           []Aggregate
	HavingAggregates     []Aggregate
	GroupBy              []string
	GroupMode            string

	// FieldsFunctionOffset is the byte offset of the first FIELDS() projection
	// in this SELECT list, or zero when absent.
	FieldsFunctionOffset int `json:"-"`
	// SecurityModeOffset is the byte offset of the WITH that names SecurityMode.
	SecurityModeOffset int `json:"-"`

	// selectFieldOffsets parallels Fields in the parsed SELECT list.
	selectFieldOffsets []int
	// rollupTotalFirst carries ExecutionContext.RollupTotalFirst to grouping.
	rollupTotalFirst bool
	groupBySpans     [][2]int

	// TimeZoneID is the user zone the query was parsed for; convertTimezone()
	// in grouped date functions shifts into it.
	TimeZoneID string

	// fromRelationships is immutable source metadata shared by cached copies.
	fromRelationships []fromRelationship

	// orderAggregates contains execution-only values for ORDER BY expressions
	// absent from SELECT. They are removed after sorting and windowing.
	orderAggregates []Aggregate
	// textComparator is private to this execution and never cached with syntax.
	textComparator *textComparator
	textLocale     string
	// LegacyPicklistNullOrder applies to unrestricted picklists on this execution.
	LegacyPicklistNullOrder bool `json:"-"`
	// LegacyRestrictedPicklistNullOrder applies to restricted picklists.
	LegacyRestrictedPicklistNullOrder bool `json:"-"`
	// ApexChildRelationshipAPI validates child edges at query creation.
	ApexChildRelationshipAPI string `json:"-"`
	// ExplicitOnlyFields can be queried by name but are omitted from FIELDS().
	// It is set on the execution's query copy.
	ExplicitOnlyFields []string `json:"-"`

	// selectionOnly marks the part of a query read before its access mode. Its
	// GROUP BY is missing, not absent.
	selectionOnly bool
}

// SelectFieldOffset returns the byte offset of a parsed SELECT field name,
// after any qualifier, or -1 when the source position is unavailable.
func (q Query) SelectFieldOffset(index int) int {
	if index < 0 || index >= len(q.selectFieldOffsets) {
		return -1
	}
	return q.selectFieldOffsets[index]
}

// GroupByFieldSpan returns the written grouping operand before alias rewriting.
func (q Query) GroupByFieldSpan(index int) (start, end int) {
	if index >= 0 && index < len(q.groupBySpans) {
		span := q.groupBySpans[index]
		return span[0], span[1]
	}
	return 0, 0
}

// fromRelationship retains an additional FROM path in source order.
type fromRelationship struct {
	written string
	path    string
	offset  int
	aliased bool
}

// SingleAliasedRootFromRelationship returns the unqualified name of a direct
// root-qualified FROM relationship with an alias and no other FROM paths.
func (q Query) SingleAliasedRootFromRelationship() string {
	if len(q.fromRelationships) != 1 || !q.fromRelationships[0].aliased || q.childHasFromRelationships() {
		return ""
	}
	root, relationship, qualified := strings.Cut(q.fromRelationships[0].written, ".")
	if !qualified || !strings.EqualFold(root, q.Object) || strings.Contains(relationship, ".") {
		return ""
	}
	return relationship
}

// HasFromRelationships reports additional FROM paths anywhere in the query.
func (q Query) HasFromRelationships() bool {
	return len(q.fromRelationships) > 0 || q.childHasFromRelationships()
}

func (q Query) childHasFromRelationships() bool {
	for _, child := range q.ChildQueries {
		if child.Query.HasFromRelationships() {
			return true
		}
	}
	return false
}

type OrderSpec struct {
	FieldSpan [2]int `json:"-"`
	Field     string
	Desc      bool
	Nulls     string

	// RewrittenAggregate distinguishes a selected aggregate expression from
	// an author-written exprN selector.
	RewrittenAggregate bool

	// textComparator carries the running user’s locale for text ordering.
	textComparator *textComparator
}

// InvalidChildOffset reports the SOQL restriction on paginating child rows.
func (q Query) InvalidChildOffset(child Query) bool {
	return child.HasOffset && (!q.HasLimit || q.Limit != 1 || q.LimitBind != "")
}

const ChildOffsetMessage = "SOQL OFFSET clause may not appear in a sub-query where the parent query retrieves more than one record"

type ChildQuery struct {
	Relationship string
	Query        Query
	// After is the number of plain select-list entries written before the
	// subquery, so a security check can report denials in source order.
	After int
}
type TypeofSpec struct {
	Relationship string
	When         map[string][]string
	Else         []string
	// After is the number of plain select-list entries written before TYPEOF.
	After     int
	whenOrder []string
}

// WhenObjects returns WHEN operands in source order while the map has its
// parsed keys. Other specs use lexical object API-name order.
// Treat the result as read-only.
func (spec TypeofSpec) WhenObjects() []string {
	if len(spec.whenOrder) == len(spec.When) {
		missing := slices.ContainsFunc(spec.whenOrder, func(object string) bool {
			_, present := spec.When[object]
			return !present
		})
		if !missing {
			return spec.whenOrder
		}
	}
	return slices.Sorted(maps.Keys(spec.When))
}

type Aggregate struct {
	Func  string
	Field string
	Alias string

	// textComparator supplies secondary strength for MIN and MAX over text.
	textComparator *textComparator
}

// HavingField returns the path bound against GROUP BY and the FROM aliases.
func (c Condition) HavingField() string {
	if c.boundHavingField != "" {
		return c.boundHavingField
	}
	return c.Field
}

type Condition struct {
	FieldSpan        [2]int `json:"-"`
	boundHavingField string
	// ResolvedLookupField marks a null comparison whose field was resolved by
	// saved Apex SYSTEM_MODE lookup policy on this execution's condition copy.
	ResolvedLookupField bool `json:"-"`

	Parenthesized bool
	// RewrittenAggregate marks an authored HAVING function, not an alias reference.
	RewrittenAggregate bool
	// SourceAnd distinguishes an authored AND from a lowered membership list.
	SourceAnd bool
	Not       bool
	And       []Condition
	Or        []Condition
	Field     string
	Formula   *FormulaExpression
	Op        string
	Value     storage.Value
	Value2    storage.Value
	Range     bool
	// ZeroWeekComparison records the captured = LAST_N_WEEKS:0 and != NEXT_N_WEEKS:0 predicates.
	ZeroWeekComparison bool
	// DateLiteralTimeZoneID records the execution user's timezone for a
	// date-literal range. Date values are retained in Value/Value2 for
	// Date-field comparisons; DateTime fields use this context to convert the
	// local midnight bounds to UTC.
	DateLiteralTimeZoneID string
	// laterThanToday marks a comparison with a date literal whose range starts
	// after today, or with a Datetime more than a day away.
	laterThanToday bool
	// fromSubquery marks a semi-join or anti-join whose inner rows have
	// replaced Subquery with Values.
	fromSubquery bool
	// CurrencyISO records the ISO code of a currency literal comparison
	// value such as USD5000 or EUR-100. The signed amount stays in Value;
	// a currency-field comparison converts both sides to the corporate
	// currency through the org's CurrencyType rates (captured at
	// testdata/conformance/soql_currency_literal).
	CurrencyISO string
	Values      []storage.Value
	Subquery    *Query
	semiJoinIDs *semiJoinIDMembership
	// bareIDSpellings maps a list amount such as 100000000000 (authored as
	// USD100000000000) to the record IDs the same tokens spell. Values keeps
	// the amounts; only an Id or reference comparison reads the IDs.
	bareIDSpellings map[string][]storage.Value
	// bareIDValues is Values with those amounts read as IDs, resolved once at
	// parse time for the original operands.
	bareIDValues    []storage.Value
	bareIDSource    *storage.Value
	bareIDSourceLen int
}
type Result struct {
	Records []storage.Record `json:"records"`
	Rows    int              `json:"rows"`
	// AggregateInputRows separates the governor row cost from the number of
	// result groups. Nil retains result-row accounting for COUNT and records.
	AggregateInputRows *int `json:"-"`
}
type ExecutionCache struct {
	mu                         sync.RWMutex
	childIndex                 *sharedChildIndex
	childRelationships         map[string]childRelationshipResolution
	childFieldQualifierMatches map[string]bool
	virtualSchema              *sharedVirtualSchema
	virtualSchemaBuildMu       sync.Mutex
}

// One immutable entry bounds retention in the generation-wide execution cache.
type sharedChildIndex struct {
	key   string
	token storage.RecordsToken
	count int
	index map[storage.ID][]string
}
type childRelationshipResolution struct {
	childObjectName string
	relation        storage.Relationship
	ok              bool
	loaded          bool
	attachmentToken attachmentRelationshipToken
}
type UnsupportedFeatureError struct {
	Message string
}
type childRelationshipQueryCache struct {
	predicates        predicateScratch
	indexes           map[string]map[storage.ID][]string
	prepared          map[string]preparedChildRelationshipQuery
	execution         *ExecutionCache
	attachmentSources *childRelationshipQueryCache
	attachmentViews   map[attachmentViewPlanKey]*attachmentViewPlan
	attachmentSchema  *attachmentRelationshipSchemaSnapshot
}
type preparedChildRelationshipQuery struct {
	childObjectName       string
	relation              storage.Relationship
	query                 Query
	projection            []projectionField
	emptyAttachmentSource bool
}

// ChildQueryDepth is the number of child levels below the root query.
func ChildQueryDepth(query Query) int {
	depth := 0
	for _, child := range query.ChildQueries {
		if d := 1 + ChildQueryDepth(child.Query); d > depth {
			depth = d
		}
	}
	return depth
}

// ReferencesStandardField reports whether a query can read a standard field
// matched by name, including fields implicitly selected by a FIELDS expansion.
// Relationship paths contribute their terminal field name.
func (query Query) ReferencesStandardField(matches func(string) bool) bool {
	return query.ReferencesFieldPath(func(path string) bool {
		return path == "*" || matches(path[strings.LastIndexByte(path, '.')+1:])
	})
}

// ReferencesFieldPath visits explicit field paths throughout a query. It passes
// "*" for FIELDS(ALL) or FIELDS(STANDARD) and preserves parent qualifiers.
func (query Query) ReferencesFieldPath(matches func(string) bool) bool {
	return query.ReferencesFieldPathWithSubqueries(matches, func(inner Query) bool {
		return inner.ReferencesFieldPath(matches)
	})
}

// ReferencesFieldPathWithSubqueries visits semi-joins in their own object scope.
func (query Query) ReferencesFieldPathWithSubqueries(matches func(string) bool, subquery func(Query) bool) bool {
	for _, field := range query.Fields {
		if queryFieldPathReference(field, matches) {
			return true
		}
	}
	for _, field := range query.GroupBy {
		if queryFieldPathReference(field, matches) {
			return true
		}
	}
	if len(query.Order) == 0 && queryFieldPathReference(query.OrderBy, matches) {
		return true
	}
	for _, order := range query.Order {
		if !order.RewrittenAggregate && queryFieldPathReference(order.Field, matches) {
			return true
		}
	}
	for _, aggregates := range [][]Aggregate{query.Aggregates, query.HavingAggregates, query.orderAggregates} {
		for _, aggregate := range aggregates {
			if queryFieldPathReference(aggregate.Field, matches) {
				return true
			}
		}
	}
	for _, child := range query.ChildQueries {
		if child.Query.ReferencesFieldPath(matches) {
			return true
		}
	}
	for _, spec := range query.Typeofs {
		for _, field := range spec.Else {
			if queryFieldPathReference(field, matches) {
				return true
			}
		}
		for _, fields := range spec.When {
			for _, field := range fields {
				if queryFieldPathReference(field, matches) {
					return true
				}
			}
		}
	}
	return conditionReferencesFieldPath(query.Where, matches, subquery) || conditionReferencesFieldPath(query.Having, matches, subquery)
}

func conditionReferencesFieldPath(condition *Condition, matches func(string) bool, subquery func(Query) bool) bool {
	if condition == nil {
		return false
	}
	if !condition.RewrittenAggregate && queryFieldPathReference(condition.Field, matches) {
		return true
	}
	if formula := condition.Formula; formula != nil &&
		(queryFieldPathReference(formula.Left, matches) || queryFieldPathReference(formula.Right, matches)) {
		return true
	}
	if condition.Subquery != nil && subquery(*condition.Subquery) {
		return true
	}
	for i := range condition.And {
		if conditionReferencesFieldPath(&condition.And[i], matches, subquery) {
			return true
		}
	}
	for i := range condition.Or {
		if conditionReferencesFieldPath(&condition.Or[i], matches, subquery) {
			return true
		}
	}
	return false
}

func queryFieldPathReference(expression string, matches func(string) bool) bool {
	if expression == "" {
		return false
	}
	if strings.ContainsRune(expression, '(') {
		if mode, ok := fieldsFunctionMode(expression); ok {
			return (mode == "ALL" || mode == "STANDARD") && matches("*")
		}
		if aggregate, ok, _ := parseAggregateField(expression); ok {
			return queryFieldPathReference(aggregate.Field, matches)
		}
		if function, ok := parseSelectFieldExpression(expression); ok {
			for _, argument := range function.Args {
				if queryFieldPathReference(selectFunctionFieldArg(argument), matches) {
					return true
				}
			}
		}
		return false
	}
	if strings.ContainsAny(expression, " \t\n\r") {
		if raw, _, ok := splitSelectFieldAlias(expression); ok {
			expression = raw
		}
	}
	return matches(expression)
}

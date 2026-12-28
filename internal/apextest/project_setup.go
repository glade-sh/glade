package apextest

import (
	"cmp"
	"crypto/sha256"
	"encoding/xml"
	"fmt"
	"hash/fnv"
	"maps"
	"path/filepath"
	"slices"
	"strings"
	"sync/atomic"

	"github.com/glade-sh/glade/internal/apexast"
	"github.com/glade-sh/glade/internal/apexcov"
	"github.com/glade-sh/glade/internal/apexversion"
	"github.com/glade-sh/glade/internal/diagnostic"
	"github.com/glade-sh/glade/internal/namespaceremap"
	"github.com/glade-sh/glade/internal/project"
	"github.com/glade-sh/glade/internal/schema"
	"github.com/glade-sh/glade/internal/storage"
	"github.com/glade-sh/glade/internal/typesys"
	"github.com/glade-sh/glade/internal/vm"
)

func compileProjectClasses(index typesys.Index, methods map[string]vm.Method, caches ...*sourceCache) []vm.Class {
	return compileProjectClassesWhere(index, methods, nil, caches...)
}

func compileProjectClassesWhere(index typesys.Index, methods map[string]vm.Method, include func(typesys.TypeSymbol) bool, caches ...*sourceCache) []vm.Class {
	var out []vm.Class
	sources := sourceCacheFor(caches)
	sources.configureNamespaceRemaps(index.Types, index.Triggers)
	index.Types = withTriggerTypes(index, sources, include)
	knownTypes := knownTypeNames(index.Types)
	sourceMembers := sourceBackedRuntimeMemberSignatures(index.Types)
	methodsByClass := projectMethodsByClass(methods)
	savedClassLines := make(map[string]map[string]int)
	innerNames := innerTypeNamesOf(index.Types)
	parsedClassLines := parseSavedClassLines(index.Types, include, sources)
	initializerUnits := make(map[string]string)
	separateInitializers := make(map[string]bool)
	for _, typ := range index.Types {
		sources.build.check()
		if typ.Kind != apexast.DeclarationClass || !typ.HasSourceSnapshot() {
			continue
		}
		key := strings.ToLower(typ.Namespace + "\x00" + typ.Name)
		unit := sources.runtimeSourceUnit(typ.File)
		if unit == "" {
			continue
		}
		if previous, exists := initializerUnits[key]; exists && previous != unit {
			separateInitializers[key] = true
		}
		initializerUnits[key] = unit
	}
	for _, typ := range index.Types {
		sources.build.check()
		if include != nil && !include(typ) {
			continue
		}
		if typ.Kind != apexast.DeclarationClass && typ.Kind != apexast.DeclarationInterface && typ.Kind != apexast.DeclarationEnum {
			continue
		}
		if !typ.HasSourceSnapshot() {
			if !typ.Artifact {
				out = append(out, passiveRuntimeClassFromTypeSymbol(typ, typeSymbolRuntimeName(typ)))
				continue
			}
			class := vm.Class{
				Name:         typ.Name,
				Namespace:    typ.Namespace,
				APIVersion:   typ.EffectiveAPIVersion,
				Access:       accessModifier(typ.Modifiers),
				Modifiers:    append([]string(nil), typ.Modifiers...),
				IsAbstract:   hasModifier(typ.Modifiers, "abstract"),
				IsInterface:  typ.Kind == apexast.DeclarationInterface,
				Nested:       typ.NestingDepth > 0,
				Dependency:   true,
				Fields:       make(map[string]vm.Field),
				StaticFields: make(map[string]vm.Field),
				Methods:      make(map[string]vm.Method),
			}
			for _, method := range methodsByClass[projectMethodOwnerKey(typ.Name, typ.File)] {
				class.Methods[methodShortName(method.Name)+methodParamKey(method.Params)] = method
			}
			for _, member := range typ.Members {
				sources.build.check()
				if member.Kind == apexast.DeclarationConstructor && !sourceBackedRuntimeMemberProvided(sourceMembers, typ, member) {
					class.Constructors = append(class.Constructors, artifactUnsupportedConstructor(typ, member))
				}
				if typ.Kind == apexast.DeclarationEnum && member.Kind == apexast.DeclarationField {
					class.EnumValues = append(class.EnumValues, member.Name)
				}
			}
			out = append(out, class)
			continue
		}
		source, err := sources.read(typ.File)
		if err != nil {
			continue
		}
		apiVersion := runtimeTypeAPIVersion(typ, sources)
		savedAPIVersion := sources.apexFileVersions(typ.File).saved
		class := vm.Class{
			SourceUnit:      sources.runtimeSourceUnit(typ.File),
			Name:            typ.Name,
			Namespace:       typ.Namespace,
			APIVersion:      apiVersion,
			SavedAPIVersion: savedAPIVersion,
			Access:          accessModifier(typ.Modifiers),
			Modifiers:       append([]string(nil), typ.Modifiers...),
			IsAbstract:      hasModifier(typ.Modifiers, "abstract"),
			IsInterface:     typ.Kind == apexast.DeclarationInterface,
			IsTest:          typ.IsTest,
			Nested:          typ.NestingDepth > 0,
			Dependency:      typ.Dependency,
			Fields:          make(map[string]vm.Field),
			StaticFields:    make(map[string]vm.Field),
			Methods:         make(map[string]vm.Method),
		}
		if typ.Kind == apexast.DeclarationClass {
			class.SetSavedHeapLineBytes(savedClassHeapLineBytes(typ, source, savedClassLines, parsedClassLines) + innerNames.size(typ))
		}
		superClass := typ.SuperClass
		interfaces := append([]string(nil), typ.Interfaces...)
		typeSource, _ := typeDeclarationSource(source, typ.Range)
		if superClass == "" {
			superClass = parseExtends(typeSource)
		}
		if len(interfaces) == 0 {
			interfaces = parseImplements(typeSource)
		}
		class.SuperClass = qualifyNestedTypeName(typ.Name, superClass, knownTypes)
		class.Interfaces = qualifyNestedTypeNames(typ.Name, interfaces, knownTypes)
		if typ.Kind == apexast.DeclarationEnum {
			class.EnumValues = parseEnumValues(typeSource)
		}
		for _, method := range methodsByClass[projectMethodOwnerKey(typ.Name, typ.File)] {
			class.Methods[methodShortName(method.Name)+methodParamKey(method.Params)] = method
		}
		sourceBoundLiterals := separateInitializers[strings.ToLower(typ.Namespace+"\x00"+typ.Name)]
		for _, member := range typ.Members {
			sources.build.check()
			switch member.Kind {
			case apexast.DeclarationField, apexast.DeclarationProperty:
				field := vm.Field{
					Name:       member.Name,
					Type:       qualifyNestedTypeNameInType(typ.Name, member.Type, knownTypes),
					Static:     hasModifier(member.Modifiers, "static"),
					Access:     accessModifier(member.Modifiers),
					Modifiers:  append([]string(nil), member.Modifiers...),
					Property:   member.Kind == apexast.DeclarationProperty,
					File:       typ.File,
					Dependency: typ.Dependency,
				}
				if member.Kind == apexast.DeclarationProperty {
					attachPropertyAccessors(&field, typ.Name, typ.File, member, source, apiVersion, savedAPIVersion)
				}
				// Merged classes retain only one field definition. Keep literal
				// assignments in source-bound bodies when distinct source units
				// declare the same class, preserving each unit's values and order.
				var value vm.Value
				var folded bool
				if field.Static || !sourceBoundLiterals {
					value, folded = compileFieldInitializer(member.Type, member.Name, member.Range, source)
				}
				if folded {
					field.Value = value
					field.InitialValue = value
					if !field.Static || len(class.StaticInitializers) != 0 && !staticConstant(field) {
						// Preserve folded field metadata and the executable-body
						// layout. The VM assigns instance literals at their source
						// position, after child initialization. A static literal
						// needs its position only behind code that can read it.
						field.InitializerLine = member.Range.Start.Line
						field.InitializerColumn = member.Range.Start.Column
					}
				} else if initializer, ok := compileFieldInitializerMethod(typ.Name, field.Name, field.Static, typ.File, member.Range, source, apiVersion); ok {
					initializer.SavedAPIVersion = savedAPIVersion
					if field.Static {
						class.StaticInitializers = append(class.StaticInitializers, initializer)
						if constant, ok := staticConstantValue(field, member.Range, source); ok {
							field.Value, field.InitialValue = constant, constant
						}
					} else {
						class.InstanceInitializers = append(class.InstanceInitializers, initializer)
					}
				}
				if field.InitialValue.Kind == vm.ValueString {
					field.MarkFoldedLiteral()
				}
				if field.Static {
					class.StaticFields[field.Name] = field
					class.StaticFieldOrder = append(class.StaticFieldOrder, field.Name)
				} else {
					class.Fields[field.Name] = field
					class.FieldOrder = append(class.FieldOrder, field.Name)
				}
			case apexast.DeclarationConstructor:
				ctor, err := compileProjectConstructor(typ.Name, typ.File, member.Range, member.BodyRange, source, apiVersion)
				if err == nil {
					ctor.SavedAPIVersion = savedAPIVersion
					ctor.Access = accessModifier(member.Modifiers)
					ctor.Modifiers = append([]string(nil), member.Modifiers...)
					class.Constructors = append(class.Constructors, ctor)
				}
			case apexast.DeclarationInitializer:
				init, err := compileProjectInitializer(typ.Name, typ.File, member.Range, member.BodyRange, source, hasModifier(member.Modifiers, "static"), apiVersion)
				if err == nil {
					init.SavedAPIVersion = savedAPIVersion
					if init.IsStatic {
						class.StaticInitializers = append(class.StaticInitializers, init)
					} else {
						class.InstanceInitializers = append(class.InstanceInitializers, init)
					}
				}
			}
		}
		out = append(out, class)
	}
	if include == nil {
		out = append(out, sources.build.passiveStandardRuntimeClasses(index.Types, out)...)
	}
	return out
}

// innerTypeNames is the heap a loaded class holds for the types it declares:
// their names, joined by commas.
type innerTypeNames map[string]int

func innerTypeNameKey(owner, file string) string { return strings.ToLower(owner) + "\x00" + file }

func innerTypeNamesOf(types []typesys.TypeSymbol) innerTypeNames {
	names := make(innerTypeNames)
	for i := range types {
		if typ := &types[i]; typ.OwnerName != "" && typ.SourceBacked {
			names[innerTypeNameKey(typ.OwnerName, typ.File)] += len(typ.LocalName) + 1
		}
	}
	return names
}

func (names innerTypeNames) size(typ typesys.TypeSymbol) int {
	return max(names[innerTypeNameKey(typ.Name, typ.File)]-1, 0)
}

// For ordinary single-line signatures the type index already gives the exact
// name line. Parse the file once for test bodies or multiline declarations.
func savedClassHeapLineBytes(typ typesys.TypeSymbol, source string, byFile, parsed map[string]map[string]int) int {
	if lines, ok := byFile[typ.File]; ok {
		return lines[strings.ToLower(typ.Name)]
	}
	declarations, indexed := indexedClassLines(typ)
	if !indexed {
		lines, ok := parsed[typ.File]
		if !ok {
			lines = apexcov.SavedClassLineBytes(typ.File, source)
		}
		byFile[typ.File] = lines
		return lines[strings.ToLower(typ.Name)]
	}
	return apexcov.SavedLineListBytes(declarations)
}

// indexedClassLines returns the declaration lines the type index gives for a
// class. It reports false when the source has to be parsed for them.
func indexedClassLines(typ typesys.TypeSymbol) (map[int]struct{}, bool) {
	declarations := make(map[int]struct{})
	for _, member := range typ.Members {
		if !member.HasBody || (member.Kind != apexast.DeclarationMethod && member.Kind != apexast.DeclarationConstructor) {
			continue
		}
		if member.IsTest || member.BodyRange == nil || member.Range.Start.Line != member.BodyRange.Start.Line {
			return nil, false
		}
		declarations[member.Range.Start.Line] = struct{}{}
	}
	return declarations, true
}

// savedClassLineParses counts the files parsed for their line sizes. Tests use
// it to prove that a start takes unchanged files from the last one.
var savedClassLineParses atomic.Int64

// parseSavedClassLines parses the files savedClassHeapLineBytes needs, on all
// build workers. Nearly every test class is among them, and one after the
// other they held up the start of a run for seconds in a large project. A run
// that may use caches parses only what no earlier run has.
func parseSavedClassLines(types []typesys.TypeSymbol, include func(typesys.TypeSymbol) bool, sources *sourceCache) map[string]map[string]int {
	var files []string
	seen := make(map[string]bool)
	for _, typ := range types {
		if typ.Kind != apexast.DeclarationClass || seen[typ.File] || !typ.HasSourceSnapshot() || include != nil && !include(typ) {
			continue
		}
		if _, indexed := indexedClassLines(typ); !indexed {
			seen[typ.File] = true
			files = append(files, typ.File)
		}
	}
	lines := make([]map[string]int, len(files))
	digests := make([][sha256.Size]byte, len(files))
	var kept savedClassLinesByDigest
	if sources.savedClassLinesRoot != "" && len(files) != 0 {
		kept = loadSavedClassLines(sources.savedClassLinesRoot)
	}
	var parses atomic.Int64
	runRuntimeBuildJobs(len(files), sources.build, "saved_class_lines", func(i int) {
		source, err := sources.read(files[i])
		if err != nil {
			return
		}
		digests[i] = sha256.Sum256([]byte(source)) // precheck:allow cache key of a parse result; no behavior depends on it
		if known, ok := kept[digests[i]]; ok {
			lines[i] = known
			return
		}
		parses.Add(1)
		lines[i] = apexcov.SavedClassLineBytes(files[i], source)
	})
	savedClassLineParses.Add(parses.Load())
	if sources.savedClassLinesRoot != "" && include == nil && parses.Load() != 0 {
		current := make(savedClassLinesByDigest, len(files))
		for i := range files {
			if lines[i] != nil {
				current[digests[i]] = lines[i]
			}
		}
		storeSavedClassLines(sources.savedClassLinesRoot, current)
	}
	parsed := make(map[string]map[string]int, len(files))
	for i, file := range files {
		if lines[i] != nil {
			parsed[file] = lines[i]
		}
	}
	return parsed
}

func compileProjectMethods(index typesys.Index, caches ...*sourceCache) map[string]vm.Method {
	return compileProjectMethodsWhere(index, nil, caches...)
}

func compileProjectMethodsWhere(index typesys.Index, include func(typesys.TypeSymbol) bool, caches ...*sourceCache) map[string]vm.Method {
	integrationFeature := integrationTestsEnabled(index)
	type methodCompileJob struct {
		ClassName  string
		TypeAccess string
		Kind       apexast.DeclarationKind
		Member     typesys.MemberSymbol
		File       string
		Source     string
		APIVersion string
		Dependency bool
	}
	type methodCompileResult struct {
		Key    string
		Method vm.Method
	}
	sources := sourceCacheFor(caches)
	sources.configureNamespaceRemaps(index.Types, index.Triggers)
	index.Types = withTriggerTypes(index, sources, include)
	sourceMembers := sourceBackedRuntimeMemberSignatures(index.Types)
	var jobs []methodCompileJob
	var syntheticResults []methodCompileResult
	for _, typ := range index.Types {
		sources.build.check()
		if include != nil && !include(typ) {
			continue
		}
		if typ.Kind != apexast.DeclarationClass && typ.Kind != apexast.DeclarationInterface {
			continue
		}
		if !typ.HasSourceSnapshot() {
			if !typ.Artifact {
				continue
			}
			for _, member := range typ.Members {
				sources.build.check()
				if member.Kind != apexast.DeclarationMethod || sourceBackedRuntimeMemberProvided(sourceMembers, typ, member) {
					continue
				}
				method := vm.Method{
					Name:        typ.Name + "." + member.Name,
					ReturnType:  member.Type,
					Params:      artifactMethodParams(member.Parameters),
					ClassName:   typ.Name,
					IsStatic:    hasModifier(member.Modifiers, "static"),
					Access:      accessModifier(member.Modifiers),
					Modifiers:   append([]string(nil), member.Modifiers...),
					Dependency:  true,
					Unsupported: capturedPackageNoLocalBody,
				}
				if typ.Kind == apexast.DeclarationInterface {
					method.Access = accessModifier(typ.Modifiers)
				}
				syntheticResults = append(syntheticResults, methodCompileResult{Key: projectMethodMapKey(method), Method: method})
			}
			continue
		}
		source := ""
		sourceLoaded := false
		for _, member := range typ.Members {
			sources.build.check()
			// Setup methods are also callable helpers, including from a selected
			// test class whose helper owner is not selected. Automatic setup
			// execution remains scoped by compileTestSetupMethodsForClasses.
			if member.Kind != apexast.DeclarationMethod || (member.IsTest && strings.EqualFold(member.Type, "void") && !isTestSetup(member.Modifiers, isIntegrationTestClass(integrationFeature, typ))) {
				continue
			}
			if !sourceLoaded {
				loaded, err := sources.read(typ.File)
				if err != nil {
					continue
				}
				source = loaded
				sourceLoaded = true
			}
			jobs = append(jobs, methodCompileJob{
				ClassName:  typ.Name,
				TypeAccess: accessModifier(typ.Modifiers),
				Kind:       typ.Kind,
				Member:     member,
				File:       typ.File,
				Source:     source,
				APIVersion: runtimeTypeAPIVersion(typ, sources),
				Dependency: typ.Dependency,
			})
		}
	}
	results := make([]methodCompileResult, len(jobs))
	compile := func(i int) {
		job := jobs[i]
		member := job.Member
		if job.Kind == apexast.DeclarationInterface {
			method, err := compileProjectMethodSignature(job.ClassName, member.Name, member.Type, append(member.Modifiers, "abstract"), job.File, member.Range, job.Source)
			if err == nil {
				// Apex interface signatures inherit the interface's public/global
				// access; source signatures do not declare their own modifier.
				method.Access = job.TypeAccess
				method.Dependency = job.Dependency
				method.APIVersion = job.APIVersion
				results[i] = methodCompileResult{Key: projectMethodMapKey(method), Method: method}
			}
			return
		}
		method, err := compileProjectMethod(job.ClassName, member.Name, member.Type, member.Modifiers, job.File, member.Range, member.BodyRange, job.Source, job.APIVersion)
		if err != nil {
			if unsupported, ok := unsupportedProjectMethod(job.ClassName, member.Name, member.Type, member.Modifiers, job.File, member.Range, job.Source, err); ok {
				unsupported.Dependency = job.Dependency
				unsupported.APIVersion = job.APIVersion
				results[i] = methodCompileResult{Key: projectMethodMapKey(unsupported), Method: unsupported}
			}
			return
		}
		method.Dependency = job.Dependency
		method.APIVersion = job.APIVersion
		results[i] = methodCompileResult{Key: projectMethodMapKey(method), Method: method}
	}
	runRuntimeBuildJobs(len(jobs), sources.build, "compile_method", compile)

	out := make(map[string]vm.Method, len(results)+len(syntheticResults))
	for _, result := range syntheticResults {
		if result.Key != "" {
			out[result.Key] = result.Method
		}
	}
	for _, result := range results {
		if result.Key != "" {
			out[result.Key] = result.Method
		}
	}
	for key, method := range out {
		sources.build.check()
		sources.bindMethodSource(&method)
		out[key] = method
	}
	return out
}

func runtimeTypeAPIVersion(typ typesys.TypeSymbol, sources *sourceCache) string {
	if sources.hasArtifactCapturedSource(typ.File) {
		return typ.EffectiveAPIVersion
	}
	version := sources.apexAPIVersion(typ.File)
	// Transient anonymous declarations have no
	// metadata sidecar. Preserve the source API captured by their index.
	if version == "" && hasModifier(typ.Modifiers, vm.AnonymousClassModifier) {
		return typ.EffectiveAPIVersion
	}
	return version
}

const capturedPackageNoLocalBody = "captured package member has no local body; add a project.packageShims entry or run this behavior in Salesforce"

func artifactMethodParams(params []apexast.Parameter) []vm.Param {
	out := make([]vm.Param, 0, len(params))
	for _, param := range params {
		out = append(out, vm.Param{Name: param.Name, Type: param.Type, Final: hasModifier(param.Modifiers, "final")})
	}
	return out
}

func artifactUnsupportedConstructor(typ typesys.TypeSymbol, member typesys.MemberSymbol) vm.Method {
	return vm.Method{
		Name:          typ.Name + ".<init>",
		ReturnType:    "void",
		Params:        artifactMethodParams(member.Parameters),
		ClassName:     typ.Name,
		IsConstructor: true,
		Access:        accessModifier(member.Modifiers),
		Modifiers:     append([]string(nil), member.Modifiers...),
		APIVersion:    typ.EffectiveAPIVersion,
		Dependency:    true,
		Unsupported:   capturedPackageNoLocalBody,
	}
}

func sourceBackedRuntimeMemberSignatures(types []typesys.TypeSymbol) map[string]map[string]bool {
	out := make(map[string]map[string]bool)
	for _, typ := range types {
		if !typ.HasSourceSnapshot() {
			continue
		}
		typeKey := typeNamespaceNameKey(typ.Namespace, typ.Name)
		for _, member := range typ.Members {
			if !member.HasBody || (member.Kind != apexast.DeclarationMethod && member.Kind != apexast.DeclarationConstructor) {
				continue
			}
			if out[typeKey] == nil {
				out[typeKey] = make(map[string]bool)
			}
			out[typeKey][runtimeMemberSignatureKey(member)] = true
		}
	}
	return out
}

func sourceBackedRuntimeMemberProvided(sourceMembers map[string]map[string]bool, typ typesys.TypeSymbol, member typesys.MemberSymbol) bool {
	return sourceMembers[typeNamespaceNameKey(typ.Namespace, typ.Name)][runtimeMemberSignatureKey(member)]
}

func runtimeMemberSignatureKey(member typesys.MemberSymbol) string {
	var b strings.Builder
	b.WriteString(fmt.Sprint(member.Kind))
	b.WriteByte('\x00')
	b.WriteString(normalizedRuntimeMemberType(member.Name))
	b.WriteByte('\x00')
	b.WriteString(normalizedRuntimeMemberType(member.Type))
	b.WriteByte('\x00')
	b.WriteString(fmt.Sprint(hasModifier(member.Modifiers, "static")))
	for _, param := range member.Parameters {
		b.WriteByte('\x00')
		b.WriteString(normalizedRuntimeMemberType(param.Type))
	}
	return b.String()
}

func normalizedRuntimeMemberType(value string) string {
	return strings.ToLower(strings.Join(strings.Fields(value), ""))
}

func typeNamespaceNameKey(namespace, name string) string {
	return strings.ToLower(strings.TrimSpace(namespace)) + "." + strings.ToLower(strings.TrimSpace(name))
}

type apexFileVersions struct {
	saved     string
	execution string
}

// versionsFromSidecar keeps the declaration for saved-version rules and takes
// the execution version from the type index's floor. A source that declares no
// version runs at indexed, the version the checker gave it.
func versionsFromSidecar(saved, indexed string) apexFileVersions {
	return apexFileVersions{saved: saved, execution: cmp.Or(apexversion.Execution(saved), indexed)}
}

// indexedAPIVersions holds the version the type index gave each source file.
func indexedAPIVersions(index typesys.Index) map[string]string {
	versions := make(map[string]string, len(index.Types)+len(index.Triggers))
	for _, typ := range index.Types {
		if typ.HasSourceSnapshot() {
			versions[typ.File] = typ.EffectiveAPIVersion
		}
	}
	for _, trigger := range index.Triggers {
		if trigger.HasSourceSnapshot() {
			versions[trigger.File] = trigger.EffectiveAPIVersion
		}
	}
	return versions
}

func apiVersionForApexFile(file string) string {
	if strings.TrimSpace(file) == "" {
		return ""
	}
	return project.EffectiveSourceAPIVersion(file, "")
}

func compileProjectMethodSignature(className, methodName, returnType string, modifiers []string, file string, r diagnostic.Range, source string) (vm.Method, error) {
	methodSource, err := extractMethodSource(source, r)
	if err != nil {
		return vm.Method{}, err
	}
	params, err := parseParams(methodSource)
	if err != nil {
		return vm.Method{}, err
	}
	return vm.Method{
		Name:       className + "." + methodName,
		ReturnType: returnType,
		Params:     params,
		ClassName:  className,
		IsStatic:   hasModifier(modifiers, "static"),
		Access:     accessModifier(modifiers),
		Modifiers:  modifiers,
		File:       file,
		Line:       r.Start.Line,
		Column:     r.Start.Column,
	}, nil
}
func compileProjectTriggers(index typesys.Index, caches ...*sourceCache) ([]vm.Trigger, []error) {
	var out []vm.Trigger
	var errs []error
	sources := sourceCacheFor(caches)
	sources.configureNamespaceRemaps(index.Types, index.Triggers)
	for _, trigger := range index.Triggers {
		sources.build.check()
		if !trigger.HasSourceSnapshot() || index.TriggerStatus(trigger) == "Inactive" {
			continue
		}
		source, err := sources.read(trigger.File)
		if err != nil {
			errs = append(errs, err)
			continue
		}
		parts := apexast.TriggerParts{Statements: source}
		var members []typesys.TypeSymbol
		if parsed := trigger.TriggerSource(); parsed == nil || parsed.HasMembers() {
			entry := sources.declarations(trigger, source)
			parts, members = entry.parts, entry.types
		}
		executable, declarations, err := triggerExecutableSource(parts.Statements, trigger)
		if err != nil {
			errs = append(errs, err)
			continue
		}
		body, err := extractMethodBody(executable, trigger.BodyRange)
		if err != nil {
			errs = append(errs, err)
			continue
		}
		program, err := vm.CompileAnonymousWithOptions(body, vm.CompileOptions{APIVersion: trigger.EffectiveAPIVersion, Trigger: true, PrefixStatementCandidates: true, TrimmedLines: trimmedBodyLines(source)})
		if err != nil {
			errs = append(errs, fmt.Errorf("Glade cannot run trigger %s (%s): %w", trigger.Name, filepath.Base(trigger.File), err))
			continue
		}
		savedAPIVersion := sources.apexFileVersions(trigger.File).saved
		localMethods := compileTriggerLocalMethods(source, trigger, declarations)
		if len(parts.Members) > 0 {
			if localMethods == nil {
				localMethods = make(map[string]vm.Method)
			}
			outer := members[0]
			for _, member := range outer.Members {
				if member.Kind != apexast.DeclarationProperty {
					continue
				}
				for _, accessor := range member.Accessors {
					if !accessor.HasBody {
						continue
					}
					method, err := compilePropertyAccessor(trigger.Name, trigger.File, member, accessor, source, trigger.EffectiveAPIVersion)
					if err != nil {
						errs = append(errs, fmt.Errorf("Glade cannot run trigger %s property %s: %w", trigger.Name, member.Name, err))
						continue
					}
					method.SavedAPIVersion, method.Namespace, method.Dependency = savedAPIVersion, trigger.Namespace, trigger.Dependency
					method.SourceContextBound, method.SharingMode = true, "without sharing"
					localMethods[vm.TriggerAccessorKey(member.Name, accessor.Kind)] = method
				}
			}
		}
		for _, event := range trigger.Events {
			timing, op := triggerEventParts(event)
			if timing == "" || op == "" {
				continue
			}
			out = append(out, vm.Trigger{
				Name:            trigger.Name,
				Namespace:       trigger.Namespace,
				Object:          trigger.ObjectName,
				Timing:          timing,
				Operation:       op,
				APIVersion:      trigger.EffectiveAPIVersion,
				SavedAPIVersion: savedAPIVersion,
				Program:         program,
				LocalMethods:    localMethods,
				File:            trigger.File,
				Line:            trigger.Range.Start.Line,
				Column:          trigger.Range.Start.Column,
			})
		}
	}
	return out, errs
}
func applyProjectReferencedStandardFields(org *storage.OrgState, index typesys.Index, caches ...*sourceCache) {
	if org == nil {
		return
	}
	childRelationshipLookup := projectReferencedChildRelationshipLookup(*org)
	cache := sourceCacheFor(caches)
	cache.configureNamespaceRemaps(index.Types, index.Triggers)
	cacheKey := projectReferencedStandardFieldCacheKey(index, cache)
	if cacheKey != "" {
		if cached, ok := projectReferencedStandardFieldCache.Load(cacheKey); ok {
			fieldSet := cached.(projectReferencedStandardFieldSet)
			for objectName := range fieldSet.CustomObjects {
				ensurePermissionReferencedObject(org, objectName)
			}
			applyReferencedStandardFieldSet(org, fieldSet.Fields, childRelationshipLookup)
			return
		}
	}
	scan := parallelScanProjectReferencedStandardFields(org, index, cache, childRelationshipLookup)
	for objectName := range scan.CustomObjects {
		ensurePermissionReferencedObject(org, objectName)
	}
	for objectName := range scan.ListCustomSettings {
		recordProjectReferencedListCustomSetting(org, objectName)
	}
	inferred := scan.Inferred
	childRelationshipRefs := scan.ChildRelationshipRefs
	applyProjectReferencedSourceChildRelationships(org, inferred, childRelationshipRefs, childRelationshipLookup)
	// Source references can supply compatibility tokens, but do not enable
	// org features. Feature selection comes from the project configuration.
	if cacheKey != "" {
		projectReferencedStandardFieldCache.Store(cacheKey, projectReferencedStandardFieldSet{Fields: inferred, CustomObjects: scan.CustomObjects})
	}
	applyReferencedStandardFieldSet(org, inferred, childRelationshipLookup)
}

func projectReferencedStandardFieldCacheKey(index typesys.Index, cache *sourceCache) string {
	if index.Project.Root == "" {
		return ""
	}
	h := fnv.New64a()
	write := func(text string) {
		_, _ = h.Write([]byte(text))
		_, _ = h.Write([]byte{0})
	}
	write(index.Project.Root)
	write(index.Project.Namespace)
	for _, ns := range index.SourceNamespaces {
		write("source-namespace:" + ns)
	}
	if index.Project.DeclaredPackages != "" {
		write("declared-packages:" + index.Project.DeclaredPackages)
	}
	write(fmt.Sprint(len(index.Types)))
	seenFiles := make(map[string]bool)
	for _, typ := range index.Types {
		cache.build.check()
		if !typ.HasSourceSnapshot() || typ.File == "" || typ.Dependency || seenFiles[typ.File] {
			continue
		}
		seenFiles[typ.File] = true
		write(typ.File)
		source, err := cache.read(typ.File)
		if err != nil {
			write("read-error:" + err.Error())
			continue
		}
		write(source)
	}
	return fmt.Sprintf("%s|%016x", index.Project.Root, h.Sum64())
}

// personAccountRecordTypeLabels returns the labels declared under the
// PersonAccount metadata object, before it is folded into Account.
func personAccountRecordTypeLabels(org storage.OrgState) map[string]bool {
	object, ok := org.Objects["PersonAccount"]
	if !ok {
		return nil
	}
	labels := make(map[string]bool)
	for _, recordType := range object.Definition.RecordTypes {
		if label := strings.ToLower(strings.TrimSpace(recordType.Name)); label != "" {
			labels[label] = true
		}
	}
	return labels
}

func applyProjectReferencedRecordTypes(org *storage.OrgState, p project.Project, personLabels map[string]bool, caches ...*sourceCache) {
	// A plain org has the record types this project declares and no others.
	//
	// NATIVE plain_developer_record_types internal/apextest/testdata/conformance/plain_developer_record_types/org.tsv istest 50.0-68.0
	if org == nil || project.PlainDeveloperOrgHasNoNamespace(p) {
		return
	}
	for _, ref := range projectReferencedRecordTypes(p, caches...) {
		canonicalObject, ok := storage.ResolveObjectName(*org, ref.ObjectName)
		if !ok {
			continue
		}
		state := org.Objects[canonicalObject]
		state.Definition = state.Definition.Clone()
		if updateRecordTypeFromProjectReference(state.Definition.RecordTypes, ref.DeveloperName, ref.Name, ref.NameDerived) {
			org.Objects[canonicalObject] = state
			continue
		}
		if profileRecordTypeExists(state.Definition.RecordTypes, ref.DeveloperName) || profileRecordTypeExists(state.Definition.RecordTypes, ref.Name) {
			continue
		}
		// A source reference to a PersonAccount record type label names a
		// person type; the family comes from that metadata, not the name.
		person := canonicalObject == "Account" && personLabels[strings.ToLower(strings.TrimSpace(ref.Name))]
		state.Definition.RecordTypes = append(state.Definition.RecordTypes, storage.RecordTypeInfo{
			DeveloperName: ref.DeveloperName,
			Name:          ref.Name,
			Active:        true,
			Available:     true,
			PersonAccount: person,
		})
		org.Objects[canonicalObject] = state
	}
}

func applyManagedDependencyReferencedRecordTypes(org *storage.OrgState, p project.Project, personLabels map[string]bool, caches ...*sourceCache) {
	if org == nil {
		return
	}
	for _, dep := range p.ManagedPackageDependencies {
		if dep.Project == nil || dep.Status != "loaded" {
			continue
		}
		applyProjectReferencedRecordTypes(org, *dep.Project, personLabels, caches...)
	}
}

func updateRecordTypeFromProjectReference(recordTypes []storage.RecordTypeInfo, developerName, name string, nameDerived bool) bool {
	for i := range recordTypes {
		recordType := &recordTypes[i]
		if !strings.EqualFold(recordType.DeveloperName, developerName) {
			continue
		}
		changed := false
		if nameDerived && strings.TrimSpace(recordType.Name) != "" {
			name = ""
		}
		if strings.TrimSpace(name) != "" && (strings.TrimSpace(recordType.Name) == "" || !strings.EqualFold(name, developerName)) && !strings.EqualFold(recordType.Name, name) {
			recordType.Name = name
			changed = true
		}
		if !recordType.Active {
			recordType.Active = true
			changed = true
		}
		if !recordType.Available {
			recordType.Available = true
			changed = true
		}
		return changed
	}
	return false
}
func applyProjectDataRelationshipReferences(org *storage.OrgState, p project.Project) {
	if org == nil {
		return
	}
	for _, ref := range projectDataFieldReferences(p) {
		ensureProjectDataReferencedObjectField(org, ref.ObjectName, ref.FieldName)
	}
	for _, ref := range projectDataRelationshipReferences(p) {
		fieldName := dataRelationshipLookupFieldName(ref.ParentRelationship)
		if fieldName == "" {
			continue
		}
		ensurePermissionReferencedObjectField(org, ref.ChildObject, fieldName)
	}
}

// ApplyProjectProfileMetadata installs the profile records and record type
// defaults used by project-backed CLI, server and debugger orgs, after
// checking PersonAccount references in both profiles and permission sets.
func ApplyProjectProfileMetadata(org *storage.OrgState, p project.Project, objects []schema.Object) error {
	cache := make(map[string]permissionSetMetadataCacheEntry)
	if org != nil {
		if err := validateProjectRecordTypeParents(p, org.Features); err != nil {
			return err
		}
		if err := validateProjectPersonRecordTypes(org, p, objects, org.HasFeature("PersonAccounts"), p.ReadFile, cache); err != nil {
			return err
		}
	}
	return applyProjectProfileMetadata(org, p, cache, p.ReadFile)
}

// Check the declared identities before profiles, permission sets or Apex source
// references can synthesize record types in the runtime schema.
func validateProjectPersonRecordTypes(org *storage.OrgState, p project.Project, objects []schema.Object, personAccountsEnabled bool, readFile func(string) ([]byte, error), cache map[string]permissionSetMetadataCacheEntry) error {
	if len(p.ProfileFiles) == 0 && len(p.PermissionSetFiles) == 0 {
		return nil
	}
	identities := make(map[string]bool)
	addIdentity := func(developer, namespace string) {
		developer = strings.ToLower(strings.TrimSpace(developer))
		if namespace == "" || strings.Contains(developer, "__") {
			identities[developer] = true
			return
		}
		identities[strings.ToLower(namespace)+"__"+developer] = true
		if strings.EqualFold(namespace, p.Namespace) {
			identities[developer] = true
		}
	}
	if personAccountsEnabled {
		identities["personaccount"] = true
	}
	// The declarations retain the namespaces that describe merges can collapse.
	for _, object := range objects {
		if !strings.EqualFold(object.Name, "PersonAccount") {
			continue
		}
		for _, rt := range object.RecordTypes {
			namespace := ""
			if rt.Namespace != nil {
				namespace = *rt.Namespace
			}
			addIdentity(rt.DeveloperName, namespace)
		}
	}
	for _, rt := range org.Objects["Account"].Definition.RecordTypes {
		if rt.PersonAccount {
			addIdentity(rt.DeveloperName, rt.Namespace)
		}
	}
	for _, file := range slices.Concat(p.ProfileFiles, p.PermissionSetFiles) {
		metadata, ok := readPermissionSetMetadata(readFile, file, cache)
		if !ok {
			continue
		}
		for _, visibility := range metadata.RecordTypeVisibilities {
			reference := strings.TrimSpace(visibility.RecordType)
			object, developer, ok := strings.Cut(reference, ".")
			if !ok || !visibility.Visible || !strings.EqualFold(object, "PersonAccount") {
				continue
			}
			name := namespaceremap.ApplyMetadataName(p.NamespaceRemaps, strings.TrimSpace(developer))
			if !identities[strings.ToLower(name)] {
				return &PersonRecordTypeReferenceError{reference: reference}
			}
		}
	}
	return nil
}

// PersonRecordTypeReferenceError reports a rejected PersonAccount metadata reference.
type PersonRecordTypeReferenceError struct {
	reference string
}

func (e *PersonRecordTypeReferenceError) Error() string {
	return fmt.Sprintf("In field: recordType - no RecordType named %s found", e.reference)
}

func applyProjectProfileMetadata(org *storage.OrgState, p project.Project, permissionSetMetadataCache map[string]permissionSetMetadataCacheEntry, readFile func(string) ([]byte, error)) error {
	if org == nil {
		return nil
	}
	// All consumers use the same bytes, including permission metadata that
	// otherwise has its own live file reader.
	bodies := make(map[string][]byte, len(p.ProfileFiles))
	for _, file := range p.ProfileFiles {
		data, err := readFile(file)
		if err != nil {
			return err
		}
		bodies[file] = data
		var metadata permissionSetMetadata
		ok := xml.Unmarshal(data, &metadata) == nil
		permissionSetMetadataCache[file] = permissionSetMetadataCacheEntry{metadata: metadata, ok: ok}
	}
	readProfile := func(file string) ([]byte, error) {
		data, ok := bodies[file]
		if !ok {
			return nil, fmt.Errorf("profile metadata was not captured: %s", file)
		}
		return data, nil
	}
	_, hadPersonAccountObject := org.Objects["PersonAccount"]
	foldPersonAccountObjectIntoAccount(org)
	if applyProjectProfileRecordTypes(org, p, readProfile) || hadPersonAccountObject {
		storage.EnsureDeterministicPlatformData(org)
	}
	collectProjectRecordTypeDescribeProfiles(org, p, readProfile)
	applyProjectProfileRecordTypeDefaults(org, p, readProfile)
	// Dependency profile files are not in bodies; read them from the
	// captured dependency sources.
	applyProjectProfileRecordTypeAvailability(org, p, func(file string) ([]byte, error) {
		if data, ok := bodies[file]; ok {
			return data, nil
		}
		return readFile(file)
	})
	if applyScratchObjectSettingsRecordTypes(org, p) {
		storage.EnsureDeterministicPlatformData(org)
	}
	applyProjectProfileRecords(org, p, permissionSetMetadataCache)
	markProjectPermissions(org, p)
	applyProjectAccountRecordTypeDefaults(org, p, readProfile)
	return nil
}

func applyProjectProfileRecordTypes(org *storage.OrgState, p project.Project, readers ...func(string) ([]byte, error)) bool {
	if org == nil || len(p.ProfileFiles) == 0 {
		return false
	}
	changed := false
	for _, file := range sortedProfileFilesForDefaults(p.ProfileFiles) {
		assigned := profileNameFromPath(file) == "System Administrator"
		for _, visibility := range loadProfileRecordTypeVisibilities(file, readers...) {
			canonicalObject, ok := profileRecordTypeObjectName(*org, visibility.ObjectName)
			if !ok {
				continue
			}
			state := org.Objects[canonicalObject]
			if (visibility.Qualified || !isAccountRecordTypeObject(visibility.ObjectName) || hasQualifiedRecordTypes(state.Definition.RecordTypes)) &&
				profileRecordTypeExists(state.Definition.RecordTypes, visibility.DeveloperName) {
				continue
			}
			if index := recordTypeDeveloperIndex(state.Definition.RecordTypes, visibility.DeveloperName); index >= 0 {
				if visibility.PersonAccount && !state.Definition.RecordTypes[index].PersonAccount {
					state.Definition = state.Definition.Clone()
					state.Definition.RecordTypes[index].PersonAccount = true
					org.Objects[canonicalObject] = state
					changed = true
				}
				continue
			}
			state.Definition = state.Definition.Clone()
			state.Definition.RecordTypes = append(state.Definition.RecordTypes, storage.RecordTypeInfo{
				DeveloperName: visibility.DeveloperName,
				Name:          visibility.Name,
				Active:        true,
				Available:     assigned,
				Unavailable:   !assigned,
				Default:       assigned && visibility.Default && !visibility.PersonAccount,
				PersonAccount: visibility.PersonAccount,
			})
			org.Objects[canonicalObject] = state
			changed = true
		}
	}
	return changed
}

// applyProjectProfileRecordTypeAvailability applies grants to the System
// Administrator running the project. An object listed in Admin profile
// metadata has explicit visibility for all its record types (Beta and Gamma
// in record_type_visibility/profile). Assigned permission sets add grants.
// When the profile does not list an object, its baseline visibility remains.
func applyProjectProfileRecordTypeAvailability(org *storage.OrgState, p project.Project, readers ...func(string) ([]byte, error)) {
	if org == nil {
		return
	}
	// Profile deploys merge: the administrator sees every record type any
	// deployed System Administrator profile grants (record_type_installed
	// rows: one profile lists Extra, another lists Cash, both are available).
	// Managed package dependencies ship their own profile files.
	type profileSource struct{ file, namespace string }
	var sources []profileSource
	seen := map[*project.Project]bool{}
	var collect func(proj project.Project, namespace string)
	collect = func(proj project.Project, namespace string) {
		for _, file := range proj.ProfileFiles {
			if profileNameFromPath(file) == "System Administrator" {
				sources = append(sources, profileSource{file, namespace})
			}
		}
		for i := range proj.ManagedPackageDependencies {
			dep := proj.ManagedPackageDependencies[i]
			if dep.Status != "loaded" || dep.Project == nil || seen[dep.Project] {
				continue
			}
			seen[dep.Project] = true
			collect(*dep.Project, dep.Namespace)
		}
	}
	collect(p, "")
	visible := map[string]map[int]bool{}
	for _, source := range sources {
		data, err := readProfileMetadataFile(source.file, readers...)
		if err != nil {
			continue
		}
		var profile profileXML
		if xml.Unmarshal(data, &profile) != nil {
			continue
		}
		for _, visibility := range profile.RecordTypeVisibilities {
			object, developerName, ok := strings.Cut(strings.TrimSpace(visibility.RecordType), ".")
			if !ok || object == "" || developerName == "" {
				continue
			}
			canonical, ok := profileRecordTypeObjectName(*org, object)
			if !ok && source.namespace != "" && !strings.Contains(strings.TrimSuffix(object, "__c"), "__") {
				canonical, ok = storage.ResolveObjectName(*org, source.namespace+"__"+object)
			}
			if !ok {
				continue
			}
			if visible[canonical] == nil {
				visible[canonical] = map[int]bool{}
			}
			types := org.Objects[canonical].Definition.RecordTypes
			if hasPersonAccountRecordType(types) {
				// In a mixed Account definition, resolve the complete developer
				// identity so a grant cannot reach another package's person type.
				i := permissionSetRecordTypeIndex(types, developerName)
				if i >= 0 && types[i].PersonAccount {
					visible[canonical][i] = visible[canonical][i] || visibility.Visible
				}
				continue
			}
			developer := stripRecordTypeNamespaceToken(developerName)
			for i, rt := range types {
				if strings.EqualFold(stripRecordTypeNamespaceToken(rt.DeveloperName), developer) {
					visible[canonical][i] = visible[canonical][i] || visibility.Visible
				}
			}
		}
	}
	for canonical, grants := range visible {
		state := org.Objects[canonical]
		personAccounts := hasPersonAccountRecordType(state.Definition.RecordTypes)
		definition := state.Definition.Clone()
		changed := false
		for i := range definition.RecordTypes {
			recordType := &definition.RecordTypes[i]
			if strings.EqualFold(recordType.DeveloperName, "Master") {
				continue
			}
			granted, named := grants[i]
			if personAccounts && !named {
				continue
			}
			unavailable := !granted
			if recordType.Unavailable != unavailable {
				recordType.Unavailable = unavailable
				changed = true
			}
		}
		if changed {
			state.Definition = definition
			org.Objects[canonical] = state
		}
	}
}

func hasPersonAccountRecordType(recordTypes []storage.RecordTypeInfo) bool {
	for _, recordType := range recordTypes {
		if recordType.PersonAccount {
			return true
		}
	}
	return false
}

// applyScratchObjectSettingsRecordTypes adds the record type a scratch
// definition's objectSettings.<object>.defaultRecordType creates. The object
// gains RecordTypeId and lists the record type, unavailable and not the
// default; Master stays the default (record_type_visibility and
// record_type_shape object_settings Opportunity rows).
func applyScratchObjectSettingsRecordTypes(org *storage.OrgState, p project.Project) bool {
	if org == nil {
		return false
	}
	changed := false
	for object, developerName := range project.ScratchObjectDefaultRecordTypesWithInputs(p.Inputs(), p.Root) {
		canonical, ok := storage.ResolveObjectName(*org, object)
		if !ok {
			continue
		}
		state := org.Objects[canonical]
		if recordTypeDeveloperIndex(state.Definition.RecordTypes, developerName) >= 0 {
			continue
		}
		state.Definition = state.Definition.Clone()
		state.Definition.RecordTypes = append(state.Definition.RecordTypes, storage.RecordTypeInfo{
			DeveloperName: developerName,
			Name:          developerName,
			Active:        true,
			Unavailable:   true,
		})
		storage.EnsureRecordTypeIDField(&state.Definition)
		org.Objects[canonical] = state
		changed = true
	}
	return changed
}

func applyProjectProfileRecordTypeDefaults(org *storage.OrgState, p project.Project, readers ...func(string) ([]byte, error)) {
	if org == nil || len(p.ProfileFiles) == 0 {
		return
	}
	defaults := projectProfileRecordTypeDefaults(p.ProfileFiles, readers...)
	for objectName, developerName := range defaults {
		canonicalObject, ok := profileRecordTypeObjectName(*org, objectName)
		if !ok {
			continue
		}
		state := org.Objects[canonicalObject]
		state.Definition = state.Definition.Clone()
		changed := false
		for i := range state.Definition.RecordTypes {
			recordType := &state.Definition.RecordTypes[i]
			isDefault := strings.EqualFold(recordType.DeveloperName, developerName)
			if recordType.Default != isDefault {
				recordType.Default = isDefault
				changed = true
			}
		}
		if changed {
			org.Objects[canonicalObject] = state
		}
	}
}

func applyProjectAccountRecordTypeDefaults(org *storage.OrgState, p project.Project, readers ...func(string) ([]byte, error)) {
	_, personAccountsEnabled := storage.ResolveFieldName(org.Objects["Account"].Definition, "", "IsPersonAccount")
	for _, file := range sortedProfileFilesForDefaults(p.ProfileFiles) {
		name := profileNameFromPath(file)
		profileID, found := recordFieldID(org.Objects["Profile"], "Name", name)
		if name == "System Administrator" {
			profileID, found = storage.DefaultProfileID, true
		}
		if !found {
			continue
		}
		data, err := readProfileMetadataFile(file, readers...)
		if err != nil {
			continue
		}
		var profile profileXML
		if xml.Unmarshal(data, &profile) != nil {
			continue
		}
		// Native person_account_profile_routes rows retain the business personAccountDefault
		// when present, but fall back to default when it is false or omitted.
		// With Person Accounts disabled, only default applies.
		businessPersonDefault := false
		if personAccountsEnabled {
			for _, visibility := range profile.RecordTypeVisibilities {
				object, _, ok := strings.Cut(strings.TrimSpace(visibility.RecordType), ".")
				if ok && strings.EqualFold(object, "Account") && visibility.Visible && visibility.PersonAccountDefault {
					businessPersonDefault = true
					break
				}
			}
		}
		for _, visibility := range profile.RecordTypeVisibilities {
			object, developerName, ok := strings.Cut(strings.TrimSpace(visibility.RecordType), ".")
			if !ok || !visibility.Visible || !(strings.EqualFold(object, "Account") || strings.EqualFold(object, "PersonAccount")) {
				continue
			}
			selected := visibility.PersonAccountDefault
			if strings.EqualFold(object, "Account") && !businessPersonDefault {
				selected = visibility.Default
			}
			if !selected {
				continue
			}
			org.Metadata.AccountRecordTypeDefaults = append(org.Metadata.AccountRecordTypeDefaults, storage.AccountRecordTypeDefault{
				ProfileID: profileID, DeveloperName: stripRecordTypeNamespaceToken(developerName), PersonAccount: strings.EqualFold(object, "PersonAccount"),
			})
		}
	}
}
func applyProjectProfileRecords(org *storage.OrgState, p project.Project, permissionSetMetadataCache map[string]permissionSetMetadataCacheEntry) {
	if org == nil || len(p.ProfileFiles) == 0 {
		return
	}
	state, ok := org.Objects["Profile"]
	if !ok {
		return
	}
	if state.Records == nil {
		state.SetRecords(make(map[storage.ID]storage.Record))
	}
	if org.IDSequences == nil {
		org.IDSequences = make(map[string]uint64)
	}
	generator := storage.NewStandardIDGenerator()
	generator.Sequences = org.IDSequences
	for _, file := range p.ProfileFiles {
		name := profileNameFromPath(file)
		if name == "" || profileRecordExists(state, name) {
			continue
		}
		addProjectProfileRecord(org, &state, &generator, name)
	}
	if !profileRecordExists(state, "Customer Community User") {
		addProjectProfileRecord(org, &state, &generator, "Customer Community User")
	}
	objectState := org.Objects["ObjectPermissions"]
	fieldState := org.Objects["FieldPermissions"]
	objectPermissionKeys := objectPermissionRecordKeys(objectState)
	fieldPermissionKeys := fieldPermissionRecordKeys(fieldState)
	// The rows the org held before this deploy; fieldPermissionKeys also gains
	// the rows the deploy adds.
	preDeployFieldKeys := fieldPermissionRecordKeys(fieldState)
	deployedObjectKeys := map[string]bool{}
	org.IDSequences = generator.Sequences
	org.Objects["Profile"] = state
	for _, file := range p.ProfileFiles {
		name := profileNameFromPath(file)
		if name == "" {
			continue
		}
		profileID, ok := recordFieldID(org.Objects["Profile"], "Name", name)
		if !ok {
			continue
		}
		parentID := ensureProjectProfilePermissionSet(org, profileID, &generator)
		if metadata, ok := readPermissionSetMetadata(p.ReadFile, file, permissionSetMetadataCache); ok {
			applyProjectSecurityEntityGrants(org, p, parentID, metadata, &generator)
			applyProjectProfileLicense(org, profileID, metadata.UserLicense, &generator)
			applyProjectProfileUserPermissions(org, profileID, metadata.UserPermissions)
			replaceShippedProfileFieldPermissions(org, name, string(parentID), metadata, preDeployFieldKeys)
			replaceShippedProfileObjectPermissions(org, name, parentID, metadata, objectPermissionKeys, deployedObjectKeys)
		}
		applyProjectPermissionSetMetadataPermissions(p.ReadFile, org, file, string(parentID), &generator, objectPermissionKeys, fieldPermissionKeys, permissionSetMetadataCache)
		if metadata, ok := readPermissionSetMetadata(p.ReadFile, file, permissionSetMetadataCache); ok {
			applyProjectProfileLicenseObjectPermissions(org, string(parentID), metadata.UserLicense, &generator, objectPermissionKeys)
		}
	}
	org.IDSequences = generator.Sequences
}

// replaceShippedProfileFieldPermissions applies a deployed shipped profile's
// field permissions to the rows its profile-owned set already held before the
// deploy. A readable field keeps its row with the deployed flags. A field that
// is neither readable nor editable loses its row. Native
// deployed_profile_field_permissions rows (APIs 50.0, 62.0, 68.0): Contract
// Manager Account.Phone and Standard User Account.Fax deployed readable, not
// editable, list 10 and runAs reads 100; Marketing User Contact.Title deployed
// not readable lists no row for the profile's set and runAs reads 000.
//
// A System Administrator entry neither readable nor editable keeps the row
// and its seeded flags: the profile's only owned set still lists Contact.Title
// 11 (standard_profile_admin_field_row_owner, anonymous, APIs 50.0, 62.0,
// 68.0). The entry is recorded instead, and the running administrator's
// @IsTest describe reads it as 000 (standard_profile_field_reseed_edges and
// standard_profile_field_reseed_flags, APIs 50.0, 62.0, 68.0).
//
// Not captured, so left at merge base (the existing row wins): a System
// Administrator entry that is readable, profiles the seed does not ship, rows
// the deploy itself added, and a field deployed editable but not readable.
func replaceShippedProfileFieldPermissions(org *storage.OrgState, profileName, parentID string, metadata permissionSetMetadata, preDeployFieldKeys map[string]bool) {
	if org == nil || parentID == "" || len(metadata.FieldPermissions) == 0 {
		return
	}
	administrator := profileName == "System Administrator"
	if !storage.IsSeededProfile(profileName) {
		return
	}
	type deployed struct{ read, edit bool }
	replace := map[string]deployed{}
	administratorSeen := map[string]bool{}
	for _, permission := range metadata.FieldPermissions {
		fieldName := strings.TrimSpace(permission.Field)
		objectName := fieldPermissionObjectName(fieldName)
		key := fieldPermissionRecordKey(parentID, objectName, fieldName)
		if objectName != "" && preDeployFieldKeys[key] {
			storage.RecordDeployedProfileFields(org, storage.ID(parentID), objectName)
		}
		if administrator {
			// Only the first Admin entry for a field counts, and only when it is
			// neither readable nor editable.
			if objectName == "" || !preDeployFieldKeys[key] || administratorSeen[key] {
				continue
			}
			administratorSeen[key] = true
			if !permission.Readable && !permission.Editable {
				storage.RecordDeployedProfileFieldDenial(org, profileName, objectName, fieldName[len(objectName)+1:])
			}
			continue
		}
		if _, listed := replace[key]; listed || objectName == "" || !preDeployFieldKeys[key] || (!permission.Readable && permission.Editable) {
			// The first entry for a field wins, as it does for new rows.
			continue
		}
		replace[key] = deployed{read: permission.Readable, edit: permission.Editable}
	}
	if len(replace) == 0 {
		return
	}
	state, _ := storage.EnsureMutableObjectRecords(org, "FieldPermissions")
	for id, record := range state.Records {
		parent, hasParent := record.GetField("ParentId")
		objectValue, hasObject := record.GetField("SObjectType")
		fieldValue, hasField := record.GetField("Field")
		if !hasParent || !hasObject || !hasField {
			continue
		}
		key := fieldPermissionRecordKey(storageRecordKeyText(parent), storageRecordKeyText(objectValue), storageRecordKeyText(fieldValue))
		grant, ok := replace[key]
		if !ok {
			continue
		}
		if !grant.read {
			state.DeleteRecord(id)
			continue
		}
		record = record.Clone()
		record.Fields["PermissionsRead"] = storage.BooleanValue(true)
		record.Fields["PermissionsEdit"] = storage.BooleanValue(grant.edit)
		state.PutRecord(id, record)
	}
	org.Objects["FieldPermissions"] = *state
}

// replaceShippedProfileObjectPermissions lets the object permissions a deployed
// shipped profile lists win over the stock rows of its set. An object the file
// does not list keeps its stock row. seen holds the objects earlier files of the
// profile list: the first entry wins, as it does for new rows.
func replaceShippedProfileObjectPermissions(org *storage.OrgState, profileName string, setID storage.ID, metadata permissionSetMetadata, objectPermissionKeys, seen map[string]bool) {
	for _, permission := range metadata.ObjectPermission {
		objectName := strings.TrimSpace(permission.Object)
		key := objectPermissionRecordKey(string(setID), objectName)
		if key == "" || seen[key] {
			continue
		}
		seen[key] = true
		if storage.DeployProfileObjectPermission(org, profileName, setID, objectName, [6]bool{permission.AllowRead, permission.AllowCreate,
			permission.AllowEdit, permission.AllowDelete, permission.ViewAllRecords, permission.ModifyAllRecords}) {
			objectPermissionKeys[key] = true // The row is there, or left out.
		}
	}
}

func applyProjectProfileLicenseObjectPermissions(org *storage.OrgState, parentID, licenseName string, generator *storage.IDGenerator, objectPermissionKeys map[string]bool) {
	rows := storage.LicenseDefaultObjectPermissions(licenseName)
	if org == nil || len(rows) == 0 || generator == nil || strings.TrimSpace(parentID) == "" {
		return
	}
	storage.EnsureStandardObject(org, "ObjectPermissions")
	state := org.Objects["ObjectPermissions"]
	if state.Records == nil {
		state.SetRecords(make(map[storage.ID]storage.Record))
	}
	for _, row := range rows {
		key := objectPermissionRecordKey(parentID, row.Object)
		if key == "" || objectPermissionKeys[key] {
			continue
		}
		id, err := generator.NextUnoccupied("ObjectPermissions", state.Records)
		if err != nil {
			continue
		}
		state.PutRecord(id, storage.Record{ID: id, Object: "ObjectPermissions", Fields: map[string]storage.Value{
			"ParentId": storage.IDValue(storage.ID(parentID)), "SobjectType": storage.StringValue(row.Object),
			"PermissionsRead": storage.BooleanValue(row.Read), "PermissionsCreate": storage.BooleanValue(row.Create),
			"PermissionsEdit": storage.BooleanValue(row.Edit), "PermissionsDelete": storage.BooleanValue(row.Delete),
			"PermissionsViewAllRecords": storage.BooleanValue(false), "PermissionsModifyAllRecords": storage.BooleanValue(false),
		}})
		objectPermissionKeys[key] = true
	}
	org.Objects["ObjectPermissions"] = state
}

// setUserPermissionFields records enabled <userPermissions> as Permissions<Name>
// booleans on a Profile or PermissionSet row, for the permissions the setup
// object models (native rows: ViewAllData and ModifyAllData lift record sharing).
func setUserPermissionFields(definition storage.ObjectDefinition, fields map[string]storage.Value, permissions []permissionSetCustomPermission) {
	for _, permission := range permissions {
		name := strings.TrimSpace(permission.Name)
		if name == "" || !permission.Enabled {
			continue
		}
		field := "Permissions" + name
		if _, modeled := definition.Fields[field]; !modeled {
			continue
		}
		fields[field] = storage.BooleanValue(true)
	}
}

func applyProjectProfileUserPermissions(org *storage.OrgState, profileID storage.ID, permissions []permissionSetCustomPermission) {
	if org == nil || len(permissions) == 0 {
		return
	}
	setOnRecord := func(objectName string, matches func(storage.Record) bool) {
		state, ok := org.Objects[objectName]
		if !ok {
			return
		}
		for id, record := range state.Records {
			if !matches(record) {
				continue
			}
			if record.Fields == nil {
				record.Fields = make(map[string]storage.Value)
			}
			setUserPermissionFields(org.Objects["PermissionSet"].Definition, record.Fields, permissions)
			state.PutRecord(id, record)
		}
	}
	setOnRecord("Profile", func(record storage.Record) bool { return storage.IDsEqual(record.ID, profileID) })
	setOnRecord("PermissionSet", func(record storage.Record) bool {
		owned := record.Fields["IsOwnedByProfile"]
		return owned.Kind == storage.ValueBoolean && owned.Boolean && storage.IDsEqual(storage.ID(record.Fields["ProfileId"].ID), profileID)
	})
}

func applyProjectProfileLicense(org *storage.OrgState, profileID storage.ID, licenseName string, generator *storage.IDGenerator) {
	licenseName = strings.TrimSpace(licenseName)
	if licenseName == "" {
		return
	}
	// License identities determine user type independently of profile names.
	// The standard and Chatter rows are captured with the project-profile fixture;
	// guest identities share the existing Sites fixture's captured license keys.
	var key, userType string
	switch {
	case strings.EqualFold(licenseName, "Salesforce"):
		key, userType = "SFDC", "Standard"
	case strings.EqualFold(licenseName, "Salesforce Platform"):
		key, userType = "AUL", "Standard"
	case strings.EqualFold(licenseName, "Customer Community"):
		key, userType = "PID_Customer_Community", "CspLitePortal"
	case strings.EqualFold(licenseName, "Customer Community Plus"):
		key, userType = "PID_Customer_Community_Plus", "PowerCustomerSuccess"
	case strings.EqualFold(licenseName, "Chatter Free"):
		key, userType = "CSN_User", "CsnOnly"
	case strings.EqualFold(licenseName, "Guest User License"):
		key, userType = "PID_Guest_User", "Guest"
	case strings.EqualFold(licenseName, "Guest"):
		key, userType = "GUEST", "Guest"
	}
	storage.EnsureStandardObject(org, "UserLicense")
	licenses := org.Objects["UserLicense"]
	licenseID, exists := recordFieldID(licenses, "Name", licenseName)
	if !exists {
		if key == "" {
			return
		}
		var err error
		licenseID, err = generator.NextUnoccupied("UserLicense", licenses.Records)
		if err != nil {
			return
		}
		if licenses.Records == nil {
			licenses.SetRecords(make(map[storage.ID]storage.Record))
		}
		licenses.PutRecord(licenseID, storage.Record{ID: licenseID, Object: "UserLicense", Fields: map[string]storage.Value{
			"Name": storage.StringValue(licenseName), "LicenseDefinitionKey": storage.StringValue(key),
		}})
		org.Objects["UserLicense"] = licenses
	}
	profiles := org.Objects["Profile"]
	profile := profiles.Records[profileID]
	profile.Fields["UserLicenseId"] = storage.IDValue(licenseID)
	if userType != "" {
		profile.Fields["UserType"] = storage.StringValue(userType)
	}
	profiles.PutRecord(profileID, profile)
	org.Objects["Profile"] = profiles
}

func addProjectProfileRecord(org *storage.OrgState, state *storage.ObjectState, generator *storage.IDGenerator, name string) {
	id, err := generator.NextUnoccupied("Profile", state.Records)
	if err != nil {
		return
	}
	fields := map[string]storage.Value{"Name": storage.StringValue(name)}
	if licenseID, ok := projectProfileLicenseID(org, name); ok {
		fields["UserLicenseId"] = storage.IDValue(licenseID)
	}
	state.PutRecord(id, storage.Record{
		ID:     id,
		Object: "Profile",
		Fields: fields,
	})
}

func projectProfileLicenseID(org *storage.OrgState, name string) (storage.ID, bool) {
	if org == nil {
		return "", false
	}
	lower := strings.ToLower(strings.TrimSpace(name))
	if !strings.Contains(lower, "community") && !strings.Contains(lower, "chatter external") {
		return "", false
	}
	state, ok := org.Objects["UserLicense"]
	if !ok {
		return "", false
	}
	for _, key := range []string{"PID_Customer_Community_Login", "PID_Customer_Community_Plus", "CSPLitePortal"} {
		if id, ok := recordFieldID(state, "LicenseDefinitionKey", key); ok {
			return id, true
		}
	}
	return "", false
}

// ApplyProjectPermissionSets seeds explicitly declared permission metadata
// without creating users or assigning permissions based on metadata names.
func ApplyProjectPermissionSets(org *storage.OrgState, p project.Project) {
	cache := make(map[string]permissionSetMetadataCacheEntry)
	seedProjectPermissionSetRecords(org, p, cache, false, p.ReadFile)
	applyManagedDependencyPermissionSetRecords(org, p, cache, p.ReadFile)
}

func applyProjectPermissionSetRecords(org *storage.OrgState, p project.Project, permissionSetMetadataCache map[string]permissionSetMetadataCacheEntry, readers ...func(string) ([]byte, error)) {
	readMetadata := p.ReadFile
	if len(readers) > 0 {
		readMetadata = readers[0]
	}
	// Preserve the existing test-runner guest fixture policy. Database creation
	// uses metadata alone and does not opt into that policy (R209-R211).
	seedProjectPermissionSetRecords(org, p, permissionSetMetadataCache, true, readMetadata)
}

func markProjectPermissions(org *storage.OrgState, p project.Project) {
	if org == nil {
		return
	}
	present := len(p.PermissionSetFiles) != 0 || len(p.ProfileFiles) != 0
	state, ok := org.Objects["PermissionSet"]
	if !ok || present == (state.Definition.Metadata[storage.ProjectPermissionFiles] == "true") {
		return
	}
	meta := maps.Clone(state.Definition.Metadata)
	if present {
		if meta == nil {
			meta = make(map[string]string)
		}
		meta[storage.ProjectPermissionFiles] = "true"
	} else {
		delete(meta, storage.ProjectPermissionFiles)
	}
	state.Definition.Metadata = meta
	org.Objects["PermissionSet"] = state
}

func seedProjectPermissionSetRecords(org *storage.OrgState, p project.Project, permissionSetMetadataCache map[string]permissionSetMetadataCacheEntry, assignGuestFixtures bool, readMetadata func(string) ([]byte, error)) {
	applyProjectCustomPermissionRecords(org, p)
	if org == nil || len(p.PermissionSetFiles) == 0 {
		markProjectPermissions(org, p)
		return
	}
	storage.EnsureStandardObject(org, "PermissionSet")
	markProjectPermissions(org, p)
	state := org.Objects["PermissionSet"]
	if state.Records == nil {
		state.SetRecords(make(map[storage.ID]storage.Record))
	}
	if org.IDSequences == nil {
		org.IDSequences = make(map[string]uint64)
	}
	generator := storage.NewStandardIDGenerator()
	generator.Sequences = org.IDSequences
	objectState := org.Objects["ObjectPermissions"]
	fieldState := org.Objects["FieldPermissions"]
	objectPermissionKeys := objectPermissionRecordKeys(objectState)
	fieldPermissionKeys := fieldPermissionRecordKeys(fieldState)
	setMetadata := maps.Clone(state.Definition.Metadata)
	for _, file := range p.PermissionSetFiles {
		name := metadataNameFromPath(file, ".permissionset-meta.xml", ".permissionset")
		if name == "" {
			continue
		}
		id, exists := permissionSetID(state, name, "")
		if !exists {
			nextID, err := generator.NextUnoccupied("PermissionSet", state.Records)
			if err != nil {
				continue
			}
			id = nextID
			metadata, hasMetadata := readPermissionSetMetadata(readMetadata, file, permissionSetMetadataCache)
			label := strings.ReplaceAll(name, "_", " ")
			if hasMetadata && strings.TrimSpace(metadata.Label) != "" {
				label = strings.TrimSpace(metadata.Label)
			}
			state.PutRecord(id, storage.Record{
				ID:     id,
				Object: "PermissionSet",
				Fields: map[string]storage.Value{
					"Name":             storage.StringValue(name),
					"Label":            storage.StringValue(label),
					"Type":             storage.StringValue("Regular"),
					"IsOwnedByProfile": storage.BooleanValue(false),
				},
			})
		}
		// Metadata-deployed permission sets materialize omitted permission
		// checkboxes as false (deployed_permissions_defaults, APIs 62 and 67).
		record := state.Records[id]
		if record.Fields == nil {
			record.Fields = make(map[string]storage.Value)
		}
		for fieldName, field := range state.Definition.Fields {
			if field.Type == storage.FieldBoolean && strings.HasPrefix(fieldName, "Permissions") && observedDeployedPermissionField(org.APIVersion, fieldName) {
				if _, present := record.GetField(fieldName); !present {
					record.Fields[fieldName] = storage.BooleanValue(false)
				}
			}
		}
		state.PutRecord(id, record)
		metadata, metadataOK := readPermissionSetMetadata(readMetadata, file, permissionSetMetadataCache)
		if metadataOK {
			setMetadata = seedPermissionSetRecordTypeGrants(setMetadata, org, p, "", id, metadata.RecordTypeVisibilities)
			applyProjectSecurityEntityGrants(org, p, id, metadata, &generator)
			customPermissions := permissionSetCustomPermissionValues(metadata)
			if len(customPermissions) > 0 {
				record := state.Records[id]
				if record.Fields == nil {
					record.Fields = make(map[string]storage.Value)
				}
				record.Fields["CustomPermissions"] = storage.ListValue(customPermissions...)
				state.PutRecord(id, record)
				applyProjectCustomPermissionGrants(org, id, customPermissions, &generator)
			}
		}
		if metadataOK {
			record := state.Records[id]
			if record.Fields == nil {
				record.Fields = make(map[string]storage.Value)
			}
			setUserPermissionFields(state.Definition, record.Fields, metadata.UserPermissions)
			record.Fields["HasActivationRequired"] = storage.BooleanValue(metadata.HasActivationRequired)
			if metadata.HasActivationRequired {
				record.Fields["Type"] = storage.StringValue("Session")
			}
			state.PutRecord(id, record)
		}
		applyProjectPermissionSetMetadataPermissions(readMetadata, org, file, string(id), &generator, objectPermissionKeys, fieldPermissionKeys, permissionSetMetadataCache)
		if assignGuestFixtures {
			applyProjectGuestPermissionSetAssignment(org, name, id, &generator)
		}
	}
	state.Definition.Metadata = setMetadata
	org.IDSequences = generator.Sequences
	org.Objects["PermissionSet"] = state
}

// applyManagedDependencyPermissionSetRecords seeds the permission sets of loaded
// managed dependency source. A subscriber sees them like installed package
// metadata: Name stays unprefixed and NamespacePrefix carries the namespace
// (native rows, api62/api67, permission_set_dependency fixture). Each set also
// grants its package's custom permissions (SetupEntityAccess), resolved within
// the package's own namespace. Object, field and record type grants use the
// installed identities of package-local metadata names.
func applyManagedDependencyPermissionSetRecords(org *storage.OrgState, p project.Project, cache map[string]permissionSetMetadataCacheEntry, readMetadata func(string) ([]byte, error)) {
	if org == nil {
		return
	}
	seen := make(map[string]bool)
	var walk func(deps []project.ManagedPackageDependency)
	walk = func(deps []project.ManagedPackageDependency) {
		for _, dep := range deps {
			if dep.Project == nil || dep.Status != "loaded" || seen[dep.SourceRoot+"|"+dep.Namespace] {
				continue
			}
			seen[dep.SourceRoot+"|"+dep.Namespace] = true
			namespace := strings.TrimSpace(dep.Namespace)
			if namespace == "" {
				namespace = strings.TrimSpace(dep.Project.Namespace)
			}
			if namespace != "" {
				seedDependencyPermissionSets(org, *dep.Project, namespace, cache, readMetadata)
			}
			walk(dep.Project.ManagedPackageDependencies)
		}
	}
	walk(p.ManagedPackageDependencies)
}

func seedDependencyPermissionSets(org *storage.OrgState, dep project.Project, namespace string, cache map[string]permissionSetMetadataCacheEntry, readMetadata func(string) ([]byte, error)) {
	if len(dep.PermissionSetFiles) == 0 {
		return
	}
	// The package's custom permissions are visible with their namespace, and its
	// permission sets grant them (native: FeatureManagement.checkPermission is
	// true after the set is assigned, at APIs 62.0 and 67.0).
	applyCustomPermissionRecordsInNamespace(org, dep, namespace)
	storage.EnsureStandardObject(org, "PermissionSet")
	state := org.Objects["PermissionSet"]
	if state.Records == nil {
		state.SetRecords(make(map[storage.ID]storage.Record))
	}
	if org.IDSequences == nil {
		org.IDSequences = make(map[string]uint64)
	}
	generator := storage.NewStandardIDGenerator()
	generator.Sequences = org.IDSequences
	setMetadata := maps.Clone(state.Definition.Metadata)
	objectPermissionKeys := objectPermissionRecordKeys(org.Objects["ObjectPermissions"])
	fieldPermissionKeys := fieldPermissionRecordKeys(org.Objects["FieldPermissions"])
	installedName := func(name string) string {
		return storage.NamespaceTokenName(namespace, namespaceremap.ApplyMetadataName(dep.NamespaceRemaps, strings.TrimSpace(name)))
	}
	type pendingGrant struct {
		id     storage.ID
		grants []storage.Value
	}
	var pendingGrants []pendingGrant
	for _, file := range dep.PermissionSetFiles {
		name := metadataNameFromPath(file, ".permissionset-meta.xml", ".permissionset")
		if name == "" {
			continue
		}
		if _, exists := permissionSetID(state, name, namespace); exists {
			continue
		}
		id, err := generator.NextUnoccupied("PermissionSet", state.Records)
		if err != nil {
			continue
		}
		metadata, ok := readPermissionSetMetadata(readMetadata, file, cache)
		label := strings.ReplaceAll(name, "_", " ")
		if ok && strings.TrimSpace(metadata.Label) != "" {
			label = strings.TrimSpace(metadata.Label)
		}
		fields := map[string]storage.Value{
			"Name":             storage.StringValue(name),
			"Label":            storage.StringValue(label),
			"NamespacePrefix":  storage.StringValue(namespace),
			"Type":             storage.StringValue("Regular"),
			"IsOwnedByProfile": storage.BooleanValue(false),
		}
		if ok {
			setMetadata = seedPermissionSetRecordTypeGrants(setMetadata, org, dep, namespace, id, metadata.RecordTypeVisibilities)
			applyPermissionSetObjectFieldGrants(org, metadata, string(id), &generator, objectPermissionKeys, fieldPermissionKeys, installedName)
			applyProjectCustomEntityGrants(org, id, metadata, installedName, &generator)
			if grants := permissionSetCustomPermissionValues(metadata); len(grants) > 0 {
				fields["CustomPermissions"] = storage.ListValue(grants...)
				pendingGrants = append(pendingGrants, pendingGrant{id, grants})
			}
		}
		state.PutRecord(id, storage.Record{ID: id, Object: "PermissionSet", Fields: fields})
	}
	state.Definition.Metadata = setMetadata
	org.Objects["PermissionSet"] = state
	for _, grant := range pendingGrants {
		applyCustomPermissionGrantsInNamespace(org, grant.id, grant.grants, namespace, &generator)
	}
	org.IDSequences = generator.Sequences
}

func applyProjectGuestPermissionSetAssignment(org *storage.OrgState, permissionSetName string, permissionSetID storage.ID, generator *storage.IDGenerator) {
	if org == nil || generator == nil || !permissionSetLooksGuestScoped(permissionSetName) {
		return
	}
	guestUserID, ok := ensureProjectGuestUser(org)
	if !ok {
		return
	}
	storage.EnsureStandardObject(org, "PermissionSetAssignment")
	state := org.Objects["PermissionSetAssignment"]
	if state.Records == nil {
		state.SetRecords(make(map[storage.ID]storage.Record))
	}
	for _, record := range state.Records {
		assignee, hasAssignee := record.GetField("AssigneeId")
		permissionSet, hasPermissionSet := record.GetField("PermissionSetId")
		if hasAssignee && hasPermissionSet &&
			storageIDValueEqualsText(assignee, string(guestUserID)) &&
			storageIDValueEqualsText(permissionSet, string(permissionSetID)) {
			return
		}
	}
	id, err := generator.NextUnoccupied("PermissionSetAssignment", state.Records)
	if err != nil {
		return
	}
	state.PutRecord(id, storage.Record{
		ID:     id,
		Object: "PermissionSetAssignment",
		Fields: map[string]storage.Value{
			"AssigneeId":      storage.IDValue(guestUserID),
			"PermissionSetId": storage.IDValue(permissionSetID),
		},
	})
	org.Objects["PermissionSetAssignment"] = state
}

func permissionSetLooksGuestScoped(name string) bool {
	name = strings.ToLower(strings.TrimSpace(name))
	if name == "" {
		return false
	}
	return strings.Contains(name, "guest")
}

func projectGuestUserID(org *storage.OrgState) (storage.ID, bool) {
	if org == nil {
		return "", false
	}
	state, ok := org.Objects["User"]
	if !ok {
		return "", false
	}
	for _, record := range state.Records {
		if value, ok := record.GetField("UserType"); ok && strings.EqualFold(value.String, "Guest") {
			return record.ID, true
		}
	}
	return "", false
}

func ensureProjectGuestUser(org *storage.OrgState) (storage.ID, bool) {
	if id, ok := projectGuestUserID(org); ok {
		return id, true
	}
	if org == nil {
		return "", false
	}
	storage.EnsureStandardObject(org, "User")
	state := org.Objects["User"]
	if state.Records == nil {
		state.SetRecords(make(map[storage.ID]storage.Record))
	}
	id := storage.ID("005000000000G01")
	if _, exists := state.Records[id]; !exists {
		state.PutRecord(id, storage.Record{
			ID:     id,
			Object: "User",
			Fields: map[string]storage.Value{
				"Username":          storage.StringValue("guest@example.invalid"),
				"Alias":             storage.StringValue("guest"),
				"Email":             storage.StringValue("guest@example.invalid"),
				"IsActive":          storage.BooleanValue(true),
				"UserType":          storage.StringValue("Guest"),
				"LocaleSidKey":      storage.StringValue("en_US"),
				"LanguageLocaleKey": storage.StringValue("en_US"),
				"TimeZoneSidKey":    storage.StringValue("UTC"),
				"EmailEncodingKey":  storage.StringValue("UTF-8"),
			},
		})
	}
	org.Objects["User"] = state
	return id, true
}

func applyPermissionSetObjectFieldGrants(org *storage.OrgState, metadata permissionSetMetadata, parentID string, generator *storage.IDGenerator, objectPermissionKeys, fieldPermissionKeys map[string]bool, metadataName func(string) string) {
	storage.EnsureStandardObject(org, "ObjectPermissions")
	storage.EnsureStandardObject(org, "FieldPermissions")
	objectState := org.Objects["ObjectPermissions"]
	if objectState.Records == nil {
		objectState.SetRecords(make(map[storage.ID]storage.Record))
	}
	fieldState := org.Objects["FieldPermissions"]
	if fieldState.Records == nil {
		fieldState.SetRecords(make(map[storage.ID]storage.Record))
	}
	for _, permission := range metadata.ObjectPermission {
		objectName := strings.TrimSpace(permission.Object)
		if metadataName != nil {
			objectName = metadataName(objectName)
		}
		key := objectPermissionRecordKey(parentID, objectName)
		if key == "" || objectPermissionKeys[key] {
			continue
		}
		ensurePermissionReferencedObject(org, objectName)
		id, err := generator.NextUnoccupied("ObjectPermissions", objectState.Records)
		if err != nil {
			continue
		}
		objectState.PutRecord(id, storage.Record{
			ID:     id,
			Object: "ObjectPermissions",
			Fields: map[string]storage.Value{
				"ParentId":                    storage.IDValue(storage.ID(parentID)),
				"SobjectType":                 storage.StringValue(objectName),
				"PermissionsRead":             storage.BooleanValue(permission.AllowRead),
				"PermissionsCreate":           storage.BooleanValue(permission.AllowCreate),
				"PermissionsEdit":             storage.BooleanValue(permission.AllowEdit),
				"PermissionsDelete":           storage.BooleanValue(permission.AllowDelete),
				"PermissionsViewAllRecords":   storage.BooleanValue(permission.ViewAllRecords),
				"PermissionsModifyAllRecords": storage.BooleanValue(permission.ModifyAllRecords),
			},
		})
		objectPermissionKeys[key] = true
	}
	for _, permission := range metadata.FieldPermissions {
		fieldName := strings.TrimSpace(permission.Field)
		objectName := fieldPermissionObjectName(fieldName)
		if objectName == "" {
			continue
		}
		if metadataName != nil {
			field := fieldName[len(objectName)+1:]
			objectName = metadataName(objectName)
			fieldName = objectName + "." + metadataName(field)
		}
		key := fieldPermissionRecordKey(parentID, objectName, fieldName)
		if fieldPermissionKeys[key] {
			continue
		}
		ensurePermissionReferencedObjectField(org, objectName, fieldName)
		id, err := generator.NextUnoccupied("FieldPermissions", fieldState.Records)
		if err != nil {
			continue
		}
		fieldState.PutRecord(id, storage.Record{
			ID:     id,
			Object: "FieldPermissions",
			Fields: map[string]storage.Value{
				"ParentId":        storage.IDValue(storage.ID(parentID)),
				"SobjectType":     storage.StringValue(objectName),
				"Field":           storage.StringValue(fieldName),
				"PermissionsRead": storage.BooleanValue(permission.Readable),
				"PermissionsEdit": storage.BooleanValue(permission.Editable),
			},
		})
		fieldPermissionKeys[key] = true
	}
	org.Objects["ObjectPermissions"] = objectState
	org.Objects["FieldPermissions"] = fieldState
}

func applyProjectPermissionSetMetadataPermissions(read func(string) ([]byte, error), org *storage.OrgState, file, parentID string, generator *storage.IDGenerator, objectPermissionKeys map[string]bool, fieldPermissionKeys map[string]bool, permissionSetMetadataCache map[string]permissionSetMetadataCacheEntry) {
	if org == nil || strings.TrimSpace(parentID) == "" || generator == nil {
		return
	}
	metadata, ok := readPermissionSetMetadata(read, file, permissionSetMetadataCache)
	if !ok {
		return
	}
	applyPermissionSetObjectFieldGrants(org, metadata, parentID, generator, objectPermissionKeys, fieldPermissionKeys, nil)
	for _, visibility := range metadata.RecordTypeVisibilities {
		if !visibility.Visible {
			continue
		}
		objectName, developerName, ok := strings.Cut(strings.TrimSpace(visibility.RecordType), ".")
		if !ok || objectName == "" || developerName == "" {
			continue
		}
		ensurePermissionReferencedObject(org, objectName)
		canonicalObject, ok := profileRecordTypeObjectName(*org, objectName)
		if !ok {
			continue
		}
		qualified := stripRecordTypeNamespaceToken(developerName) != strings.TrimSpace(developerName)
		developerName = stripRecordTypeNamespaceToken(developerName)
		state := org.Objects[canonicalObject]
		if (qualified || !isAccountRecordTypeObject(objectName) || hasQualifiedRecordTypes(state.Definition.RecordTypes)) &&
			profileRecordTypeExists(state.Definition.RecordTypes, developerName) {
			continue
		}
		if index := recordTypeDeveloperIndex(state.Definition.RecordTypes, developerName); index >= 0 {
			if strings.EqualFold(objectName, "PersonAccount") && !state.Definition.RecordTypes[index].PersonAccount {
				state.Definition = state.Definition.Clone()
				state.Definition.RecordTypes[index].PersonAccount = true
				org.Objects[canonicalObject] = state
			}
			continue
		}
		state.Definition = state.Definition.Clone()
		state.Definition.RecordTypes = append(state.Definition.RecordTypes, storage.RecordTypeInfo{
			DeveloperName: developerName,
			Name:          recordTypeLabelFromDeveloperName(stripRecordTypeNamespaceToken(developerName)),
			Active:        true,
			Unavailable:   true,
			PersonAccount: strings.EqualFold(objectName, "PersonAccount"),
		})
		org.Objects[canonicalObject] = state
	}
}

func applyProjectPermissionSetGroupRecords(org *storage.OrgState, p project.Project, readFile func(string) ([]byte, error)) {
	if org == nil || len(p.PermissionSetGroupFiles) == 0 {
		return
	}
	storage.EnsureStandardObject(org, "PermissionSetGroup")
	storage.EnsureStandardObject(org, "PermissionSet")
	state := org.Objects["PermissionSetGroup"]
	permissionSets := org.Objects["PermissionSet"]
	if state.Records == nil {
		state.SetRecords(make(map[storage.ID]storage.Record))
	}
	if permissionSets.Records == nil {
		permissionSets.SetRecords(make(map[storage.ID]storage.Record))
	}
	if org.IDSequences == nil {
		org.IDSequences = make(map[string]uint64)
	}
	generator := storage.NewStandardIDGenerator()
	generator.Sequences = org.IDSequences
	for _, file := range p.PermissionSetGroupFiles {
		name := metadataNameFromPath(file, ".permissionsetgroup-meta.xml", ".permissionsetgroup")
		var metadata struct {
			Label                 string `xml:"label"`
			HasActivationRequired bool   `xml:"hasActivationRequired"`
		}
		data, err := readFile(file)
		if err != nil || xml.Unmarshal(data, &metadata) != nil {
			continue
		}
		label := strings.TrimSpace(metadata.Label)
		if label == "" {
			label = strings.ReplaceAll(name, "_", " ")
		}
		if name == "" {
			continue
		}
		id, exists := recordFieldID(state, "DeveloperName", name)
		if !exists {
			var err error
			id, err = generator.NextUnoccupied("PermissionSetGroup", state.Records)
			if err != nil {
				continue
			}
			state.PutRecord(id, storage.Record{
				ID:     id,
				Object: "PermissionSetGroup",
				Fields: map[string]storage.Value{
					"DeveloperName": storage.StringValue(name),
					"MasterLabel":   storage.StringValue(label),
					"Status":        storage.StringValue("Updated"),
				},
			})
		}
		group := state.Records[id].Clone()
		group.Fields["HasActivationRequired"] = storage.BooleanValue(metadata.HasActivationRequired)
		state.PutRecord(id, group)
		if recordFieldExists(permissionSets, "PermissionSetGroupId", string(id)) {
			continue
		}
		permissionSetID, err := generator.NextUnoccupied("PermissionSet", permissionSets.Records)
		if err != nil {
			continue
		}
		permissionSets.PutRecord(permissionSetID, storage.Record{
			ID:     permissionSetID,
			Object: "PermissionSet",
			Fields: map[string]storage.Value{
				"Name":                 storage.StringValue(name),
				"Label":                storage.StringValue(label),
				"Type":                 storage.StringValue("Group"),
				"PermissionSetGroupId": storage.IDValue(id),
				"IsCustom":             storage.BooleanValue(true),
				"IsOwnedByProfile":     storage.BooleanValue(false),
			},
		})
	}
	org.IDSequences = generator.Sequences
	org.Objects["PermissionSetGroup"] = state
	org.Objects["PermissionSet"] = permissionSets
}

func compileProjectMethod(className, methodName, returnType string, modifiers []string, file string, r diagnostic.Range, bodyRange *diagnostic.Range, source, apiVersion string) (vm.Method, error) {
	methodSource, err := extractMethodSource(source, r)
	if err != nil {
		return vm.Method{}, err
	}
	params, err := parseParams(methodSource)
	if err != nil {
		return vm.Method{}, err
	}
	body, err := extractMethodBody(source, bodyRange)
	if err != nil {
		return vm.Method{}, err
	}
	program, err := vm.CompileAnonymousWithOptions(body, vm.CompileOptions{APIVersion: apiVersion, PrefixStatementCandidates: true, TrimmedLines: trimmedBodyLines(source)})
	if err != nil {
		return vm.Method{}, err
	}
	return vm.Method{
		Name:       className + "." + methodName,
		ReturnType: returnType,
		Params:     params,
		Program:    program,
		ClassName:  className,
		IsStatic:   hasModifier(modifiers, "static"),
		Access:     accessModifier(modifiers),
		Modifiers:  modifiers,
		File:       file,
		APIVersion: apiVersion,
		Line:       r.Start.Line,
		Column:     r.Start.Column,
	}, nil
}
func compileProjectConstructor(className, file string, r diagnostic.Range, bodyRange *diagnostic.Range, source, apiVersion string) (vm.Method, error) {
	methodSource, err := extractMethodSource(source, r)
	if err != nil {
		return vm.Method{}, err
	}
	params, err := parseParams(methodSource)
	if err != nil {
		return vm.Method{}, err
	}
	body, err := extractMethodBody(source, bodyRange)
	if err != nil {
		return vm.Method{}, err
	}
	program, err := vm.CompileAnonymousWithOptions(body, vm.CompileOptions{APIVersion: apiVersion, PrefixStatementCandidates: true, TrimmedLines: trimmedBodyLines(source)})
	if err != nil {
		return vm.Method{}, err
	}
	return vm.Method{
		Name:          className + ".<init>",
		ReturnType:    "void",
		Params:        params,
		Program:       program,
		ClassName:     className,
		IsConstructor: true,
		APIVersion:    apiVersion,
		File:          file,
		Line:          r.Start.Line,
		Column:        r.Start.Column,
	}, nil
}
func compileProjectInitializer(className, file string, r diagnostic.Range, bodyRange *diagnostic.Range, source string, static bool, apiVersion string) (vm.Method, error) {
	body, err := extractMethodBody(source, bodyRange)
	if err != nil {
		return vm.Method{}, err
	}
	program, err := vm.CompileAnonymousWithOptions(body, vm.CompileOptions{APIVersion: apiVersion, PrefixStatementCandidates: true, TrimmedLines: trimmedBodyLines(source)})
	if err != nil {
		return vm.Method{}, err
	}
	name := className + ".<init_block>"
	if static {
		name = className + ".<static_init>"
	}
	return vm.Method{
		Name:       name,
		ReturnType: "void",
		Program:    program,
		ClassName:  className,
		IsStatic:   static,
		APIVersion: apiVersion,
		File:       file,
		Line:       r.Start.Line,
		Column:     r.Start.Column,
	}, nil
}

// PermissionSetsWithRecordTypeGrants identifies the deployed sets whose field
// grants for an object must use the same assignment as their record-type grants.
func PermissionSetsWithRecordTypeGrants(org *storage.OrgState, p project.Project) map[string]map[string]bool {
	var setsByObject map[string]map[string]bool
	for _, file := range p.PermissionSetFiles {
		name := metadataNameFromPath(file, ".permissionset-meta.xml", ".permissionset")
		id, ok := permissionSetID(org.Objects["PermissionSet"], name, "")
		if !ok {
			continue
		}
		metadata, ok := readPermissionSetMetadata(p.ReadFile, file, nil)
		if !ok {
			continue
		}
		for _, visibility := range metadata.RecordTypeVisibilities {
			object, _, ok := strings.Cut(strings.TrimSpace(visibility.RecordType), ".")
			if !ok || !visibility.Visible {
				continue
			}
			object = namespaceremap.ApplyMetadataName(p.NamespaceRemaps, strings.TrimSpace(object))
			canonical, ok := profileRecordTypeObjectName(*org, object)
			if !ok {
				continue
			}
			if setsByObject == nil {
				setsByObject = make(map[string]map[string]bool)
			}
			if setsByObject[canonical] == nil {
				setsByObject[canonical] = make(map[string]bool)
			}
			setsByObject[canonical][string(id)] = true
		}
	}
	return setsByObject
}

// Assigned permission sets add record type visibility to the running profile.
// A sole active grant also supplies the fallback for an omitted RecordTypeId
// when the profile has no non-Master default (standard_recordtype_picklist_default).
func applyAssignedPermissionSetRecordTypes(org *storage.OrgState, p project.Project) {
	applyPermissionSetRecordTypes(org, p, assignedPermissionSetFiles(p))
}

// ApplyExecPermissionSetRecordTypes projects the running user's saved
// assignments onto the exec schema. It returns the definitions' original
// record types so the projection can be kept out of the saved database.
func ApplyExecPermissionSetRecordTypes(org, projectOrg *storage.OrgState, p project.Project, assignedIDs []string) map[string][]storage.RecordTypeInfo {
	original := applyExecProjectRecordTypeMappings(org, projectOrg, p)
	if len(assignedIDs) == 0 {
		return original
	}
	sets := org.Objects["PermissionSet"]
	assigned := make(map[storage.ID]bool, len(assignedIDs))
	for _, id := range assignedIDs {
		if stored, _, ok := storage.LookupRecordByID(sets.Records, storage.ID(id)); ok {
			assigned[stored] = true
		}
	}
	var files []string
	for _, file := range p.PermissionSetFiles {
		name := metadataNameFromPath(file, ".permissionset-meta.xml", ".permissionset")
		if id, ok := permissionSetID(sets, name, ""); ok && assigned[id] {
			files = append(files, file)
		}
	}
	assignedOriginal := applyPermissionSetRecordTypes(org, p, files)
	if len(original) == 0 {
		return assignedOriginal
	}
	for object, recordTypes := range assignedOriginal {
		if _, ok := original[object]; !ok {
			original[object] = recordTypes
		}
	}
	return original
}

// The schema fingerprint omits record-type visibility and defaults. Overlay
// both project mappings while keeping saved IDs and any record types the
// project does not declare.
func applyExecProjectRecordTypeMappings(org, projectOrg *storage.OrgState, p project.Project) map[string][]storage.RecordTypeInfo {
	if p.SchemaSnapshot != "" || !projectOrg.HasFeature(project.StandardFieldEditionDeveloper) {
		return nil
	}
	var original map[string][]storage.RecordTypeInfo
	for name, source := range projectOrg.Objects {
		state := org.Objects[name]
		for index, recordType := range state.Definition.RecordTypes {
			for _, projectType := range source.Definition.RecordTypes {
				if !strings.EqualFold(recordType.DeveloperName, projectType.DeveloperName) ||
					!strings.EqualFold(recordType.Namespace, projectType.Namespace) {
					continue
				}
				if recordType.Unavailable != projectType.Unavailable || recordType.Default != projectType.Default {
					if original == nil {
						original = make(map[string][]storage.RecordTypeInfo)
					}
					if _, copied := original[name]; !copied {
						original[name] = state.Definition.RecordTypes
						state.Definition.RecordTypes = slices.Clone(state.Definition.RecordTypes)
					}
					state.Definition.RecordTypes[index].Unavailable = projectType.Unavailable
					state.Definition.RecordTypes[index].Default = projectType.Default
				}
				break
			}
		}
		if _, changed := original[name]; changed {
			org.Objects[name] = state
		}
	}
	return original
}

func applyPermissionSetRecordTypes(org *storage.OrgState, p project.Project, files []string) map[string][]storage.RecordTypeInfo {
	grants := map[string]map[int]bool{}
	for _, file := range files {
		data, err := p.ReadFile(file)
		if err != nil {
			continue
		}
		var set profileXML
		if xml.Unmarshal(data, &set) != nil {
			continue
		}
		for _, visibility := range set.RecordTypeVisibilities {
			canonical, i, ok := projectPermissionSetRecordType(org, p, "", visibility)
			if !ok {
				continue
			}
			if grants[canonical] == nil {
				grants[canonical] = map[int]bool{}
			}
			// Keep unresolved grants in the count so they preclude a sole default.
			grants[canonical][i] = true
		}
	}
	var original map[string][]storage.RecordTypeInfo
	for canonical, indices := range grants {
		state := org.Objects[canonical]
		// Business and person account defaults are mapped separately by profile.
		hasDefault := hasPersonAccountRecordType(state.Definition.RecordTypes)
		for _, recordType := range state.Definition.RecordTypes {
			if recordType.Default && !strings.EqualFold(recordType.DeveloperName, "Master") {
				hasDefault = true
				break
			}
		}
		if original == nil {
			original = make(map[string][]storage.RecordTypeInfo)
		}
		original[canonical] = state.Definition.RecordTypes
		state.Definition = state.Definition.Clone()
		for i := range indices {
			if i < 0 {
				continue
			}
			recordType := &state.Definition.RecordTypes[i]
			if !recordType.Active || strings.EqualFold(recordType.DeveloperName, "Master") {
				continue
			}
			recordType.Unavailable = false
			if len(indices) == 1 && !hasDefault {
				recordType.Default = true
			}
		}
		org.Objects[canonical] = state
	}
	return original
}

func seedPermissionSetRecordTypeGrants(metadata map[string]string, org *storage.OrgState, p project.Project, namespace string, setID storage.ID, visibilities []profileRecordTypeVisibilityXML) map[string]string {
	var visible []string
	for _, visibility := range visibilities {
		object, index, ok := projectPermissionSetRecordType(org, p, namespace, visibility)
		if ok && index >= 0 {
			if id := org.Objects[object].Definition.RecordTypes[index].ID; id != "" {
				visible = append(visible, string(storage.IDIdentityKey(id)))
			}
		}
	}
	key := storage.PermissionSetRecordTypeGrantKey(setID)
	if len(visible) == 0 {
		delete(metadata, key)
		return metadata
	}
	if metadata == nil {
		metadata = make(map[string]string)
	}
	metadata[key] = strings.Join(visible, " ")
	return metadata
}

func projectPermissionSetRecordType(org *storage.OrgState, p project.Project, namespace string, visibility profileRecordTypeVisibilityXML) (string, int, bool) {
	object, developer, ok := strings.Cut(strings.TrimSpace(visibility.RecordType), ".")
	if !ok || !visibility.Visible {
		return "", -1, false
	}
	object = namespaceremap.ApplyMetadataName(p.NamespaceRemaps, object)
	canonical, ok := profileRecordTypeObjectName(*org, storage.NamespaceTokenName(namespace, object))
	if !ok {
		return "", -1, false
	}
	developer = namespaceremap.ApplyMetadataName(p.NamespaceRemaps, strings.TrimSpace(developer))
	if namespace != "" && stripRecordTypeNamespaceToken(developer) == developer {
		developer = namespace + "__" + developer
	}
	return canonical, permissionSetRecordTypeIndex(org.Objects[canonical].Definition.RecordTypes, developer), true
}

func permissionSetRecordTypeIndex(recordTypes []storage.RecordTypeInfo, developer string) int {
	if i := recordTypeDeveloperIndex(recordTypes, developer); i >= 0 {
		return i
	}
	// Permission sets qualify installed record type names, while Apex
	// describe exposes their developer names without the namespace.
	namespace, name, qualified := strings.Cut(developer, "__")
	if !qualified || namespace == "" || name == "" {
		return -1
	}
	// Older snapshots omit namespace metadata. Use a unique bare name from
	// such a snapshot only when no fully qualified identity matches.
	snapshotIndex := -1
	snapshotMatches := 0
	for i, recordType := range recordTypes {
		if !strings.EqualFold(recordType.DeveloperName, name) {
			continue
		}
		if strings.EqualFold(recordType.Namespace, namespace) {
			return i
		}
		if recordType.NamespaceUnknown {
			snapshotIndex = i
			snapshotMatches++
		}
	}
	if snapshotMatches == 1 {
		return snapshotIndex
	}
	return -1
}

// assignedPermissionSetFiles lists the project files of the permission sets
// glade.yml assigns to the test user, directly or through a group.
func assignedPermissionSetFiles(p project.Project) []string {
	if len(p.Test.PermissionSets) == 0 && len(p.Test.PermissionSetGroups) == 0 {
		return nil
	}
	byName := map[string]string{}
	for _, file := range p.PermissionSetFiles {
		base := filepath.Base(file)
		for _, suffix := range []string{".permissionset-meta.xml", ".permissionset"} {
			if strings.HasSuffix(base, suffix) {
				byName[strings.TrimSuffix(base, suffix)] = file
				break
			}
		}
	}
	names := append([]string(nil), p.Test.PermissionSets...)
	for _, group := range p.Test.PermissionSetGroups {
		for _, file := range p.PermissionSetGroupFiles {
			base := filepath.Base(file)
			if strings.TrimSuffix(strings.TrimSuffix(base, ".permissionsetgroup-meta.xml"), ".permissionsetgroup") != group {
				continue
			}
			if data, err := p.ReadFile(file); err == nil {
				if members, err := project.PermissionSetGroupGrantingMembers(data); err == nil {
					names = append(names, members...)
				}
			}
		}
	}
	var files []string
	seen := map[string]bool{}
	for _, name := range names {
		if file, ok := byName[name]; ok && !seen[file] {
			seen[file] = true
			files = append(files, file)
		}
	}
	return files
}

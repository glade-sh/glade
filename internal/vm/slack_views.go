package vm

import (
	"fmt"
	"regexp"
	"sort"
	"strings"

	"github.com/glade-sh/glade/internal/slacklocal"
)

const slackViewOwnerField = "__slackOwner"

var slackViewExpression = regexp.MustCompile(`\{!\s*([^{}]*?)\s*\}`)
var slackViewPath = regexp.MustCompile(`^[a-zA-Z_][a-zA-Z0-9_]*(\.[a-zA-Z_][a-zA-Z0-9_]*)*$`)

type slackViewRenderer struct {
	owner Value
}

func (vm *VM) slackRenderView(session, reference Value, result *Result) (Value, error) {
	name := reference.Fields["name"].Text
	if vm.slackCatalog == nil {
		return Null, fmt.Errorf("Slack view metadata is unavailable")
	}
	view, ok := vm.slackCatalog.View(name)
	if !ok {
		return Null, fmt.Errorf("unknown Slack view %q", name)
	}
	properties := slackViewMap()
	for _, key := range slackSortedKeys(view.Schema.Properties) {
		property := view.Schema.Properties[key]
		if supplied, ok := slackViewMapLookup(reference.Fields["properties"], key); ok && supplied.Kind != ValueNull {
			slackViewMapPut(&properties, key, supplied)
		} else if property.Required {
			return Null, fmt.Errorf("Slack view %q requires property %q", name, key)
		} else if property.DefaultValue != nil {
			slackViewMapPut(&properties, key, slackEncodeViewLiteral(property.DefaultValue))
		}
	}
	viewContext := slackViewMap()
	slackViewMapPut(&viewContext, "properties", properties)
	env := map[string]Value{"view": viewContext}
	for _, key := range slackSortedKeys(view.DataProviders) {
		provider := view.DataProviders[key]
		parameters, err := slackBindViewProperties(provider.Properties, env)
		if err != nil {
			return Null, fmt.Errorf("Slack view %q data provider %q: %w", name, key, err)
		}
		value, err := vm.slackExecuteDataProvider(provider.Definition, parameters, result)
		if err != nil {
			return Null, fmt.Errorf("Slack view %q data provider %q: %w", name, key, err)
		}
		env[key] = value
	}
	renderer := slackViewRenderer{owner: vm.slackViewOwner(session)}
	roots, err := renderer.render(view.Components, env)
	if err != nil {
		return Null, fmt.Errorf("Slack view %q: %w", name, err)
	}
	if len(roots) != 1 {
		return Null, fmt.Errorf("Slack view %q must render one root surface", name)
	}
	switch roots[0].Fields["kind"].Text {
	case "modal", "home", "message":
		return roots[0], nil
	default:
		return Null, fmt.Errorf("Slack view %q has unsupported root %q", name, roots[0].Fields["kind"].Text)
	}
}

func (r slackViewRenderer) render(definitions []slacklocal.Component, env map[string]Value) ([]Value, error) {
	var rendered []Value
	for _, definition := range definitions {
		visible, err := slackBindViewValue(definition.Visibility, env)
		if err != nil {
			return nil, err
		}
		if definition.Visibility != nil && (visible.Kind != ValueBool || !visible.Bool) {
			continue
		}
		fields, err := slackBindViewProperties(definition.Properties, env)
		if err != nil {
			return nil, fmt.Errorf("%s component: %w", definition.Definition, err)
		}
		if strings.EqualFold(definition.Definition, "iteration") {
			children, err := r.renderIteration(definition, fields, env)
			if err != nil {
				return nil, err
			}
			rendered = append(rendered, children...)
			continue
		}
		node, err := r.renderComponent(definition, fields, env)
		if err != nil {
			return nil, err
		}
		rendered = append(rendered, node)
	}
	return rendered, nil
}

func (r slackViewRenderer) renderIteration(definition slacklocal.Component, fields Value, env map[string]Value) ([]Value, error) {
	values, _ := slackViewMapLookup(fields, "foreach")
	itemName, _ := slackViewMapLookup(fields, "foritem")
	if values.Kind == ValueNull {
		return nil, nil
	}
	if values.Kind != ValueList || itemName.Kind != ValueString || itemName.Text == "" {
		return nil, fmt.Errorf("Slack iteration requires a list and a foritem variable")
	}
	var rendered []Value
	iterationEnv := make(map[string]Value, len(env)+1)
	for key, value := range env {
		iterationEnv[key] = value
	}
	for _, item := range values.Coll.GetList() {
		iterationEnv[itemName.Text] = item
		children, err := r.render(definition.Components, iterationEnv)
		if err != nil {
			return nil, err
		}
		rendered = append(rendered, children...)
	}
	return rendered, nil
}

func (r slackViewRenderer) renderComponent(definition slacklocal.Component, fields Value, env map[string]Value) (Value, error) {
	kind := strings.ToLower(definition.Definition)
	names := map[string]string{
		"modal": "Modal", "home": "Home", "message": "Message",
		"header": "Header", "section": "Section", "divider": "Divider", "context": "Context", "text": "Text",
		"actions": "Actions", "input": "Input", "button": "Button",
		"textinput": "TextInput", "select": "SelectInput",
		"externalselect": "ExternalSelect", "datepicker": "DatePicker",
	}
	typeName, ok := names[kind]
	if !ok {
		return Null, fmt.Errorf("unsupported Slack component %q", definition.Definition)
	}
	node := Object("Slack.TestHarness." + typeName)
	for key, value := range fields.Coll.GetMap() {
		node.Fields[fields.Coll.GetMapKeys()[key].Text] = value
	}
	node.Fields["kind"] = String(kind)
	if definition.Name != "" {
		name, err := slackBindViewValue(definition.Name, env)
		if err != nil {
			return Null, err
		}
		node.Fields["name"] = name
	}
	if value := node.Fields["text"]; value.Kind == ValueMap {
		node.Fields["textType"], _ = slackViewMapLookup(value, "type")
		node.Fields["text"], _ = slackViewMapLookup(value, "text")
	}
	for _, name := range []string{"text", "title", "label"} {
		if value, ok := node.Fields[name]; ok {
			node.Fields[name] = String(slackViewText(value))
		}
	}
	if options, ok := node.Fields["options"]; ok {
		node.Fields["options"], node.Fields["optionGroups"] = slackViewOptions(options)
	} else if groups, ok := node.Fields["optionGroups"]; ok {
		node.Fields["options"], node.Fields["optionGroups"] = slackViewOptions(groups)
	}
	children, err := r.render(definition.Components, env)
	if err != nil {
		return Null, err
	}
	node.Fields["components"] = List(children...)
	if kind == "modal" || kind == "button" || kind == "externalselect" || len(definition.Events) != 0 {
		node.Fields[slackViewOwnerField] = r.owner
	}
	if len(definition.Events) != 0 {
		events := slackViewMap()
		for _, name := range slackSortedKeys(definition.Events) {
			event := definition.Events[name]
			binding := Object("Object")
			binding.Fields["definition"] = String(event.Definition)
			binding.Fields["parameters"] = slackEncodeViewLiteral(event.Properties)
			slackViewMapPut(&events, name, binding)
		}
		node.Fields["__slackEvents"] = events
		eventEnv := slackViewMap()
		for _, key := range slackSortedKeys(env) {
			slackViewMapPut(&eventEnv, key, env[key])
		}
		node.Fields["__slackEnv"] = eventEnv
	}
	if kind == "select" || kind == "externalselect" {
		if expression, ok := definition.Properties["options"].(string); ok && slackViewExpression.MatchString(expression) {
			matches := slackViewExpression.FindStringSubmatch(expression)
			if len(matches) == 2 && matches[0] == expression && slackViewPath.MatchString(matches[1]) && !strings.Contains(matches[1], ".") {
				node.Fields["__slackSelectionBinding"] = String(matches[1])
			}
		}
	}
	return node, nil
}

func (vm *VM) slackExecuteDataProvider(definition string, parameters Value, result *Result) (Value, error) {
	source := slacklocal.DataSource{Definition: definition}
	className, methodName := source.Target()
	if className == "" || methodName == "" {
		return Null, fmt.Errorf("unsupported Slack data provider %q", definition)
	}
	for _, candidate := range vm.staticTypeNameCandidates(className) {
		for _, method := range vm.registeredMethodCandidates(candidate + "." + methodName) {
			if !method.IsStatic || len(method.Params) != len(parameters.Coll.GetMap()) {
				continue
			}
			args := make([]Value, len(method.Params))
			matched := true
			for index, param := range method.Params {
				value, ok := slackViewMapLookup(parameters, param.Name)
				if !ok {
					matched = false
					break
				}
				args[index] = value
			}
			if matched {
				selected, ok, ambiguous := vm.resolveStaticMethodForArgs(candidate, methodName, args)
				if ok && !ambiguous {
					if err := vm.ensureClassInitialized(selected.ClassName); err != nil {
						return Null, err
					}
					return vm.callMethod(selected, args, result)
				}
			}
		}
	}
	return Null, fmt.Errorf("no matching Apex method for Slack data provider %q", definition)
}

func slackBindViewProperties(properties map[string]any, env map[string]Value) (Value, error) {
	value := slackViewMap()
	for _, key := range slackSortedKeys(properties) {
		property, err := slackBindViewValue(properties[key], env)
		if err != nil {
			return Null, fmt.Errorf("property %q: %w", key, err)
		}
		slackViewMapPut(&value, key, property)
	}
	return value, nil
}

func slackBindViewValue(raw any, env map[string]Value) (Value, error) {
	return slackResolveDeferredViewValue(slackEncodeViewLiteral(raw), env)
}

func slackEncodeViewLiteral(raw any) Value {
	switch raw := raw.(type) {
	case map[string]any:
		out := slackViewMap()
		for _, key := range slackSortedKeys(raw) {
			slackViewMapPut(&out, key, slackEncodeViewLiteral(raw[key]))
		}
		return out
	case []any:
		out := List()
		for _, element := range raw {
			out.SetList(append(out.Coll.GetList(), slackEncodeViewLiteral(element)))
		}
		return out
	case int:
		return Int(int64(raw))
	case int64:
		return Int(raw)
	default:
		return valueFromJSON(raw)
	}
}

func slackResolveDeferredViewValue(value Value, env map[string]Value) (Value, error) {
	switch value.Kind {
	case ValueString:
		return slackBindViewString(value.Text, env)
	case ValueMap:
		out := slackViewMap()
		for _, key := range value.Coll.GetMapOrder() {
			name := value.Coll.GetMapKeys()[key].Text
			field, err := slackResolveDeferredViewValue(value.Coll.GetMap()[key], env)
			if err != nil {
				return Null, fmt.Errorf("property %q: %w", name, err)
			}
			slackViewMapPut(&out, name, field)
		}
		return out, nil
	case ValueList:
		out := List()
		for _, item := range value.Coll.GetList() {
			field, err := slackResolveDeferredViewValue(item, env)
			if err != nil {
				return Null, err
			}
			out.SetList(append(out.Coll.GetList(), field))
		}
		return out, nil
	default:
		return value, nil
	}
}

func slackBindViewString(raw string, env map[string]Value) (Value, error) {
	parts := slackViewExpression.FindAllStringSubmatchIndex(raw, -1)
	if len(parts) == 0 {
		return String(raw), nil
	}
	var text strings.Builder
	cursor := 0
	for _, part := range parts {
		path := raw[part[2]:part[3]]
		if !slackViewPath.MatchString(path) {
			return Null, fmt.Errorf("unsupported Slack view expression %q", path)
		}
		keys := strings.Split(path, ".")
		value := slackExpressionValue(env[keys[0]], keys[1:])
		if part[0] == 0 && part[1] == len(raw) {
			return value, nil
		}
		text.WriteString(raw[cursor:part[0]])
		text.WriteString(slackViewText(value))
		cursor = part[1]
	}
	text.WriteString(raw[cursor:])
	return String(text.String()), nil
}

func slackExpressionValue(value Value, path []string) Value {
	for _, key := range path {
		switch value.Kind {
		case ValueMap:
			value, _ = slackViewMapLookup(value, key)
		case ValueObject:
			_, value, _ = objectFieldValue(value, key)
		default:
			return Null
		}
	}
	if value.Kind == "" {
		return Null
	}
	return value
}

func slackViewText(value Value) string {
	if value.Kind == "" || value.Kind == ValueNull {
		return ""
	}
	if strings.EqualFold(value.Type, "Date") {
		if day, err := parsePlatformDate(value); err == nil {
			return day.Format("Mon Jan 02 15:04:05 GMT 2006")
		}
	}
	return value.String()
}

func slackViewMap() Value {
	value := Map()
	value.Type = "Map<String,Object>"
	return value
}

func slackViewMapLookup(value Value, name string) (Value, bool) {
	found, ok := value.Coll.GetMap()[mapKey(String(name))]
	return found, ok
}

func slackViewMapPut(value *Value, name string, item Value) {
	key := String(name)
	encoded := mapKey(key)
	if _, exists := value.Coll.GetMap()[encoded]; !exists {
		value.AddMapOrder(encoded)
	}
	value.Coll.GetMap()[encoded] = item
	value.Coll.GetMapKeys()[encoded] = key
}

func slackSortedKeys[T any](values map[string]T) []string {
	keys := make([]string, 0, len(values))
	for key := range values {
		keys = append(keys, key)
	}
	sort.Strings(keys)
	return keys
}

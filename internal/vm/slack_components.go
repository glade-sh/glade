package vm

import (
	"fmt"
	"strings"
)

func (vm *VM) callSlackComponents(receiver Value, method string, args []Value, result *Result) (Value, Value, bool, bool, error) {
	kind := receiver.Fields["kind"].Text
	if kind == "" || !strings.HasPrefix(receiver.Type, "Slack.TestHarness.") {
		return Null, receiver, false, false, nil
	}
	call := strings.ToLower(method)
	value, mutated, handled, err := vm.slackComponentMethod(receiver, kind, call, args, result)
	return value, receiver, mutated, handled, err
}

func (vm *VM) slackComponentMethod(node Value, kind, method string, args []Value, result *Result) (Value, bool, bool, error) {
	switch method {
	case "getcomponent":
		switch {
		case len(args) == 1 && kind == "input" && typeValueText(args[0]) != "":
			return slackFindComponent(node, false, func(child Value) bool {
				return slackComponentHasType(child, args[0])
			}), false, true, nil
		case len(args) == 2 && args[0].Kind == ValueInt && typeValueText(args[1]) != "":
			children := node.Fields["components"].Coll.GetList()
			index := args[0].Int
			if index >= 0 && index < int64(len(children)) && slackComponentHasType(children[index], args[1]) {
				return children[index], false, true, nil
			}
			return Null, false, true, nil
		default:
			return Null, false, true, fmt.Errorf("%s.getComponent requires a component type and, on surfaces, an index", node.Type)
		}
	case "getcomponentbyname":
		if len(args) != 2 || args[0].Kind != ValueString || typeValueText(args[1]) == "" {
			return Null, false, true, fmt.Errorf("%s.getComponentByName expects String and Type", node.Type)
		}
		return slackFindComponent(node, false, func(child Value) bool {
			return child.Fields["name"].Text == args[0].Text && slackComponentHasType(child, args[1])
		}), false, true, nil
	case "getcomponentcount":
		if len(args) == 0 {
			return Int(int64(len(node.Fields["components"].Coll.GetList()))), false, true, nil
		}
	case "getinputbylabel", "getbuttonbylabel":
		if len(args) != 1 || args[0].Kind != ValueString {
			return Null, false, true, fmt.Errorf("%s.%s expects a label String", node.Type, method)
		}
		wanted := "button"
		if method == "getinputbylabel" {
			wanted = "input"
		}
		return slackFindComponent(node, true, func(child Value) bool {
			return child.Fields["kind"].Text == wanted && child.Fields["label"].Text == args[0].Text
		}), false, true, nil
	case "setvalue":
		if !slackValueComponent(kind) {
			break
		}
		if len(args) != 1 {
			return Null, false, true, fmt.Errorf("%s.setValue expects a String", node.Type)
		}
		value, err := vm.coerceAssignable("String", args[0])
		if err != nil {
			return Null, false, true, err
		}
		node.Fields["value"] = value
		return Null, true, true, nil
	case "query":
		if kind != "externalselect" {
			break
		}
		if len(args) != 1 || args[0].Kind != ValueString {
			return Null, false, true, fmt.Errorf("%s.query expects a String", node.Type)
		}
		err := vm.slackQueryExternalSelect(node, args[0], result)
		return Null, err == nil, true, err
	case "click":
		if kind == "button" && len(args) == 0 {
			_, err := vm.slackInvokeComponentEvent(node, "onclick", result)
			return Null, false, true, err
		}
	case "submit":
		if kind == "modal" && len(args) == 0 {
			value, err := vm.slackSubmitModal(node, result)
			return value, false, true, err
		}
	case "close":
		if kind == "modal" && len(args) == 0 {
			slackPopModal(vm.slackSessionForView(node.Fields[slackViewOwnerField]), node)
			return Null, false, true, nil
		}
	case "hasinputerrors", "getinputerrorblocks", "getinputerror":
		if kind == "modal" {
			return slackModalInputErrors(node, method, args), false, true, nil
		}
	case "getoptions", "getoptiongroups":
		if (kind == "select" || kind == "externalselect" || kind == "optiongroup") && len(args) == 0 {
			field := "options"
			if method == "getoptiongroups" {
				field = "optionGroups"
			}
			if value, ok := node.Fields[field]; ok {
				return value, false, true, nil
			}
			typeName := "List<Slack.TestHarness.Option>"
			if field == "optionGroups" {
				typeName = "List<Slack.TestHarness.OptionGroup>"
			}
			return typedList(typeName), false, true, nil
		}
	}
	if len(args) == 0 && strings.HasPrefix(method, "get") {
		if _, value, ok := objectFieldValue(node, strings.TrimPrefix(method, "get")); ok {
			return value, false, true, nil
		}
	}
	return Null, false, false, nil
}

func slackViewOptions(value Value) (Value, Value) {
	options := typedList("List<Slack.TestHarness.Option>")
	groups := typedList("List<Slack.TestHarness.OptionGroup>")
	if value.Kind == ValueObject && strings.EqualFold(value.Type, "Slack.OptionDataResponse") {
		options, _ = slackViewOptions(value.Fields["options"])
		_, groups = slackViewOptions(value.Fields["optionGroups"])
		return options, groups
	}
	for _, item := range value.Coll.GetList() {
		children := slackOptionField(item, "options")
		if children.Kind == ValueList {
			group := Object("Slack.TestHarness.OptionGroup")
			group.Fields["kind"] = String("optiongroup")
			group.Fields["label"] = slackOptionField(item, "label")
			group.Fields["options"], _ = slackViewOptions(children)
			groups.SetList(append(groups.Coll.GetList(), group))
			continue
		}
		option := Object("Slack.TestHarness.Option")
		option.Fields["kind"] = String("option")
		for _, field := range []string{"label", "text"} {
			if val := slackOptionField(item, field); val.Kind != ValueNull {
				option.Fields["label"] = val
				option.Fields["text"] = val
				break
			}
		}
		for _, field := range []string{"identifier", "value"} {
			if val := slackOptionField(item, field); val.Kind != ValueNull {
				option.Fields["identifier"] = val
				option.Fields["value"] = val
				break
			}
		}
		options.SetList(append(options.Coll.GetList(), option))
	}
	return options, groups
}

func slackOptionField(item Value, key string) Value {
	if item.Kind == ValueMap {
		if value, ok := slackViewMapLookup(item, key); ok {
			return value
		}
	} else if _, value, ok := objectFieldValue(item, key); ok {
		return value
	}
	return Null
}

func (vm *VM) slackQueryExternalSelect(node, query Value, result *Result) error {
	if min := node.Fields["minQueryLength"]; min.Kind == ValueInt && int64(len([]rune(query.Text))) < min.Int {
		node.Fields["options"] = typedList("List<Slack.TestHarness.Option>")
		node.Fields["optionGroups"] = typedList("List<Slack.TestHarness.OptionGroup>")
		return nil
	}
	datasource := node.Fields["datasource"]
	definition := datasource.Text
	parameters := slackViewMap()
	if datasource.Kind == ValueMap {
		name, _ := slackViewMapLookup(datasource, "definition")
		definition = name.Text
		if specified, ok := slackViewMapLookup(datasource, "properties"); ok && specified.Kind == ValueMap {
			for _, key := range specified.Coll.GetMapOrder() {
				name := specified.Coll.GetMapKeys()[key].Text
				slackViewMapPut(&parameters, name, specified.Coll.GetMap()[key])
			}
		}
	}
	slackViewMapPut(&parameters, "value", query)
	value, err := vm.slackExecuteDataProvider(definition, parameters, result)
	if err != nil {
		return err
	}
	node.Fields["options"], node.Fields["optionGroups"] = slackViewOptions(value)
	return nil
}

func slackComponentHasType(node, token Value) bool {
	return strings.EqualFold(slackTestHarnessRuntimeType(node.Type), slackTestHarnessRuntimeType(typeValueIdentityName(token)))
}

func slackFindComponent(node Value, recursive bool, matches func(Value) bool) Value {
	for _, child := range node.Fields["components"].Coll.GetList() {
		if matches(child) {
			return child
		}
		if recursive {
			if found := slackFindComponent(child, true, matches); found.Kind != ValueNull {
				return found
			}
		}
	}
	return Null
}

func slackValueComponent(kind string) bool {
	switch kind {
	case "textinput", "select", "externalselect", "datepicker":
		return true
	default:
		return false
	}
}

func (vm *VM) slackSubmitModal(modal Value, result *Result) (Value, error) {
	session := vm.slackSessionForView(modal.Fields[slackViewOwnerField])
	if session.Kind != ValueObject {
		return Null, fmt.Errorf("Slack modal session is no longer available")
	}
	if top := slackTopModal(session); top.Ref != modal.Ref {
		return Null, fmt.Errorf("Slack modal is no longer open")
	}
	errors := slackRequiredInputErrors(modal)
	modal.Fields["inputErrors"] = errors
	if len(errors.Coll.GetMap()) != 0 {
		return Bool(false), nil
	}
	if _, err := vm.slackInvokeComponentEvent(modal, "onsubmit", result); err != nil {
		return Null, err
	}
	slackPopModal(session, modal)
	return Bool(true), nil
}

func slackModalInputErrors(modal Value, method string, args []Value) Value {
	errors := modal.Fields["inputErrors"]
	switch method {
	case "hasinputerrors":
		return Bool(len(errors.Coll.GetMap()) != 0)
	case "getinputerrorblocks":
		out := typedList("List<String>")
		for _, key := range errors.Coll.GetMapOrder() {
			out.SetList(append(out.Coll.GetList(), errors.Coll.GetMapKeys()[key]))
		}
		return out
	case "getinputerror":
		if len(args) == 1 {
			if message, ok := slackViewMapLookup(errors, args[0].Text); ok {
				return message
			}
		}
	}
	return Null
}

func slackRequiredInputErrors(modal Value) Value {
	errors := slackViewMap()
	for _, block := range modal.Fields["components"].Coll.GetList() {
		if block.Fields["kind"].Text != "input" || !block.Fields["required"].Bool {
			continue
		}
		for _, child := range block.Fields["components"].Coll.GetList() {
			value := child.Fields["value"]
			if slackValueComponent(child.Fields["kind"].Text) && (value.Kind == "" || value.Kind == ValueNull || value.Kind == ValueString && value.Text == "") {
				name := block.Fields["name"].Text
				if name == "" {
					name = child.Fields["name"].Text
				}
				slackViewMapPut(&errors, name, String("This field is required."))
			}
		}
	}
	return errors
}

func slackTopModal(session Value) Value {
	stack := session.Fields["modalStack"].Coll.GetList()
	if len(stack) != 0 {
		return stack[len(stack)-1]
	}
	return Null
}

func slackPopModal(session, modal Value) {
	stack := session.Fields["modalStack"]
	if children := stack.Coll.GetList(); len(children) != 0 && children[len(children)-1].Ref == modal.Ref {
		stack.SetList(children[:len(children)-1])
		session.Fields["modalStack"] = stack
	}
}

func slackCollectModalValues(modal Value, data *Value, env map[string]Value) {
	for _, child := range modal.Fields["components"].Coll.GetList() {
		if slackValueComponent(child.Fields["kind"].Text) {
			name, value := child.Fields["name"].Text, child.Fields["value"]
			if name != "" && value.Kind != "" && value.Kind != ValueNull {
				slackViewMapPut(data, name, value)
				if bind := child.Fields["__slackSelectionBinding"].Text; bind != "" {
					env[bind] = value
				}
			}
		}
		slackCollectModalValues(child, data, env)
	}
}

func (vm *VM) slackInvokeComponentEvent(node Value, event string, result *Result) (bool, error) {
	binding, ok := slackViewMapLookup(node.Fields["__slackEvents"], event)
	if !ok {
		return false, nil
	}
	session := vm.slackSessionForView(node.Fields[slackViewOwnerField])
	if session.Kind != ValueObject {
		return false, fmt.Errorf("Slack component session is no longer available")
	}
	eventEnv := node.Fields["__slackEnv"]
	env := make(map[string]Value, len(eventEnv.Coll.GetMap()))
	for key, value := range eventEnv.Coll.GetMap() {
		env[eventEnv.Coll.GetMapKeys()[key].Text] = value
	}
	form := slackViewMap()
	if session.Fields["__slackMessage"].Kind != ValueObject {
		slackCollectModalValues(slackTopModal(session), &form, env)
	}
	parameters, err := slackResolveDeferredViewValue(binding.Fields["parameters"], env)
	if err != nil {
		return false, err
	}
	const formField = "__slackFormData"
	previous, hadForm := session.Fields[formField]
	session.Fields[formField] = form
	defer func() {
		if hadForm {
			session.Fields[formField] = previous
		} else {
			delete(session.Fields, formField)
		}
	}()
	return true, vm.slackInvoke(session, binding.Fields["definition"].Text, parameters, result)
}

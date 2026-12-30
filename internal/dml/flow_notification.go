package dml

import (
	"strings"

	"github.com/glade-sh/glade/internal/storage"
)

// checkFlowNotification checks the inputs of a Send Custom Notification action as
// Salesforce does, in a test too, and before anything is sent. The first group of missing
// inputs or the first wrong one is the fault of the element. A notification that passes is
// not delivered: Glade sends none.
//
// NATIVE flow_notification/org.tsv istest 62.0. An input that Glade cannot read is not
// checked. Kinds of recipients without a row are taken as they are.
func (e *Engine) checkFlowNotification(action storage.FlowAction, source storage.Record, definition storage.ObjectDefinition, lookupOutputs map[string]flowLookupOutput, frame *flowFrame) error {
	fault := func(code, text string) error {
		return &flowElementFault{err: dmlErrorf(code, nil, "%s", text), message: text, verb: flowEmailActionVerb, code: code, text: text, inTest: e.flowFaultInTest(), notification: true}
	}
	read := func(name string) flowNotificationInput {
		return e.flowNotificationInput(action, name, source, definition, lookupOutputs, frame)
	}
	kind, recipients, target, page := read("customNotifTypeId"), read("recipientIds"), read("targetId"), read("targetPageRef")
	var missing []string
	for _, input := range []flowNotificationInput{kind, recipients, read("title"), read("body")} {
		if input.empty() {
			missing = append(missing, "Missing required input parameter: "+input.name)
		}
	}
	if len(missing) > 0 {
		return fault("REQUIRED_FIELD_MISSING", strings.Join(missing, "\n"))
	}
	for _, recipient := range recipients.values {
		id := storage.ID(strings.TrimSpace(workflowValueString(recipient)))
		if storage.ValidateID(id) != nil {
			return fault("INVALID_FIELD", "Invalid parameter value for: recipientIds")
		}
		switch strings.ToLower(string(id[:3])) {
		case "005":
			user, found := e.flowNotificationRecord("User", id)
			if !found {
				return fault("INVALID_FIELD", "Invalid parameter value for: recipientIds")
			}
			if active, ok := sourceRecordFieldValue(user, "IsActive"); ok && active.Kind == storage.ValueBoolean && !active.Boolean {
				return fault("INVALID_FIELD", "recipientIds must be active to receive a notification")
			}
		case "001":
			return fault("INVALID_FIELD", "Enable Account Team Selling to send notifications to account team")
		}
	}
	if target.empty() && page.empty() {
		return fault("MISSING_ARGUMENT", "You can't send a custom notification without a navigation target. Specify either a Target ID or Target Page Reference on the Send Custom Notification action.")
	}
	if target.known && !target.empty() && storage.ValidateID(storage.ID(strings.TrimSpace(workflowValueString(target.values[0])))) != nil {
		return fault("INVALID_ARGUMENT_TYPE", "Invalid parameter value for: targetId")
	}
	if kind.known {
		id := storage.ID(strings.TrimSpace(workflowValueString(kind.values[0])))
		if storage.ValidateID(id) != nil {
			return fault("INVALID_FIELD", "Invalid parameter value for: customNotifTypeId")
		}
		if _, found := e.flowNotificationRecord("CustomNotificationType", id); !found {
			return fault("INVALID_FIELD", "Invalid parameter value for: customNotifTypeId")
		}
	}
	return nil
}

func (e *Engine) flowNotificationRecord(object string, id storage.ID) (storage.Record, bool) {
	name, ok := storage.ResolveObjectName(*e.Org, object)
	if !ok {
		return storage.Record{}, false
	}
	_, record, found := storage.LookupRecordByID(e.Org.Objects[name].Records, id)
	return record, found && !record.System.IsDeleted
}

// flowNotificationInput is what an input holds. known is false for one that Glade cannot
// read.
type flowNotificationInput struct {
	name   string
	known  bool
	values []storage.Value
}

func (input flowNotificationInput) empty() bool { return input.known && len(input.values) == 0 }

func (e *Engine) flowNotificationInput(action storage.FlowAction, name string, source storage.Record, definition storage.ObjectDefinition, lookupOutputs map[string]flowLookupOutput, frame *flowFrame) flowNotificationInput {
	out := flowNotificationInput{name: name, known: true}
	for _, input := range action.Inputs {
		if !strings.EqualFold(strings.TrimSpace(input.Name), name) {
			continue
		}
		reference := strings.TrimSpace(input.SourceField)
		if reference == "" && input.Formula == "" && input.LiteralValue == "" && input.UnreadReference != "" {
			reference = input.UnreadReference
		}
		if frame != nil && reference != "" {
			key := flowFrameKey(reference)
			if _, template := frame.textTemplates[key]; template {
				out.values = []storage.Value{storage.StringValue(reference)}
				return out
			}
			if variable, declared := frame.variables[key]; declared && variable.IsCollection {
				for _, value := range frame.scalars[key].List {
					if !flowNotificationBlank(value) {
						out.values = append(out.values, value)
					}
				}
				return out
			}
		}
		value, ok := e.flowActionInputValue(input, source, definition, lookupOutputs, frame)
		if !ok || value.Kind == storage.ValueNull && reference != "" {
			switch read := e.flowReadReference("", reference, source, definition, frame, false); read.state {
			case flowKnown:
				value, ok = read.value, true
			case flowNull:
				value, ok = storage.NullValue(), true
			default:
				ok = false
			}
		}
		out.known = ok
		if ok && !flowNotificationBlank(value) {
			out.values = []storage.Value{value}
		}
		return out
	}
	return out
}

func flowNotificationBlank(value storage.Value) bool {
	return value.Kind == "" || value.Kind == storage.ValueNull || strings.TrimSpace(workflowValueString(value)) == ""
}

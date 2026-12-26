package vm

import (
	"fmt"
	"strings"
)

var (
	xmlStreamWriterTextReplacer = strings.NewReplacer("&", "&amp;", "<", "&lt;", ">", "&gt;")
	xmlStreamWriterAttrReplacer = strings.NewReplacer("&", "&amp;", "<", "&lt;", ">", "&gt;", `"`, "&quot;")
)

func newXmlStreamWriter() Value {
	writer := Object("XmlStreamWriter")
	writer.Fields["xml"] = String("")
	writer.Fields["stack"] = List()
	writer.Fields["namespaceStack"] = List()
	writer.Fields["openStart"] = Bool(false)
	writer.Fields["emptyStart"] = Bool(false)
	writer.Fields["closed"] = Bool(false)
	writer.Fields["defaultNamespace"] = String("")
	return writer
}

func (vm *VM) callXmlStreamWriterMember(receiver Value, method string, args []Value) (Value, Value, bool, bool, error) {
	if receiver.Type != "XmlStreamWriter" {
		return Null, receiver, false, false, nil
	}
	method = canonicalXmlStreamWriterMethod(method)
	if method == "" {
		return Null, receiver, false, false, nil
	}
	if closed := receiver.Fields["closed"]; closed.Kind == ValueBool && closed.Bool {
		return Null, receiver, false, true, newExceptionError("XmlException", "Stream already closed")
	}
	if index := xmlStreamWriterRequiredNullArgument(method, args); index > 0 {
		return Null, receiver, false, true, xmlNullArgument(index)
	}
	if method != "getXmlString" && method != "toString" {
		vm.noteHeapStaticWrite(receiver)
		vm.heapChanged = vm.heapWindow
		if vm.heapAccount != nil && vm.heapAccount.tracks(receiver) {
			defer vm.repriceWriterFields(receiver, "xml", "stack", "namespaceStack", "openStart", "emptyStart", "closed", "defaultNamespace")()
		}
	}
	switch method {
	case "close":
		if len(args) != 0 {
			return Null, receiver, false, true, fmt.Errorf("XmlStreamWriter.close expects 0 arguments")
		}
		receiver = xmlStreamWriterCloseOpenStart(receiver)
		receiver.Fields["closed"] = Bool(true)
		return Null, receiver, true, true, nil
	case "getXmlString":
		if len(args) != 0 {
			return Null, receiver, false, true, fmt.Errorf("XmlStreamWriter.%s expects 0 arguments", method)
		}
		return String(xmlStreamWriterText(receiver)), receiver, false, true, nil
	case "toString":
		if len(args) != 0 {
			return Null, receiver, false, true, fmt.Errorf("XmlStreamWriter.toString expects 0 arguments")
		}
		return String("System.XmlStreamWriter[]"), receiver, false, true, nil
	case "setDefaultNamespace":
		if len(args) != 1 || args[0].Kind != ValueString {
			return Null, receiver, false, true, fmt.Errorf("XmlStreamWriter.setDefaultNamespace expects String")
		}
		receiver.Fields["defaultNamespace"] = args[0]
		return Null, receiver, true, true, nil
	case "writeStartDocument":
		if len(args) != 2 || (args[0].Kind != ValueString && args[0].Kind != ValueNull) || args[1].Kind != ValueString {
			return Null, receiver, false, true, fmt.Errorf("XmlStreamWriter.writeStartDocument expects encoding String and version String")
		}
		declaration := fmt.Sprintf(`<?xml version="%s"`, xmlStreamWriterEscapeAttr(args[1].Text))
		if args[0].Kind != ValueNull {
			declaration += fmt.Sprintf(` encoding="%s"`, xmlStreamWriterEscapeAttr(args[0].Text))
		}
		receiver = xmlStreamWriterAppend(receiver, declaration+"?>")
		return Null, receiver, true, true, nil
	case "writeStartElement":
		if len(args) != 3 || (args[0].Kind != ValueString && args[0].Kind != ValueNull) || args[1].Kind != ValueString || (args[2].Kind != ValueString && args[2].Kind != ValueNull) {
			return Null, receiver, false, true, fmt.Errorf("XmlStreamWriter.writeStartElement expects prefix, localName, and namespaceURI Strings")
		}
		name := xmlStreamWriterQualifiedName(args[0].Text, args[1].Text)
		receiver = xmlStreamWriterCloseOpenStart(receiver)
		receiver = xmlStreamWriterAppend(receiver, "<"+name)
		receiver = xmlStreamWriterPushElement(receiver, name)
		if args[2].Text != "" {
			receiver = xmlStreamWriterDeclareNamespace(receiver, args[0].Text, args[2].Text)
		}
		receiver.Fields["openStart"] = Bool(true)
		return Null, receiver, true, true, nil
	case "writeEndElement":
		if len(args) != 0 {
			return Null, receiver, false, true, fmt.Errorf("XmlStreamWriter.writeEndElement expects 0 arguments")
		}
		receiver = xmlStreamWriterCloseEmptyStart(receiver)
		name, updated, ok := xmlStreamWriterPopElement(receiver)
		receiver = updated
		if !ok {
			return Null, receiver, false, true, newExceptionError("XmlException", "No element was found to write: ")
		}
		receiver = xmlStreamWriterCloseOpenStart(receiver)
		receiver = xmlStreamWriterAppend(receiver, "</"+name+">")
		return Null, receiver, true, true, nil
	case "writeEndDocument":
		if len(args) != 0 {
			return Null, receiver, false, true, fmt.Errorf("XmlStreamWriter.writeEndDocument expects 0 arguments")
		}
		receiver = xmlStreamWriterCloseEmptyStart(receiver)
		for {
			name, updated, ok := xmlStreamWriterPopElement(receiver)
			receiver = updated
			if !ok {
				break
			}
			receiver = xmlStreamWriterCloseOpenStart(receiver)
			receiver = xmlStreamWriterAppend(receiver, "</"+name+">")
		}
		return Null, receiver, true, true, nil
	case "writeCharacters":
		if len(args) != 1 || args[0].Kind != ValueString {
			return Null, receiver, false, true, fmt.Errorf("XmlStreamWriter.writeCharacters expects String")
		}
		receiver = xmlStreamWriterCloseOpenStart(receiver)
		receiver = xmlStreamWriterAppend(receiver, xmlStreamWriterEscapeText(args[0].Text))
		return Null, receiver, true, true, nil
	case "writeCData":
		if len(args) != 1 || args[0].Kind != ValueString {
			return Null, receiver, false, true, fmt.Errorf("XmlStreamWriter.writeCData expects String")
		}
		receiver = xmlStreamWriterCloseOpenStart(receiver)
		receiver = xmlStreamWriterAppend(receiver, "<![CDATA["+args[0].Text+"]]>")
		return Null, receiver, true, true, nil
	case "writeComment":
		if len(args) != 1 || args[0].Kind != ValueString {
			return Null, receiver, false, true, fmt.Errorf("XmlStreamWriter.writeComment expects String")
		}
		receiver = xmlStreamWriterCloseOpenStart(receiver)
		receiver = xmlStreamWriterAppend(receiver, "<!--"+args[0].Text+"-->")
		return Null, receiver, true, true, nil
	case "writeProcessingInstruction":
		if len(args) != 2 || args[0].Kind != ValueString || args[1].Kind != ValueString {
			return Null, receiver, false, true, fmt.Errorf("XmlStreamWriter.writeProcessingInstruction expects target and data Strings")
		}
		receiver = xmlStreamWriterCloseOpenStart(receiver)
		receiver = xmlStreamWriterAppend(receiver, "<?"+args[0].Text+" "+strings.ReplaceAll(args[1].Text, "?>", "? >")+"?>")
		return Null, receiver, true, true, nil
	case "writeAttribute":
		if len(args) != 4 || (args[0].Kind != ValueString && args[0].Kind != ValueNull) || (args[1].Kind != ValueString && args[1].Kind != ValueNull) || args[2].Kind != ValueString || args[3].Kind != ValueString {
			return Null, receiver, false, true, fmt.Errorf("XmlStreamWriter.writeAttribute expects prefix, namespaceURI, localName, and value Strings")
		}
		if !xmlStreamWriterOpenStart(receiver) {
			return Null, receiver, false, true, newExceptionError("XmlException", "Attribute not associated with any element")
		}
		name := xmlStreamWriterQualifiedName(args[0].Text, args[2].Text)
		if name == "" {
			return Null, receiver, false, true, fmt.Errorf("XmlStreamWriter.writeAttribute expects localName")
		}
		receiver = xmlStreamWriterAppend(receiver, " "+name+`="`+xmlStreamWriterEscapeAttr(args[3].Text)+`"`)
		return Null, receiver, true, true, nil
	case "writeNamespace", "writeDefaultNamespace":
		if method == "writeNamespace" {
			if len(args) != 2 || args[0].Kind != ValueString || args[1].Kind != ValueString {
				return Null, receiver, false, true, fmt.Errorf("XmlStreamWriter.writeNamespace expects prefix and namespaceURI Strings")
			}
		} else if len(args) != 1 || args[0].Kind != ValueString {
			return Null, receiver, false, true, fmt.Errorf("XmlStreamWriter.writeDefaultNamespace expects namespaceURI String")
		}
		if !xmlStreamWriterOpenStart(receiver) {
			return Null, receiver, false, true, newExceptionError("XmlException", fmt.Sprintf("Illegal State: Invalid state: start tag is not opened at writeNamespace(%s, %s)", args[0].Text, args[len(args)-1].Text))
		}
		prefix := ""
		uri := args[0].Text
		if method == "writeNamespace" {
			prefix = args[0].Text
			uri = args[1].Text
		}
		receiver = xmlStreamWriterDeclareNamespace(receiver, prefix, uri)
		return Null, receiver, true, true, nil
	case "writeEmptyElement":
		if len(args) != 3 || (args[0].Kind != ValueString && args[0].Kind != ValueNull) || args[1].Kind != ValueString || (args[2].Kind != ValueString && args[2].Kind != ValueNull) {
			return Null, receiver, false, true, fmt.Errorf("XmlStreamWriter.writeEmptyElement expects prefix, localName, and namespaceURI Strings")
		}
		name := xmlStreamWriterQualifiedName(args[0].Text, args[1].Text)
		receiver = xmlStreamWriterCloseOpenStart(receiver)
		receiver = xmlStreamWriterAppend(receiver, "<"+name)
		receiver = xmlStreamWriterPushElement(receiver, name)
		if args[2].Text != "" {
			receiver = xmlStreamWriterDeclareNamespace(receiver, args[0].Text, args[2].Text)
		}
		receiver.Fields["openStart"] = Bool(true)
		receiver.Fields["emptyStart"] = Bool(true)
		return Null, receiver, true, true, nil
	default:
		return Null, receiver, false, false, nil
	}
}

func canonicalXmlStreamWriterMethod(method string) string {
	return canonicalStdlibMemberName(method,
		"close", "getXmlString", "setDefaultNamespace", "toString", "writeAttribute",
		"writeCData", "writeCharacters", "writeComment", "writeDefaultNamespace",
		"writeEmptyElement", "writeEndDocument", "writeEndElement", "writeNamespace",
		"writeProcessingInstruction", "writeStartDocument", "writeStartElement",
	)
}

func xmlStreamWriterText(receiver Value) string {
	if text, ok := receiver.Fields["xml"]; ok && text.Kind == ValueString {
		return text.Text
	}
	return ""
}

func xmlStreamWriterAppend(receiver Value, text string) Value {
	receiver.Fields["xml"] = String(xmlStreamWriterText(receiver) + text)
	return receiver
}

func xmlStreamWriterOpenStart(receiver Value) bool {
	value, ok := receiver.Fields["openStart"]
	return ok && value.Kind == ValueBool && value.Bool
}

func xmlStreamWriterCloseOpenStart(receiver Value) Value {
	if empty := receiver.Fields["emptyStart"]; empty.Kind == ValueBool && empty.Bool {
		return xmlStreamWriterCloseEmptyStart(receiver)
	}
	if xmlStreamWriterOpenStart(receiver) {
		receiver = xmlStreamWriterAppend(receiver, ">")
		receiver.Fields["openStart"] = Bool(false)
	}
	return receiver
}

func xmlStreamWriterPushElement(receiver Value, name string) Value {
	stack := receiver.Fields["stack"]
	if stack.Kind != ValueList {
		stack = List()
	}
	stack.SetList(append(stack.Coll.GetList(), String(name)))
	receiver.Fields["stack"] = stack
	namespaceStack := receiver.Fields["namespaceStack"]
	if namespaceStack.Kind != ValueList {
		namespaceStack = List()
	}
	namespaceStack.SetList(append(namespaceStack.Coll.GetList(), Map()))
	receiver.Fields["namespaceStack"] = namespaceStack
	return receiver
}

func xmlStreamWriterPopElement(receiver Value) (string, Value, bool) {
	stack := receiver.Fields["stack"]
	if stack.Kind != ValueList || len(stack.Coll.GetList()) == 0 {
		return "", receiver, false
	}
	last := stack.Coll.GetList()[len(stack.Coll.GetList())-1]
	stack.SetList(stack.Coll.GetList()[:len(stack.Coll.GetList())-1])
	receiver.Fields["stack"] = stack
	namespaceStack := receiver.Fields["namespaceStack"]
	if namespaceStack.Kind == ValueList && len(namespaceStack.Coll.GetList()) > 0 {
		namespaceStack.SetList(namespaceStack.Coll.GetList()[:len(namespaceStack.Coll.GetList())-1])
		receiver.Fields["namespaceStack"] = namespaceStack
	}
	if last.Kind != ValueString {
		return "", receiver, false
	}
	return last.Text, receiver, true
}

func xmlStreamWriterDeclareNamespace(receiver Value, prefix, uri string) Value {
	namespaceStack := receiver.Fields["namespaceStack"]
	for i := len(namespaceStack.Coll.GetList()) - 1; i >= 0; i-- {
		if namespaceStack.Coll.GetList()[i].Kind != ValueMap {
			continue
		}
		if current, ok := namespaceStack.Coll.GetList()[i].Coll.GetMap()[prefix]; ok && current.Kind == ValueString {
			if current.Text == uri {
				return receiver
			}
			break
		}
	}
	name := "xmlns"
	if prefix != "" {
		name += ":" + prefix
	}
	receiver = xmlStreamWriterAppend(receiver, " "+name+`="`+xmlStreamWriterEscapeAttr(uri)+`"`)
	if namespaceStack.Kind == ValueList && len(namespaceStack.Coll.GetList()) > 0 {
		last := len(namespaceStack.Coll.GetList()) - 1
		namespaceStack.Coll.GetList()[last].Coll.GetMap()[prefix] = String(uri)
		receiver.Fields["namespaceStack"] = namespaceStack
	}
	return receiver
}

func xmlStreamWriterQualifiedName(prefix, localName string) string {
	if prefix == "" {
		return localName
	}
	return prefix + ":" + localName
}

func xmlStreamWriterEscapeText(text string) string {
	return xmlStreamWriterTextReplacer.Replace(text)
}

func xmlStreamWriterEscapeAttr(text string) string {
	return xmlStreamWriterAttrReplacer.Replace(text)
}

// Empty elements remain writable start tags until the next output operation.
func xmlStreamWriterCloseEmptyStart(receiver Value) Value {
	if empty := receiver.Fields["emptyStart"]; empty.Kind == ValueBool && empty.Bool {
		receiver = xmlStreamWriterAppend(receiver, "/>")
		_, receiver, _ = xmlStreamWriterPopElement(receiver)
		receiver.Fields["emptyStart"] = Bool(false)
		receiver.Fields["openStart"] = Bool(false)
	}
	return receiver
}

func xmlStreamWriterRequiredNullArgument(method string, args []Value) int {
	var required []int
	switch method {
	case "writeStartElement", "writeEmptyElement":
		// R260 and N001-N003: null localName is rejected as argument 2.
		required = []int{1}
	case "writeAttribute":
		// N004-N010: localName/value are required before checking element state;
		// argument 3 takes precedence when both are null.
		required = []int{2, 3}
	case "writeCharacters", "writeCData", "writeComment":
		required = []int{0}
	}
	for _, index := range required {
		if index < len(args) && args[index].Kind == ValueNull {
			return index + 1
		}
	}
	return 0
}

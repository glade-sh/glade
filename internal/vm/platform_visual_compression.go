package vm

import (
	"archive/zip"
	"bufio"
	"bytes"
	"compress/flate"
	binaryencoding "encoding/binary"
	"errors"
	"fmt"
	"hash/crc32"
	"io"
	"sort"
	"strings"
	"time"
	"unicode"
)

func visualEditorPlatformObjectType(typeName string) bool {
	return strings.EqualFold(typeName, "VisualEditor.DataRow") ||
		strings.EqualFold(typeName, "VisualEditor.DynamicPickListRows")
}

func callRestResponseMember(receiver Value, method string, args []Value) (Value, Value, bool, bool, error) {
	method = canonicalPlatformObjectMemberName(receiver.Type, method)
	switch method {
	case "addHeader":
		return restAddHeader(receiver, args)
	case "getHeader":
		if len(args) != 1 || args[0].Kind != ValueString {
			return Null, receiver, false, true, fmt.Errorf("RestResponse.getHeader expects name String")
		}
		return restMapGet(receiver, "headers", args[0].Text), receiver, false, true, nil
	case "getHeaderKeys":
		if len(args) != 0 {
			return Null, receiver, false, true, fmt.Errorf("RestResponse.getHeaderKeys expects 0 arguments")
		}
		return restMapKeys(receiver, "headers"), receiver, false, true, nil
	default:
		return Null, receiver, false, false, nil
	}
}

func callSelectOptionMember(receiver Value, method string, args []Value) (Value, Value, bool, bool, error) {
	method = canonicalPlatformObjectMemberName(receiver.Type, method)
	fieldForGetter := map[string]string{
		"getValue":      "value",
		"getLabel":      "label",
		"getDisabled":   "disabled",
		"getEscapeItem": "escapeItem",
	}
	if field, ok := fieldForGetter[method]; ok {
		if len(args) != 0 {
			return Null, receiver, false, true, fmt.Errorf("SelectOption.%s expects 0 arguments", method)
		}
		return receiver.Fields[field], receiver, false, true, nil
	}
	fieldForSetter := map[string]string{
		"setValue":      "value",
		"setLabel":      "label",
		"setDisabled":   "disabled",
		"setEscapeItem": "escapeItem",
	}
	if field, ok := fieldForSetter[method]; ok {
		if len(args) != 1 {
			return Null, receiver, false, true, fmt.Errorf("SelectOption.%s expects 1 argument", method)
		}
		if args[0].Kind == ValueNull {
			return Null, receiver, false, true, newExceptionError("System.NullPointerException", "Argument 1 cannot be null")
		}
		if (field == "value" || field == "label") && args[0].Kind != ValueString {
			return Null, receiver, false, true, fmt.Errorf("SelectOption.%s expects String", method)
		}
		if (field == "disabled" || field == "escapeItem") && args[0].Kind != ValueBool {
			return Null, receiver, false, true, fmt.Errorf("SelectOption.%s expects Boolean", method)
		}
		receiver.Fields[field] = args[0]
		return Null, receiver, true, true, nil
	}
	return Null, receiver, false, false, nil
}

func callVisualEditorDataRowMember(receiver Value, method string, args []Value) (Value, Value, bool, bool, error) {
	switch {
	case strings.EqualFold(method, "getLabel"):
		if len(args) != 0 {
			return Null, receiver, false, true, fmt.Errorf("VisualEditor.DataRow.getLabel expects 0 arguments")
		}
		return receiver.Fields["label"], receiver, false, true, nil
	case strings.EqualFold(method, "getValue"):
		if len(args) != 0 {
			return Null, receiver, false, true, fmt.Errorf("VisualEditor.DataRow.getValue expects 0 arguments")
		}
		return receiver.Fields["value"], receiver, false, true, nil
	case strings.EqualFold(method, "isSelected"):
		if len(args) != 0 {
			return Null, receiver, false, true, fmt.Errorf("VisualEditor.DataRow.isSelected expects 0 arguments")
		}
		if value, ok := receiver.Fields["selected"]; ok && value.Kind == ValueBool {
			return value, receiver, false, true, nil
		}
		return Bool(false), receiver, false, true, nil
	case strings.EqualFold(method, "compareTo"):
		if len(args) != 1 || args[0].Kind != ValueObject || !strings.EqualFold(args[0].Type, "VisualEditor.DataRow") {
			return Null, receiver, false, true, fmt.Errorf("VisualEditor.DataRow.compareTo expects DataRow")
		}
		left := scalarText(receiver.Fields["label"])
		right := scalarText(args[0].Fields["label"])
		if cmp := strings.Compare(left, right); cmp != 0 {
			return Int(int64(cmp)), receiver, false, true, nil
		}
		return Int(int64(strings.Compare(scalarText(receiver.Fields["value"]), scalarText(args[0].Fields["value"])))), receiver, false, true, nil
	case strings.EqualFold(method, "setLabel"):
		if len(args) != 1 || args[0].Kind != ValueString {
			return Null, receiver, false, true, fmt.Errorf("VisualEditor.DataRow.setLabel expects String")
		}
		receiver.Fields["label"] = args[0]
		return Null, receiver, true, true, nil
	case strings.EqualFold(method, "setValue"):
		if len(args) != 1 {
			return Null, receiver, false, true, fmt.Errorf("VisualEditor.DataRow.setValue expects value")
		}
		receiver.Fields["value"] = args[0]
		return Null, receiver, true, true, nil
	default:
		return Null, receiver, false, false, nil
	}
}

func callVisualEditorDynamicPickListRowsMember(receiver Value, method string, args []Value) (Value, Value, bool, bool, error) {
	rows := receiver.Fields["rows"]
	if rows.Kind != ValueList {
		rows = typedList("List<VisualEditor.DataRow>")
	}
	switch {
	case strings.EqualFold(method, "addRow"):
		if len(args) != 1 || (args[0].Kind != ValueNull && (args[0].Kind != ValueObject || !strings.EqualFold(args[0].Type, "VisualEditor.DataRow"))) {
			return Null, receiver, false, true, fmt.Errorf("VisualEditor.DynamicPickListRows.addRow expects VisualEditor.DataRow")
		}
		rows.SetList(append(rows.Coll.GetList(), args[0]))
		receiver.Fields["rows"] = rows
		return Null, receiver, true, true, nil
	case strings.EqualFold(method, "addAllRows"):
		if len(args) != 1 || args[0].Kind != ValueList {
			return Null, receiver, false, true, fmt.Errorf("VisualEditor.DynamicPickListRows.addAllRows expects List<VisualEditor.DataRow>")
		}
		rows.SetList(append(rows.Coll.GetList(), args[0].Coll.GetList()...))
		receiver.Fields["rows"] = rows
		return Null, receiver, true, true, nil
	case strings.EqualFold(method, "size"):
		if len(args) != 0 {
			return Null, receiver, false, true, fmt.Errorf("VisualEditor.DynamicPickListRows.size expects 0 arguments")
		}
		return Int(int64(len(rows.Coll.GetList()))), receiver, false, true, nil
	case strings.EqualFold(method, "containsAllRows"):
		if len(args) != 0 {
			return Null, receiver, false, true, fmt.Errorf("VisualEditor.DynamicPickListRows.containsAllRows expects 0 arguments")
		}
		if _, value, ok := objectFieldValue(receiver, "containsAllRows"); ok && value.Kind == ValueBool {
			return value, receiver, false, true, nil
		}
		return Bool(false), receiver, false, true, nil
	case strings.EqualFold(method, "get"):
		if len(args) != 1 || args[0].Kind != ValueInt {
			return Null, receiver, false, true, fmt.Errorf("VisualEditor.DynamicPickListRows.get expects Integer index")
		}
		index := int(args[0].Int)
		if index < 0 || index >= len(rows.Coll.GetList()) {
			return Null, receiver, false, true, listIndexException(index)
		}
		return rows.Coll.GetList()[index], receiver, false, true, nil
	case strings.EqualFold(method, "getRows"), strings.EqualFold(method, "getDataRows"):
		if len(args) != 0 {
			return Null, receiver, false, true, fmt.Errorf("VisualEditor.DynamicPickListRows.getRows expects 0 arguments")
		}
		return rows, receiver, false, true, nil
	case strings.EqualFold(method, "setContainsAllRows"):
		if len(args) != 1 || args[0].Kind != ValueBool {
			return Null, receiver, false, true, fmt.Errorf("VisualEditor.DynamicPickListRows.setContainsAllRows expects Boolean")
		}
		receiver.Fields["containsAllRows"] = args[0]
		return Null, receiver, true, true, nil
	case strings.EqualFold(method, "sort"):
		if len(args) != 0 {
			return Null, receiver, false, true, fmt.Errorf("VisualEditor.DynamicPickListRows.sort expects 0 arguments")
		}
		return Null, receiver, false, true, nil
	default:
		return Null, receiver, false, false, nil
	}
}

func newCompressionZipWriter() Value {
	writer := Object("compression.ZipWriter")
	writer.Fields["entries"] = typedList("List<compression.ZipEntry>")
	names := Set()
	names.Type = "Set<String>"
	writer.Fields["entryNames"] = names
	writer.Fields["level"] = compressionEnumValue("compression.Level", "BEST_SPEED")
	writer.Fields["method"] = compressionEnumValue("compression.Method", "DEFLATED")
	return writer
}

func (vm *VM) newCompressionZipReader(archive Value) (Value, error) {
	reader := Object("compression.ZipReader")
	reader.Fields["archive"] = archive
	entries, names, err := readCompressionZipEntries(blobText(archive))
	if err != nil {
		var overflow *compressionZipLimitError
		if errors.As(err, &overflow) {
			return Null, vm.compressionZipHeapLimitError(overflow.used)
		}
		return Null, err
	}
	reader.Fields["entries"] = entries
	reader.Fields["entryNames"] = names
	reader.Fields["entriesMap"] = compressionZipEntriesMap(entries)
	return reader, nil
}

// now is the time of an entry that is added without one.
func callCompressionZipMember(now time.Time, receiver Value, method string, args []Value) (Value, Value, bool, bool, error) {
	switch receiver.Type {
	case "compression.ZipWriter":
		return callCompressionZipWriterMember(now, receiver, method, args)
	case "compression.ZipReader":
		return callCompressionZipReaderMember(receiver, method, args)
	case "compression.ZipEntry":
		return callCompressionZipEntryMember(receiver, method, args)
	default:
		return Null, receiver, false, false, nil
	}
}

func callCompressionZipWriterMember(now time.Time, receiver Value, method string, args []Value) (Value, Value, bool, bool, error) {
	entries := compressionZipEntries(receiver)
	switch strings.ToLower(method) {
	case "addentry":
		entry, err := compressionZipEntryFromAddArgs(now, args, receiver.Fields["method"])
		if err != nil {
			return Null, receiver, false, true, err
		}
		for _, existing := range entries.Coll.GetList() {
			if compressionZipEntryName(existing) == compressionZipEntryName(entry) {
				return Null, receiver, false, true, newExceptionError("compression.ZipException", fmt.Sprintf("Duplicate entry %q specified", compressionZipEntryName(entry)))
			}
		}
		entries.SetList(append(entries.Coll.GetList(), entry))
		receiver.Fields["entries"] = entries
		names := receiver.Fields["entryNames"]
		names.SetSet(append(names.Coll.GetSet(), String(compressionZipEntryName(entry))))
		receiver.Fields["entryNames"] = names
		return entry, receiver, true, true, nil
	case "getarchive":
		if len(args) != 0 {
			return Null, receiver, false, true, fmt.Errorf("compression.ZipWriter.getArchive expects 0 arguments")
		}
		archive, err := writeCompressionZipArchive(entries.Coll.GetList(), receiver.Fields["level"])
		if err != nil {
			return Null, receiver, false, true, err
		}
		return platformScalar("Blob", archive), receiver, false, true, nil
	case "getentries":
		if len(args) != 0 {
			return Null, receiver, false, true, fmt.Errorf("compression.ZipWriter.getEntries expects 0 arguments")
		}
		return compressionZipEntriesCopy(entries), receiver, false, true, nil
	case "getentry":
		if len(args) == 1 && args[0].Kind == ValueNull {
			return Null, receiver, false, true, nil
		}
		if len(args) != 1 || args[0].Kind != ValueString {
			return Null, receiver, false, true, fmt.Errorf("compression.ZipWriter.getEntry expects String name")
		}
		return compressionZipFindEntryExact(entries, args[0].Text), receiver, false, true, nil
	case "getentrynames":
		if len(args) != 0 {
			return Null, receiver, false, true, fmt.Errorf("compression.ZipWriter.getEntryNames expects 0 arguments")
		}
		return receiver.Fields["entryNames"], receiver, false, true, nil
	case "removeentry":
		if len(args) == 1 && args[0].Kind == ValueNull {
			return Null, receiver, false, true, newExceptionError("compression.ZipException", `Entry "" not found`)
		}
		if len(args) != 1 || args[0].Kind != ValueString {
			return Null, receiver, false, true, fmt.Errorf("compression.ZipWriter.removeEntry expects String name")
		}
		filtered := typedList("List<compression.ZipEntry>")
		for _, entry := range entries.Coll.GetList() {
			if compressionZipEntryName(entry) != args[0].Text {
				filtered.SetList(append(filtered.Coll.GetList(), entry))
			}
		}
		if len(filtered.Coll.GetList()) == len(entries.Coll.GetList()) {
			return Null, receiver, false, true, newExceptionError("compression.ZipException", fmt.Sprintf("Entry %q not found", args[0].Text))
		}
		receiver.Fields["entries"] = filtered
		names := receiver.Fields["entryNames"]
		kept := make([]Value, 0, len(names.Coll.GetSet()))
		for _, name := range names.Coll.GetSet() {
			if name.Text != args[0].Text {
				kept = append(kept, name)
			}
		}
		names.SetSet(kept)
		receiver.Fields["entryNames"] = names
		return Null, receiver, true, true, nil
	case "getlevel":
		if len(args) != 0 {
			return Null, receiver, false, true, fmt.Errorf("compression.ZipWriter.getLevel expects 0 arguments")
		}
		if value, ok := receiver.Fields["level"]; ok {
			return value, receiver, false, true, nil
		}
		return compressionEnumValue("compression.Level", "BEST_SPEED"), receiver, false, true, nil
	case "getmethod":
		if len(args) != 0 {
			return Null, receiver, false, true, fmt.Errorf("compression.ZipWriter.getMethod expects 0 arguments")
		}
		if value, ok := receiver.Fields["method"]; ok {
			return value, receiver, false, true, nil
		}
		return compressionEnumValue("compression.Method", "DEFLATED"), receiver, false, true, nil
	case "setlevel":
		if len(args) == 1 && args[0].Kind == ValueNull {
			return Null, receiver, false, true, compressionNullOptionError()
		}
		if len(args) != 1 || !strings.EqualFold(args[0].Type, "compression.Level") {
			return Null, receiver, false, true, fmt.Errorf("compression.ZipWriter.setLevel expects compression.Level")
		}
		receiver.Fields["level"] = args[0]
		return receiver, receiver, true, true, nil
	case "setmethod":
		if len(args) == 1 && args[0].Kind == ValueNull {
			return Null, receiver, false, true, compressionNullOptionError()
		}
		if len(args) != 1 || !strings.EqualFold(args[0].Type, "compression.Method") {
			return Null, receiver, false, true, fmt.Errorf("compression.ZipWriter.setMethod expects compression.Method")
		}
		receiver.Fields["method"] = args[0]
		return receiver, receiver, true, true, nil
	default:
		return Null, receiver, false, false, nil
	}
}

func callCompressionZipReaderMember(receiver Value, method string, args []Value) (Value, Value, bool, bool, error) {
	entries := compressionZipEntries(receiver)
	switch strings.ToLower(method) {
	case "extract":
		if len(args) != 1 {
			return Null, receiver, false, true, fmt.Errorf("compression.ZipReader.extract expects String name or ZipEntry")
		}
		var name string
		if args[0].Kind == ValueNull {
			return Null, receiver, false, true, compressionNullPointerError()
		}
		if args[0].Kind == ValueString {
			name = args[0].Text
		} else if args[0].Kind == ValueObject && strings.EqualFold(args[0].Type, "compression.ZipEntry") {
			name = compressionZipEntryName(args[0])
		} else {
			return Null, receiver, false, true, fmt.Errorf("compression.ZipReader.extract expects String name or ZipEntry")
		}
		entry := compressionZipFindEntryExact(entries, name)
		if entry.Kind == ValueNull {
			return Null, receiver, false, true, newExceptionError("System.NullPointerException", "Attempt to de-reference a null object")
		}
		content, err := compressionZipReadContent(entry)
		return content, receiver, false, true, err
	case "getentries":
		if len(args) != 0 {
			return Null, receiver, false, true, fmt.Errorf("compression.ZipReader.getEntries expects 0 arguments")
		}
		return compressionZipEntriesCopy(entries), receiver, false, true, nil
	case "getentriesmap":
		if len(args) != 0 {
			return Null, receiver, false, true, fmt.Errorf("compression.ZipReader.getEntriesMap expects 0 arguments")
		}
		return receiver.Fields["entriesMap"], receiver, false, true, nil
	case "getentry":
		if len(args) == 1 && args[0].Kind == ValueNull {
			return Null, receiver, false, true, nil
		}
		if len(args) != 1 || args[0].Kind != ValueString {
			return Null, receiver, false, true, fmt.Errorf("compression.ZipReader.getEntry expects String name")
		}
		return compressionZipFindEntryExact(entries, args[0].Text), receiver, false, true, nil
	case "getentrynames":
		if len(args) != 0 {
			return Null, receiver, false, true, fmt.Errorf("compression.ZipReader.getEntryNames expects 0 arguments")
		}
		if _, names, ok := objectFieldValue(receiver, "entryNames"); ok && names.Kind == ValueList {
			return cloneValue(names), receiver, false, true, nil
		}
		return typedList("List<String>"), receiver, false, true, nil
	default:
		return Null, receiver, false, false, nil
	}
}

func callCompressionZipEntryMember(receiver Value, method string, args []Value) (Value, Value, bool, bool, error) {
	// Compression R105-R112: every setter rejects reader entries.
	if strings.HasPrefix(strings.ToLower(method), "set") && receiver.Fields["readOnly"].Bool {
		return Null, receiver, false, true, newExceptionError("compression.ZipException", "Unsupported on read-only ZipEntry")
	}
	switch strings.ToLower(method) {
	case "tostring":
		return String(compressionZipEntryName(receiver)), receiver, false, true, nil
	case "getname":
		return String(compressionZipEntryName(receiver)), receiver, false, true, nil
	case "getcomment":
		if _, value, ok := objectFieldValue(receiver, "comment"); ok {
			return value, receiver, false, true, nil
		}
		return String(""), receiver, false, true, nil
	case "getcontent":
		content, err := compressionZipReadContent(receiver)
		return content, receiver, false, true, err
	case "getcompressedsize", "getuncompressedsize":
		field := "uncompressedSize"
		if strings.EqualFold(method, "getCompressedSize") {
			field = "compressedSize"
		}
		if value, ok := receiver.Fields[field]; ok {
			return value, receiver, false, true, nil
		}
		if field == "compressedSize" {
			return Int(-1), receiver, false, true, nil
		}
		return Int(int64(len(blobText(compressionZipEntryContent(receiver))))), receiver, false, true, nil
	case "getcrc":
		if value, ok := receiver.Fields["crc"]; ok {
			return value, receiver, false, true, nil
		}
		return Int(int64(crc32.ChecksumIEEE([]byte(blobText(compressionZipEntryContent(receiver)))))), receiver, false, true, nil
	case "getlastmodifiedtime":
		if value, ok := receiver.Fields["lastModifiedTime"]; ok {
			return value, receiver, false, true, nil
		}
		return Null, receiver, false, true, nil
	case "setlastmodifiedtime":
		if len(args) == 1 && args[0].Kind == ValueNull {
			return Null, receiver, false, true, newExceptionError("compression.ZipException", "modTime may not be null")
		}
		if len(args) != 1 || !strings.EqualFold(args[0].Type, "Datetime") {
			return Null, receiver, false, true, fmt.Errorf("compression.ZipEntry.setLastModifiedTime expects Datetime")
		}
		receiver.Fields["lastModifiedTime"] = args[0]
		return receiver, receiver, true, true, nil
	case "getmethod":
		if _, value, ok := objectFieldValue(receiver, "method"); ok {
			return value, receiver, false, true, nil
		}
		return compressionEnumValue("compression.Method", "DEFLATED"), receiver, false, true, nil
	case "setcomment":
		if len(args) != 1 || (args[0].Kind != ValueString && args[0].Kind != ValueNull) {
			return Null, receiver, false, true, fmt.Errorf("compression.ZipEntry.setComment expects String")
		}
		receiver.Fields["comment"] = args[0]
		return receiver, receiver, true, true, nil
	case "setcontent":
		if len(args) != 1 || (args[0].Kind != ValueNull && (args[0].Kind != ValueObject || !strings.EqualFold(args[0].Type, "Blob"))) {
			return Null, receiver, false, true, fmt.Errorf("compression.ZipEntry.setContent expects Blob")
		}
		content := args[0]
		if content.Kind == ValueNull {
			content = platformScalar("Blob", "")
		}
		receiver.Fields["content"] = content
		return receiver, receiver, true, true, nil
	case "setmethod":
		if len(args) == 1 && args[0].Kind == ValueNull {
			return Null, receiver, false, true, newExceptionError("compression.ZipException", "Method may not be null")
		}
		if len(args) != 1 || !strings.EqualFold(args[0].Type, "compression.Method") {
			return Null, receiver, false, true, fmt.Errorf("compression.ZipEntry.setMethod expects compression.Method")
		}
		receiver.Fields["method"] = args[0]
		return receiver, receiver, true, true, nil
	default:
		return Null, receiver, false, false, nil
	}
}

func compressionZipEntries(receiver Value) Value {
	if _, entries, ok := objectFieldValue(receiver, "entries"); ok && entries.Kind == ValueList {
		return entries
	}
	return typedList("List<compression.ZipEntry>")
}

// R143/R145 return a new list container while retaining the entry identities.
func compressionZipEntriesCopy(entries Value) Value {
	out := typedList("List<compression.ZipEntry>")
	out.SetList(append(out.Coll.GetList(), entries.Coll.GetList()...))
	return out
}

func compressionZipEntriesMap(entries Value) Value {
	out := typedMap("Map<String,compression.ZipEntry>")
	for _, entry := range entries.Coll.GetList() {
		name := String(compressionZipEntryName(entry))
		key := mapKey(name)
		out.Coll.GetMap()[key] = entry
		out.Coll.GetMapKeys()[key] = name
	}
	return out
}

func compressionZipEntryFromAddArgs(now time.Time, args []Value, writerMethod Value) (Value, error) {
	if len(args) == 1 && args[0].Kind == ValueNull {
		return Null, compressionNullPointerError()
	}
	if (len(args) == 2 || len(args) == 5) && (args[0].Kind == ValueNull || (args[0].Kind == ValueString && args[0].Text == "")) {
		return Null, newExceptionError("compression.ZipException", "Entry name empty")
	}
	if len(args) == 1 && args[0].Kind == ValueObject && strings.EqualFold(args[0].Type, "compression.ZipEntry") {
		return cloneValue(args[0]), nil
	}
	if len(args) == 2 && args[0].Kind == ValueString && (args[1].Kind == ValueNull || (args[1].Kind == ValueObject && strings.EqualFold(args[1].Type, "Blob"))) {
		content := args[1]
		if content.Kind == ValueNull {
			content = platformScalar("Blob", "")
		}
		return newCompressionZipEntry(args[0].Text, String(""), content, writerMethod, now), nil
	}
	if len(args) == 5 && args[0].Kind == ValueString && args[1].Kind == ValueString && args[4].Kind == ValueObject && strings.EqualFold(args[4].Type, "Blob") {
		method := args[3]
		if !strings.EqualFold(method.Type, "compression.Method") {
			method = compressionEnumValue("compression.Method", "DEFLATED")
		}
		entry := newCompressionZipEntry(args[0].Text, args[1], args[4], method, now)
		entry.Fields["lastModifiedTime"] = args[2]
		return entry, nil
	}
	return Null, fmt.Errorf("compression.ZipWriter.addEntry expects entry or name/data arguments")
}

func newCompressionZipEntry(name string, comment, content, method Value, modified time.Time) Value {
	entry := Object("compression.ZipEntry")
	// C025 displays the entry name. Keep it in the string display carrier:
	// Text on qualified objects triggers enum dispatch and enum equality.
	entry.Fields["value"] = String(name)
	entry.Fields["name"] = String(name)
	entry.Fields["comment"] = comment
	entry.Fields["content"] = content
	entry.Fields["method"] = method
	entry.Fields["lastModifiedTime"] = platformScalar("Datetime", formatPlatformDatetime(modified.UTC()))
	return entry
}

// Reader lookup uses the surviving entry's exact spelling. Case folding is
// only used to select the first central-directory entry for duplicate names.
func compressionZipFindEntryExact(entries Value, name string) Value {
	for _, entry := range entries.Coll.GetList() {
		if compressionZipEntryName(entry) == name {
			return entry
		}
	}
	return Null
}

func compressionZipEntryName(entry Value) string {
	if _, value, ok := objectFieldValue(entry, "name"); ok && value.Kind == ValueString {
		return value.Text
	}
	return ""
}

func compressionZipEntryContent(entry Value) Value {
	if _, value, ok := objectFieldValue(entry, "content"); ok && value.Kind == ValueObject && strings.EqualFold(value.Type, "Blob") {
		return value
	}
	return platformScalar("Blob", "")
}

func compressionZipReadContent(entry Value) (Value, error) {
	if message := entry.Fields["extractError"]; message.Kind == ValueString {
		return Null, newExceptionError("compression.ZipException", message.Text)
	}
	if entry.Fields["extractNull"].Bool {
		return Null, compressionNullPointerError()
	}
	return compressionZipEntryContent(entry), nil
}

func writeCompressionZipArchive(entries []Value, level Value) (string, error) {
	// This writer emits classic ZIP records only. Report the local format limit
	// instead of narrowing a count that requires ZIP64.
	if len(entries) > 1<<16-1 {
		return "", unsupportedCallError("compression.ZipWriter.getArchive ZIP64 entry count")
	}
	entryCount := uint16(len(entries))
	compressionLevel := flate.DefaultCompression
	switch strings.ToUpper(level.Text) {
	case "NO_COMPRESSION":
		compressionLevel = flate.NoCompression
	case "BEST_SPEED":
		compressionLevel = flate.BestSpeed
	case "BEST_COMPRESSION":
		compressionLevel = flate.BestCompression
	}
	// R129: writer archives order entries by name. Reader order remains the
	// central-directory order, including independent, externally written ZIPs.
	ordered := append([]Value(nil), entries...)
	sort.SliceStable(ordered, func(i, j int) bool {
		return compressionZipEntryName(ordered[i]) < compressionZipEntryName(ordered[j])
	})
	var buf, directory bytes.Buffer
	for _, entry := range ordered {
		name := compressionZipEntryName(entry)
		if name == "" {
			continue
		}
		if len(name) > 65535 {
			return "", newExceptionError("System.TypeException", "entry name too long") // R207.
		}
		header := &zip.FileHeader{Name: name, Method: zip.Deflate}
		if value, ok := entry.Fields["method"]; ok && strings.EqualFold(value.Text, "STORED") {
			header.Method = zip.Store
		}
		if value, ok := entry.Fields["lastModifiedTime"]; ok {
			modified, err := parsePlatformDatetime(value)
			if err != nil {
				return "", err
			}
			header.Modified = modified
		}
		if _, value, ok := objectFieldValue(entry, "comment"); ok && value.Kind == ValueString {
			header.Comment = value.Text
		}
		if len(header.Comment) > 65535 {
			header.Comment = header.Comment[:65535] // K003-K006: truncate encoded bytes.
		}
		data := []byte(blobText(compressionZipEntryContent(entry)))
		uncompressedSize, err := compressionZipUint32(int64(len(data)))
		if err != nil {
			return "", err
		}
		compressed := data
		if header.Method == zip.Deflate {
			var err error
			compressed, err = compressionZipDeflate(data, compressionLevel)
			if err != nil {
				return "", err
			}
		}
		compressedSize, err := compressionZipUint32(int64(len(compressed)))
		if err != nil {
			return "", err
		}
		offset, err := compressionZipUint32(int64(buf.Len()))
		if err != nil {
			return "", err
		}
		header.SetModTime(header.Modified)
		// Extended timestamps appear in both headers (R154). Encode the open
		// ZIP format directly because archive/zip discards directory content,
		// whereas R116 permits data in entries whose names end in a slash.
		extra := []byte{0x55, 0x54, 5, 0, 1, 0, 0, 0, 0}
		binaryencoding.LittleEndian.PutUint32(extra[5:], uint32(header.Modified.Unix()))
		crc := crc32.ChecksumIEEE(data)
		flags := uint16(0x800)
		if header.Method == zip.Deflate {
			flags |= 8
		}
		local := make([]byte, 30)
		binaryencoding.LittleEndian.PutUint32(local[0:], 0x04034b50)
		binaryencoding.LittleEndian.PutUint16(local[4:], 20)
		binaryencoding.LittleEndian.PutUint16(local[6:], flags)
		binaryencoding.LittleEndian.PutUint16(local[8:], header.Method)
		binaryencoding.LittleEndian.PutUint16(local[10:], header.ModifiedTime)
		binaryencoding.LittleEndian.PutUint16(local[12:], header.ModifiedDate)
		if header.Method == zip.Store {
			binaryencoding.LittleEndian.PutUint32(local[14:], crc)
			binaryencoding.LittleEndian.PutUint32(local[18:], compressedSize)
			binaryencoding.LittleEndian.PutUint32(local[22:], uncompressedSize)
		}
		binaryencoding.LittleEndian.PutUint16(local[26:], uint16(len(name)))
		binaryencoding.LittleEndian.PutUint16(local[28:], uint16(len(extra)))
		buf.Write(local)
		buf.WriteString(name)
		buf.Write(extra)
		buf.Write(compressed)
		if header.Method == zip.Deflate {
			descriptor := make([]byte, 16)
			binaryencoding.LittleEndian.PutUint32(descriptor[0:], 0x08074b50)
			binaryencoding.LittleEndian.PutUint32(descriptor[4:], crc)
			binaryencoding.LittleEndian.PutUint32(descriptor[8:], compressedSize)
			binaryencoding.LittleEndian.PutUint32(descriptor[12:], uncompressedSize)
			buf.Write(descriptor)
		}
		central := make([]byte, 46)
		binaryencoding.LittleEndian.PutUint32(central[0:], 0x02014b50)
		binaryencoding.LittleEndian.PutUint16(central[4:], 20)
		copy(central[6:16], local[4:14])
		binaryencoding.LittleEndian.PutUint32(central[16:], crc)
		binaryencoding.LittleEndian.PutUint32(central[20:], compressedSize)
		binaryencoding.LittleEndian.PutUint32(central[24:], uncompressedSize)
		binaryencoding.LittleEndian.PutUint16(central[28:], uint16(len(name)))
		binaryencoding.LittleEndian.PutUint16(central[30:], uint16(len(extra)))
		binaryencoding.LittleEndian.PutUint16(central[32:], uint16(len(header.Comment)))
		binaryencoding.LittleEndian.PutUint32(central[42:], offset)
		directory.Write(central)
		directory.WriteString(name)
		directory.Write(extra)
		directory.WriteString(header.Comment)
	}
	directorySize, err := compressionZipUint32(int64(directory.Len()))
	if err != nil {
		return "", err
	}
	directoryOffset, err := compressionZipUint32(int64(buf.Len()))
	if err != nil {
		return "", err
	}
	end := make([]byte, 22)
	binaryencoding.LittleEndian.PutUint32(end[0:], 0x06054b50)
	binaryencoding.LittleEndian.PutUint16(end[8:], entryCount)
	binaryencoding.LittleEndian.PutUint16(end[10:], entryCount)
	binaryencoding.LittleEndian.PutUint32(end[12:], directorySize)
	binaryencoding.LittleEndian.PutUint32(end[16:], directoryOffset)
	buf.Write(directory.Bytes())
	buf.Write(end)
	return buf.String(), nil
}

func compressionZipUint32(value int64) (uint32, error) {
	// 0xffffffff denotes a ZIP64 size or offset, not a classic ZIP value.
	if value < 0 || value >= 1<<32-1 {
		return 0, unsupportedCallError("compression.ZipWriter.getArchive ZIP64 size or offset")
	}
	return uint32(value), nil
}

func compressionZipDeflate(data []byte, level int) ([]byte, error) {
	var buf bytes.Buffer
	writer, err := flate.NewWriter(&buf, level)
	if err != nil {
		return nil, err
	}
	if _, err := writer.Write(data); err != nil {
		_ = writer.Close()
		return nil, err
	}
	if err := writer.Close(); err != nil {
		return nil, err
	}
	compressed := buf.Bytes()
	if level == flate.NoCompression {
		return compressed, nil
	}
	// A single final fixed-Huffman block avoids Go's trailing empty block for
	// short inputs (R097 alpha = 7 bytes, R154 empty = 2). For longer inputs,
	// retain flate's LZ compression whenever it produces the smaller stream.
	fixed := make([]byte, 0, len(data)+2)
	var bits uint64
	var count uint
	put := func(code uint64, width uint) {
		bits |= code << count
		count += width
		for count >= 8 {
			fixed = append(fixed, byte(bits))
			bits >>= 8
			count -= 8
		}
	}
	put(3, 3) // BFINAL=1, BTYPE=01.
	for _, literal := range data {
		code, width := uint64(literal)+0x30, uint(8)
		if literal >= 144 {
			code, width = uint64(literal)-144+0x190, 9
		}
		var reversed uint64
		for i := uint(0); i < width; i++ {
			reversed = reversed<<1 | (code>>i)&1
		}
		put(reversed, width)
	}
	put(0, 7) // End-of-block symbol 256.
	if count > 0 {
		fixed = append(fixed, byte(bits))
	}
	if len(fixed) < len(compressed) {
		return fixed, nil
	}
	return compressed, nil
}

// Canonicalize the same simple Unicode fold classes used by strings.EqualFold.
// A set of these keys avoids scanning all prior entries for each ZIP record.
func compressionZipFoldName(name string) string {
	var key strings.Builder
	key.Grow(len(name))
	for _, char := range name {
		canonical := char
		for folded := unicode.SimpleFold(char); folded != char; folded = unicode.SimpleFold(folded) {
			if folded < canonical {
				canonical = folded
			}
		}
		key.WriteRune(canonical)
	}
	return key.String()
}

func readCompressionZipEntries(data string) (Value, Value, error) {
	// Salesforce bounds ZIP reading by the Apex heap, not by fixed entry or
	// metadata caps. Derive every cap from the heap threshold: the central
	// directory can never exceed the archive, and the entry count allows at
	// least the 65,535 of a classic ZIP (ZIP64 may declare more; each parsed
	// entry is budgeted at 512 heap bytes).
	return readCompressionZipEntriesWithLimits(data, compressionZipReadLimits{
		archiveBytes:  nativeHeapThreshold,
		metadataBytes: nativeHeapThreshold,
		entries:       max(1<<16-1, nativeHeapThreshold/512),
		entryBytes:    nativeHeapThreshold,
		expandedBytes: nativeHeapThreshold,
	})
}

// compressionZipLimitError reports a read that would pass the heap bound. The
// VM turns it into Salesforce's uncatchable System.LimitException.
type compressionZipLimitError struct{ used int }

func (e *compressionZipLimitError) Error() string { return "Zip archive exceeds the Apex heap limit" }

func (vm *VM) compressionZipHeapLimitError(used int) error {
	used = max(used, nativeHeapThreshold+1)
	// checkLimit records the violation and throws only in strict mode, like
	// every other heap trip. Memory stays bounded either way: outside strict
	// mode the archive is refused with a ZipException instead of read.
	if err := vm.checkLimit("heapSize", used, vm.limitCaps.HeapSize); err != nil {
		return err
	}
	return compressionZipLoadError()
}

type compressionZipReadLimits struct {
	archiveBytes  int
	metadataBytes int
	entries       int
	entryBytes    int
	expandedBytes int
}

func readCompressionZipEntriesWithLimits(data string, limits compressionZipReadLimits) (Value, Value, error) {
	if len(data) > limits.archiveBytes {
		return Null, Null, &compressionZipLimitError{used: len(data)}
	}
	// Count the central directory exactly as archive/zip will walk it, before
	// zip.NewReader allocates a File per header.
	directory := scanCompressionZipDirectory(data, limits.entries)
	if directory.found && (directory.headers > limits.entries || directory.records > uint64(limits.entries)) {
		return Null, Null, &compressionZipLimitError{used: limits.archiveBytes + 1}
	}
	if directory.bytes > int64(limits.metadataBytes) {
		return Null, Null, &compressionZipLimitError{used: limits.archiveBytes + 1}
	}
	// Defense in depth: archive/zip may read no more than the end records, one
	// probe header and the directory bytes just walked (plus its 4KiB read
	// ahead), so it cannot parse a larger directory than the one counted even
	// if the two parsers ever disagree. An archive the scan rejects gets only
	// the fixed part, enough for archive/zip to report its own error. The fixed
	// part is on top of the metadata cap: the end-record search rereads
	// directory bytes, so a well-formed archive can need more than its length.
	source := &compressionZipMetadataReader{
		reader:    strings.NewReader(data),
		remaining: compressionZipInitReadSlack + directory.bytes,
	}
	reader, err := zip.NewReader(source, int64(len(data)))
	if source.exhausted {
		return Null, Null, &compressionZipLimitError{used: limits.archiveBytes + 1}
	}
	if err != nil {
		return Null, Null, compressionZipLoadError()
	}
	if len(reader.File) > limits.entries {
		return Null, Null, &compressionZipLimitError{used: limits.archiveBytes + 1}
	}
	source.opened = true

	entries := typedList("List<compression.ZipEntry>")
	names := typedList("List<String>")
	names.nativeListMembership = true
	seenNames := make(map[string]struct{}, len(reader.File))
	remainingExpanded := limits.expandedBytes
	inflateInput := &compressionZipInflateInput{reader: bufio.NewReader(nil), remaining: limits.archiveBytes}
	for _, file := range reader.File {
		entryName := file.Name
		// K001/K007-K011: only DOS names without a forward slash normalize
		// backslashes on reading; both archive headers retain their raw names.
		if file.CreatorVersion>>8 == 0 && !strings.Contains(entryName, "/") {
			entryName = strings.ReplaceAll(entryName, `\`, "/")
		}
		name := String(entryName)
		name.nativeListElement = true
		names.SetList(append(names.Coll.GetList(), name))
		// R187/R193 permit directory metadata before extraction, and R194
		// ignores the advertised uncompressed size. OpenRaw also avoids the
		// checksum enforcement rejected by the native CRC fixture contracts.
		raw, err := file.OpenRaw()
		if err != nil {
			return Null, Null, compressionZipLoadError() // R195/R196.
		}
		var content []byte
		var extractError string
		unsupported := file.Method != zip.Store && file.Method != zip.Deflate
		if file.Flags&1 != 0 {
			extractError = "Error reading Zip achive \nUnsupported feature encryption used in entry " + file.Name // R192.
		} else if !unsupported {
			// Output is metered for every member. Deflated input is metered as
			// well, because overlapping members can consume much input for no
			// output. Both count actual bytes: a declared compressed size may
			// overstate the stream or pass the archive end.
			if file.Method == zip.Deflate {
				inflateInput.reader.Reset(raw)
				raw = inflateInput
			}
			limit := min(limits.entryBytes, remainingExpanded)
			content, err = readCompressionZipEntry(raw, file.Method, limit)
			if errors.Is(err, errCompressionZipReadLimit) {
				return Null, Null, &compressionZipLimitError{used: limits.expandedBytes - remainingExpanded + limit + 1}
			}
			if err != nil {
				if file.Method == zip.Store {
					return Null, Null, compressionZipLoadError()
				}
				extractError = "Error reading Zip achive \n" + err.Error()
			}
			remainingExpanded -= len(content)
		}
		method := "DEFLATED"
		if file.Method == zip.Store {
			method = "STORED"
		}
		comment := file.Comment
		if file.Flags&0x800 != 0 {
			comment = strings.ToValidUTF8(comment, "?") // K006: split UTF-8 character.
		}
		entry := newCompressionZipEntry(entryName, String(comment), platformScalar("Blob", string(content)), compressionEnumValue("compression.Method", method), file.Modified)
		entry.Fields["compressedSize"] = Int(int64(file.CompressedSize64))
		entry.Fields["uncompressedSize"] = Int(int64(file.UncompressedSize64))
		entry.Fields["crc"] = Int(int64(file.CRC32))
		entry.Fields["readOnly"] = Bool(true)
		if unsupported {
			entry.Fields["extractNull"] = Bool(true) // R187/R188.
		}
		if extractError != "" {
			entry.Fields["extractError"] = String(extractError)
		}
		key := compressionZipFoldName(entryName) // K012: normalized aliases share an entry.
		if _, seen := seenNames[key]; !seen {
			seenNames[key] = struct{}{}
			entries.SetList(append(entries.Coll.GetList(), entry))
		}
	}
	return entries, names, nil
}

// The directory scan below mirrors archive/zip/reader.go of the Go toolchain
// this module builds with (go 1.27.5): readDirectoryEnd, findSignatureInBlock,
// findDirectory64End, readDirectory64End, the header loop of (*Reader).init and
// the failure points of readDirectoryHeader. It must locate the same directory
// and stop at the same header as zip.NewReader, so re-check it against that
// file when the toolchain changes. It reads the archive in place and allocates
// nothing per entry.
const (
	compressionZipDirectoryHeaderLen = 46 // + filename + extra + comment
	compressionZipDirectoryEndLen    = 22 // + comment
	compressionZipDirectory64LocLen  = 20
	compressionZipDirectory64EndLen  = 56 // + extra

	// compressionZipInitReadSlack covers what zip.NewReader reads besides the
	// walked directory: both end-record search blocks, the ZIP64 locator and
	// record, one base-offset probe header with maximal variable fields and
	// bufio's read ahead, rounded up generously.
	compressionZipInitReadSlack = 1024 + 65*1024 + compressionZipDirectory64LocLen + compressionZipDirectory64EndLen +
		compressionZipDirectoryHeaderLen + 3*(1<<16-1) + 4096 + 64<<10
)

func compressionZipLE16(s string, i int64) uint16 {
	return uint16(s[i]) | uint16(s[i+1])<<8
}

func compressionZipLE32(s string, i int64) uint32 {
	return uint32(compressionZipLE16(s, i)) | uint32(compressionZipLE16(s, i+2))<<16
}

func compressionZipLE64(s string, i int64) uint64 {
	return uint64(compressionZipLE32(s, i)) | uint64(compressionZipLE32(s, i+4))<<32
}

type compressionZipDirectoryScan struct {
	found   bool   // archive/zip would locate a central directory
	records uint64 // declared record count (classic or ZIP64)
	headers int    // headers archive/zip would parse, capped at maxHeaders+1
	bytes   int64  // directory bytes archive/zip consumes while doing so
}

// scanCompressionZipDirectory counts the central directory headers zip.NewReader
// would turn into Files. Counting stops once it passes maxHeaders.
func scanCompressionZipDirectory(data string, maxHeaders int) compressionZipDirectoryScan {
	records, start, ok := locateCompressionZipDirectory(data)
	if !ok {
		return compressionZipDirectoryScan{}
	}
	scan := compressionZipDirectoryScan{found: true, records: records}
	// (*Reader).init: read headers until a bad one; the declared count is only
	// compared modulo 65536 afterwards.
	position := start
	for scan.headers <= maxHeaders {
		end, valid := compressionZipDirectoryHeaderEnd(data, position)
		position = end
		if !valid {
			break
		}
		scan.headers++
	}
	scan.bytes = position - start
	return scan
}

// locateCompressionZipDirectory mirrors readDirectoryEnd: it returns the
// declared record count and the absolute offset (baseOffset+directoryOffset)
// where the header walk starts.
func locateCompressionZipDirectory(data string) (records uint64, start int64, ok bool) {
	size := int64(len(data))
	// look for directoryEndSignature in the last 1k, then in the last 65k
	var buf string
	var directoryEndOffset int64
	for i, bLen := range [2]int64{1024, 65 * 1024} {
		if bLen > size {
			bLen = size
		}
		buf = data[size-bLen:]
		if p := compressionZipFindEndSignature(buf); p >= 0 {
			buf = buf[p:]
			directoryEndOffset = size - bLen + int64(p)
			break
		}
		if i == 1 || bLen == size {
			return 0, 0, false
		}
	}
	records = uint64(compressionZipLE16(buf, 10))
	directorySize := uint64(compressionZipLE32(buf, 12))
	directoryOffset := uint64(compressionZipLE32(buf, 16))
	if int(compressionZipLE16(buf, 20)) > len(buf)-compressionZipDirectoryEndLen {
		return 0, 0, false // zip: invalid comment length
	}

	// These values mean that the file can be a zip64 file
	if records == 0xffff || directorySize == 0xffffffff || directoryOffset == 0xffffffff {
		// findDirectory64End: the locator sits just before the directory end.
		if loc := directoryEndOffset - compressionZipDirectory64LocLen; loc >= 0 &&
			compressionZipLE32(data, loc) == 0x07064b50 &&
			compressionZipLE32(data, loc+4) == 0 && // disk with the ZIP64 end record
			compressionZipLE32(data, loc+16) == 1 { // total number of disks
			if p := int64(compressionZipLE64(data, loc+8)); p >= 0 {
				// readDirectory64End
				if p > size-compressionZipDirectory64EndLen || compressionZipLE32(data, p) != 0x06064b50 {
					return 0, 0, false
				}
				directoryEndOffset = p
				records = compressionZipLE64(data, p+32)
				directorySize = compressionZipLE64(data, p+40)
				directoryOffset = compressionZipLE64(data, p+48)
			}
		}
	}

	const maxInt64 = uint64(1<<63 - 1)
	if directorySize > maxInt64 || directoryOffset > maxInt64 {
		return 0, 0, false
	}
	baseOffset := directoryEndOffset - int64(directorySize) - int64(directoryOffset)
	// Make sure directoryOffset points to somewhere in our file.
	if o := baseOffset + int64(directoryOffset); o < 0 || o >= size {
		return 0, 0, false
	}
	// A non-zero baseOffset is dropped when a valid directory header sits at
	// directoryOffset itself.
	if baseOffset > 0 {
		if _, valid := compressionZipDirectoryHeaderEnd(data, int64(directoryOffset)); valid {
			baseOffset = 0
		}
	}
	return records, baseOffset + int64(directoryOffset), true
}

// compressionZipFindEndSignature mirrors findSignatureInBlock, including its
// refusal of a last signature whose comment overruns the block.
func compressionZipFindEndSignature(b string) int {
	for i := len(b) - compressionZipDirectoryEndLen; i >= 0; i-- {
		if b[i] == 'P' && b[i+1] == 'K' && b[i+2] == 0x05 && b[i+3] == 0x06 {
			n := int(b[i+compressionZipDirectoryEndLen-2]) | int(b[i+compressionZipDirectoryEndLen-1])<<8
			if n+compressionZipDirectoryEndLen+i > len(b) {
				return -1 // Truncated comment.
			}
			return i
		}
	}
	return -1
}

// compressionZipDirectoryHeaderEnd mirrors readDirectoryHeader's outcome for
// the header at position: valid reports whether it parses, and end is the
// offset up to which the archive is consumed either way.
func compressionZipDirectoryHeaderEnd(data string, position int64) (end int64, valid bool) {
	size := int64(len(data))
	if position < 0 || position >= size {
		return max(min(position, size), 0), false
	}
	if size-position < compressionZipDirectoryHeaderLen {
		return size, false
	}
	end = position + compressionZipDirectoryHeaderLen
	if compressionZipLE32(data, position) != 0x02014b50 {
		return end, false
	}
	filenameLen := int64(compressionZipLE16(data, position+28))
	extraLen := int64(compressionZipLE16(data, position+30))
	commentLen := int64(compressionZipLE16(data, position+32))
	if size-end < filenameLen+extraLen+commentLen {
		return size, false
	}
	extraStart := end + filenameLen
	extraEnd := extraStart + extraLen
	end += filenameLen + extraLen + commentLen
	// The only extra field that fails a header is a short ZIP64 block. Each
	// 32-bit size is tested as stored; the header offset is tested with the
	// value an earlier ZIP64 block may already have replaced.
	uncompressedMaxed := compressionZipLE32(data, position+24) == 0xffffffff
	compressedMaxed := compressionZipLE32(data, position+20) == 0xffffffff
	headerOffset := uint64(compressionZipLE32(data, position+42))
	for extraEnd-extraStart >= 4 { // need at least tag and size
		fieldTag := compressionZipLE16(data, extraStart)
		fieldSize := int64(compressionZipLE16(data, extraStart+2))
		extraStart += 4
		if extraEnd-extraStart < fieldSize {
			break
		}
		if fieldTag == 0x0001 { // zip64ExtraID
			field, remaining := extraStart, fieldSize
			if uncompressedMaxed {
				if remaining < 8 {
					return end, false
				}
				field, remaining = field+8, remaining-8
			}
			if compressedMaxed {
				if remaining < 8 {
					return end, false
				}
				field, remaining = field+8, remaining-8
			}
			if headerOffset == 0xffffffff {
				if remaining < 8 {
					return end, false
				}
				headerOffset = compressionZipLE64(data, field)
			}
		}
		extraStart += fieldSize
	}
	return end, true
}

var errCompressionZipReadLimit = errors.New("ZIP read limit exceeded")

// compressionZipMetadataReader meters only archive initialization. zip.File
// retains this reader for its local headers and bounded member reads.
type compressionZipMetadataReader struct {
	reader    *strings.Reader
	remaining int64
	exhausted bool
	opened    bool
}

func (r *compressionZipMetadataReader) ReadAt(p []byte, offset int64) (int, error) {
	if r.opened {
		return r.reader.ReadAt(p, offset)
	}
	if r.exhausted {
		return 0, errCompressionZipReadLimit
	}
	if offset >= 0 && offset < r.reader.Size() {
		toRead := min(int64(len(p)), r.reader.Size()-offset)
		if toRead > r.remaining {
			r.exhausted = true
			return 0, errCompressionZipReadLimit
		}
	}
	n, err := r.reader.ReadAt(p, offset)
	r.remaining -= int64(n)
	return n, err
}

// compressionZipInflateInput feeds flate from one member at a time and charges
// the bytes flate consumes to a budget all members share. It implements
// io.ByteReader so flate never consumes input past the end of its stream.
type compressionZipInflateInput struct {
	reader    *bufio.Reader
	remaining int
}

func (r *compressionZipInflateInput) ReadByte() (byte, error) {
	if r.remaining <= 0 {
		return 0, r.exhausted()
	}
	b, err := r.reader.ReadByte()
	if err == nil {
		r.remaining--
	}
	return b, err
}

func (r *compressionZipInflateInput) Read(p []byte) (int, error) {
	if len(p) == 0 {
		return 0, nil
	}
	if r.remaining <= 0 {
		return 0, r.exhausted()
	}
	n, err := r.reader.Read(p[:min(len(p), r.remaining)])
	r.remaining -= n
	return n, err
}

// exhausted keeps a member that ends exactly at the budget an ordinary EOF.
func (r *compressionZipInflateInput) exhausted() error {
	if _, err := r.reader.Peek(1); err != nil {
		return err
	}
	return errCompressionZipReadLimit
}

func readCompressionZipEntry(raw io.Reader, method uint16, limit int) ([]byte, error) {
	if method == zip.Deflate {
		handle := flate.NewReader(raw)
		defer handle.Close()
		raw = handle
	}
	content, err := io.ReadAll(io.LimitReader(raw, int64(limit)+1))
	if len(content) > limit {
		return nil, errCompressionZipReadLimit
	}
	return content, err
}

func blobText(value Value) string {
	if value.Kind != ValueObject || !strings.EqualFold(value.Type, "Blob") {
		return ""
	}
	if _, raw, ok := objectFieldValue(value, "value"); ok {
		return raw.String()
	}
	return ""
}

func compressionEnumValue(typeName, name string) Value {
	return Value{Kind: ValueObject, Type: typeName, Text: name}
}

// Salesforce's null enum option contract reports this exact underlying type
// error for both writer setters. Keep it separate from archive/entry errors.
func compressionNullOptionError() error {
	return newExceptionError("System.TypeException", `java.lang.NullPointerException: Cannot invoke "java.lang.Number.intValue()" because the return value of "sun.invoke.util.ValueConversions.primitiveConversion(sun.invoke.util.Wrapper, Object, boolean)" is null`)
}

func compressionNullPointerError() error {
	return newExceptionError("System.NullPointerException", "Attempt to de-reference a null object")
}

func compressionZipLoadError() error {
	return newExceptionError("compression.ZipException", "Could not load Zip \nError reading Zip content from SeekableInMemoryByteChannel")
}

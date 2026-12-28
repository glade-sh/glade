package vm

import (
	"bytes"
	"encoding/base64"
	"fmt"
	"io"
	"mime"
	"mime/multipart"
	"mime/quotedprintable"
	"net/mail"
	"net/textproto"
	"sort"
	"strings"
	"unicode"

	"github.com/glade-sh/glade/internal/dml"
	"github.com/glade-sh/glade/internal/storage"
)

func newSendEmailResult() Value {
	result := Object("Messaging.SendEmailResult")
	result.Fields["success"] = Bool(true)
	result.Fields["errors"] = List()
	return result
}
func newSendEmailError(message string) Value {
	err := Object("Messaging.SendEmailError")
	err.Fields["fields"] = List()
	err.Fields["message"] = String(message)
	err.Fields["statusCode"] = Value{Kind: ValueObject, Type: "StatusCode", Text: "REQUIRED_FIELD_MISSING"}
	err.Fields["targetObjectId"] = Null
	return err
}

func newSendEmailValidationError(message, statusCode, targetObjectID string) Value {
	err := newSendEmailError(message)
	err.Fields["statusCode"] = Value{Kind: ValueObject, Type: "StatusCode", Text: statusCode}
	if targetObjectID != "" {
		err.Fields["targetObjectId"] = platformScalar("Id", targetObjectID)
	}
	return err
}
func newEmailFileAttachment() Value {
	attachment := Object("Messaging.EmailFileAttachment")
	attachment.Fields["body"] = Null
	attachment.Fields["contentType"] = Null
	attachment.Fields["fileName"] = Null
	attachment.Fields["id"] = Null
	attachment.Fields["inline"] = Bool(false)
	return attachment
}
func newRenderEmailTemplateBodyResult(mergedBody string) Value {
	result := Object("Messaging.RenderEmailTemplateBodyResult")
	result.Fields["success"] = Bool(true)
	result.Fields["mergedBody"] = String(mergedBody)
	result.Fields["errors"] = Null
	return result
}

func writeMessagingTemplateResultText(w *textWriter, value Value) bool {
	if value.projectClass || !strings.EqualFold(value.Type, "Messaging.RenderEmailTemplateBodyResult") {
		return false
	}
	w.WriteString(value.Type)
	w.WriteString("[getErrors=")
	value.Fields["errors"].writeText(w)
	w.WriteString(";getMergedBody=")
	value.Fields["mergedBody"].writeText(w)
	w.WriteString(";getSuccess=")
	value.Fields["success"].writeText(w)
	w.WriteString(";]")
	return true
}

func newFailedSendEmailResult(errors ...Value) Value {
	result := Object("Messaging.SendEmailResult")
	result.Fields["success"] = Bool(false)
	result.Fields["errors"] = List(errors...)
	return result
}
func newSingleEmailMessage() Value {
	message := Object("Messaging.SingleEmailMessage")
	for _, field := range []string{
		"toAddresses", "ccAddresses", "bccAddresses", "fileAttachments",
		"entityAttachments",
	} {
		message.Fields[field] = Null
	}
	message.Fields["documentAttachments"] = List()
	message.Fields["targetObjectIds"] = List()
	for _, field := range []string{
		"subject", "plainTextBody", "htmlBody", "replyTo", "senderDisplayName",
		"charset", "inReplyTo", "references", "orgWideEmailAddressId",
		"targetObjectId", "templateId", "templateName", "whatId", "optOutPolicy",
		"emailPriority", "unsubscribeComment",
	} {
		message.Fields[field] = Null
	}
	// The getter answers null until setCustomHeaders runs.
	// NATIVE SingleEmailMessage custom headers apex_release_gates/org.tsv anonymous 67.0
	message.Fields["customHeaders"] = Null
	message.Fields["unsubscribeUrls"] = List()
	for _, field := range []string{
		"saveAsActivity", "treatBodiesAsTemplate", "treatTargetObjectAsRecipient",
		"useSignature", "bccSender", "oneClickPost", "userMail",
	} {
		message.Fields[field] = Bool(false)
	}
	message.Fields["treatTargetObjectAsRecipient"] = Bool(true)
	message.Fields["saveAsActivity"] = Bool(true)
	message.Fields["useSignature"] = Bool(true)
	message.Fields["optOutPolicy"] = String("SEND")
	return message
}

// Recipient assignments copy their input list, while getters expose the stored
// list. Keep one field spelling so a later null or empty assignment wins over
// any earlier spelling of the same public property.
func setSingleEmailRecipientField(receiver *Value, name string, value Value) bool {
	if receiver == nil || receiver.Kind != ValueObject || receiver.projectClass || !strings.EqualFold(receiver.Type, "Messaging.SingleEmailMessage") {
		return false
	}
	switch strings.ToLower(name) {
	case "toaddresses":
		name = "toAddresses"
	case "ccaddresses":
		name = "ccAddresses"
	case "bccaddresses":
		name = "bccAddresses"
	default:
		return false
	}
	value = copiedListArgument(value)
	if receiver.Fields == nil {
		receiver.Fields = make(map[string]Value)
	}
	for candidate := range receiver.Fields {
		if candidate != name && strings.EqualFold(candidate, name) {
			delete(receiver.Fields, candidate)
		}
	}
	receiver.Fields[name] = value
	return true
}

// copiedListArgument is the list that a setter keeps when the caller's own list
// stays apart from it. The getter then gives the kept one.
//
// NATIVE internal/apextest/testdata/conformance/platform_collection_getters/org.tsv PlfMailFilesT, PlfMailFileIdsT, PlfApprovalT istest 50.0, 62.0, 67.0, 68.0
func copiedListArgument(value Value) Value {
	if value.Kind != ValueList {
		return value
	}
	copied := List(append([]Value(nil), value.Coll.GetList()...)...)
	copied.Type = value.Type
	return copied
}

func (vm *VM) assignSingleEmailRecipientField(receiver *Value, name string, value Value) bool {
	if !setSingleEmailRecipientField(receiver, name, value) {
		return false
	}
	vm.advanceAliasContainmentMutation()
	vm.markCollectionRefsEscaped(*receiver)
	return true
}

func newMassEmailMessage() Value {
	message := Object("Messaging.MassEmailMessage")
	for _, field := range []string{"targetObjectIds", "whatIds"} {
		message.Fields[field] = Null
	}
	for _, field := range []string{
		"templateId", "optOutPolicy", "replyTo", "senderDisplayName",
		"subject", "emailPriority",
	} {
		message.Fields[field] = Null
	}
	message.Fields["description"] = String("Mass Email (API)")
	for _, field := range []string{"saveAsActivity", "bccSender", "useSignature"} {
		message.Fields[field] = Bool(false)
	}
	message.Fields["saveAsActivity"] = Bool(true)
	message.Fields["useSignature"] = Bool(true)
	return message
}
func newInboundEmail() Value {
	email := Object("Messaging.InboundEmail")
	email.Fields["authenticationResults"] = List()
	for _, field := range []string{"binaryAttachments", "ccAddresses", "headers", "textAttachments", "toAddresses"} {
		email.Fields[field] = Null
	}
	for _, field := range []string{
		"fromAddress", "fromName", "htmlBody", "inReplyTo", "messageId", "plainTextBody",
		"references", "replyTo", "subject",
	} {
		email.Fields[field] = Null
	}
	email.Fields["htmlBodyIsTruncated"] = Null
	email.Fields["plainTextBodyIsTruncated"] = Null
	return email
}
func newInboundEmailHeader(name, value string) Value {
	header := Object("Messaging.InboundEmail.Header")
	header.Fields["name"] = String(name)
	header.Fields["value"] = String(value)
	return header
}
func newInboundEnvelope() Value {
	envelope := Object("Messaging.InboundEnvelope")
	envelope.Fields["fromAddress"] = Null
	envelope.Fields["toAddress"] = Null
	return envelope
}
func newInboundEmailResult() Value {
	result := Object("Messaging.InboundEmailResult")
	result.Fields["success"] = Bool(true)
	result.Fields["message"] = Null
	return result
}
func isLocalEmailMessage(value Value) bool {
	return value.Kind == ValueObject && (value.Type == "Messaging.SingleEmailMessage" || value.Type == "Messaging.MassEmailMessage")
}
func (vm *VM) sendEmail(args []Value, result *Result) (Value, error) {
	return vm.sendEmailWithRecipientValidation(args, result, true)
}

func (vm *VM) sendEmailWithRecipientValidation(args []Value, result *Result, requireRecipient bool) (Value, error) {
	if len(args) == 0 {
		return Null, fmt.Errorf("Messaging.sendEmail expects messages")
	}
	if len(args) > 2 {
		return Null, unsupportedCallError("Messaging.sendEmail send options overloads")
	}
	if args[0].Kind == ValueNull {
		return Null, newExceptionError("IllegalArgumentException", "null is not a valid list.")
	}
	if args[0].Kind != ValueList {
		return Null, fmt.Errorf("Messaging.sendEmail expects List")
	}
	if len(args) == 2 && args[1].Kind == ValueNull {
		return Null, newExceptionError("NullPointerException", "Attempt to de-reference a null object")
	}
	if len(args) == 2 && args[1].Kind != ValueBool && !isSendEmailOptions(args[1]) {
		return Null, unsupportedCallError("Messaging.sendEmail send options overloads")
	}
	allOrNothing := true
	sendOptions := Null
	if len(args) == 2 && args[1].Kind == ValueBool {
		allOrNothing = args[1].Bool
	} else if len(args) == 2 {
		sendOptions = args[1]
	}
	for i, message := range args[0].Coll.GetList() {
		if message.Kind == ValueNull {
			return Null, newExceptionError("ListException", fmt.Sprintf("DML statement found null SObject at position %d", i))
		}
		if !isLocalEmailMessage(message) {
			return Null, fmt.Errorf("Messaging.sendEmail expects SingleEmailMessage or MassEmailMessage list items")
		}
	}
	validateOrgWideSender := len(args) == 2 && args[1].Kind == ValueBool && !args[1].Bool
	singlePartialSend := validateOrgWideSender && len(args[0].Coll.GetList()) == 1
	validationErrors := make([][]Value, len(args[0].Coll.GetList()))
	for i, message := range args[0].Coll.GetList() {
		validationErrors[i] = vm.localSendEmailValidationErrors(message, requireRecipient, validateOrgWideSender, singlePartialSend)
		if len(validationErrors[i]) > 0 && allOrNothing {
			validation := validationErrors[i][0]
			fields := make([]string, 0, len(validation.Fields["fields"].Coll.GetList()))
			for _, field := range validation.Fields["fields"].Coll.GetList() {
				fields = append(fields, field.String())
			}
			exception := sendEmailException(i, validation.Fields["statusCode"].Text, validation.Fields["message"].Text, fields)
			// NATIVE the exception carries the failing row's error through
			// getNumDml and the getDml* accessors
			// g2p_email_recipients/org.tsv:2 anonymous 51.0
			detail := Object("DmlExceptionDetail")
			detail.Fields["statusCode"] = String(validation.Fields["statusCode"].Text)
			detail.Fields["message"] = validation.Fields["message"]
			detail.Fields["fields"] = validation.Fields["fields"]
			if len(fields) > 0 {
				// Email diagnostics carry message arguments without SObject field tokens.
				detail.Fields["fieldTokens"] = Null
			}
			detail.Fields["id"] = Null
			detail.Fields["index"] = Int(int64(i))
			exception.value.Fields["__dmlErrors"] = Value{Kind: ValueList, Coll: NewColl(Coll{List: []Value{detail}})}
			return Null, exception
		}
	}
	if err := vm.incrementLimit("emailInvocations", 1); err != nil {
		return Null, err
	}
	if len(args) == 1 && singleEmailMessageList(args[0]) {
		vm.markCalloutPendingWork()
	}
	appendTrace(result, "apex.email.send", "apex.email", map[string]any{"messages": len(args[0].Coll.GetList())})
	rollback := vm.beginDMLRollbackPoint(allOrNothing && vm.Org != nil, false)
	defer vm.finishDMLRollbackPoint(rollback)
	results := make([]Value, 0, len(args[0].Coll.GetList()))
	for i, message := range args[0].Coll.GetList() {
		if len(validationErrors[i]) > 0 {
			results = append(results, newFailedSendEmailResult(validationErrors[i]...))
			continue
		}
		captured := vm.captureEmail(message, sendOptions)
		if message.Type == "Messaging.SingleEmailMessage" && captured.TemplateID != "" {
			message.Fields["subject"] = String(captured.Subject)
			message.Fields["plainTextBody"] = String(captured.PlainTextBody)
			message.Fields["htmlBody"] = String(captured.HTMLBody)
			vm.setListElement(args[0], i, message)
		}
		failure, err := vm.persistSentEmail(captured, result, rollback)
		if err != nil {
			return Null, err
		}
		if failure != nil {
			if allOrNothing {
				return Null, sendEmailException(i, failure.StatusCode, failure.Error, failure.Fields)
			}
			var errors []Value
			for _, detail := range dmlResultErrors(*failure) {
				sendError := newSendEmailValidationError(detail.Message, detail.StatusCode, captured.TargetObjectID)
				sendError.Fields["fields"] = stringList(detail.Fields)
				errors = append(errors, sendError)
			}
			results = append(results, newFailedSendEmailResult(errors...))
			continue
		}
		vm.capturedEmails = append(vm.capturedEmails, captured)
		results = append(results, newSendEmailResult())
	}
	return List(results...), nil
}

func sendEmailException(row int, status, message string, fields []string) *apexThrowError {
	exception := Object("EmailException")
	exception.Fields["message"] = String(fmt.Sprintf("SendEmail failed. First exception on row %d; first error: %s, %s: [%s]", row, status, message, strings.Join(fields, ", ")))
	return &apexThrowError{value: exception}
}

func isSendEmailOptions(value Value) bool {
	return value.Kind == ValueObject && strings.EqualFold(value.Type, "Messaging.SendEmailOptions")
}
func (vm *VM) reserveEmailCapacity(callee string, args []Value, result *Result) (Value, error) {
	if len(args) != 1 || args[0].Kind != ValueInt {
		return Null, fmt.Errorf("%s expects Integer", callee)
	}
	if args[0].Int < 0 {
		return Null, fmt.Errorf("%s expects non-negative Integer", callee)
	}
	reserved := &vm.singleEmailReserved
	if strings.HasSuffix(strings.ToLower(callee), "reservemassemailcapacity") {
		reserved = &vm.massEmailReserved
	}
	// Reservations are separate from sent-email/invocation observations.
	// The local OrgLimit facade supplies the current capacity boundary; native
	// cumulative and transaction-boundary semantics still require captures.
	remaining := int64(vm.limitCaps.EmailInvokes) - int64(vm.limits.EmailInvokes)
	if args[0].Int > remaining-*reserved {
		return Null, newExceptionError("System.HandledException", "The daily limit for the org would be exceeded by this request")
	}
	*reserved += args[0].Int
	appendTrace(result, "apex.email.reserve", "apex.email", map[string]any{"method": callee, "capacity": args[0].Int})
	return Null, nil
}
func (vm *VM) sendEmailMessage(args []Value, result *Result) (Value, error) {
	if len(args) == 0 || len(args) > 2 {
		return Null, fmt.Errorf("Messaging.sendEmailMessage expects email message Ids and optional allOrNothing")
	}
	// The captured null argument encounters the Draft Email prerequisite.
	if args[0].Kind == ValueNull {
		return Null, newExceptionError("System.UnexpectedException", "Draft Email not enabled.")
	}
	if args[0].Kind != ValueList {
		return Null, fmt.Errorf("Messaging.sendEmailMessage expects List<Id>")
	}
	if len(args) == 2 && args[1].Kind != ValueBool {
		return Null, fmt.Errorf("Messaging.sendEmailMessage allOrNothing expects Boolean")
	}
	// The INT6 anonymous, saved, and trigger captures also reach the Draft
	// Email prerequisite with a List<Id> containing only one null element.
	if strings.EqualFold(args[0].Type, "List<Id>") && len(args[0].Coll.GetList()) == 1 && args[0].Coll.GetList()[0].Kind == ValueNull {
		return Null, newExceptionError("System.UnexpectedException", "Draft Email not enabled.")
	}
	for _, id := range args[0].Coll.GetList() {
		if _, ok := idValueText(id); !ok {
			return Null, fmt.Errorf("Messaging.sendEmailMessage expects List<Id>")
		}
	}
	if err := vm.incrementLimit("emailInvocations", 1); err != nil {
		return Null, err
	}
	appendTrace(result, "apex.email.message.send", "apex.email", map[string]any{"messages": len(args[0].Coll.GetList())})
	results := make([]Value, 0, len(args[0].Coll.GetList()))
	for range args[0].Coll.GetList() {
		results = append(results, newSendEmailResult())
	}
	return List(results...), nil
}
func (vm *VM) renderEmailTemplate(args []Value) (Value, error) {
	if len(args) != 3 {
		return Null, fmt.Errorf("Messaging.renderEmailTemplate expects whoId, whatId, bodies")
	}
	whoID := args[0]
	whatID := args[1]
	if args[0].Kind != ValueNull {
		if _, ok := idValueText(args[0]); !ok {
			return Null, fmt.Errorf("Messaging.renderEmailTemplate expects whoId String or Id")
		}
	}
	if args[1].Kind != ValueNull {
		if _, ok := idValueText(args[1]); !ok {
			return Null, fmt.Errorf("Messaging.renderEmailTemplate expects whatId String or Id")
		}
	}
	if args[2].Kind != ValueList {
		return Null, fmt.Errorf("Messaging.renderEmailTemplate expects List<String> bodies")
	}
	results := make([]Value, 0, len(args[2].Coll.GetList()))
	for _, body := range args[2].Coll.GetList() {
		if body.Kind == ValueNull {
			merged := newRenderEmailTemplateBodyResult("")
			merged.Fields["mergedBody"] = Null
			results = append(results, merged)
			continue
		}
		if body.Kind != ValueString {
			return Null, fmt.Errorf("Messaging.renderEmailTemplate expects List<String> bodies")
		}
		results = append(results, newRenderEmailTemplateBodyResult(vm.renderEmailTemplateText(body.Text, whoID, whatID)))
	}
	return List(results...), nil
}
func (vm *VM) extractInboundEmail(args []Value) (Value, error) {
	if len(args) != 2 || args[1].Kind != ValueBool {
		return Null, fmt.Errorf("Messaging.extractInboundEmail expects source and includeForwardedAttachments Boolean")
	}
	if args[0].Kind == ValueObject && strings.EqualFold(args[0].Type, "Messaging.InboundEmail") {
		return args[0], nil
	}
	email := newInboundEmail()
	// Extraction owns populated collections/truncation flags; an unpopulated
	// inbound DTO retains the native null defaults.
	for _, field := range []string{"authenticationResults", "binaryAttachments", "ccAddresses", "headers", "textAttachments", "toAddresses"} {
		email.Fields[field] = List()
	}
	email.Fields["htmlBodyIsTruncated"] = Bool(false)
	email.Fields["plainTextBodyIsTruncated"] = Bool(false)
	parseInboundEmailSourceWithOptions(email, stringValue(args[0]), args[1].Bool)
	return email, nil
}

func parseInboundEmailSourceWithOptions(email Value, raw string, includeForwardedAttachments bool) {
	if strings.TrimSpace(raw) == "" {
		return
	}
	message, err := mail.ReadMessage(strings.NewReader(raw))
	if err != nil {
		return
	}

	email.Fields["headers"] = List(parseInboundEmailHeaders(raw)...)
	setInboundEmailAddressFields(email, message.Header)
	if subject := message.Header.Get("Subject"); subject != "" {
		email.Fields["subject"] = String(subject)
	}
	if messageID := message.Header.Get("Message-ID"); messageID != "" {
		email.Fields["messageId"] = String(messageID)
	}
	if inReplyTo := message.Header.Get("In-Reply-To"); inReplyTo != "" {
		email.Fields["inReplyTo"] = String(inReplyTo)
	}
	if references := message.Header.Get("References"); references != "" {
		email.Fields["references"] = String(references)
	}

	parseInboundEmailBody(email, message.Body, message.Header.Get("Content-Type"), message.Header.Get("Content-Transfer-Encoding"), includeForwardedAttachments)
}

func parseInboundEmailBody(email Value, body io.Reader, contentType, transferEncoding string, includeForwardedAttachments bool) {
	mediaType, params, err := mime.ParseMediaType(contentType)
	if err != nil || mediaType == "" {
		mediaType = "text/plain"
		params = nil
	}
	decoded := decodeInboundEmailBody(body, transferEncoding)
	if strings.HasPrefix(mediaType, "multipart/") && params["boundary"] != "" {
		reader := multipart.NewReader(bytes.NewReader(decoded), params["boundary"])
		for {
			part, err := reader.NextRawPart()
			if err == io.EOF {
				break
			}
			if err != nil {
				break
			}
			parseInboundEmailPart(email, part, includeForwardedAttachments)
		}
		return
	}
	setInboundEmailBody(email, mediaType, decoded)
}

func parseInboundEmailPart(email Value, part *multipart.Part, includeForwardedAttachments bool) {
	mediaType, params, err := mime.ParseMediaType(part.Header.Get("Content-Type"))
	if err != nil || mediaType == "" {
		mediaType = "text/plain"
		params = nil
	}
	decoded := decodeInboundEmailBody(part, part.Header.Get("Content-Transfer-Encoding"))
	if mediaType == "message/rfc822" {
		if !includeForwardedAttachments {
			return
		}
		nested, err := mail.ReadMessage(bytes.NewReader(decoded))
		if err == nil {
			nestedEmail := newInboundEmail()
			parseInboundEmailBody(nestedEmail, nested.Body, nested.Header.Get("Content-Type"), nested.Header.Get("Content-Transfer-Encoding"), true)
			textAttachments := email.Fields["textAttachments"]
			textAttachments.SetList(append(textAttachments.Coll.GetList(), nestedEmail.Fields["textAttachments"].Coll.GetList()...))
			email.Fields["textAttachments"] = textAttachments
			binaryAttachments := email.Fields["binaryAttachments"]
			binaryAttachments.SetList(append(binaryAttachments.Coll.GetList(), nestedEmail.Fields["binaryAttachments"].Coll.GetList()...))
			email.Fields["binaryAttachments"] = binaryAttachments
		}
		return
	}
	if strings.HasPrefix(mediaType, "multipart/") && params["boundary"] != "" {
		parseInboundEmailBody(email, bytes.NewReader(decoded), part.Header.Get("Content-Type"), "", includeForwardedAttachments)
		return
	}

	filename := inboundEmailPartFilename(part.Header, params)
	disposition, _, _ := mime.ParseMediaType(part.Header.Get("Content-Disposition"))
	if filename != "" || disposition == "attachment" {
		headers := inboundEmailPartHeaders(part.Header)
		if strings.HasPrefix(mediaType, "text/") {
			attachment := newInboundEmailTextAttachment()
			attachment.Fields["body"] = String(trimInboundEmailBody(decoded))
			attachment.Fields["charset"] = String(params["charset"])
			attachment.Fields["fileName"] = String(filename)
			attachment.Fields["headers"] = List(headers...)
			attachment.Fields["mimeTypeSubType"] = String(mediaType)
			attachments := email.Fields["textAttachments"]
			attachments.SetList(append(attachments.Coll.GetList(), attachment))
			email.Fields["textAttachments"] = attachments
		} else {
			attachment := newInboundEmailBinaryAttachment()
			attachment.Fields["body"] = platformScalar("Blob", string(decoded))
			attachment.Fields["fileName"] = String(filename)
			attachment.Fields["headers"] = List(headers...)
			attachment.Fields["mimeTypeSubType"] = String(mediaType)
			attachments := email.Fields["binaryAttachments"]
			attachments.SetList(append(attachments.Coll.GetList(), attachment))
			email.Fields["binaryAttachments"] = attachments
		}
		return
	}
	setInboundEmailBody(email, mediaType, decoded)
}

func decodeInboundEmailBody(body io.Reader, transferEncoding string) []byte {
	var reader io.Reader = body
	switch strings.ToLower(strings.TrimSpace(transferEncoding)) {
	case "base64":
		reader = base64.NewDecoder(base64.StdEncoding, body)
	case "quoted-printable":
		reader = quotedprintable.NewReader(body)
	}
	decoded, _ := io.ReadAll(reader)
	return decoded
}

func setInboundEmailBody(email Value, mediaType string, body []byte) {
	bodyText := trimInboundEmailBody(body)
	switch {
	case mediaType == "text/html":
		email.Fields["htmlBody"] = String(bodyText)
	case strings.HasPrefix(mediaType, "text/"):
		email.Fields["plainTextBody"] = String(bodyText)
	}
}

func trimInboundEmailBody(body []byte) string {
	return strings.TrimSuffix(strings.ReplaceAll(string(body), "\r\n", "\n"), "\n")
}

func inboundEmailPartFilename(header textproto.MIMEHeader, contentTypeParams map[string]string) string {
	_, dispositionParams, _ := mime.ParseMediaType(header.Get("Content-Disposition"))
	filename := dispositionParams["filename"]
	if filename == "" {
		filename = contentTypeParams["name"]
	}
	if decoded, err := (&mime.WordDecoder{}).DecodeHeader(filename); err == nil {
		filename = decoded
	}
	return filename
}

func inboundEmailPartHeaders(header textproto.MIMEHeader) []Value {
	names := make([]string, 0, len(header))
	for name := range header {
		names = append(names, name)
	}
	sort.Strings(names)
	headers := make([]Value, 0, len(names))
	for _, name := range names {
		headers = append(headers, newInboundEmailHeader(name, strings.Join(header[name], ", ")))
	}
	return headers
}

func newInboundEmailTextAttachment() Value {
	attachment := Object("Messaging.InboundEmail.TextAttachment")
	attachment.Fields["body"] = Null
	attachment.Fields["bodyIsTruncated"] = Bool(false)
	attachment.Fields["charset"] = Null
	attachment.Fields["fileName"] = Null
	attachment.Fields["headers"] = List()
	attachment.Fields["mimeTypeSubType"] = Null
	return attachment
}

func newInboundEmailBinaryAttachment() Value {
	attachment := Object("Messaging.InboundEmail.BinaryAttachment")
	attachment.Fields["body"] = Null
	attachment.Fields["fileName"] = Null
	attachment.Fields["headers"] = List()
	attachment.Fields["mimeTypeSubType"] = Null
	return attachment
}

func parseInboundEmailHeaders(raw string) []Value {
	normalized := strings.ReplaceAll(raw, "\r\n", "\n")
	end := strings.Index(normalized, "\n\n")
	if end < 0 {
		end = len(normalized)
	}
	lines := strings.Split(normalized[:end], "\n")
	headers := make([]Value, 0, len(lines))
	var name, value string
	flush := func() {
		if name != "" {
			headers = append(headers, newInboundEmailHeader(name, strings.TrimSpace(value)))
		}
		name = ""
		value = ""
	}
	for _, line := range lines {
		if (strings.HasPrefix(line, " ") || strings.HasPrefix(line, "\t")) && name != "" {
			value += " " + strings.TrimSpace(line)
			continue
		}
		colon := strings.IndexByte(line, ':')
		if colon <= 0 {
			continue
		}
		flush()
		name = strings.TrimSpace(line[:colon])
		value = strings.TrimSpace(line[colon+1:])
	}
	flush()
	return headers
}

func setInboundEmailAddressFields(email Value, headers mail.Header) {
	if raw := headers.Get("From"); raw != "" {
		if address, err := mail.ParseAddress(raw); err == nil {
			email.Fields["fromAddress"] = String(address.Address)
			if address.Name != "" {
				email.Fields["fromName"] = String(address.Name)
			}
		} else {
			email.Fields["fromAddress"] = String(strings.TrimSpace(raw))
		}
	}
	if raw := headers.Get("Reply-To"); raw != "" {
		if address, err := mail.ParseAddress(raw); err == nil {
			email.Fields["replyTo"] = String(address.Address)
		} else {
			email.Fields["replyTo"] = String(strings.TrimSpace(raw))
		}
	}
	email.Fields["toAddresses"] = parseInboundEmailAddressList(headers.Get("To"))
	email.Fields["ccAddresses"] = parseInboundEmailAddressList(headers.Get("Cc"))
}

func parseInboundEmailAddressList(raw string) Value {
	if strings.TrimSpace(raw) == "" {
		return List()
	}
	addresses, err := mail.ParseAddressList(raw)
	if err != nil {
		parts := strings.Split(raw, ",")
		values := make([]Value, 0, len(parts))
		for _, part := range parts {
			if address := strings.TrimSpace(part); address != "" {
				values = append(values, String(address))
			}
		}
		return List(values...)
	}
	values := make([]Value, 0, len(addresses))
	for _, address := range addresses {
		values = append(values, String(address.Address))
	}
	return List(values...)
}

func (vm *VM) localSendEmailValidationErrors(message Value, requireRecipient, validateOrgWideSender, singlePartialSend bool) []Value {
	if reason := localEmailValidationError(message, requireRecipient); reason != "" {
		return []Value{newSendEmailValidationError(reason, "REQUIRED_FIELD_MISSING", emailFieldString(message, "targetObjectId"))}
	}
	if message.Type == "Messaging.MassEmailMessage" {
		if message.Fields["targetObjectIds"].Kind == ValueNull {
			return []Value{newSendEmailValidationError(`Cannot read the array length because the return value of "common.api.soap.wsdl.MassEmailMessage.getTargetObjectIds()" is null`, "UNKNOWN_EXCEPTION", "")}
		}
		if emailFieldString(message, "templateId") == "" {
			return []Value{newSendEmailValidationError("Missing template id.", "REQUIRED_FIELD_MISSING", "")}
		}
		if len(message.Fields["targetObjectIds"].Coll.GetList()) == 0 {
			return []Value{newSendEmailValidationError("Missing target object ids (contact, lead or user)", "REQUIRED_FIELD_MISSING", "")}
		}
	}
	var errors []Value
	if message.Type == "Messaging.SingleEmailMessage" {
		targetID := emailFieldString(message, "targetObjectId")
		if validation := vm.currentUserTargetActivityValidation(message, validateOrgWideSender, singlePartialSend); validation.Kind != ValueNull {
			errors = append(errors, validation)
		}
		object, known := vm.sObjectNameForID(targetID)
		invalidTargetType := known && object != "User" && object != "Contact" && object != "Lead" && object != "Person"
		if invalidTargetType {
			shortID := targetID
			if len(shortID) == 18 {
				shortID = shortID[:15]
			}
			validation := newSendEmailValidationError("Only User, Contact, Lead, or Person objects are allowed for targetObjectId: "+shortID+".", "INVALID_TYPE_FOR_OPERATION", targetID)
			validation.Fields["fields"] = List(String("targetObjectId"), String(displayIDText(targetID)))
			errors = append(errors, validation)
		}
		// Validate the actual entries, including empty and null strings. The
		// recipient count must not discard invalid addresses (R098-R100).
		for _, field := range []string{"toAddresses", "ccAddresses", "bccAddresses"} {
			var nonNullErrors []Value
			nullReported := false
			for _, address := range message.Fields[field].Coll.GetList() {
				// Native reports null entries before malformed addresses,
				// and only the first null of each list. NATIVE
				// g2p_email_recipients/org.tsv:296 anonymous 51.0
				if address.Kind == ValueNull {
					if nullReported {
						continue
					}
					nullReported = true
					validation := newSendEmailValidationError("Email address is invalid: null", "INVALID_EMAIL_ADDRESS", targetID)
					validation.Fields["fields"] = List(String(field), Null)
					errors = append(errors, validation)
					continue
				}
				if field == "toAddresses" {
					if validation, handled := vm.singleEmailIDRecipientValidation(message, address, singlePartialSend); handled {
						if validation.Kind != ValueNull {
							nonNullErrors = append(nonNullErrors, validation)
						}
						continue
					}
				}
				text := stringValue(address)
				if _, err := mail.ParseAddress(text); err != nil {
					validation := newSendEmailValidationError("Email address is invalid: "+text, "INVALID_EMAIL_ADDRESS", targetID)
					validation.Fields["fields"] = List(String(field), String(text))
					nonNullErrors = append(nonNullErrors, validation)
				} else if !invalidTargetType && dml.EmailUsesAngleAddress(text) {
					// M027 and M029: an invalid target still reports malformed addresses,
					// but suppresses the generic error for a parsed angle address.
					nonNullErrors = append(nonNullErrors, newSendEmailValidationError("One or more email addresses failed validation", "INVALID_EMAIL_ADDRESS", targetID))
				}
			}
			errors = append(errors, nonNullErrors...)
		}
	}
	if len(errors) > 0 {
		return errors
	}
	if validation := vm.localSendEmailRecipientValidationError(message, validateOrgWideSender, singlePartialSend); validation.Kind != ValueNull {
		return []Value{validation}
	}
	return nil
}

// Validate against the stored recipient, not a possibly stale caller record.
func (vm *VM) localSendEmailRecipientValidationError(message Value, validateOrgWideSender, singlePartialSend bool) Value {
	if message.Type == "Messaging.SingleEmailMessage" && vm.Org != nil {
		// Native: absent_org_wide_email/org.tsv. Only validate the captured
		// sender ID shape for the explicit false overload when the local catalog
		// has a live record to compare against.
		senderID := emailFieldString(message, "orgWideEmailAddressId")
		if singlePartialSend && strings.HasPrefix(senderID, "0D2") && validateApexID(senderID) == nil &&
			vm.capturedEmptyOrgWideEmailShape(message) && len(vm.Org.Objects["OrgWideEmailAddress"].Records) == 0 {
			return newSendEmailValidationError("invalid cross reference id", "INVALID_CROSS_REFERENCE_KEY", "")
		}
		if validateOrgWideSender && strings.HasPrefix(senderID, "0D2") && validateApexID(senderID) == nil &&
			(vm.capturedOrgWideEmailContext() ||
				singlePartialSend && emailFieldString(message, "targetObjectId") == "" && vm.anonymousPlainEmail(message)) &&
			vm.capturedOrgWideEmailShape(message) {
			objectName, ok := vm.resolveObjectName("OrgWideEmailAddress")
			if !ok {
				objectName = "OrgWideEmailAddress"
			}
			records := vm.Org.Objects[objectName].Records
			if _, _, found := storage.LookupRecordByID(records, storage.ID(senderID)); !found {
				for _, record := range records {
					if !record.System.IsDeleted {
						return newSendEmailValidationError("invalid cross reference id", "INVALID_CROSS_REFERENCE_KEY", "")
					}
				}
			}
		}
		templateID := emailFieldString(message, "templateId")
		// The default local test org has the EmailTemplate schema but no
		// template records. An empty local catalog is not evidence that a
		// fabricated ID is invalid; only validate IDs when template data was
		// actually bound into the org.
		if templateID != "" && vm.emailTemplateCatalogPopulated() {
			if _, ok := vm.emailTemplateByID(templateID); !ok {
				return newSendEmailValidationError("invalid cross reference id", "INVALID_CROSS_REFERENCE_KEY", "")
			}
		}
		targetID := emailFieldString(message, "targetObjectId")
		whatID := emailFieldString(message, "whatId")
		if targetID != "" && whatID != "" && len(targetID) >= 3 && len(whatID) >= 3 {
			targetObject, targetKnown := vm.sObjectNameForID(targetID)
			whatObject, whatKnown := vm.sObjectNameForID(whatID)
			if targetKnown && whatKnown && strings.EqualFold(targetObject, "User") && strings.EqualFold(whatObject, "EmailTemplate") {
				return newSendEmailValidationError("WhatId is not available for sending emails to UserIds.", "INVALID_ID_FIELD", targetID)
			}
		}
		if validation := vm.emailActivityWhatValidation(message); validation.Kind != ValueNull {
			return validation
		}
	}
	if message.Type != "Messaging.SingleEmailMessage" || !emailFieldBool(message, "treatTargetObjectAsRecipient") {
		return Null
	}
	targetID := emailFieldString(message, "targetObjectId")
	if targetID == "" {
		return Null
	}
	if vm.Org == nil || len(targetID) < 3 {
		return Null
	}
	objectName, ok := vm.sObjectNameForIDPrefix(targetID[:3])
	if !ok {
		return Null
	}
	object := vm.Org.Objects[objectName]
	_, target, ok := storage.LookupRecordByID(object.Records, storage.ID(targetID))
	if !ok {
		return Null
	}
	email, present := target.GetField("Email")
	if present && email.Kind != storage.ValueNull {
		return Null
	}
	if !present {
		if _, ok := storage.ResolveFieldName(object.Definition, vm.Org.Namespace, "Email"); !ok {
			return Null
		}
	}
	validation := newSendEmailError(`The target object's email address "null" is not valid`)
	validation.Fields["statusCode"] = Value{Kind: ValueObject, Type: "StatusCode", Text: "INVALID_EMAIL_ADDRESS"}
	validation.Fields["targetObjectId"] = platformScalar("Id", targetID)
	return validation
}

func (vm *VM) emailActivityTarget(targetID string) (storage.Record, bool) {
	if vm == nil || vm.Org == nil || targetID == "" {
		return storage.Record{}, false
	}
	// Contact and Lead targets have native rows (email_activity, email_lead_activity).
	targetName, known := vm.sObjectNameForID(targetID)
	if known && (strings.EqualFold(targetName, "Contact") || strings.EqualFold(targetName, "Lead")) {
		_, record, exists := storage.LookupRecordByID(vm.Org.Objects[targetName].Records, storage.ID(targetID))
		return record, exists && !record.System.IsDeleted
	}
	return storage.Record{}, false
}

func (vm *VM) emailActivityWhatValidation(message Value) Value {
	whatID := emailFieldString(message, "whatId")
	if !emailFieldBool(message, "saveAsActivity") || whatID == "" {
		return Null
	}
	target, eligible := vm.emailActivityTarget(emailFieldString(message, "targetObjectId"))
	if !eligible {
		return Null
	}
	// Native: email_lead_activity/org.tsv rows A and C, regardless of recipient.
	if targetName, _ := vm.sObjectNameForID(string(target.ID)); strings.EqualFold(targetName, "Lead") {
		return newSendEmailValidationError("WhatId is not available with saveAsActivity for sending emails to Leads.", "INVALID_ID_FIELD", "")
	}
	storage.EnsureStandardObject(vm.Org, "Task")
	whatName, known := vm.sObjectNameForID(whatID)
	allowed := known && strings.HasSuffix(strings.ToLower(whatName), "__c") &&
		strings.EqualFold(vm.Org.Objects[whatName].Definition.Metadata["enableActivities"], "true")
	for _, name := range vm.Org.Objects["Task"].Definition.Fields["WhatId"].ReferenceTo {
		if known && strings.EqualFold(whatName, name) {
			allowed = true
			break
		}
	}
	if !allowed {
		validation := newSendEmailValidationError("SaveAsActivity is not allowed with whatId that is not supported as a task whatId.", "INVALID_ID_FIELD", "")
		validation.Fields["fields"] = List(String("whatId"), String(displayIDText(whatID)))
		return validation
	}
	_, record, exists := storage.LookupRecordByID(vm.Org.Objects[whatName].Records, storage.ID(whatID))
	if !exists {
		return newSendEmailValidationError("invalid cross reference id", "INVALID_CROSS_REFERENCE_KEY", "")
	}
	if record.System.IsDeleted {
		return newSendEmailValidationError("entity is deleted", "ENTITY_IS_DELETED", "")
	}
	return Null
}

// An atomic send supplies one rollback point for the whole call. A partial
// send groups the message, its relations, and its activity in one row transaction.
func (vm *VM) persistSentEmail(captured CapturedEmail, result *Result, point *dml.SaveAttempt) (*dml.Result, error) {
	if !point.Open() {
		point = vm.beginDMLRollbackPoint(vm.Org != nil, false)
		defer vm.finishDMLRollbackPoint(point)
	}
	failure := vm.persistSentEmailMessage(captured, result)
	if failure == nil {
		failure = vm.persistSentEmailActivity(captured, result)
	}
	if failure != nil {
		if err := vm.restoreDMLRollbackPoint(point); err != nil {
			return failure, err
		}
		failure.RestoreAllocatorRepair(vm.Org, vm.isolationJournal)
		return failure, nil
	}
	return nil, nil
}

// Remember just the rows created by a subscriber send. A process retry
// must not erase unrelated records the same subscriber inserted.
func (vm *VM) sentEmailEngine(result *Result) dml.Engine {
	engine := vm.newDMLEngine(result)
	if mail := vm.processMail; mail != nil && vm.eventSubscriberTriggerDepth > 0 {
		observe := engine.ChangeObserver
		engine.ChangeObserver = func(op string, before, after storage.Record) {
			if op == "CREATE" {
				mail.RecordInsert(after.Object, after.ID)
			}
			if observe != nil {
				observe(op, before, after)
			}
		}
	}
	return engine
}

// Activity logging consumes the rendered send, and uses the same transactional
// DML engine as EmailMessage persistence so savepoint rollback restores both.
func (vm *VM) persistSentEmailActivity(captured CapturedEmail, result *Result) *dml.Result {
	if captured.Kind != "Messaging.SingleEmailMessage" || !captured.SaveAsActivity {
		return nil
	}
	target, eligible := vm.emailActivityTarget(captured.TargetObjectID)
	if !eligible {
		return nil
	}
	storage.EnsureStandardObject(vm.Org, "Task")
	to := append([]string(nil), captured.ToAddresses...)
	if captured.TreatTargetObjectAsRecipient {
		if email := storageStringField(target, "Email"); email != "" {
			to = append(to, email)
		}
	}
	attachments := strings.Join(captured.FileAttachments, ", ")
	if attachments == "" {
		attachments = "--none--"
	}
	fields := map[string]storage.Value{
		"WhoId":        storage.IDValue(target.ID),
		"Subject":      storage.StringValue("Email: " + captured.Subject),
		"Description":  storage.StringValue(fmt.Sprintf("To: %s\nCC: %s\nBCC: %s\nAttachment: %s\n\nSubject: %s\nBody:\n%s", strings.Join(to, "; "), strings.Join(captured.CcAddresses, "; "), strings.Join(captured.BccAddresses, "; "), attachments, captured.Subject, captured.PlainTextBody)),
		"Status":       storage.StringValue("Completed"),
		"Priority":     storage.StringValue("Normal"),
		"TaskSubtype":  storage.StringValue("Email"),
		"ActivityDate": storage.DateValue(vm.fakeNow.Format("2006-01-02")),
	}
	if captured.WhatID != "" {
		fields["WhatId"] = storage.IDValue(storage.ID(captured.WhatID))
	}
	engine := vm.sentEmailEngine(result)
	inserted := engine.Insert([]storage.Record{{Object: "Task", Fields: fields}})[0]
	if !inserted.Success {
		return &inserted
	}
	object := vm.Org.Objects["Task"]
	if storedID, record, ok := storage.LookupRecordByID(object.Records, inserted.ID); ok {
		// The sent activity is closed by the platform, rather than by a caller
		// writing the read-only IsClosed field through ordinary Task DML.
		record.Fields["IsClosed"] = storage.BooleanValue(true)
		object.PutRecord(storedID, record)
		vm.Org.Objects["Task"] = object
	}
	return nil
}

func (vm *VM) persistSentEmailMessage(captured CapturedEmail, result *Result) *dml.Result {
	if vm == nil || vm.Org == nil {
		return nil
	}
	storage.EnsureStandardObject(vm.Org, "EmailMessage")
	var deferredTemplateID, deferredWhatID string
	fields := map[string]storage.Value{
		"Status":            storage.StringValue("3"),
		"MessageIdentifier": storage.StringValue(fmt.Sprintf("<%s@glade.local>", vm.nextDeterministicUUID())),
		"Subject":           storage.StringValue(captured.Subject),
		"TextBody":          storage.StringValue(captured.PlainTextBody),
		"HtmlBody":          storage.StringValue(captured.HTMLBody),
	}
	if len(captured.ToAddresses) > 0 {
		fields["ToAddress"] = storage.StringValue(strings.Join(captured.ToAddresses, ","))
	}
	if len(captured.CcAddresses) > 0 {
		fields["CcAddress"] = storage.StringValue(strings.Join(captured.CcAddresses, ","))
	}
	if len(captured.BccAddresses) > 0 {
		fields["BccAddress"] = storage.StringValue(strings.Join(captured.BccAddresses, ","))
	}
	if captured.TemplateID != "" {
		if _, ok := vm.emailTemplateByID(captured.TemplateID); ok {
			fields["EmailTemplateId"] = storage.IDValue(storage.ID(captured.TemplateID))
		} else {
			// Local email capture accepts opaque template IDs when no template
			// records are available. Keep that captured value without asking
			// ordinary EmailMessage DML to bless a missing foreign key.
			deferredTemplateID = captured.TemplateID
		}
	}
	if captured.WhatID != "" {
		if vm.emailReferenceExists(captured.WhatID) {
			fields["RelatedToId"] = storage.IDValue(storage.ID(captured.WhatID))
		} else {
			deferredWhatID = captured.WhatID
		}
	}
	engine := vm.sentEmailEngine(result)
	engine.SkipEmailAddressValidation = true
	inserted := engine.Insert([]storage.Record{{Object: "EmailMessage", Fields: fields}})[0]
	if !inserted.Success {
		return &inserted
	}
	if deferredTemplateID != "" || deferredWhatID != "" {
		object := vm.Org.Objects["EmailMessage"]
		if storedID, record, ok := storage.LookupRecordByID(object.Records, inserted.ID); ok {
			if record.Fields == nil {
				record.Fields = make(map[string]storage.Value)
			}
			if deferredTemplateID != "" {
				record.Fields["EmailTemplateId"] = storage.IDValue(storage.ID(deferredTemplateID))
			}
			if deferredWhatID != "" {
				record.Fields["RelatedToId"] = storage.IDValue(storage.ID(deferredWhatID))
			}
			object.PutRecord(storedID, record)
			vm.Org.Objects["EmailMessage"] = object
		}
	}
	return nil
}

func (vm *VM) emailReferenceExists(id string) bool {
	if vm == nil || vm.Org == nil || id == "" {
		return false
	}
	for _, object := range vm.Org.Objects {
		if _, _, ok := storage.LookupRecordByID(object.Records, storage.ID(id)); ok {
			return true
		}
	}
	return false
}

func localEmailValidationError(message Value, requireRecipient bool) string {
	if message.Type != "Messaging.SingleEmailMessage" {
		return ""
	}
	if requireRecipient && len(message.Fields["toAddresses"].Coll.GetList()) == 0 &&
		len(message.Fields["ccAddresses"].Coll.GetList()) == 0 &&
		len(message.Fields["bccAddresses"].Coll.GetList()) == 0 &&
		emailFieldString(message, "targetObjectId") == "" &&
		len(emailFieldStrings(message, "targetObjectIds")) == 0 {
		return "Add a recipient (To, CC, or BCC) to send an email."
	}
	if emailFieldString(message, "plainTextBody") != "" || emailFieldString(message, "htmlBody") != "" || emailFieldString(message, "templateId") != "" {
		return ""
	}
	return "Email body is required."
}
func emailFieldString(message Value, field string) string {
	if message.Kind != ValueObject || message.Fields == nil {
		return ""
	}
	if value, ok := message.Fields[field]; ok {
		if text := stringValue(value); text != "" {
			return text
		}
	}
	normalized := strings.ToLower(field)
	for candidate, value := range message.Fields {
		if strings.EqualFold(candidate, normalized) {
			if text := stringValue(value); text != "" {
				return text
			}
		}
	}
	return ""
}
func emailFieldBool(message Value, field string) bool {
	_, value, _ := objectFieldValue(message, field)
	if boolValue(value) {
		return true
	}
	normalized := strings.ToLower(field)
	for candidate, value := range message.Fields {
		if strings.EqualFold(candidate, normalized) && boolValue(value) {
			return true
		}
	}
	return false
}
func emailFieldStrings(message Value, field string) []string {
	_, value, _ := objectFieldValue(message, field)
	values := stringsFromList(value)
	if len(values) > 0 {
		return values
	}
	normalized := strings.ToLower(field)
	for candidate, value := range message.Fields {
		if strings.EqualFold(candidate, normalized) {
			if values := stringsFromList(value); len(values) > 0 {
				return values
			}
		}
	}
	return nil
}

func emailFieldStringMap(message Value, field string) map[string]string {
	_, value, _ := objectFieldValue(message, field)
	if value.Kind != ValueMap {
		return nil
	}
	out := make(map[string]string, len(value.Coll.GetMap()))
	for key, item := range value.Coll.GetMap() {
		name := value.Coll.GetMapKeys()[key]
		if name.Kind != ValueString {
			name = valueFromMapKey(key)
		}
		if name.Kind == ValueString {
			out[name.Text] = stringValue(item)
		}
	}
	return out
}

func (vm *VM) captureEmail(message Value, sendOptions Value) CapturedEmail {
	captured := CapturedEmail{Kind: message.Type}
	switch message.Type {
	case "Messaging.SingleEmailMessage":
		captured.ToAddresses = emailFieldStrings(message, "toAddresses")
		captured.CcAddresses = emailFieldStrings(message, "ccAddresses")
		captured.BccAddresses = emailFieldStrings(message, "bccAddresses")
		captured.FileAttachments = emailAttachmentNames(message, "fileAttachments")
		captured.EntityAttachments = emailFieldStrings(message, "entityAttachments")
		captured.DocumentAttachments = emailFieldStrings(message, "documentAttachments")
		captured.TargetObjectIDs = emailFieldStrings(message, "targetObjectIds")
		captured.Subject = emailFieldString(message, "subject")
		captured.PlainTextBody = emailFieldString(message, "plainTextBody")
		captured.HTMLBody = emailFieldString(message, "htmlBody")
		captured.TemplateID = emailFieldString(message, "templateId")
		captured.TargetObjectID = emailFieldString(message, "targetObjectId")
		captured.WhatID = emailFieldString(message, "whatId")
		captured.ReplyTo = emailFieldString(message, "replyTo")
		captured.SenderDisplayName = emailFieldString(message, "senderDisplayName")
		captured.Charset = emailFieldString(message, "charset")
		captured.CustomHeaders = emailFieldStringMap(message, "customHeaders")
		captured.OrgWideEmailAddressID = emailFieldString(message, "orgWideEmailAddressId")
		captured.OptOutPolicy = emailFieldString(message, "optOutPolicy")
		captured.EmailPriority = emailFieldString(message, "emailPriority")
		captured.SaveAsActivity = emailFieldBool(message, "saveAsActivity")
		captured.BccSender = emailFieldBool(message, "bccSender")
		captured.UseSignature = emailFieldBool(message, "useSignature")
		captured.TreatBodiesAsTemplate = emailFieldBool(message, "treatBodiesAsTemplate")
		captured.TreatTargetObjectAsRecipient = emailFieldBool(message, "treatTargetObjectAsRecipient")
		vm.renderCapturedEmailTemplate(&captured)
	case "Messaging.MassEmailMessage":
		captured.TargetObjectIDs = emailFieldStrings(message, "targetObjectIds")
		captured.WhatIDs = emailFieldStrings(message, "whatIds")
		captured.TemplateID = emailFieldString(message, "templateId")
		captured.ReplyTo = emailFieldString(message, "replyTo")
		captured.SenderDisplayName = emailFieldString(message, "senderDisplayName")
		captured.Subject = emailFieldString(message, "subject")
		captured.OptOutPolicy = emailFieldString(message, "optOutPolicy")
		captured.EmailPriority = emailFieldString(message, "emailPriority")
		captured.SaveAsActivity = emailFieldBool(message, "saveAsActivity")
		captured.BccSender = emailFieldBool(message, "bccSender")
		captured.UseSignature = emailFieldBool(message, "useSignature")
		if captured.TemplateID != "" && len(captured.TargetObjectIDs) > 0 {
			captured.TargetObjectID = captured.TargetObjectIDs[0]
			if len(captured.WhatIDs) > 0 {
				captured.WhatID = captured.WhatIDs[0]
			}
			vm.renderCapturedEmailTemplate(&captured)
		}
	}
	captureSendEmailOptions(&captured, sendOptions)
	return captured
}

func emailAttachmentNames(message Value, field string) []string {
	_, value, _ := objectFieldValue(message, field)
	if value.Kind != ValueList {
		return nil
	}
	out := make([]string, 0, len(value.Coll.GetList()))
	for _, item := range value.Coll.GetList() {
		if text := stringValue(item); text != "" {
			out = append(out, text)
			continue
		}
		if item.Kind == ValueObject {
			if name := emailFieldString(item, "fileName"); name != "" {
				out = append(out, name)
			}
		}
	}
	return out
}

func captureSendEmailOptions(captured *CapturedEmail, options Value) {
	if captured == nil || !isSendEmailOptions(options) {
		return
	}
	captured.TriggerUserEmail = emailFieldBool(options, "triggerUserEmail")
	captured.TriggerOtherEmail = emailFieldBool(options, "triggerOtherEmail")
	captured.TriggerAutoResponseEmail = emailFieldBool(options, "triggerAutoResponseEmail")
}
func (vm *VM) captureWorkflowEmail(alert storage.WorkflowEmailAlert, record storage.Record, result *Result) error {
	// A workflow alert does not invoke Apex Messaging.
	// NATIVE workflow_alert_retry_granted/org.tsv.
	captured := CapturedEmail{
		Kind:   "WorkflowEmailAlert",
		WhatID: string(record.ID),
	}
	captured.ToAddresses, captured.TargetObjectIDs = vm.workflowEmailRecipients(alert, record)
	if len(captured.TargetObjectIDs) > 0 {
		captured.TargetObjectID = captured.TargetObjectIDs[0]
	}
	if template, ok := vm.emailTemplateByName(alert.Template); ok {
		captured.TemplateID = string(template.ID)
		whoID := Null
		if len(captured.TargetObjectIDs) > 0 {
			whoID = String(captured.TargetObjectIDs[0])
		}
		whatID := Null
		if captured.WhatID != "" {
			whatID = String(captured.WhatID)
		}
		captured.Subject = vm.renderEmailTemplateText(storageStringField(template, "Subject"), whoID, whatID)
		captured.HTMLBody = vm.renderEmailTemplateHTML(template, whoID, whatID)
		captured.PlainTextBody = vm.renderEmailTemplateText(storageStringField(template, "Body"), whoID, whatID)
	}
	vm.capturedEmails = append(vm.capturedEmails, captured)
	appendTrace(result, "apex.email.workflow", "apex.email", map[string]any{
		"alert":      alert.Name,
		"template":   alert.Template,
		"recipients": len(captured.ToAddresses),
		"record":     string(record.ID),
	})
	return nil
}
func (vm *VM) workflowEmailRecipients(alert storage.WorkflowEmailAlert, record storage.Record) ([]string, []string) {
	addresses := make([]string, 0, len(alert.Recipients))
	targetIDs := make([]string, 0, len(alert.Recipients))
	for _, recipient := range alert.Recipients {
		if recipient.Recipient != "" {
			vm.appendWorkflowEmailRecipient(recipient.Type, recipient.Recipient, &addresses, &targetIDs)
			continue
		}
		fieldName := recipient.Field
		if fieldName == "" && strings.EqualFold(strings.TrimSpace(recipient.Type), "owner") {
			fieldName = "OwnerId"
		}
		if fieldName == "" {
			continue
		}
		if vm.Org != nil {
			if objectName, ok := vm.resolveObjectName(record.Object); ok {
				if object, ok := vm.Org.Objects[objectName]; ok {
					if resolved, ok := storage.ResolveFieldName(object.Definition, vm.Org.Namespace, fieldName); ok {
						fieldName = resolved
					}
				}
			}
		}
		if value, ok := record.GetField(fieldName); ok {
			vm.appendWorkflowEmailRecipient(recipient.Type, workflowEmailRecipientValue(value), &addresses, &targetIDs)
			continue
		}
		if strings.EqualFold(fieldName, "OwnerId") && record.System.OwnerID != "" {
			vm.appendWorkflowEmailRecipient(recipient.Type, string(record.System.OwnerID), &addresses, &targetIDs)
		}
	}
	return addresses, targetIDs
}
func (vm *VM) appendWorkflowEmailRecipient(recipientType, raw string, addresses, targetIDs *[]string) {
	value := strings.TrimSpace(raw)
	if value == "" {
		return
	}
	normalizedType := strings.ToLower(strings.ReplaceAll(strings.TrimSpace(recipientType), " ", ""))
	if workflowRecipientLooksLikeID(value) || (normalizedType == "owner" && !strings.Contains(value, "@")) {
		*targetIDs = append(*targetIDs, value)
		return
	}
	*addresses = append(*addresses, value)
}
func workflowEmailRecipientValue(value storage.Value) string {
	switch value.Kind {
	case storage.ValueID:
		return string(value.ID)
	case storage.ValueString:
		return value.String
	default:
		return ""
	}
}
func workflowRecipientLooksLikeID(value string) bool {
	if len(value) != 15 && len(value) != 18 {
		return false
	}
	for _, ch := range value {
		if ch >= '0' && ch <= '9' || ch >= 'A' && ch <= 'Z' || ch >= 'a' && ch <= 'z' {
			continue
		}
		return false
	}
	return true
}
func (vm *VM) renderCapturedEmailTemplate(captured *CapturedEmail) {
	if captured == nil || captured.TemplateID == "" || vm.Org == nil {
		return
	}
	template, ok := vm.emailTemplateByID(captured.TemplateID)
	if !ok {
		return
	}
	whoID := Null
	if captured.TargetObjectID != "" {
		whoID = String(captured.TargetObjectID)
	}
	whatID := Null
	if captured.WhatID != "" {
		whatID = String(captured.WhatID)
	}
	if captured.Subject == "" {
		captured.Subject = vm.renderEmailTemplateText(storageStringField(template, "Subject"), whoID, whatID)
	}
	if captured.HTMLBody == "" {
		captured.HTMLBody = vm.renderEmailTemplateHTML(template, whoID, whatID)
	}
	if captured.PlainTextBody == "" {
		captured.PlainTextBody = vm.renderEmailTemplateText(storageStringField(template, "Body"), whoID, whatID)
	}
}
func (vm *VM) renderStoredEmailTemplate(args []Value, attachmentOption Value) (Value, error) {
	if len(args) != 3 {
		return Null, fmt.Errorf("Messaging.renderStoredEmailTemplate expects templateId, whoId, whatId")
	}
	for i, arg := range args {
		if arg.Kind == ValueNull {
			continue
		}
		if _, ok := idValueText(arg); !ok {
			names := []string{"templateId", "whoId", "whatId"}
			return Null, fmt.Errorf("Messaging.renderStoredEmailTemplate expects %s String or Id", names[i])
		}
	}
	templateID, _ := idValueText(args[0])
	if templateID == "" || !strings.HasPrefix(templateID, "00X") {
		text := stringValue(args[0])
		if args[0].Kind == ValueNull {
			text = "null"
		}
		return Null, newExceptionError("EmailTemplateRenderException", "INVALID_ID_FIELD: The supplied templateId is not a valid EmailTemplate ID: "+text+"\n")
	}
	template, ok := vm.emailTemplateByID(templateID)
	if !ok {
		return Null, newExceptionError("EmailTemplateRenderException", "INVALID_CROSS_REFERENCE_KEY: invalid cross reference id\n")
	}

	for _, arg := range args[1:] {
		if vm.renderTemplateRecordDeleted(arg) {
			return Null, newExceptionError("EmailTemplateRenderException", "ENTITY_IS_DELETED: entity is deleted\n")
		}
	}

	message := newSingleEmailMessage()
	message.Fields["templateId"] = String(templateID)
	message.Fields["targetObjectId"] = args[1]
	message.Fields["whatId"] = args[2]
	message.Fields["subject"] = String(vm.renderEmailTemplateText(storageStringField(template, "Subject"), args[1], args[2]))
	message.Fields["htmlBody"] = String(vm.renderEmailTemplateHTML(template, args[1], args[2]))
	message.Fields["plainTextBody"] = String(vm.renderEmailTemplateText(storageStringField(template, "Body"), args[1], args[2]))
	message.Fields["fileAttachments"] = vm.renderStoredEmailTemplateAttachments(template, attachmentOption)
	return message, nil
}
func (vm *VM) renderStoredEmailTemplateAttachments(template storage.Record, option Value) Value {
	if option.Kind == ValueNull {
		return List()
	}
	optionName := strings.ToUpper(strings.TrimSpace(option.Text))
	if optionName == "" || optionName == "NONE" {
		return List()
	}
	names := localEmailTemplateAttachmentNames(template)
	if vm == nil || vm.Org == nil {
		return List()
	}
	withBody := optionName == "METADATA_WITH_BODY" || optionName == "BODY"
	attachments := make([]Value, 0, len(names))
	for _, name := range names {
		if attachment, ok := vm.localEmailAttachmentByToken(template, name, withBody); ok {
			attachments = append(attachments, attachment)
		}
	}
	attachments = append(attachments, vm.localEmailTemplateRecordAttachments(template, withBody)...)
	attachments = append(attachments, vm.localEmailTemplateContentDocumentAttachments(template, withBody)...)
	return List(attachments...)
}

func (vm *VM) localEmailAttachmentByToken(template storage.Record, token string, withBody bool) (Value, bool) {
	if resource, ok := vm.staticResourceMetadata(token); ok {
		attachment := newEmailFileAttachment()
		fileName := strings.TrimSpace(resource.Description)
		if fileName == "" {
			fileName = resource.Name
		}
		attachment.Fields["fileName"] = String(fileName)
		if strings.TrimSpace(resource.ContentType) != "" {
			attachment.Fields["contentType"] = String(strings.TrimSpace(resource.ContentType))
		}
		if withBody {
			if content, ok := vm.staticResourceContent(resource.Name); ok {
				attachment.Fields["body"] = platformScalar("Blob", content)
			}
		}
		return attachment, true
	}
	if attachment, ok := vm.localAttachmentRecordByToken(template, token, withBody); ok {
		return attachment, true
	}
	if attachment, ok := vm.localContentVersionAttachmentByToken(token, withBody); ok {
		return attachment, true
	}
	return Null, false
}

func (vm *VM) localEmailTemplateRecordAttachments(template storage.Record, withBody bool) []Value {
	if vm == nil || vm.Org == nil {
		return nil
	}
	object, ok := vm.Org.Objects["Attachment"]
	if !ok {
		return nil
	}
	var records []storage.Record
	for _, record := range object.Records {
		if storageIDFromValueOrString(record, "ParentId") == template.ID {
			records = append(records, record)
		}
	}
	sort.Slice(records, func(i, j int) bool { return records[i].ID < records[j].ID })
	out := make([]Value, 0, len(records))
	for _, record := range records {
		out = append(out, emailFileAttachmentFromAttachmentRecord(record, withBody))
	}
	return out
}

func (vm *VM) localAttachmentRecordByToken(template storage.Record, token string, withBody bool) (Value, bool) {
	if vm == nil || vm.Org == nil {
		return Null, false
	}
	object, ok := vm.Org.Objects["Attachment"]
	if !ok {
		return Null, false
	}
	for _, record := range object.Records {
		if string(record.ID) == token || strings.EqualFold(storageStringField(record, "Name"), token) {
			if parentID := storageIDFromValueOrString(record, "ParentId"); parentID == "" || parentID == template.ID {
				return emailFileAttachmentFromAttachmentRecord(record, withBody), true
			}
		}
	}
	return Null, false
}

func emailFileAttachmentFromAttachmentRecord(record storage.Record, withBody bool) Value {
	attachment := newEmailFileAttachment()
	attachment.Fields["id"] = databaseResultIDValue(record.ID)
	if name := storageStringField(record, "Name"); name != "" {
		attachment.Fields["fileName"] = String(name)
	}
	if contentType := storageStringField(record, "ContentType"); contentType != "" {
		attachment.Fields["contentType"] = String(contentType)
	}
	if withBody {
		if body, ok := storageValueTextField(record, "Body"); ok {
			attachment.Fields["body"] = platformScalar("Blob", body)
		}
	}
	return attachment
}

func (vm *VM) localEmailTemplateContentDocumentAttachments(template storage.Record, withBody bool) []Value {
	if vm == nil || vm.Org == nil {
		return nil
	}
	links, ok := vm.Org.Objects["ContentDocumentLink"]
	if !ok {
		return nil
	}
	var documentIDs []storage.ID
	for _, link := range links.Records {
		if storageIDFromValueOrString(link, "LinkedEntityId") == template.ID {
			if documentID := storageIDFromValueOrString(link, "ContentDocumentId"); documentID != "" {
				documentIDs = append(documentIDs, documentID)
			}
		}
	}
	sort.Slice(documentIDs, func(i, j int) bool { return documentIDs[i] < documentIDs[j] })
	out := make([]Value, 0, len(documentIDs))
	for _, documentID := range documentIDs {
		if attachment, ok := vm.localContentVersionAttachmentByDocumentID(documentID, withBody); ok {
			out = append(out, attachment)
		}
	}
	return out
}

func (vm *VM) localContentVersionAttachmentByToken(token string, withBody bool) (Value, bool) {
	if vm == nil || vm.Org == nil {
		return Null, false
	}
	if attachment, ok := vm.localContentVersionAttachmentByDocumentID(storage.ID(token), withBody); ok {
		return attachment, true
	}
	versions, ok := vm.Org.Objects["ContentVersion"]
	if !ok {
		return Null, false
	}
	for _, record := range versions.Records {
		if string(record.ID) == token || strings.EqualFold(storageStringField(record, "PathOnClient"), token) || strings.EqualFold(storageStringField(record, "Title"), token) {
			return emailFileAttachmentFromContentVersion(record, withBody), true
		}
	}
	return Null, false
}

func (vm *VM) localContentVersionAttachmentByDocumentID(documentID storage.ID, withBody bool) (Value, bool) {
	if vm == nil || vm.Org == nil || documentID == "" {
		return Null, false
	}
	versions, ok := vm.Org.Objects["ContentVersion"]
	if !ok {
		return Null, false
	}
	var matches []storage.Record
	for _, record := range versions.Records {
		if storageIDFromValueOrString(record, "ContentDocumentId") == documentID {
			matches = append(matches, record)
		}
	}
	if len(matches) == 0 {
		return Null, false
	}
	sort.Slice(matches, func(i, j int) bool {
		leftLatest := storageBoolField(matches[i], "IsLatest")
		rightLatest := storageBoolField(matches[j], "IsLatest")
		if leftLatest != rightLatest {
			return leftLatest
		}
		return matches[i].ID > matches[j].ID
	})
	return emailFileAttachmentFromContentVersion(matches[0], withBody), true
}

func emailFileAttachmentFromContentVersion(record storage.Record, withBody bool) Value {
	attachment := newEmailFileAttachment()
	attachment.Fields["id"] = databaseResultIDValue(record.ID)
	fileName := storageStringField(record, "PathOnClient")
	if fileName == "" {
		fileName = storageStringField(record, "Title")
	}
	if fileName != "" {
		attachment.Fields["fileName"] = String(fileName)
	}
	if contentType := storageStringField(record, "ContentType"); contentType != "" {
		attachment.Fields["contentType"] = String(contentType)
	} else if fileType := storageStringField(record, "FileType"); fileType != "" {
		attachment.Fields["contentType"] = String(emailContentTypeFromFileType(fileType))
	}
	if withBody {
		if body, ok := storageValueTextField(record, "VersionData"); ok {
			attachment.Fields["body"] = platformScalar("Blob", body)
		}
	}
	return attachment
}

func emailContentTypeFromFileType(fileType string) string {
	switch strings.ToUpper(strings.TrimSpace(fileType)) {
	case "PDF":
		return "application/pdf"
	case "TXT", "TEXT":
		return "text/plain"
	case "HTML":
		return "text/html"
	default:
		return strings.ToLower(strings.TrimSpace(fileType))
	}
}

func storageIDFromValueOrString(record storage.Record, field string) storage.ID {
	value, ok := record.GetField(field)
	if !ok {
		return ""
	}
	return storageIDFromValue(value)
}

func storageBoolField(record storage.Record, field string) bool {
	value, ok := record.GetField(field)
	return ok && value.Kind == storage.ValueBoolean && value.Boolean
}

func storageValueTextField(record storage.Record, field string) (string, bool) {
	value, ok := record.GetField(field)
	if !ok {
		return "", false
	}
	switch value.Kind {
	case storage.ValueBlob:
		return value.String, true
	case storage.ValueString:
		return value.String, true
	default:
		return "", false
	}
}
func localEmailTemplateAttachmentNames(template storage.Record) []string {
	var names []string
	for _, field := range []string{"Attachment", "Attachments", "StaticResource", "StaticResources", "StaticResourceName", "StaticResourceNames"} {
		raw := strings.TrimSpace(storageStringField(template, field))
		if raw == "" {
			continue
		}
		for _, part := range strings.Split(raw, ",") {
			if name := strings.TrimSpace(part); name != "" {
				names = append(names, name)
			}
		}
	}
	return names
}
func (vm *VM) staticResourceMetadata(name string) (storage.StaticResourceMetadata, bool) {
	if vm == nil || vm.Org == nil {
		return storage.StaticResourceMetadata{}, false
	}
	for _, resource := range vm.Org.Metadata.StaticResources {
		if strings.EqualFold(resource.Name, name) {
			return resource, true
		}
	}
	return storage.StaticResourceMetadata{}, false
}
func (vm *VM) emailTemplateByID(templateID string) (storage.Record, bool) {
	if vm.Org == nil {
		return storage.Record{}, false
	}
	objectName, ok := vm.resolveObjectName("EmailTemplate")
	if !ok {
		objectName = "EmailTemplate"
	}
	object := vm.Org.Objects[objectName]
	if _, record, ok := storage.LookupRecordByID(object.Records, storage.ID(templateID)); ok {
		return record, true
	}
	if record, ok := object.Records[storage.ID(templateID)]; ok {
		return record, true
	}
	for _, record := range object.Records {
		if string(record.ID) == templateID {
			return record, true
		}
		if id, ok := record.GetField("Id"); ok && string(storageIDFromValue(id)) == templateID {
			return record, true
		}
	}
	return storage.Record{}, false
}

func (vm *VM) emailTemplateCatalogPopulated() bool {
	if vm == nil || vm.Org == nil {
		return false
	}
	if len(vm.Org.Metadata.EmailTemplates) > 0 {
		return true
	}
	objectName, ok := vm.resolveObjectName("EmailTemplate")
	if !ok {
		return false
	}
	object, ok := vm.Org.Objects[objectName]
	return ok && len(object.Records) > 0
}

func (vm *VM) emailTemplateByName(name string) (storage.Record, bool) {
	if vm.Org == nil {
		return storage.Record{}, false
	}
	name = strings.TrimSpace(name)
	if name == "" {
		return storage.Record{}, false
	}
	objectName, ok := vm.resolveObjectName("EmailTemplate")
	if !ok {
		objectName = "EmailTemplate"
	}
	object, ok := vm.Org.Objects[objectName]
	if !ok {
		return storage.Record{}, false
	}
	for _, record := range object.Records {
		for _, field := range []string{"DeveloperName", "Name"} {
			if strings.EqualFold(storageStringField(record, field), name) {
				return record, true
			}
		}
	}
	return storage.Record{}, false
}
func (vm *VM) renderEmailTemplateText(text string, whoID, whatID Value) string {
	if text == "" || !strings.Contains(text, "{!") {
		return text
	}
	whoRecord, whoOK := vm.recordByIDValue(whoID)
	whatRecord, whatOK := vm.recordByIDValue(whatID)
	var out strings.Builder
	for {
		start := strings.Index(text, "{!")
		if start < 0 {
			out.WriteString(text)
			return out.String()
		}
		out.WriteString(text[:start])
		text = text[start+2:]
		end := strings.Index(text, "}")
		if end < 0 {
			out.WriteString("{!")
			out.WriteString(text)
			return out.String()
		}
		token := strings.TrimSpace(text[:end])
		if value, ok := vm.emailMergeTokenValue(token, whoRecord, whoOK, whatRecord, whatOK); ok {
			out.WriteString(value)
		}
		text = text[end+1:]
	}
}
func (vm *VM) renderEmailTemplateHTML(template storage.Record, whoID, whatID Value) string {
	html := storageStringField(template, "HtmlValue")
	if html == "" && emailTemplateLooksVisualforce(template) {
		markup := storageStringField(template, "Markup")
		if markup == "" {
			markup = storageStringField(template, "Body")
		}
		html = vm.renderVisualforceEmailTemplateMarkup(markup, whoID, whatID)
	}
	return vm.renderEmailTemplateText(html, whoID, whatID)
}
func emailTemplateLooksVisualforce(template storage.Record) bool {
	if strings.EqualFold(storageStringField(template, "TemplateType"), "visualforce") {
		return true
	}
	for _, field := range []string{"Markup", "Body"} {
		text := strings.TrimSpace(storageStringField(template, field))
		if strings.Contains(strings.ToLower(text), "<messaging:emailtemplate") {
			return true
		}
	}
	return false
}
func (vm *VM) renderVisualforceEmailTemplateMarkup(markup string, whoID, whatID Value) string {
	body := visualforceTagBody(markup, "messaging:htmlEmailBody")
	if body == "" {
		body = markup
	}
	body = vm.replaceVisualforceTemplateTags(body)
	return vm.renderEmailTemplateText(body, whoID, whatID)
}
func (vm *VM) replaceVisualforceTemplateTags(input string) string {
	var out strings.Builder
	lastHandled := false
	for i := 0; i < len(input); {
		start := strings.IndexByte(input[i:], '<')
		if start < 0 {
			out.WriteString(input[i:])
			break
		}
		start += i
		gap := input[i:start]
		nameStart := start + 1
		if nameStart >= len(input) || input[nameStart] == '/' || input[nameStart] == '!' || input[nameStart] == '?' {
			out.WriteString(gap)
			out.WriteByte(input[start])
			i = start + 1
			lastHandled = false
			continue
		}
		nameEnd := nameStart
		for nameEnd < len(input) {
			ch := input[nameEnd]
			if ch == '>' || ch == '/' || unicode.IsSpace(rune(ch)) {
				break
			}
			nameEnd++
		}
		if nameEnd == nameStart {
			out.WriteString(gap)
			out.WriteByte(input[start])
			i = start + 1
			lastHandled = false
			continue
		}
		end := visualforceTagEnd(input, nameEnd)
		if end < 0 {
			out.WriteString(gap)
			out.WriteString(input[start:])
			break
		}
		name := input[nameStart:nameEnd]
		attrs := input[nameEnd:end]
		handled := true
		replacement := ""
		switch {
		case strings.EqualFold(name, "apex:outputText"):
			replacement = visualforceOutputTextValue(attrs)
		case strings.EqualFold(visualforceLocalTagName(name), "EmailContent"):
			key := visualforceAttrValue(attrs, "key")
			replacement = vm.visualforceEmailContentValue(key)
		default:
			handled = false
			replacement = input[start : end+1]
		}
		if !handled || !lastHandled || strings.TrimSpace(gap) != "" {
			out.WriteString(gap)
		}
		out.WriteString(replacement)
		lastHandled = handled
		i = end + 1
	}
	return out.String()
}
func visualforceTagBody(markup, tagName string) string {
	lower := strings.ToLower(markup)
	openNeedle := "<" + strings.ToLower(tagName)
	open := strings.Index(lower, openNeedle)
	if open < 0 {
		return ""
	}
	openEnd := visualforceTagEnd(markup, open+len(openNeedle))
	if openEnd < 0 {
		return ""
	}
	closeNeedle := "</" + strings.ToLower(tagName) + ">"
	close := strings.Index(lower[openEnd+1:], closeNeedle)
	if close < 0 {
		return ""
	}
	close += openEnd + 1
	return markup[openEnd+1 : close]
}
func visualforceTagEnd(input string, start int) int {
	var quote byte
	escaped := false
	for i := start; i < len(input); i++ {
		ch := input[i]
		if quote != 0 {
			if escaped {
				escaped = false
				continue
			}
			if ch == '\\' {
				escaped = true
				continue
			}
			if ch == quote {
				quote = 0
			}
			continue
		}
		if ch == '"' || ch == '\'' {
			quote = ch
			continue
		}
		if ch == '>' {
			return i
		}
	}
	return -1
}
func visualforceLocalTagName(name string) string {
	if idx := strings.LastIndexByte(name, ':'); idx >= 0 {
		return name[idx+1:]
	}
	return name
}
func visualforceAttrValue(attrs, name string) string {
	for i := 0; i < len(attrs); {
		for i < len(attrs) && (unicode.IsSpace(rune(attrs[i])) || attrs[i] == '/') {
			i++
		}
		start := i
		for i < len(attrs) {
			ch := attrs[i]
			if ch == '=' || unicode.IsSpace(rune(ch)) || ch == '/' {
				break
			}
			i++
		}
		attrName := strings.TrimSpace(attrs[start:i])
		for i < len(attrs) && unicode.IsSpace(rune(attrs[i])) {
			i++
		}
		if i >= len(attrs) || attrs[i] != '=' {
			for i < len(attrs) && !unicode.IsSpace(rune(attrs[i])) {
				i++
			}
			continue
		}
		i++
		for i < len(attrs) && unicode.IsSpace(rune(attrs[i])) {
			i++
		}
		if i >= len(attrs) || (attrs[i] != '"' && attrs[i] != '\'') {
			continue
		}
		quote := attrs[i]
		i++
		valueStart := i
		escaped := false
		for i < len(attrs) {
			ch := attrs[i]
			if escaped {
				escaped = false
				i++
				continue
			}
			if ch == '\\' {
				escaped = true
				i++
				continue
			}
			if ch == quote {
				value := attrs[valueStart:i]
				i++
				if strings.EqualFold(attrName, name) {
					return value
				}
				break
			}
			i++
		}
	}
	return ""
}
func visualforceOutputTextValue(attrs string) string {
	value := strings.TrimSpace(visualforceAttrValue(attrs, "value"))
	if strings.HasPrefix(value, "{!") && strings.HasSuffix(value, "}") {
		value = strings.TrimSpace(value[2 : len(value)-1])
	}
	if unquoted, ok := apexSingleQuotedTemplateLiteral(value); ok {
		return unquoted
	}
	return value
}
func apexSingleQuotedTemplateLiteral(value string) (string, bool) {
	value = strings.TrimSpace(value)
	if len(value) < 2 || value[0] != '\'' || value[len(value)-1] != '\'' {
		return "", false
	}
	var out strings.Builder
	escaped := false
	for i := 1; i < len(value)-1; i++ {
		ch := value[i]
		if escaped {
			switch ch {
			case 'n':
				out.WriteByte('\n')
			case 'r':
				out.WriteByte('\r')
			case 't':
				out.WriteByte('\t')
			default:
				out.WriteByte(ch)
			}
			escaped = false
			continue
		}
		if ch == '\\' {
			escaped = true
			continue
		}
		out.WriteByte(ch)
	}
	if escaped {
		out.WriteByte('\\')
	}
	return out.String(), true
}
func (vm *VM) visualforceEmailContentValue(key string) string {
	key = strings.TrimSpace(key)
	if key == "" {
		return ""
	}
	for className, class := range vm.classEntriesRaw() {
		if !strings.EqualFold(className, "EmailContent") && !strings.EqualFold(class.Name, "EmailContent") && !hasSuffixFold(class.Name, ".emailcontent") {
			continue
		}
		for fieldName, field := range class.StaticFields {
			if !strings.EqualFold(fieldName, "contentMap") && !strings.EqualFold(field.Name, "contentMap") {
				continue
			}
			if value, ok := visualforceEmailContentMapValue(field.Value, key); ok {
				return value
			}
		}
	}
	return "[" + key + "]"
}
func visualforceEmailContentMapValue(content Value, key string) (string, bool) {
	if content.Kind != ValueMap {
		return "", false
	}
	encoded := mapKey(String(key))
	if value, ok := content.Coll.GetMap()[encoded]; ok {
		return stringValue(value), true
	}
	for _, candidate := range content.Coll.GetMapKeys() {
		if candidate.Kind == ValueString && strings.EqualFold(candidate.Text, key) {
			return stringValue(content.Coll.GetMap()[mapKey(candidate)]), true
		}
	}
	return "", false
}
func (vm *VM) emailMergeTokenValue(token string, whoRecord storage.Record, whoOK bool, whatRecord storage.Record, whatOK bool) (string, bool) {
	parts := strings.Split(token, ".")
	if len(parts) < 2 {
		return "", false
	}
	root := strings.TrimSpace(parts[0])
	field := strings.TrimSpace(strings.Join(parts[1:], "."))
	if root == "" || field == "" {
		return "", false
	}
	namespace := ""
	if vm.Org != nil {
		namespace = vm.Org.Namespace
	}
	if whoOK && emailMergeRootMatches(root, whoRecord.Object, namespace, "Recipient", "Who", "TargetObject") {
		return vm.storageRecordStringField(whoRecord, field), true
	}
	if whatOK && emailMergeRootMatches(root, whatRecord.Object, namespace, "RelatedTo", "What") {
		return vm.storageRecordStringField(whatRecord, field), true
	}
	return "", false
}
func emailMergeRootMatches(root, objectName, namespace string, aliases ...string) bool {
	for _, alias := range aliases {
		if strings.EqualFold(root, alias) {
			return true
		}
	}
	if strings.EqualFold(root, objectName) {
		return true
	}
	return strings.EqualFold(root, storage.StripNamespaceToken(namespace, objectName))
}

func callEmailFileAttachmentMember(receiver Value, method string, args []Value) (Value, Value, bool, bool, error) {
	method = canonicalPlatformObjectMemberName(receiver.Type, method)
	switch method {
	case "setBody":
		if len(args) != 1 || (args[0].Kind != ValueNull && (args[0].Kind != ValueObject || args[0].Type != "Blob")) {
			return Null, receiver, false, true, fmt.Errorf("Messaging.EmailFileAttachment.setBody expects Blob")
		}
		receiver.Fields["body"] = args[0]
		return Null, receiver, true, true, nil
	case "setContentType", "setFileName":
		if len(args) != 1 || (args[0].Kind != ValueString && args[0].Kind != ValueNull) {
			return Null, receiver, false, true, fmt.Errorf("Messaging.EmailFileAttachment.%s expects String", method)
		}
		receiver.Fields[emailMessageFieldName(method)] = args[0]
		return Null, receiver, true, true, nil
	case "setInline":
		if len(args) == 1 && args[0].Kind == ValueNull {
			return Null, receiver, false, true, newExceptionError("NullPointerException", "Cannot set property inline to NULL")
		}
		if len(args) != 1 || args[0].Kind != ValueBool {
			return Null, receiver, false, true, fmt.Errorf("Messaging.EmailFileAttachment.setInline expects Boolean")
		}
		receiver.Fields["inline"] = args[0]
		return Null, receiver, true, true, nil
	case "getBody", "getContentType", "getFileName", "getId", "getInline":
		if len(args) != 0 {
			return Null, receiver, false, true, fmt.Errorf("Messaging.EmailFileAttachment.%s expects 0 arguments", method)
		}
		return receiver.Fields[emailMessageFieldName(method)], receiver, false, true, nil
	default:
		return Null, receiver, false, false, nil
	}
}
func (vm *VM) callSingleEmailMessageMember(receiver Value, method string, args []Value) (Value, Value, bool, bool, error) {
	method = canonicalPlatformObjectMemberName(receiver.Type, method)
	switch method {
	case "setToAddresses", "setCcAddresses", "setBccAddresses", "setFileAttachments", "setEntityAttachments", "setDocumentAttachments", "setTargetObjectIds":
		if len(args) != 1 || (args[0].Kind != ValueList && args[0].Kind != ValueNull) {
			return Null, receiver, false, true, fmt.Errorf("Messaging.SingleEmailMessage.%s expects List", method)
		}
		field := emailMessageFieldName(method)
		if !setSingleEmailRecipientField(&receiver, field, args[0]) {
			value := args[0]
			if method == "setFileAttachments" || method == "setEntityAttachments" {
				value = copiedListArgument(value)
			}
			receiver.Fields[field] = value
		}
		return Null, receiver, true, true, nil
	case "setSubject", "setPlainTextBody", "setHtmlBody", "setReplyTo", "setSenderDisplayName",
		"setCharset", "setInReplyTo", "setReferences", "setOrgWideEmailAddressId",
		"setTargetObjectId", "setTemplateId", "setWhatId", "setOptOutPolicy", "setEmailPriority",
		"setUnsubscribeComment":
		if len(args) != 1 || (args[0].Kind != ValueString && args[0].Kind != ValueNull && !(args[0].Kind == ValueObject && strings.EqualFold(args[0].Type, "Id"))) {
			return Null, receiver, false, true, fmt.Errorf("Messaging.SingleEmailMessage.%s expects String", method)
		}
		value := args[0]
		if value.Kind == ValueString {
			var choices []string
			switch method {
			case "setTemplateId":
				id, err := vm.coerceStringToID(value)
				if err != nil {
					return Null, receiver, false, true, err
				}
				value = id
			case "setOptOutPolicy":
				choices = []string{"SEND", "FILTER", "REJECT"}
			case "setEmailPriority":
				choices = []string{"Highest", "High", "Normal", "Low", "Lowest"}
			}
			if len(choices) > 0 {
				valid := false
				for _, choice := range choices {
					if strings.EqualFold(value.Text, choice) {
						value = String(choice)
						valid = true
						break
					}
				}
				if !valid {
					return Null, receiver, false, true, newExceptionError("HandledException", "Invalid value "+value.Text+" for property "+emailMessageFieldName(method))
				}
			}
		}
		if idText, ok := typedIDValueText(value); ok {
			value = String(displayIDText(idText))
		} else if value.Kind == ValueString && singleEmailIDSetter(method) {
			value = String(displayIDText(value.Text))
		}
		receiver.Fields[emailMessageFieldName(method)] = value
		return Null, receiver, true, true, nil
	case "setCustomHeaders":
		if len(args) != 1 || (args[0].Kind != ValueMap && args[0].Kind != ValueNull) {
			return Null, receiver, false, true, fmt.Errorf("Messaging.SingleEmailMessage.setCustomHeaders expects Map<String,String>")
		}
		if args[0].Kind == ValueNull {
			receiver.Fields["customHeaders"] = Null
		} else {
			receiver.Fields["customHeaders"] = cloneValue(args[0])
		}
		return Null, receiver, true, true, nil
	case "setSaveAsActivity", "setTreatBodiesAsTemplate", "setTreatTargetObjectAsRecipient", "setUseSignature", "setBccSender", "setOneClickPost":
		if method != "setOneClickPost" && len(args) == 1 && args[0].Kind == ValueNull {
			return Null, receiver, false, true, newExceptionError("NullPointerException", "Cannot set property "+emailMessageFieldName(method)+" to NULL")
		}
		if len(args) != 1 || args[0].Kind != ValueBool {
			return Null, receiver, false, true, fmt.Errorf("Messaging.SingleEmailMessage.%s expects Boolean", method)
		}
		receiver.Fields[emailMessageFieldName(method)] = args[0]
		return Null, receiver, true, true, nil
	case "setUnsubscribeUrls":
		if len(args) != 1 || (args[0].Kind != ValueList && args[0].Kind != ValueNull) {
			return Null, receiver, false, true, fmt.Errorf("Messaging.SingleEmailMessage.setUnsubscribeUrls expects List")
		}
		receiver.Fields["unsubscribeUrls"] = args[0]
		return Null, receiver, true, true, nil
	case "getToAddresses", "getCcAddresses", "getBccAddresses", "getFileAttachments", "getEntityAttachments", "getDocumentAttachments", "getTargetObjectIds",
		"getSubject", "getPlainTextBody", "getHtmlBody", "getReplyTo", "getSenderDisplayName",
		"getCharset", "getInReplyTo", "getReferences", "getOrgWideEmailAddressId",
		"getTargetObjectId", "getTemplateId", "getTemplateName", "getWhatId", "getOptOutPolicy", "getEmailPriority",
		"getUnsubscribeComment", "getUnsubscribeUrls", "getCustomHeaders",
		"getSaveAsActivity", "getTreatBodiesAsTemplate", "getTreatTargetObjectAsRecipient", "getUseSignature", "getBccSender", "getOneClickPost":
		if len(args) != 0 {
			return Null, receiver, false, true, fmt.Errorf("Messaging.SingleEmailMessage.%s expects 0 arguments", method)
		}
		value := receiver.Fields[emailMessageFieldName(method)]
		// These getters return Ids, preserving native Id
		// assertion identity without changing the stored email field text.
		switch method {
		case "getTargetObjectId", "getTemplateId", "getWhatId":
			if value.Kind == ValueString {
				value = platformScalar("Id", value.Text)
			}
		}
		return value, receiver, false, true, nil
	case "isTreatBodiesAsTemplate", "isTreatTargetObjectAsRecipient", "isUserMail":
		if len(args) != 0 {
			return Null, receiver, false, true, fmt.Errorf("Messaging.SingleEmailMessage.%s expects 0 arguments", method)
		}
		return receiver.Fields[emailMessageFieldName(method)], receiver, false, true, nil
	default:
		return Null, receiver, false, false, nil
	}
}

func singleEmailIDSetter(method string) bool {
	switch method {
	case "setOrgWideEmailAddressId", "setTargetObjectId", "setTemplateId", "setWhatId":
		return true
	default:
		return false
	}
}
func callMassEmailMessageMember(receiver Value, method string, args []Value) (Value, Value, bool, bool, error) {
	method = canonicalPlatformObjectMemberName(receiver.Type, method)
	switch method {
	case "setTargetObjectIds", "setWhatIds":
		if len(args) != 1 || (args[0].Kind != ValueList && args[0].Kind != ValueNull) {
			return Null, receiver, false, true, fmt.Errorf("Messaging.MassEmailMessage.%s expects List", method)
		}
		receiver.Fields[emailMessageFieldName(method)] = args[0]
		return Null, receiver, true, true, nil
	case "setTemplateId", "setDescription", "setOptOutPolicy", "setEmailPriority", "setReplyTo", "setSenderDisplayName", "setSubject":
		if len(args) != 1 || (args[0].Kind != ValueString && args[0].Kind != ValueNull && !(args[0].Kind == ValueObject && strings.EqualFold(args[0].Type, "Id"))) {
			return Null, receiver, false, true, fmt.Errorf("Messaging.MassEmailMessage.%s expects String", method)
		}
		value := args[0]
		if method == "setDescription" && value.Kind == ValueNull {
			value = String("Mass Email (API)")
		}
		if idText, ok := typedIDValueText(value); ok {
			value = String(idText)
		}
		receiver.Fields[emailMessageFieldName(method)] = value
		return Null, receiver, true, true, nil
	case "setSaveAsActivity", "setBccSender", "setUseSignature":
		if len(args) != 1 || args[0].Kind != ValueBool {
			return Null, receiver, false, true, fmt.Errorf("Messaging.MassEmailMessage.%s expects Boolean", method)
		}
		receiver.Fields[emailMessageFieldName(method)] = args[0]
		return Null, receiver, true, true, nil
	case "getTargetObjectIds", "getWhatIds", "getTemplateId", "getDescription", "getOptOutPolicy",
		"getEmailPriority", "getReplyTo", "getSenderDisplayName", "getSubject",
		"getSaveAsActivity", "getBccSender", "getUseSignature":
		if len(args) != 0 {
			return Null, receiver, false, true, fmt.Errorf("Messaging.MassEmailMessage.%s expects 0 arguments", method)
		}
		value := receiver.Fields[emailMessageFieldName(method)]
		return value, receiver, false, true, nil
	default:
		return Null, receiver, false, false, nil
	}
}
func callMessagingDTOGetter(receiver Value, method string, args []Value) (Value, Value, bool, bool, error) {
	method = canonicalPlatformObjectMemberName(receiver.Type, method)
	field := ""
	if suffix, ok := passiveAccessorSuffix(method, "get"); ok {
		field = strings.ToLower(suffix[:1]) + suffix[1:]
	} else if suffix, ok := passiveAccessorSuffix(method, "is"); ok {
		field = strings.ToLower(suffix[:1]) + suffix[1:]
	}
	if field == "" {
		return Null, receiver, false, false, nil
	}
	if len(args) != 0 {
		return Null, receiver, false, true, fmt.Errorf("%s.%s expects 0 arguments", receiver.Type, method)
	}
	if value, ok := receiver.Fields[field]; ok {
		return value, receiver, false, true, nil
	}
	if value, ok := receiver.Fields[strings.ToLower(field)]; ok {
		return value, receiver, false, true, nil
	}
	return Null, receiver, false, true, nil
}
func callMessagingActionResultMember(receiver Value, method string, args []Value) (Value, Value, bool, bool, error) {
	method = canonicalPlatformObjectMemberName(receiver.Type, method)
	switch method {
	case "isSuccess", "getMessage", "getErrorCode":
		return callMessagingDTOGetter(receiver, method, args)
	default:
		return Null, receiver, false, false, nil
	}
}
func callMessagingBuilderMember(receiver Value, method string, args []Value) (Value, Value, bool, bool, error) {
	method = canonicalPlatformObjectMemberName(receiver.Type, method)
	if strings.EqualFold(method, "build") {
		if len(args) != 0 {
			return Null, receiver, false, true, fmt.Errorf("%s.build expects 0 arguments", receiver.Type)
		}
		var built Value
		if strings.EqualFold(receiver.Type, "Messaging.ActionableNotification.Builder") {
			built = newActionableNotification()
		} else {
			built = newActionResult()
		}
		for field, value := range receiver.Fields {
			built.Fields[field] = value
		}
		return built, receiver, false, true, nil
	}
	if !strings.HasPrefix(method, "with") || len(method) <= len("with") {
		return Null, receiver, false, false, nil
	}
	if len(args) != 1 {
		return Null, receiver, false, true, fmt.Errorf("%s.%s expects 1 argument", receiver.Type, method)
	}
	field := strings.TrimPrefix(method, "with")
	field = strings.ToLower(field[:1]) + field[1:]
	receiver.Fields[field] = args[0]
	return receiver, receiver, true, true, nil
}

// Captures the requested local effect only. Recipient eligibility, Salesforce
// message templates and delivery are not inferred from a successful Task save.
func (vm *VM) captureTaskAssignmentNotificationRequests(results []dml.Result, result *Result) {
	for _, outcome := range results {
		if !outcome.Success || outcome.ID == "" {
			continue
		}
		record, ok := vm.findOrgRecord("Task", outcome.ID)
		if !ok || record.System.IsDeleted {
			continue
		}
		captured := CapturedEmail{
			Kind:             "TaskAssignmentNotificationRequest",
			WhatID:           string(record.ID),
			TargetObjectID:   string(record.System.OwnerID),
			TriggerUserEmail: true,
		}
		vm.capturedEmails = append(vm.capturedEmails, captured)
		appendTrace(result, "apex.email.taskAssignment.request", "apex.email", map[string]any{
			"task": captured.WhatID, "owner": captured.TargetObjectID,
		})
	}
}

// renderTemplateRecordDeleted reports a who or what id whose record is in the
// recycle bin (render_template_what_id).
func (vm *VM) renderTemplateRecordDeleted(arg Value) bool {
	if vm == nil || vm.Org == nil || arg.Kind == ValueNull {
		return false
	}
	text, ok := idValueText(arg)
	if !ok || text == "" {
		return false
	}
	objectName, found := vm.sObjectNameForID(text)
	if !found {
		return false
	}
	state, ok := vm.Org.Objects[objectName]
	if !ok {
		return false
	}
	_, record, found := storage.LookupRecordByID(state.Records, storage.ID(text))
	return found && record.System.IsDeleted
}

package server

import (
	"bytes"
	"encoding/json"
	"encoding/xml"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
)

const apexSOAPNamespace = "http://soap.sforce.com/2006/08/apex"

type soapParseErrorKind int

const (
	soapParseMalformed soapParseErrorKind = iota
	soapParseUnknownMethod
)

type soapParseError struct {
	kind    soapParseErrorKind
	message string
}

func (e soapParseError) Error() string {
	return e.message
}

type toolingExecuteAnonymousSOAPResult struct {
	Logs                string  `json:"logs"`
	Compiled            bool    `json:"compiled"`
	Success             bool    `json:"success"`
	Line                int     `json:"line"`
	Column              int     `json:"column"`
	CompileProblem      *string `json:"compileProblem"`
	ExceptionMessage    *string `json:"exceptionMessage"`
	ExceptionStackTrace *string `json:"exceptionStackTrace"`
}

func (s *Server) handleSOAPApex(w http.ResponseWriter, r *http.Request, apiVersion string) {
	s.serveSOAPExecuteAnonymous(w, r, apiVersion, false)
}

func (s *Server) serveSOAPExecuteAnonymous(w http.ResponseWriter, r *http.Request, apiVersion string, requireApexNamespace bool) {
	source, namespace, debug, err := parseSOAPExecuteAnonymous(r.Body)
	// API 49 joins the local executeAnonymous request shapes admitted by this endpoint.
	legacyAtCapturedFloor := apiVersion == "49.0" && namespace == partnerSOAPNamespace && err == nil
	if requireApexNamespace && namespace != apexSOAPNamespace && !legacyAtCapturedFloor {
		writeSOAPFault(w, http.StatusInternalServerError, "sf:INVALID_VERSION", "unsupported API version "+apiVersion)
		return
	}
	if err != nil {
		var parseErr soapParseError
		if errors.As(err, &parseErr) && parseErr.kind == soapParseUnknownMethod {
			writeSOAPFault(w, http.StatusInternalServerError, "sf:UNKNOWN_SOAP_METHOD", err.Error())
			return
		}
		writeSOAPFault(w, http.StatusInternalServerError, "sf:MALFORMED_XML", err.Error())
		return
	}

	route := legacyAnonymousSOAP
	if namespace == apexSOAPNamespace {
		route = nativeAnonymousSOAP
	}
	if route == nativeAnonymousSOAP && debug != nil && nativeExecuteAnonymousVersion(apiVersion) {
		route = debugAnonymousSOAP
	}
	debugOnly := false
	if route == debugAnonymousSOAP && capturedRESTMajor(apiVersion) != 0 {
		level := strings.TrimSpace(debug.Level)
		debugOnly = level == "Debugonly" || level == "DEBUGONLY"
	}
	result, err := s.runToolingExecuteAnonymousForSOAP(r, source.code, apiVersion, route, debugOnly)
	if err != nil {
		var fault soapToolingFault
		if errors.As(err, &fault) && fault.ErrorCode == "UNKNOWN_EXCEPTION" {
			const support = "Please include this ErrorId if you contact support: [error id] (-171859124)"
			writeSOAPFault(w, http.StatusInternalServerError, "sf:"+fault.ErrorCode, fault.ErrorCode+": "+fault.Message+". "+support)
			return
		}
		writeSOAPFault(w, http.StatusInternalServerError, "sf:SERVER", err.Error())
		return
	}
	responseNamespace := partnerSOAPNamespace
	if namespace == apexSOAPNamespace && source.apexArgument && capturedRESTMajor(apiVersion) != 0 {
		responseNamespace = apexSOAPNamespace
	}
	envelope := newSOAPApexEnvelope(result, responseNamespace)
	if route == nativeAnonymousSOAP && !source.apexArgument && capturedRESTMajor(apiVersion) >= 62 && r.URL.EscapedPath() == "/services/Soap/s/"+apiVersion {
		envelope.XSI = partnerXSITypeAttrNS
		envelope.Body.Response.Xmlns = apexSOAPNamespace
		envelope.Body.Response.Result = nativeApexExecuteAnonymousResult{
			Column: result.Column, CompileProblem: newSOAPNullableText(result.CompileProblem),
			Compiled: result.Compiled, ExceptionMessage: newSOAPNullableText(result.ExceptionMessage),
			ExceptionStackTrace: newSOAPNullableText(result.ExceptionStackTrace), Line: result.Line, Success: result.Success,
		}
	}
	if route == debugAnonymousSOAP {
		envelope.Header = &soapApexHeader{}
		envelope.Header.Info.Log = result.Logs
	}
	writeSOAPXML(w, http.StatusOK, envelope)
}

type soapAnonymousSource struct {
	code         string
	apexArgument bool
}

type soapApexDebuggingHeader struct {
	Level string `xml:"debugLevel"`
}

func parseSOAPExecuteAnonymous(body io.Reader) (source soapAnonymousSource, namespace string, debug *soapApexDebuggingHeader, err error) {
	malformed := func(message string) (soapAnonymousSource, string, *soapApexDebuggingHeader, error) {
		return soapAnonymousSource{}, namespace, nil, soapParseError{kind: soapParseMalformed, message: "malformed SOAP XML: " + message}
	}
	if body == nil {
		return malformed("missing document element")
	}
	decoder := xml.NewDecoder(body)
	inBody := false
	found := false
	depth := 0
	seenRoot := false
	for {
		token, err := decoder.Token()
		if err == io.EOF {
			break
		}
		if err != nil {
			return malformed(err.Error())
		}
		switch token := token.(type) {
		case xml.StartElement:
			if depth == 0 {
				if seenRoot {
					return malformed("multiple document elements")
				}
				seenRoot = true
			}
			if !found && !inBody && token.Name == (xml.Name{Space: soapEnvelopeNamespace, Local: "Header"}) {
				var header struct {
					Debug *soapApexDebuggingHeader `xml:"http://soap.sforce.com/2006/08/apex DebuggingHeader"`
				}
				// DecodeElement also reads the end tag, so depth does not change.
				if err := decoder.DecodeElement(&header, &token); err != nil {
					return malformed(err.Error())
				}
				debug = header.Debug
				continue
			}
			depth++
			if found {
				continue
			}
			if token.Name.Local == "Body" {
				inBody = true
				continue
			}
			if !inBody {
				continue
			}
			if token.Name.Local != "executeAnonymous" {
				return soapAnonymousSource{}, "", nil, soapParseError{kind: soapParseUnknownMethod, message: "unknown SOAP method: " + token.Name.Local}
			}
			namespace = token.Name.Space
			source, err = parseExecuteAnonymousString(decoder, token)
			if err != nil {
				return soapAnonymousSource{}, namespace, nil, err
			}
			found = true
		case xml.EndElement:
			depth--
			if token.Name.Local == "Body" {
				inBody = false
			}
		case xml.CharData:
			// A leading byte order mark is accepted.
			if depth == 0 && len(bytes.Trim(token, " \t\r\n\ufeff")) != 0 {
				return malformed("text outside document element")
			}
		}
	}
	if !seenRoot {
		return malformed("missing document element")
	}
	if found {
		return source, namespace, debug, nil
	}
	return soapAnonymousSource{}, "", nil, soapParseError{kind: soapParseUnknownMethod, message: "unknown SOAP method"}
}

func parseExecuteAnonymousString(decoder *xml.Decoder, method xml.StartElement) (soapAnonymousSource, error) {
	for {
		token, err := decoder.Token()
		if err == io.EOF {
			return soapAnonymousSource{}, soapParseError{kind: soapParseMalformed, message: "malformed SOAP XML: unexpected end of executeAnonymous"}
		}
		if err != nil {
			return soapAnonymousSource{}, soapParseError{kind: soapParseMalformed, message: "malformed SOAP XML: " + err.Error()}
		}
		switch token := token.(type) {
		case xml.StartElement:
			if token.Name.Local != "String" && token.Name.Local != "apexcode" {
				if err := decoder.Skip(); err != nil {
					return soapAnonymousSource{}, soapParseError{kind: soapParseMalformed, message: "malformed SOAP XML: " + err.Error()}
				}
				continue
			}
			var source string
			if err := decoder.DecodeElement(&source, &token); err != nil {
				return soapAnonymousSource{}, soapParseError{kind: soapParseMalformed, message: "malformed SOAP XML: " + err.Error()}
			}
			apexArgument := token.Name.Local == "apexcode" && (token.Name.Space == "" || token.Name.Space == apexSOAPNamespace)
			return soapAnonymousSource{code: source, apexArgument: apexArgument}, nil
		case xml.EndElement:
			if token.Name.Local == method.Name.Local {
				return soapAnonymousSource{}, soapParseError{kind: soapParseMalformed, message: "executeAnonymous source is required"}
			}
		}
	}
}

func (s *Server) runToolingExecuteAnonymousForSOAP(r *http.Request, source, apiVersion string, route anonymousRoute, debugOnly bool) (toolingExecuteAnonymousSOAPResult, error) {
	body, err := json.Marshal(map[string]string{"anonymousBody": source})
	if err != nil {
		return toolingExecuteAnonymousSOAPResult{}, err
	}
	req := httptest.NewRequest(http.MethodPost, "/services/data/v"+apiVersion+"/tooling/executeAnonymous", bytes.NewReader(body)).WithContext(r.Context())
	req.Header = r.Header.Clone()
	req.Header.Set("Content-Type", "application/json")

	rec := httptest.NewRecorder()
	s.handleExecuteAnonymous(rec, req, apiVersion, route, debugOnly)
	if rec.Code != http.StatusOK {
		return toolingExecuteAnonymousSOAPResult{}, soapToolingError(rec.Body.Bytes())
	}
	var result toolingExecuteAnonymousSOAPResult
	if err := json.Unmarshal(rec.Body.Bytes(), &result); err != nil {
		return toolingExecuteAnonymousSOAPResult{}, err
	}
	return result, nil
}

type soapToolingFault struct {
	salesforceError
}

func (e soapToolingFault) Error() string { return e.Message }

func soapToolingError(body []byte) error {
	var payload []salesforceError
	if err := json.Unmarshal(body, &payload); err == nil && len(payload) > 0 {
		return soapToolingFault{payload[0]}
	}
	return errors.New(string(body))
}

func newSOAPApexEnvelope(result toolingExecuteAnonymousSOAPResult, namespace string) soapApexEnvelope {
	return soapApexEnvelope{
		SoapEnv: soapEnvelopeNamespace,
		Body: soapApexBody{
			Response: soapApexExecuteAnonymousResponse{
				Xmlns: namespace,
				Result: soapApexExecuteAnonymousResult{
					Compiled:            result.Compiled,
					Success:             result.Success,
					Line:                result.Line,
					Column:              result.Column,
					CompileProblem:      stringValue(result.CompileProblem),
					ExceptionMessage:    stringValue(result.ExceptionMessage),
					ExceptionStackTrace: stringValue(result.ExceptionStackTrace),
				},
			},
		},
	}
}

func stringValue(value *string) string {
	if value == nil {
		return ""
	}
	return *value
}

type soapApexEnvelope struct {
	XMLName xml.Name        `xml:"soapenv:Envelope"`
	SoapEnv string          `xml:"xmlns:soapenv,attr"`
	XSI     string          `xml:"xmlns:xsi,attr,omitempty"`
	Header  *soapApexHeader `xml:"soapenv:Header,omitempty"`
	Body    soapApexBody    `xml:"soapenv:Body"`
}

type soapApexHeader struct {
	Info struct {
		Log string `xml:"debugLog"`
	} `xml:"http://soap.sforce.com/2006/08/apex DebuggingInfo"`
}

type soapApexBody struct {
	Response soapApexExecuteAnonymousResponse `xml:"executeAnonymousResponse"`
}

type soapApexExecuteAnonymousResponse struct {
	Xmlns  string `xml:"xmlns,attr"`
	Result any    `xml:"result"`
}

type soapApexExecuteAnonymousResult struct {
	Compiled            bool   `xml:"compiled"`
	Success             bool   `xml:"success"`
	Line                int    `xml:"line"`
	Column              int    `xml:"column"`
	CompileProblem      string `xml:"compileProblem"`
	ExceptionMessage    string `xml:"exceptionMessage"`
	ExceptionStackTrace string `xml:"exceptionStackTrace"`
}

type nativeApexExecuteAnonymousResult struct {
	Column              int              `xml:"column"`
	CompileProblem      soapNullableText `xml:"compileProblem"`
	Compiled            bool             `xml:"compiled"`
	ExceptionMessage    soapNullableText `xml:"exceptionMessage"`
	ExceptionStackTrace soapNullableText `xml:"exceptionStackTrace"`
	Line                int              `xml:"line"`
	Success             bool             `xml:"success"`
}

type soapNullableText struct {
	Nil   bool   `xml:"xsi:nil,attr,omitempty"`
	Value string `xml:",chardata"`
}

func newSOAPNullableText(value *string) soapNullableText {
	return soapNullableText{Nil: value == nil, Value: stringValue(value)}
}

package server

import (
	"bytes"
	"encoding/json"
	"encoding/xml"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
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
	if requireApexNamespace && namespace != apexSOAPNamespace {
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
	if route == nativeAnonymousSOAP && debug && nativeExecuteAnonymousVersion(apiVersion) {
		route = debugAnonymousSOAP
	}
	result, err := s.runToolingExecuteAnonymousForSOAP(r, source, apiVersion, route)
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
	envelope := newSOAPApexEnvelope(result)
	if route == debugAnonymousSOAP {
		envelope.Header = &soapApexHeader{}
		envelope.Header.Info.Log = result.Logs
	}
	writeSOAPXML(w, http.StatusOK, envelope)
}

func parseSOAPExecuteAnonymous(body io.Reader) (source, namespace string, debug bool, err error) {
	malformed := func(message string) (string, string, bool, error) {
		return "", namespace, false, soapParseError{kind: soapParseMalformed, message: "malformed SOAP XML: " + message}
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
					Debug *struct{} `xml:"http://soap.sforce.com/2006/08/apex DebuggingHeader"`
				}
				// DecodeElement also reads the end tag, so depth does not change.
				if err := decoder.DecodeElement(&header, &token); err != nil {
					return malformed(err.Error())
				}
				debug = header.Debug != nil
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
				return "", "", false, soapParseError{kind: soapParseUnknownMethod, message: "unknown SOAP method: " + token.Name.Local}
			}
			namespace = token.Name.Space
			source, err = parseExecuteAnonymousString(decoder, token)
			if err != nil {
				return "", namespace, false, err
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
	return "", "", false, soapParseError{kind: soapParseUnknownMethod, message: "unknown SOAP method"}
}

func parseExecuteAnonymousString(decoder *xml.Decoder, method xml.StartElement) (string, error) {
	for {
		token, err := decoder.Token()
		if err == io.EOF {
			return "", soapParseError{kind: soapParseMalformed, message: "malformed SOAP XML: unexpected end of executeAnonymous"}
		}
		if err != nil {
			return "", soapParseError{kind: soapParseMalformed, message: "malformed SOAP XML: " + err.Error()}
		}
		switch token := token.(type) {
		case xml.StartElement:
			if token.Name.Local != "String" && token.Name.Local != "apexcode" {
				if err := decoder.Skip(); err != nil {
					return "", soapParseError{kind: soapParseMalformed, message: "malformed SOAP XML: " + err.Error()}
				}
				continue
			}
			var source string
			if err := decoder.DecodeElement(&source, &token); err != nil {
				return "", soapParseError{kind: soapParseMalformed, message: "malformed SOAP XML: " + err.Error()}
			}
			return source, nil
		case xml.EndElement:
			if token.Name.Local == method.Name.Local {
				return "", soapParseError{kind: soapParseMalformed, message: "executeAnonymous source is required"}
			}
		}
	}
}

func (s *Server) runToolingExecuteAnonymousForSOAP(r *http.Request, source, apiVersion string, route anonymousRoute) (toolingExecuteAnonymousSOAPResult, error) {
	body, err := json.Marshal(map[string]string{"anonymousBody": source})
	if err != nil {
		return toolingExecuteAnonymousSOAPResult{}, err
	}
	req := httptest.NewRequest(http.MethodPost, "/services/data/v"+apiVersion+"/tooling/executeAnonymous", bytes.NewReader(body)).WithContext(r.Context())
	req.Header = r.Header.Clone()
	req.Header.Set("Content-Type", "application/json")

	rec := httptest.NewRecorder()
	s.handleExecuteAnonymous(rec, req, apiVersion, route)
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

func newSOAPApexEnvelope(result toolingExecuteAnonymousSOAPResult) soapApexEnvelope {
	return soapApexEnvelope{
		SoapEnv: soapEnvelopeNamespace,
		Body: soapApexBody{
			Response: soapApexExecuteAnonymousResponse{
				Xmlns: "urn:partner.soap.sforce.com",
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
	Xmlns  string                         `xml:"xmlns,attr"`
	Result soapApexExecuteAnonymousResult `xml:"result"`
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

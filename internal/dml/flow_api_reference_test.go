package dml

import (
	"net/url"
	"strings"
	"testing"
)

func TestFlowPartnerEndpointDomain(t *testing.T) {
	for _, domain := range []string{"", "https://configured.example.test"} {
		org := testOrg()
		org.DomainURL = domain
		engine := NewEngine(&org)
		value, ok := engine.flowAPIReference("$Api.Partner_Server_URL_560")
		if !ok {
			t.Fatal("missing Partner API endpoint")
		}
		endpoint, err := url.Parse(value.String)
		if err != nil || endpoint.Scheme != "https" || !strings.HasPrefix(endpoint.Path, "/services/Soap/u/56.0/") {
			t.Fatal("invalid Partner API endpoint")
		}
		if domain == "" && !strings.HasSuffix(endpoint.Hostname(), ".salesforce.com") {
			t.Error("default Partner API endpoint does not have the Salesforce hostname suffix")
		}
		if domain != "" && endpoint.Hostname() != "configured.example.test" {
			t.Error("Partner API endpoint lost the configured org domain")
		}
	}
}

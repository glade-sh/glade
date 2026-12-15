package server

import (
	"encoding/xml"
	"net/http"
	"slices"
)

const metadataSOAPNamespace = "http://soap.sforce.com/2006/04/metadata"

type metadataDescribeEnvelope struct {
	XMLName xml.Name                 `xml:"soapenv:Envelope"`
	SoapEnv string                   `xml:"xmlns:soapenv,attr"`
	Result  metadataDescribeResponse `xml:"soapenv:Body>describeMetadataResponse"`
}

type metadataDescribeResponse struct {
	Namespace string                 `xml:"xmlns,attr"`
	Result    metadataDescribeResult `xml:"result"`
}

type metadataDescribeResult struct {
	Objects               []metadataSOAPType `xml:"metadataObjects"`
	OrganizationNamespace string             `xml:"organizationNamespace"`
	PartialSaveAllowed    bool               `xml:"partialSaveAllowed"`
	TestRequired          bool               `xml:"testRequired"`
}

type metadataSOAPType struct {
	DirectoryName string `xml:"directoryName"`
	InFolder      bool   `xml:"inFolder"`
	MetaFile      bool   `xml:"metaFile"`
	Suffix        string `xml:"suffix,omitempty"`
	Name          string `xml:"xmlName"`
}

func (s *Server) serveMetadataDescribe(w http.ResponseWriter, r *http.Request, version string) bool {
	if r.Body == nil {
		return false
	}
	method, node, err := parsePartnerSOAPBody(r.Body)
	if err != nil || method != "describeMetadata" || node.Name.Space != metadataSOAPNamespace ||
		node.firstChildText("asOfVersion") != version {
		return false
	}

	// CustomSite is available even when the project contains no sites.
	types := []string{"CustomSite"}
	// The repeated API 68 Developer capture also lists this type in an empty project.
	if version == "68.0" {
		types = append(types, "PrivacyPolicyDefinition")
	}
	for _, component := range s.Source.Components {
		types = append(types, component.Type)
	}
	slices.Sort(types)
	types = slices.Compact(types)
	objects := make([]metadataSOAPType, 0, len(types))
	for _, name := range types {
		object := metadataSOAPType{
			DirectoryName: metadataDirectoryName(name),
			MetaFile:      metadataTypeHasMetaFile(name),
			Suffix:        metadataSuffix(name),
			Name:          name,
		}
		if name == "CustomSite" {
			object.DirectoryName = "sites"
			object.Suffix = "site"
		}
		objects = append(objects, object)
	}
	writeSOAPXML(w, http.StatusOK, metadataDescribeEnvelope{
		SoapEnv: soapEnvelopeNamespace,
		Result: metadataDescribeResponse{
			Namespace: metadataSOAPNamespace,
			Result:    metadataDescribeResult{Objects: objects, OrganizationNamespace: s.Source.Project.Namespace},
		},
	})
	return true
}

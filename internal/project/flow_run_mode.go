package project

import (
	"bytes"
	"crypto/sha256"
	"encoding/xml"
	"fmt"
	"path/filepath"
	"strconv"
	"strings"
	"sync"

	"github.com/glade-sh/glade/internal/apexversion"
	"github.com/glade-sh/glade/internal/diagnostic"
)

// flowShapeCache maps a Flow file's content hash to its parsed shape, so
// repeated identity checks read a file but parse it once. It is cleared when it
// grows past flowShapeCacheLimit.
var (
	flowShapeCacheMu sync.Mutex
	flowShapeCache   = map[[sha256.Size]byte]FlowVersionShape{}
)

const flowShapeCacheLimit = 8192

func flowShapeForContent(data []byte) (FlowVersionShape, bool) {
	key := sha256.Sum256(data)
	flowShapeCacheMu.Lock()
	shape, ok := flowShapeCache[key]
	flowShapeCacheMu.Unlock()
	if ok {
		return shape, true
	}
	var parsed struct {
		APIVersion string `xml:"apiVersion"`
		RunInMode  string `xml:"runInMode"`
		Start      struct {
			Object      string `xml:"object"`
			TriggerType string `xml:"triggerType"`
		} `xml:"start"`
		Subflows []FlowVersionSubflow `xml:"subflows"`
		Actions  []flowVersionAction  `xml:"actionCalls"`
	}
	if err := xml.Unmarshal(data, &parsed); err != nil {
		return FlowVersionShape{}, false
	}
	shape = FlowVersionShape{
		APIVersion: strings.TrimSpace(parsed.APIVersion),
		RunInMode:  strings.TrimSpace(parsed.RunInMode),
		Subflows:   parsed.Subflows,
	}
	shape.APIVersionProblem, shape.APIVersionPosition = flowAPIVersionProblem(data)
	for _, action := range parsed.Actions {
		if len(action.NameSegments) > 0 {
			shape.HasActionNameSegment = true
		}
		if len(action.Offsets) > 0 {
			shape.HasActionOffset = true
		}
		if action.TransactionModel == nil {
			continue
		}
		// Native captures cover Apex actions and the Rel_EM1–EM3 email actions.
		if strings.EqualFold(strings.TrimSpace(action.Type), "apex") && shape.ActionTransactionModelPosition.Line == 0 {
			shape.ActionTransactionModelPosition = action.start
		}
		if *action.TransactionModel != "" && action.Type == "emailSimple" &&
			parsed.Start.Object == "Contact" && parsed.Start.TriggerType == "RecordAfterSave" {
			shape.HasEmailTransactionModel = true
		}
	}
	flowShapeCacheMu.Lock()
	if len(flowShapeCache) >= flowShapeCacheLimit {
		flowShapeCache = map[[sha256.Size]byte]FlowVersionShape{}
	}
	flowShapeCache[key] = shape
	flowShapeCacheMu.Unlock()
	return shape, true
}

type flowVersionAction struct {
	start            diagnostic.Position
	Type             string   `xml:"actionType"`
	TransactionModel *string  `xml:"flowTransactionModel"`
	NameSegments     []string `xml:"nameSegment"`
	Offsets          []string `xml:"offset"`
}

// Salesforce places the property rejection immediately after the opening actionCalls tag.
func (action *flowVersionAction) UnmarshalXML(decoder *xml.Decoder, start xml.StartElement) error {
	line, column := decoder.InputPos()
	action.start = diagnostic.Position{Line: line, Column: column, Offset: int(decoder.InputOffset())}
	type fields flowVersionAction
	return decoder.DecodeElement((*fields)(action), &start)
}

// FlowVersionRejection names a Flow file that Salesforce rejects at deploy
// time because a property needs a later Flow API version.
type FlowVersionRejection struct {
	Code     string
	File     string
	Message  string
	Position diagnostic.Position
}

// FlowVersionShape contains the Flow metadata used by version-dependent deploy checks.
type FlowVersionShape struct {
	APIVersion                     string
	APIVersionProblem              string              `json:",omitempty"`
	APIVersionPosition             diagnostic.Position `json:",omitzero"`
	RunInMode                      string
	ActionTransactionModelPosition diagnostic.Position  `json:",omitzero"`
	HasEmailTransactionModel       bool                 `json:",omitempty"`
	HasActionNameSegment           bool                 `json:",omitempty"`
	HasActionOffset                bool                 `json:",omitempty"`
	Subflows                       []FlowVersionSubflow `json:",omitempty"`
}

// FlowVersionSubflow identifies a call to another deployed Flow.
type FlowVersionSubflow struct {
	Name     string `xml:"name"`
	FlowName string `xml:"flowName"`
}

// FlowVersionShapes selects files that use version-dependent properties and
// reads their shape once for both the index diagnostics and cache identity.
func FlowVersionShapes(p Project, read func(string) ([]byte, error)) map[string]FlowVersionShape {
	if len(p.FlowFiles) == 0 {
		return nil
	}
	if read == nil {
		read = p.ReadFile
	}
	manifestVersion, _ := apexversion.NormalizeSource(p.RequestedSourceVersion())
	checkSubflows := manifestVersion == "50.0"
	var shapes map[string]FlowVersionShape
	var callers []string
	mayRefuse := false
	for _, file := range p.FlowFiles {
		if IsInstalledDependencyFile(file) {
			continue
		}
		data, err := read(file)
		if err == nil && !checkSubflows && bytes.Contains(data, []byte("subflows")) {
			callers = append(callers, file)
		}
		if err != nil || (!mayRefuseFlowAPIVersion(data) &&
			!bytes.Contains(data, []byte("runInMode")) &&
			!bytes.Contains(data, []byte("flowTransactionModel")) &&
			!bytes.Contains(data, []byte("nameSegment")) &&
			!bytes.Contains(data, []byte("offset")) &&
			(!checkSubflows || !bytes.Contains(data, []byte("subflows")))) {
			continue
		}
		shape, ok := flowShapeForContent(data)
		if !ok {
			continue
		}
		if shapes == nil {
			shapes = make(map[string]FlowVersionShape)
		}
		mayRefuse = mayRefuse || shape.APIVersionProblem != "" || shape.RunInMode == "UserMode" || shape.ActionTransactionModelPosition.Line != 0 ||
			shape.HasEmailTransactionModel || shape.HasActionNameSegment || shape.HasActionOffset
		if !checkSubflows {
			shape.Subflows = nil
		}
		shapes[file] = shape
	}
	// A flow that calls a refused one is refused too, at every deployment version.
	if mayRefuse {
		for _, file := range callers {
			if data, err := read(file); err == nil {
				if shape, ok := flowShapeForContent(data); ok {
					shapes[file] = shape
				}
			}
		}
	}
	return shapes
}

// FlowVersionRejectionsFromShapes checks the deploy manifest schema and the
// Flow's declared runtime version separately.
func FlowVersionRejectionsFromShapes(p Project, shapes map[string]FlowVersionShape) []FlowVersionRejection {
	manifestVersion, _ := apexversion.NormalizeSource(p.RequestedSourceVersion())
	effectiveVersion, _ := apexversion.PreserveSource(p.RequestedSourceVersion())
	var rejections []FlowVersionRejection
	for _, file := range p.FlowFiles {
		shape, ok := shapes[file]
		if !ok {
			continue
		}
		if shape.APIVersionPosition.Line != 0 {
			rejections = append(rejections, FlowVersionRejection{
				Code: "GLADEFLOWPROPERTY001", File: file, Message: shape.APIVersionProblem, Position: shape.APIVersionPosition,
			})
			continue
		}
		// The source-directory deploy uses the project's version in package.xml.
		// Rel_EM1–EM3 (email) and the flow_filtered_* and flow_action_dependency
		// Apex actions reject this property with manifest 50.0. The refire
		// controls deploy Flow 50.0 with this property under manifest 67.0.
		var unsupportedActionProperty string
		var position diagnostic.Position
		version := manifestVersion
		switch {
		case shape.ActionTransactionModelPosition.Line != 0 && effectiveVersion == "50.0":
			unsupportedActionProperty = "flowTransactionModel"
			position = shape.ActionTransactionModelPosition
			version = effectiveVersion
		case shape.HasEmailTransactionModel && manifestVersion == "50.0":
			unsupportedActionProperty = "flowTransactionModel"
		// The flow_filtered_* native deployments rejected these action properties
		// against the package manifest before the named tests could run.
		case shape.HasActionNameSegment && (apexversion.Range{Since: 51, Until: 58}).Allows(manifestVersion):
			unsupportedActionProperty = "nameSegment"
		case shape.HasActionOffset && (apexversion.Range{Since: 58, Until: 61}).Allows(manifestVersion):
			unsupportedActionProperty = "offset"
		}
		if unsupportedActionProperty != "" {
			rejections = append(rejections, FlowVersionRejection{
				Code: "GLADEFLOWPROPERTY001", File: file,
				Message:  fmt.Sprintf("Property '%s' not valid in version %s", unsupportedActionProperty, version),
				Position: position,
			})
		}
		major, err := strconv.ParseFloat(shape.APIVersion, 64)
		// FLOW-DEPLOY-67-USERMODE and FLOW-DEPLOY-68 in api68_native.
		// NATIVE flow_user_mode/org.tsv 2.Aq2_none_UserMode. An omitted
		// version receives the same rejection as an explicit 49.0.
		if shape.RunInMode != "UserMode" || (err != nil && shape.APIVersion != "") || major >= 68 {
			// The run mode and property refusals come before this one
			// (flow_api_version/deploy.tsv, ModeSet).
			if shape.APIVersionProblem != "" && unsupportedActionProperty == "" {
				rejections = append(rejections, FlowVersionRejection{Code: FlowAPIVersionCode, File: file, Message: shape.APIVersionProblem})
			}
			continue
		}
		name := flowVersionComponentName(file)
		rejections = append(rejections, FlowVersionRejection{
			Code: "GLADEFLOWMODE001", File: file,
			Message: fmt.Sprintf("We can't save the %q flow. The Explicit User Mode run mode requires API version 68 or later. Select API version 68 or later, or choose a different run mode.", name),
		})
	}
	if len(rejections) != 0 {
		rejections = appendSubflowVersionRejections(p.FlowFiles, shapes, rejections)
	}
	return rejections
}

// appendSubflowVersionRejections refuses the callers of refused flows. This
// comes before a missing action of the caller, so it has the code that stops the
// search for one (NATIVE
// internal/apextest/testdata/conformance/flow_api_version/deploy.tsv
// BothATSet BothSTSet BothATWord CallMode 50.0 55.0 62.0 68.0).
func appendSubflowVersionRejections(files []string, shapes map[string]FlowVersionShape, rejections []FlowVersionRejection) []FlowVersionRejection {
	type reference struct {
		file string
		call FlowVersionSubflow
	}
	dependents := make(map[string][]reference)
	for _, file := range files {
		for _, call := range shapes[file].Subflows {
			target := strings.ToLower(strings.TrimSpace(call.FlowName))
			dependents[target] = append(dependents[target], reference{file, call})
		}
	}
	rejected := make(map[string]bool, len(rejections))
	for _, rejection := range rejections {
		rejected[rejection.File] = true
	}
	for i := 0; i < len(rejections); i++ {
		rejection := rejections[i]
		name := strings.ToLower(flowVersionComponentName(rejection.File))
		for _, ref := range dependents[name] {
			if rejected[ref.file] {
				continue
			}
			rejected[ref.file] = true
			rejections = append(rejections, FlowVersionRejection{
				Code: "GLADEFLOWPROPERTY001", File: ref.file,
				Message: fmt.Sprintf("%s (Subflow) - The flow %s doesn't exist.", ref.call.Name, ref.call.FlowName),
			})
		}
	}
	return rejections
}

func flowVersionComponentName(file string) string {
	return strings.TrimSuffix(strings.TrimSuffix(filepath.Base(file), "-meta.xml"), ".flow")
}

// installedDependencyDir is the checkout directory for installed dependency
// packages. Their metadata deploys as an installed package version under the
// package's own API version, so the consumer manifest's deploy-time Flow
// checks do not apply to it.
const installedDependencyDir = ".glade-deps"

// IsInstalledDependencyFile reports whether a file belongs to a separately installed package.
func IsInstalledDependencyFile(file string) bool {
	for _, part := range strings.Split(filepath.ToSlash(file), "/") {
		if part == installedDependencyDir {
			return true
		}
	}
	return false
}

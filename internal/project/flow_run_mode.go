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
		APIVersion        string   `xml:"apiVersion"`
		RunInMode         string   `xml:"runInMode"`
		TransactionModels []string `xml:"actionCalls>flowTransactionModel"`
	}
	if err := xml.Unmarshal(data, &parsed); err != nil {
		return FlowVersionShape{}, false
	}
	shape = FlowVersionShape{
		APIVersion:                strings.TrimSpace(parsed.APIVersion),
		RunInMode:                 strings.TrimSpace(parsed.RunInMode),
		HasActionTransactionModel: len(parsed.TransactionModels) > 0,
	}
	flowShapeCacheMu.Lock()
	if len(flowShapeCache) >= flowShapeCacheLimit {
		flowShapeCache = map[[sha256.Size]byte]FlowVersionShape{}
	}
	flowShapeCache[key] = shape
	flowShapeCacheMu.Unlock()
	return shape, true
}

// FlowVersionRejection names a Flow file that Salesforce rejects at deploy
// time because a property needs a later Flow API version.
type FlowVersionRejection struct {
	Code    string
	File    string
	Message string
}

// FlowVersionShape contains the Flow metadata used by version-dependent deploy checks.
type FlowVersionShape struct {
	APIVersion                string
	RunInMode                 string
	HasActionTransactionModel bool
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
	var shapes map[string]FlowVersionShape
	for _, file := range p.FlowFiles {
		data, err := read(file)
		if err != nil || (!bytes.Contains(data, []byte("runInMode")) && !bytes.Contains(data, []byte("flowTransactionModel"))) {
			continue
		}
		shape, ok := flowShapeForContent(data)
		if !ok {
			continue
		}
		if shapes == nil {
			shapes = make(map[string]FlowVersionShape)
		}
		shapes[file] = shape
	}
	return shapes
}

// FlowVersionRejectionsFromShapes checks the deploy manifest schema and the
// Flow's declared runtime version separately.
func FlowVersionRejectionsFromShapes(p Project, shapes map[string]FlowVersionShape) []FlowVersionRejection {
	manifestVersion, _ := apexversion.NormalizeSource(p.RequestedSourceVersion())
	var rejections []FlowVersionRejection
	for _, file := range p.FlowFiles {
		shape, ok := shapes[file]
		if !ok {
			continue
		}
		// The source-directory deploy uses the project's version in package.xml.
		// Rel_EM1–EM3 reject this property with manifest 50.0. The refire
		// controls deploy Flow 50.0 with this property under manifest 67.0.
		if shape.HasActionTransactionModel && manifestVersion == "50.0" {
			rejections = append(rejections, FlowVersionRejection{
				Code: "GLADEFLOWPROPERTY001", File: file,
				Message: "Property 'flowTransactionModel' not valid in version 50.0",
			})
		}
		major, err := strconv.ParseFloat(shape.APIVersion, 64)
		// FLOW-DEPLOY-67-USERMODE and FLOW-DEPLOY-68 in api68_native.
		if shape.RunInMode != "UserMode" || err != nil || major >= 68 {
			continue
		}
		name := strings.TrimSuffix(strings.TrimSuffix(filepath.Base(file), "-meta.xml"), ".flow")
		rejections = append(rejections, FlowVersionRejection{
			Code: "GLADEFLOWMODE001", File: file,
			Message: fmt.Sprintf("We can't save the %q flow. The Explicit User Mode run mode requires API version 68 or later. Select API version 68 or later, or choose a different run mode.", name),
		})
	}
	return rejections
}

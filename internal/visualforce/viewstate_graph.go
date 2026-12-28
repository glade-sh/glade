package visualforce

import (
	"encoding/json"

	"github.com/glade-sh/glade/internal/vm"
)

// The local state format assigns its own graph IDs. VM reference numbers are
// request-local and must never be reused by the next request. Shared collection
// and object nodes stay shared; equal but independent nodes stay independent.
type viewStateGraph struct {
	Payload    ViewStatePayload `json:"payload"`
	Nodes      []viewStateNode  `json:"nodes"`
	Controller map[string]int   `json:"controller,omitempty"`
	Extensions []map[string]int `json:"extensions,omitempty"`
}

type viewStateNode = vm.ValueNode

func marshalViewStateGraph(payload ViewStatePayload) ([]byte, error) {
	graph := viewStateGraph{Payload: payload, Nodes: []viewStateNode{}}
	graph.Nodes, graph.Controller, graph.Extensions = vm.EncodeValueGraph(payload.ControllerValues, payload.ExtensionValues)
	graph.Payload.ControllerValues, graph.Payload.ExtensionValues = nil, nil
	// Typed state supersedes the legacy string fallback. Avoid storing each
	// field twice, especially lists and the controller's observation string.
	if payload.ControllerValues != nil {
		graph.Payload.ControllerFields = viewStateFallbackFields(payload.ControllerFields, payload.ControllerValues)
	}
	if payload.ExtensionValues != nil {
		graph.Payload.ExtensionFields = make([]map[string]string, len(payload.ExtensionFields))
		for i, fields := range payload.ExtensionFields {
			if i < len(payload.ExtensionValues) {
				graph.Payload.ExtensionFields[i] = viewStateFallbackFields(fields, payload.ExtensionValues[i])
			} else {
				graph.Payload.ExtensionFields[i] = fields
			}
		}
	}
	return json.Marshal(graph)
}

func viewStateFallbackFields(fields map[string]string, values map[string]vm.Value) map[string]string {
	var out map[string]string
	for name, text := range fields {
		if _, typed := values[name]; typed {
			continue
		}
		if out == nil {
			out = make(map[string]string)
		}
		out[name] = text
	}
	return out
}

func unmarshalViewStateGraph(data []byte) (ViewStatePayload, error) {
	var envelope map[string]json.RawMessage
	if err := json.Unmarshal(data, &envelope); err != nil {
		return ViewStatePayload{}, err
	}
	if _, ok := envelope["payload"]; !ok {
		// Existing authenticated local envelopes remain readable.
		var payload ViewStatePayload
		err := json.Unmarshal(data, &payload)
		return payload, err
	}
	var graph viewStateGraph
	if err := json.Unmarshal(data, &graph); err != nil {
		return ViewStatePayload{}, err
	}
	payload := graph.Payload
	var err error
	payload.ControllerValues, payload.ExtensionValues, err = vm.DecodeValueGraph(graph.Nodes, graph.Controller, graph.Extensions)
	return payload, err
}

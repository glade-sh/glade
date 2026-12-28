package vm

import (
	"fmt"
	"maps"
	"slices"
	"sort"
)

// ValueNode stores one node of an Apex object graph across VM requests.
type ValueNode struct {
	Value           Value          `json:"value"`
	Fields          map[string]int `json:"fields,omitempty"`
	List            []int          `json:"list,omitempty"`
	Set             []int          `json:"set,omitempty"`
	Map             map[string]int `json:"map,omitempty"`
	MapKeys         map[string]int `json:"keys,omitempty"`
	MapOrder        []string       `json:"order,omitempty"`
	MapIdentityKeys []string       `json:"identityKeys,omitempty"`
	Static          string         `json:"static,omitempty"`
	Runtime         string         `json:"runtime,omitempty"`
	ExplicitScale   bool           `json:"scale,omitempty"`
	View            bool           `json:"view,omitempty"`
}

// EncodeValueGraph retains aliases across groups of named values.
func EncodeValueGraph(root map[string]Value, others []map[string]Value) ([]ValueNode, map[string]int, []map[string]int) {
	return encodeValueGraph(root, others, nil)
}

func encodeValueGraph(root map[string]Value, others []map[string]Value, prepare func(Value) Value) ([]ValueNode, map[string]int, []map[string]int) {
	nodes := []ValueNode{}
	seen := map[uint64]int{}
	var add func(Value) int
	var fields func(map[string]Value) map[string]int
	fields = func(values map[string]Value) map[string]int {
		if values == nil {
			return nil
		}
		out := make(map[string]int, len(values))
		keys := make([]string, 0, len(values))
		for name := range values {
			keys = append(keys, name)
		}
		sort.Strings(keys)
		for _, name := range keys {
			out[name] = add(values[name])
		}
		return out
	}
	items := func(values []Value) []int {
		if values == nil {
			return nil
		}
		out := make([]int, len(values))
		for i, value := range values {
			out[i] = add(value)
		}
		return out
	}
	add = func(value Value) int {
		if value.Ref != 0 {
			if id, ok := seen[value.Ref]; ok {
				return id
			}
		}
		id := len(nodes)
		nodes = append(nodes, ValueNode{})
		if value.Ref != 0 {
			seen[value.Ref] = id
		}
		if prepare != nil {
			value = prepare(value)
		}
		node := ValueNode{Value: value, Static: value.Static, Runtime: value.Runtime, ExplicitScale: value.ExplicitScale, MapOrder: value.Coll.GetMapOrder()}
		if _, view := value.Fields[collectionViewField]; view {
			// The mark is an identity of this request. The next one makes its own.
			node.View = true
			value.Fields = maps.Clone(value.Fields)
			delete(value.Fields, collectionViewField)
		}
		node.Value.Fields = nil
		node.Value.SetList(nil)
		node.Value.SetSet(nil)
		node.Value.SetMap(nil)
		node.Value.SetMapKeys(nil)
		node.Value.SetMapOrder(nil)
		node.Fields = fields(value.Fields)
		node.List, node.Set = items(value.Coll.GetList()), items(value.Coll.GetSet())
		node.Map, node.MapKeys = fields(value.Coll.GetMap()), fields(value.Coll.GetMapKeys())
		for name, key := range value.Coll.GetMapKeys() {
			if _, present := value.Coll.GetMap()[name]; present && key.Kind == ValueObject && key.Ref != 0 && name == graphIdentityMapKey(key) {
				node.MapIdentityKeys = append(node.MapIdentityKeys, name)
			}
		}
		sort.Strings(node.MapIdentityKeys)
		nodes[id] = node
		return id
	}
	first := fields(root)
	var rest []map[string]int
	if others != nil {
		rest = make([]map[string]int, len(others))
		for i, group := range others {
			rest[i] = fields(group)
		}
	}
	return nodes, first, rest
}

// VM map dispatch uses this storage key for objects without a custom hashCode.
// Only exact identity keys are marked during encoding. Recomputing all keys
// would discard retained insertion hashes when a value-based key has mutated.
func graphIdentityMapKey(key Value) string {
	return fmt.Sprintf("object:%s:ref:%d", key.Type, key.Ref)
}

// DecodeValueGraph allocates fresh references before resolving cycles.
func DecodeValueGraph(nodes []ValueNode, root map[string]int, others []map[string]int) (map[string]Value, []map[string]Value, error) {
	_, first, rest, err := decodeValueGraph(nodes, root, others)
	return first, rest, err
}

// decodeValueGraph also returns the value of each node.
func decodeValueGraph(nodes []ValueNode, root map[string]int, others []map[string]int) ([]Value, map[string]Value, []map[string]Value, error) {
	values := make([]Value, len(nodes))
	for i, node := range nodes {
		value := node.Value
		switch value.Kind {
		case ValueObject:
			value.Ref = Object(value.Type).Ref
			value.Fields = make(map[string]Value, len(node.Fields))
		case ValueList:
			value.Ref = List().Ref
			value.SetList(make([]Value, len(node.List)))
		case ValueSet:
			value.Ref = Set().Ref
			value.SetSet(make([]Value, len(node.Set)))
		case ValueMap:
			value.Ref = Map().Ref
			value.SetMap(make(map[string]Value, len(node.Map)))
			value.SetMapKeys(make(map[string]Value, len(node.MapKeys)))
		case ValueNull, ValueInt, ValueDecimal, ValueBool, ValueString:
		default:
			return nil, nil, nil, fmt.Errorf("invalid state value kind %q", value.Kind)
		}
		switch value.Kind {
		case ValueList, ValueSet, ValueMap:
			// Collections can carry VM metadata, such as a SOQL list's query.
			// Allocate it before resolving references so aliases and cycles share it.
			if node.Fields != nil {
				value.Fields = make(map[string]Value, len(node.Fields))
			}
		}
		if node.View {
			value = collectionView(value)
		}
		value.Static = node.Static
		value.Runtime = node.Runtime
		value.ExplicitScale = node.ExplicitScale
		value.SetMapOrder(slices.Clone(node.MapOrder))
		values[i] = value
	}
	resolve := func(id int) (Value, error) {
		if id < 0 || id >= len(values) {
			return Null, fmt.Errorf("invalid state graph reference")
		}
		return values[id], nil
	}
	fill := func(dst map[string]Value, src map[string]int, names map[string]string) error {
		for name, id := range src {
			value, err := resolve(id)
			if err != nil {
				return err
			}
			if replacement, ok := names[name]; ok {
				name = replacement
			}
			if _, exists := dst[name]; exists {
				return fmt.Errorf("invalid state graph duplicate map key")
			}
			dst[name] = value
		}
		return nil
	}
	for i, node := range nodes {
		value := &values[i]
		var mapNames map[string]string
		if len(node.MapIdentityKeys) != 0 {
			mapNames = make(map[string]string, len(node.MapIdentityKeys))
			for _, name := range node.MapIdentityKeys {
				keyID, present := node.MapKeys[name]
				if _, entry := node.Map[name]; !present || !entry || value.Kind != ValueMap {
					return nil, nil, nil, fmt.Errorf("invalid state graph identity map key")
				}
				key, err := resolve(keyID)
				if err != nil {
					return nil, nil, nil, err
				}
				if key.Kind != ValueObject || key.Ref == 0 {
					return nil, nil, nil, fmt.Errorf("invalid state graph identity map key")
				}
				mapNames[name] = graphIdentityMapKey(key)
			}
			for j, name := range value.Coll.GetMapOrder() {
				if replacement, ok := mapNames[name]; ok {
					value.Coll.GetMapOrder()[j] = replacement
				}
			}
		}
		for _, pair := range []struct {
			dst   map[string]Value
			src   map[string]int
			names map[string]string
		}{{value.Fields, node.Fields, nil}, {value.Coll.GetMap(), node.Map, mapNames}, {value.Coll.GetMapKeys(), node.MapKeys, mapNames}} {
			if len(pair.src) != 0 && pair.dst == nil {
				return nil, nil, nil, fmt.Errorf("invalid state graph container")
			}
			if err := fill(pair.dst, pair.src, pair.names); err != nil {
				return nil, nil, nil, err
			}
		}
		for _, pair := range []struct {
			dst []Value
			src []int
		}{{value.Coll.GetList(), node.List}, {value.Coll.GetSet(), node.Set}} {
			if len(pair.dst) != len(pair.src) {
				return nil, nil, nil, fmt.Errorf("invalid state graph collection")
			}
			for j, id := range pair.src {
				item, err := resolve(id)
				if err != nil {
					return nil, nil, nil, err
				}
				pair.dst[j] = item
			}
		}
	}
	var first map[string]Value
	var rest []map[string]Value
	if root != nil {
		first = make(map[string]Value, len(root))
		if err := fill(first, root, nil); err != nil {
			return nil, nil, nil, err
		}
	}
	if others != nil {
		rest = make([]map[string]Value, len(others))
		for i, fields := range others {
			if fields == nil {
				continue
			}
			rest[i] = make(map[string]Value, len(fields))
			if err := fill(rest[i], fields, nil); err != nil {
				return nil, nil, nil, err
			}
		}
	}
	return values, first, rest, nil
}

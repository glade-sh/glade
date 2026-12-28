package vm

import (
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"slices"
	"strconv"
	"strings"
)

// A map or set files an entry under the hash its key had on insertion. A key
// that changed later keeps that place, and the immediate copy of a Queueable
// keeps it too. A stored job keeps it without the earlier content of the key:
//
//	"="       the hash of the key as it is stored
//	"@"       the identity of the key, which has a new reference after the load
//	""        none, for a member of a set without history
//	digest    of the insertion hash, where that can hold erased content
//	other     the number that a hashCode method gave, with its map slot
const (
	currentKeyHash  = "="
	identityKeyHash = "@"
	digestKeyPrefix = "\x00digest:"
)

func isKeyDigest(hash string) bool {
	if list, ok := strings.CutPrefix(hash, customListHashPrefix); ok {
		_, hash, _ = strings.Cut(list, ":")
	}
	return strings.HasPrefix(hash, digestKeyPrefix)
}

func keyDigest(hash string) string {
	if isKeyDigest(hash) {
		// The job was stored before and submits itself again.
		return hash
	}
	bucket := customListMapBucket(hash)
	sum := sha256.Sum256([]byte(hash))
	if bucket == "" {
		return digestKeyPrefix + hex.EncodeToString(sum[:])
	}
	// Lists with custom members share a bucket. Keep its form and the slot.
	sum = sha256.Sum256([]byte(bucket))
	text := digestKeyPrefix + hex.EncodeToString(sum[:])
	return customListHashPrefix + strconv.Itoa(len(text)) + ":" + text + hash[len(bucket):]
}

// is reports whether the entry was filed under key.
func (h setInsertionHash) is(key string) bool {
	return h.key == key || strings.HasPrefix(h.key, digestKeyPrefix) && h.key == keyDigest(key)
}

// hasDigests reports whether a lookup in the map has to try the digest too.
func (c *Coll) hasDigests() bool {
	c = c.root()
	return c != nil && c.digested
}

// digestedMapKey finds the entry that a stored job filed under a digest.
func digestedMapKey(receiver Value, key string) string {
	if receiver.Coll.hasDigests() {
		if digest := keyDigest(key); digest != key {
			if _, ok := receiver.Coll.GetMap()[digest]; ok {
				return digest
			}
		}
	}
	return key
}

func numericKeyHash(hash string) bool {
	number, slot, collides := strings.Cut(hash, mapHashCollisionSuffix)
	if _, err := strconv.ParseInt(number, 10, 64); err != nil {
		return false
	}
	if !collides {
		return true
	}
	_, err := strconv.Atoi(slot)
	return err == nil
}

func currentMapKey(receiver, key Value) string {
	return mapKey(mapHashValue(madeCollectionType(receiver), key))
}

// storedMapKey describes the place of an entry without calling Apex.
func storedMapKey(receiver, key Value, raw string) string {
	prefix := string(ValueObject) + ":" + key.Type + ":hash:"
	switch {
	case key.Kind == ValueObject && key.Ref != 0 && raw == graphIdentityMapKey(key):
		return identityKeyHash
	case customObjectHashKey(key, raw) && numericKeyHash(raw[len(prefix):]):
		return raw
	case raw == currentMapKey(receiver, key):
		return currentKeyHash
	}
	return keyDigest(raw)
}

func storedSetHashes(set Value) []string {
	out := make([]string, len(set.Coll.GetSet()))
	for i, item := range set.Coll.GetSet() {
		hash := set.setInsertionHashAt(i)
		switch {
		case !hash.tracked:
		case item.Kind == ValueObject && item.Ref != 0 && hash.key == graphIdentityMapKey(item):
			out[i] = identityKeyHash
		case item.Kind == ValueObject && numericKeyHash(hash.key):
			out[i] = hash.key
		case hash.key == mapKey(item):
			out[i] = currentKeyHash
		default:
			out[i] = keyDigest(hash.key)
		}
	}
	return out
}

// restoreJobKeys files the entries of a decoded graph in their old places. A
// key can hold collections itself, so its content comes first.
func restoreJobKeys(root Value, stored map[uint64][]string) error {
	seen := make(map[uint64]bool)
	invalid := errors.New("invalid delayed job collection keys")
	var visit func(Value) error
	visitAll := func(values []Value) error {
		for _, value := range values {
			if err := visit(value); err != nil {
				return err
			}
		}
		return nil
	}
	visit = func(v Value) error {
		if v.Ref != 0 {
			if seen[v.Ref] {
				return nil
			}
			seen[v.Ref] = true
		}
		for _, child := range v.Fields {
			if err := visit(child); err != nil {
				return err
			}
		}
		if err := visitAll(v.Coll.GetList()); err != nil {
			return err
		}
		if err := visitAll(v.Coll.GetSet()); err != nil {
			return err
		}
		places := stored[v.Ref]
		switch v.Kind {
		case ValueSet:
			if len(places) != len(v.Coll.GetSet()) {
				return invalid
			}
			if len(places) == 0 {
				return nil
			}
			hashes := make([]setInsertionHash, len(places))
			for i, place := range places {
				item := v.Coll.GetSet()[i]
				switch place {
				case "":
					continue
				case identityKeyHash:
					place = graphIdentityMapKey(item)
				case currentKeyHash:
					place = mapKey(item)
				}
				hashes[i] = setInsertionHash{key: place, tracked: true}
			}
			set := Set()
			set.SetSet(v.Coll.GetSet())
			set.setHashes(hashes)
			v.Coll.copyFrom(set.Coll)
		case ValueMap:
			slots := slices.Clone(v.Coll.GetMapOrder())
			if len(places) != len(slots) {
				return invalid
			}
			m := Map()
			digested := false
			for i, slot := range slots {
				key, item := v.Coll.GetMapKeys()[slot], v.Coll.GetMap()[slot]
				if err := visit(key); err != nil {
					return err
				}
				if err := visit(item); err != nil {
					return err
				}
				raw := places[i]
				switch raw {
				case "":
					return invalid
				case identityKeyHash:
					raw = graphIdentityMapKey(key)
				case currentKeyHash:
					raw = currentMapKey(v, key)
				}
				digested = digested || strings.Contains(raw, digestKeyPrefix)
				raw = vacantMapEntryKey(m, raw)
				m.AddMapOrder(raw)
				m.Coll.GetMapKeys()[raw], m.Coll.GetMap()[raw] = key, item
			}
			m.Coll.root().digested = digested
			v.Coll.copyFrom(m.Coll)
		}
		return nil
	}
	return visit(root)
}

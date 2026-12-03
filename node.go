package main

import (
	"bytes"
	"encoding/json"
	"errors"
	"slices"
	"strconv"
)

// node is a JSON value with its object members in the order the producer
// wrote them. encoding/json's maps reorder keys, and a page that lists a
// disk's serial before its model reads as noise.
type node struct {
	kind    nodeKind
	members []member
	items   []node
	scalar  string
	isText  bool
}

type nodeKind int

const (
	missingNode nodeKind = iota
	scalarNode
	objectNode
	arrayNode
)

type member struct {
	Key   string
	Value node
}

func parseNode(b []byte) (node, error) {
	dec := json.NewDecoder(bytes.NewReader(b))
	dec.UseNumber()
	return decodeNode(dec)
}

// UnmarshalJSON lets a response of the inventory hold a node.
func (n *node) UnmarshalJSON(b []byte) error {
	v, err := parseNode(b)
	*n = v
	return err
}

func decodeNode(dec *json.Decoder) (node, error) {
	tok, err := dec.Token()
	if err != nil {
		return node{}, err
	}
	switch t := tok.(type) {
	case json.Delim:
		if t == '{' {
			return decodeObject(dec)
		}
		return decodeArray(dec)
	case string:
		return node{kind: scalarNode, scalar: t, isText: true}, nil
	case json.Number:
		return node{kind: scalarNode, scalar: t.String()}, nil
	case bool:
		return node{kind: scalarNode, scalar: strconv.FormatBool(t)}, nil
	case nil:
		return node{kind: scalarNode, scalar: "null"}, nil
	}
	return node{}, errors.New("unexpected JSON token")
}

func decodeObject(dec *json.Decoder) (node, error) {
	n := node{kind: objectNode}
	for dec.More() {
		tok, err := dec.Token()
		if err != nil {
			return node{}, err
		}
		v, err := decodeNode(dec)
		if err != nil {
			return node{}, err
		}
		n.members = append(n.members, member{Key: tok.(string), Value: v})
	}
	_, err := dec.Token()
	return n, err
}

func decodeArray(dec *json.Decoder) (node, error) {
	n := node{kind: arrayNode}
	for dec.More() {
		v, err := decodeNode(dec)
		if err != nil {
			return node{}, err
		}
		n.items = append(n.items, v)
	}
	_, err := dec.Token()
	return n, err
}

// The methods below are what the page templates see.

func (n node) IsScalar() bool { return n.kind == scalarNode }
func (n node) IsObject() bool { return n.kind == objectNode }
func (n node) IsArray() bool  { return n.kind == arrayNode }
func (n node) IsMissing() bool {
	return n.kind == missingNode
}
func (n node) Text() string      { return n.scalar }
func (n node) Members() []member { return n.members }
func (n node) Items() []node     { return n.items }

// IsTable tells whether the value is a list of objects, shown as a table
// with one row per object.
func (n node) IsTable() bool {
	if n.kind != arrayNode || len(n.items) == 0 {
		return false
	}
	for _, item := range n.items {
		if item.kind != objectNode {
			return false
		}
	}
	return true
}

// Columns returns the keys of a list of objects in the order they first
// appear: objects of one list may not all have the same keys.
func (n node) Columns() []string {
	return columnsOf(n.items)
}

func columnsOf(objects []node) []string {
	var keys []string
	for _, o := range objects {
		keys = appendMissing(keys, o.keys())
	}
	return keys
}

func (n node) keys() []string {
	var keys []string
	for _, m := range n.members {
		keys = append(keys, m.Key)
	}
	return keys
}

// appendMissing appends the items of more that list lacks, keeping the
// order they first appear in.
func appendMissing(list, more []string) []string {
	for _, item := range more {
		if !slices.Contains(list, item) {
			list = append(list, item)
		}
	}
	return list
}

func (n node) Get(key string) node {
	for _, m := range n.members {
		if m.Key == key {
			return m.Value
		}
	}
	return node{}
}

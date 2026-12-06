package main

import "strings"

// valueView is a value of a record's data as the pages show it, from its
// shape alone. Each part is a list for a template to range over, and all
// but one are empty: a template shows a value without telling shapes
// apart, and a value that is missing shows as nothing.
type valueView struct {
	Texts   []string
	Nones   []string
	Objects []objectView
	Tables  []tableView
	Items   []valueView
}

type objectView struct {
	Pairs []pairView
}

type pairView struct {
	Key   string
	Value valueView
}

// tableView is a list of objects: one row each, a column for every key.
type tableView struct {
	Count   string
	Notes   []string
	Columns []string
	Rows    [][]valueView
}

func viewValue(n node) valueView {
	switch n.kind {
	case scalarNode:
		return valueView{Texts: []string{n.scalar}}
	case objectNode:
		return viewObject(n)
	case arrayNode:
		return viewList(n.items)
	default:
		return valueView{}
	}
}

func viewNone() valueView {
	return valueView{Nones: []string{"none"}}
}

func viewObject(n node) valueView {
	if len(n.members) == 0 {
		return viewNone()
	}
	var o objectView
	for _, m := range n.members {
		o.Pairs = append(o.Pairs, pairView{Key: m.Key, Value: viewValue(m.Value)})
	}
	return valueView{Objects: []objectView{o}}
}

// viewList shows a list of objects as a table and one of scalars on a
// line. A list of anything else, as of lists, is shown item by item.
func viewList(items []node) valueView {
	switch {
	case len(items) == 0:
		return viewNone()
	case allOf(items, objectNode):
		return valueView{Tables: []tableView{viewTable(items)}}
	case allOf(items, scalarNode):
		return valueView{Texts: []string{strings.Join(scalars(items), ", ")}}
	}
	var v valueView
	for _, item := range items {
		v.Items = append(v.Items, viewValue(item))
	}
	return v
}

func allOf(items []node, kind nodeKind) bool {
	for _, item := range items {
		if item.kind != kind {
			return false
		}
	}
	return true
}

func scalars(items []node) []string {
	var texts []string
	for _, item := range items {
		texts = append(texts, item.scalar)
	}
	return texts
}

// viewTable gives the table the keys of its objects as columns, in the
// order they first appear: objects of one list may not all have the same
// keys, and a row is empty where its object has none.
func viewTable(objects []node) tableView {
	t := tableView{Count: counted(len(objects), "row")}
	t.Columns, t.Notes = firstColumns(columnsOf(objects))
	for _, o := range objects {
		t.Rows = append(t.Rows, viewCells(o, t.Columns))
	}
	return t
}

func viewCells(object node, columns []string) []valueView {
	var cells []valueView
	for _, c := range columns {
		cells = append(cells, viewValue(object.get(c)))
	}
	return cells
}

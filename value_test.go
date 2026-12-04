package main

import (
	"reflect"
	"testing"
)

func TestAValueIsShownByItsShape(t *testing.T) {
	text := func(s string) valueView { return valueView{Texts: []string{s}} }
	for data, want := range map[string]valueView{
		`"sda"`:      text("sda"),
		`512`:        text("512"),
		`["a","b"]`:  text("a, b"),
		`[]`:         viewNone(),
		`{}`:         viewNone(),
		`{"a":"x"}`:  {Objects: []objectView{{Pairs: []pairView{{Key: "a", Value: text("x")}}}}},
		`[["a"],{}]`: {Items: []valueView{text("a"), viewNone()}},
		`[{"name":"sda","size":512},{"name":"sdb","model":"X"}]`: {Tables: []tableView{{
			Count: "2 rows", Columns: []string{"name", "size", "model"},
			Rows: [][]valueView{{text("sda"), text("512"), {}}, {text("sdb"), {}, text("X")}},
		}}},
	} {
		n, err := parseNode([]byte(data))
		if err != nil {
			t.Fatal(err)
		}
		if got := viewValue(n); !reflect.DeepEqual(got, want) {
			t.Errorf("%s is shown as %+v, want %+v", data, got, want)
		}
	}
}

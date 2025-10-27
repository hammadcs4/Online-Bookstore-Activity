package main

import (
	"encoding/json"
	"testing"
)

func TestMarshalUnmarshal(t *testing.T) {
	b := Book{ID: "1", Title: "A", Author: "B", Price: 9.9, Stock: 10}
	m := make(map[string]Book)
	m[b.ID] = b
	data, err := json.Marshal(m)
	if err != nil { t.Fatal(err) }
	var m2 map[string]Book
	if err := json.Unmarshal(data, &m2); err != nil { t.Fatal(err) }
	if _, ok := m2["1"]; !ok { t.Fatalf("missing") }
}

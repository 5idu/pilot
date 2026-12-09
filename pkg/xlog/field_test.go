package xlog

import (
	"encoding/json"
	"reflect"
	"testing"
)

func TestFieldExtra(t *testing.T) {
	want := map[string]interface{}{
		"message": "中文\n\"hello\"",
		"nested":  map[string]interface{}{"enabled": true},
	}
	field := FieldExtra(want)
	if field.Key != "extra" {
		t.Fatalf("field key = %q, want extra", field.Key)
	}
	var got map[string]interface{}
	if err := json.Unmarshal([]byte(field.String), &got); err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("decoded extra = %#v, want %#v", got, want)
	}
}

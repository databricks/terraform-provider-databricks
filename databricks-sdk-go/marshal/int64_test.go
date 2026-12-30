package marshal

import (
	"encoding/json"
	"math"
	"reflect"
	"testing"
)

func TestUnmarshal_int64NumberOrString(t *testing.T) {
	type nested struct {
		ID int64 `json:"id"`
	}
	type response struct {
		ID     int64            `json:"id"`
		IDs    []int64          `json:"ids"`
		Nested nested           `json:"nested"`
		ByName map[string]int64 `json:"by_name"`
		Name   string           `json:"name"`
	}

	input := []byte(`{
		"id": "9223372036854775807",
		"ids": [1, "-9223372036854775808"],
		"nested": {"id": "3"},
		"by_name": {"four": "4"},
		"name": "5"
	}`)
	want := response{
		ID:     math.MaxInt64,
		IDs:    []int64{1, math.MinInt64},
		Nested: nested{ID: 3},
		ByName: map[string]int64{"four": 4},
		Name:   "5",
	}

	var got response
	if err := Unmarshal(input, &got); err != nil {
		t.Fatalf("Unmarshal() error = %v", err)
	}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("Unmarshal() = %#v, want %#v", got, want)
	}
}

func TestUnmarshal_invalidInt64String(t *testing.T) {
	type response struct {
		ID int64 `json:"id"`
	}

	err := Unmarshal([]byte(`{"id":"not-an-int"}`), &response{})
	if err == nil {
		t.Fatal("Unmarshal() error = nil, want non-nil")
	}
}

func TestUnmarshal_int64NullPreservesValue(t *testing.T) {
	type response struct {
		ID int64 `json:"id"`
	}

	got := response{ID: 7}
	if err := Unmarshal([]byte(`{"id":null}`), &got); err != nil {
		t.Fatalf("Unmarshal() error = %v", err)
	}
	if got.ID != 7 {
		t.Errorf("Unmarshal() ID = %d, want 7", got.ID)
	}
}

func TestUnmarshal_int64StringPreservesRawMessage(t *testing.T) {
	type response struct {
		Created int64             `json:"created"`
		Outputs []json.RawMessage `json:"outputs"`
	}

	input := []byte(`{
		"created": "7",
		"outputs": [{ "escaped": "<value>", "numbers" : [1, 2] }]
	}`)
	var baseline struct {
		Outputs []json.RawMessage `json:"outputs"`
	}
	if err := json.Unmarshal(input, &baseline); err != nil {
		t.Fatalf("json.Unmarshal() error = %v", err)
	}

	var got response
	if err := Unmarshal(input, &got); err != nil {
		t.Fatalf("Unmarshal() error = %v", err)
	}
	if got.Created != 7 {
		t.Errorf("Unmarshal() Created = %d, want 7", got.Created)
	}
	if !reflect.DeepEqual(got.Outputs, baseline.Outputs) {
		t.Errorf("Unmarshal() Outputs = %q, want %q", got.Outputs, baseline.Outputs)
	}
}

func TestNormalizeInt64Strings_preservesSkippedValuesAndWhitespace(t *testing.T) {
	type response struct {
		Raw json.RawMessage `json:"raw"`
		IDs []int64         `json:"ids"`
	}
	const input = ` { "raw" : [ {"id":"7"}, " \" }" ] ,
		"unknown" : {"nested":[1, null, "8"]}, "ids" : [ 1, "2", null, "-3" ] } `
	const want = ` { "raw" : [ {"id":"7"}, " \" }" ] ,
		"unknown" : {"nested":[1, null, "8"]}, "ids" : [ 1, 2, null, -3 ] } `
	got, err := normalizeInt64Strings([]byte(input), &response{})
	if err != nil {
		t.Fatal(err)
	}
	if string(got) != want {
		t.Errorf("normalizeInt64Strings() = %q, want %q", got, want)
	}
}

func TestUnmarshal_int64StringInAnonymousField(t *testing.T) {
	type Embedded struct {
		ID int64 `json:"id"`
	}
	type response struct {
		Embedded
	}

	var got response
	if err := Unmarshal([]byte(`{"id":"7"}`), &got); err != nil {
		t.Fatalf("Unmarshal() error = %v", err)
	}
	if got.ID != 7 {
		t.Errorf("Unmarshal() ID = %d, want 7", got.ID)
	}
}

func TestUnmarshal_customUnmarshalerInt64String(t *testing.T) {
	got := int64FieldsWithForceSend{}
	if err := json.Unmarshal([]byte(`{"id":"7"}`), &got); err != nil {
		t.Fatalf("json.Unmarshal() error = %v", err)
	}
	if got.ID != 7 {
		t.Errorf("json.Unmarshal() ID = %d, want 7", got.ID)
	}
}

func TestUnmarshal_caseInsensitiveFieldName(t *testing.T) {
	type response struct {
		Value string
	}

	var got response
	if err := Unmarshal([]byte(`{"value":"test"}`), &got); err != nil {
		t.Fatalf("Unmarshal() error = %v", err)
	}
	if got.Value != "test" {
		t.Errorf("Unmarshal() Value = %q, want %q", got.Value, "test")
	}
}

type int64FieldsWithForceSend struct {
	ID int64 `json:"id,omitempty"`

	ForceSendFields []string `json:"-"`
}

func (s *int64FieldsWithForceSend) UnmarshalJSON(data []byte) error {
	return Unmarshal(data, s)
}

type fieldLookupResponse struct {
	Folded int64 `json:"Count"`
	Exact  int64 `json:"count"`
	Other  int64 `json:"COUNT_OTHER"`
}

func TestUnmarshal_int64StringFieldLookup(t *testing.T) {
	testCases := []struct {
		name string
		data string
		want fieldLookupResponse
	}{
		{
			name: "exact match wins over an earlier case-insensitive match",
			data: `{"count":"1"}`,
			want: fieldLookupResponse{Exact: 1},
		},
		{
			name: "first case-insensitive match wins",
			data: `{"COUNT":"2"}`,
			want: fieldLookupResponse{Folded: 2},
		},
		{
			name: "case-insensitive match of a later field",
			data: `{"count_other":"3"}`,
			want: fieldLookupResponse{Other: 3},
		},
		{
			name: "unknown key is skipped",
			data: `{"missing":"4","Count":"5"}`,
			want: fieldLookupResponse{Folded: 5},
		},
	}
	// Run twice so the second pass reads field lookups from the cache.
	for pass := range 2 {
		for _, tc := range testCases {
			t.Run(tc.name, func(t *testing.T) {
				var got fieldLookupResponse
				if err := Unmarshal([]byte(tc.data), &got); err != nil {
					t.Fatalf("pass %d: Unmarshal() error = %v", pass, err)
				}
				if got != tc.want {
					t.Errorf("pass %d: Unmarshal() = %+v, want %+v", pass, got, tc.want)
				}
			})
		}
	}
}

type PromotedInt64 struct {
	Value int64 `json:"value"`
}

type duplicateTagResponse struct {
	PromotedInt64
	Text string `json:"value"`
}

func TestUnmarshal_int64StringDuplicateTagUsesFirstField(t *testing.T) {
	// The promoted int64 field comes first in VisibleFields order, so its type
	// decides how the shared key is normalized. Text also receives the value,
	// through setField's quoting fallback.
	for pass := range 2 {
		var got duplicateTagResponse
		if err := Unmarshal([]byte(`{"value":"5"}`), &got); err != nil {
			t.Fatalf("pass %d: Unmarshal() error = %v", pass, err)
		}
		want := duplicateTagResponse{PromotedInt64: PromotedInt64{Value: 5}, Text: "5"}
		if got != want {
			t.Errorf("pass %d: Unmarshal() = %+v, want %+v", pass, got, want)
		}
	}
}

type benchmarkResponse struct {
	ID          int64             `json:"id,omitempty"`
	Name        string            `json:"name,omitempty"`
	Description string            `json:"description,omitempty"`
	CreatedAt   int64             `json:"created_at,omitempty"`
	UpdatedAt   int64             `json:"updated_at,omitempty"`
	Owner       string            `json:"owner,omitempty"`
	Enabled     bool              `json:"enabled,omitempty"`
	Size        int64             `json:"size,omitempty"`
	Tags        map[string]string `json:"tags,omitempty"`
	Children    []benchmarkChild  `json:"children,omitempty"`

	ForceSendFields []string `json:"-"`
}

type benchmarkChild struct {
	ID   int64  `json:"id,omitempty"`
	Path string `json:"path,omitempty"`
	Size int64  `json:"size,omitempty"`
}

var benchmarkResponseJSON = []byte(`{
	"id": "1234567890123",
	"name": "example",
	"description": "a typical API response",
	"created_at": 1700000000000,
	"updated_at": "1700000000001",
	"owner": "someone@example.com",
	"enabled": true,
	"size": 42,
	"tags": {"team": "devtools", "env": "test"},
	"children": [
		{"id": 1, "path": "/a", "size": "10"},
		{"id": 2, "path": "/b", "size": "20"},
		{"id": 3, "path": "/c", "size": "30"}
	]
}`)

func BenchmarkUnmarshal_struct(b *testing.B) {
	b.ReportAllocs()
	for b.Loop() {
		var got benchmarkResponse
		if err := Unmarshal(benchmarkResponseJSON, &got); err != nil {
			b.Fatal(err)
		}
	}
}

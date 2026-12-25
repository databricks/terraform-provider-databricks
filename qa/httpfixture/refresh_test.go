package httpfixture

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestRefreshPreservesMatchersAcrossInterleavingAndRepeatedCalls(t *testing.T) {
	old := Call{Request: Request{Method: "POST", Path: "/items", Query: map[string][]string{"request_id": {"old"}},
		Body: &Body{JSON: map[string]any{"name": "old"}}, Matchers: Matchers{
			Query: map[string]Matcher{"request_id": {Type: AnyString}}, Headers: map[string]Matcher{"X-Request-ID": {Type: AnyString}},
			JSON: []JSONMatcher{{Path: []any{"name"}, Type: AnyString}},
		}}, Response: Response{Status: 200}}
	newCall := func() Call {
		return Call{Request: Request{Method: "POST", Path: "/items", Query: map[string][]string{"request_id": {"new"}},
			Body: &Body{JSON: map[string]any{"name": "new"}}, Headers: map[string]string{"X-Request-Id": "new-id", "User-Agent": "sdk"}},
			Response: Response{Status: 201}}
	}
	calls := []Call{{Request: Request{Method: "GET", Path: "/other"}}, newCall(), newCall(), newCall()}
	require.NoError(t, PreserveMatchers(calls, []Call{old, old}))
	for _, call := range calls[1:] {
		require.Equal(t, old.Request.Matchers, call.Request.Matchers)
		require.Equal(t, "new-id", call.Request.Headers["X-Request-Id"])
		require.NotContains(t, call.Request.Headers, "User-Agent")
		require.Equal(t, "new", call.Request.Body.JSON.(map[string]any)["name"])
	}
	require.Empty(t, calls[0].Request.Matchers)
	require.ErrorContains(t, PreserveMatchers(calls[:1], []Call{old}), "could not preserve")
}

func TestRefreshPreservesAbsentHeaders(t *testing.T) {
	get := func(name string, headers map[string]string, matchers Matchers) Call {
		return Call{Request: Request{Method: "GET", Path: "/items", Query: map[string][]string{"name": {name}},
			Headers: headers, Matchers: matchers}, Response: Response{Status: 200}}
	}
	anyRequestID := Matchers{Headers: map[string]Matcher{"X-Request-Id": {Type: AnyString}}}
	cases := []struct {
		name     string
		previous []Call
		captured []Call
		want     []Call
		wantErr  *absentHeaderSentError
	}{
		{
			name:     "capture omits the header",
			previous: []Call{get("a", map[string]string{"Accept": "application/json", "X-Absent": ""}, Matchers{})},
			captured: []Call{get("a", map[string]string{"Accept": "application/json", "User-Agent": "sdk"}, Matchers{})},
			want:     []Call{get("a", map[string]string{"Accept": "application/json", "X-Absent": ""}, Matchers{})},
		},
		{
			name:     "capture without headers",
			previous: []Call{get("a", map[string]string{"X-Absent": ""}, Matchers{})},
			captured: []Call{get("a", nil, Matchers{})},
			want:     []Call{get("a", map[string]string{"X-Absent": ""}, Matchers{})},
		},
		{
			name:     "old call with matchers",
			previous: []Call{get("a", map[string]string{"X-Absent": "", "X-Request-Id": "old"}, anyRequestID)},
			captured: []Call{get("a", map[string]string{"X-Request-Id": "new"}, Matchers{})},
			want:     []Call{get("a", map[string]string{"X-Absent": "", "X-Request-Id": "new"}, anyRequestID)},
		},
		{
			name:     "changed query falls back to the same method and path",
			previous: []Call{get("old", map[string]string{"X-Absent": ""}, Matchers{})},
			captured: []Call{get("new", nil, Matchers{})},
			want:     []Call{get("new", map[string]string{"X-Absent": ""}, Matchers{})},
		},
		{
			name: "matching old call wins over an earlier one with the same path",
			previous: []Call{
				get("other", nil, Matchers{}),
				get("a", map[string]string{"X-Absent": ""}, Matchers{}),
			},
			captured: []Call{get("a", nil, Matchers{})},
			want:     []Call{get("a", map[string]string{"X-Absent": ""}, Matchers{})},
		},
		{
			name: "changed query keeps only the checks every old call on the path shares",
			previous: []Call{
				get("a", map[string]string{"X-A": "", "X-B": ""}, Matchers{}),
				get("b", map[string]string{"X-A": ""}, Matchers{}),
			},
			captured: []Call{get("new", nil, Matchers{})},
			want:     []Call{get("new", map[string]string{"X-A": ""}, Matchers{})},
		},
		{
			name:     "changed query fails when every old call on the path forbids the header",
			previous: []Call{get("a", map[string]string{"X-A": "", "X-B": ""}, Matchers{}), get("b", map[string]string{"X-A": ""}, Matchers{})},
			captured: []Call{get("new", map[string]string{"X-A": "value"}, Matchers{})},
			wantErr:  &absentHeaderSentError{call: 1, method: "GET", path: "/items", header: "X-A", oldCall: 1},
		},
		{
			name: "an annotated call doesn't take a capture another old call matches as sent",
			previous: []Call{
				get("a", map[string]string{"X-Mode": ""}, Matchers{Query: map[string]Matcher{"name": {Type: AnyString}}}),
				get("a", map[string]string{"X-Mode": "full"}, Matchers{}),
			},
			captured: []Call{get("a", map[string]string{"X-Mode": "full"}, Matchers{}), get("a", nil, Matchers{})},
			want: []Call{
				get("a", map[string]string{"X-Mode": "full"}, Matchers{}),
				get("a", map[string]string{"X-Mode": ""}, Matchers{Query: map[string]Matcher{"name": {Type: AnyString}}}),
			},
		},
		{
			name: "matchers and absence checks come from the same old call",
			previous: []Call{
				get("a", map[string]string{"X-A": ""}, Matchers{}),
				get("any", map[string]string{"X-B": ""}, Matchers{Query: map[string]Matcher{"name": {Type: AnyString}}}),
			},
			captured: []Call{get("a", nil, Matchers{}), get("b", nil, Matchers{})},
			want: []Call{
				get("a", map[string]string{"X-B": ""}, Matchers{Query: map[string]Matcher{"name": {Type: AnyString}}}),
				get("b", map[string]string{"X-B": ""}, Matchers{Query: map[string]Matcher{"name": {Type: AnyString}}}),
			},
		},
		{
			name:     "a repeated read that sends a header its taken old call forbids fails",
			previous: []Call{get("a", map[string]string{"X-Mode": ""}, Matchers{}), get("b", nil, Matchers{})},
			captured: []Call{get("a", nil, Matchers{}), get("a", map[string]string{"X-Mode": "full"}, Matchers{})},
			wantErr:  &absentHeaderSentError{call: 2, method: "GET", path: "/items", header: "X-Mode", oldCall: 1},
		},
		{
			name:     "an extra identical read leaves the later call its checks",
			previous: []Call{get("a", map[string]string{"X-Mode": "full"}, Matchers{}), get("a", map[string]string{"X-Mode": ""}, Matchers{})},
			captured: []Call{
				get("a", map[string]string{"X-Mode": "full"}, Matchers{}),
				get("a", map[string]string{"X-Mode": "full"}, Matchers{}),
				get("a", nil, Matchers{}),
			},
			want: []Call{
				get("a", map[string]string{"X-Mode": "full"}, Matchers{}),
				get("a", map[string]string{"X-Mode": "full"}, Matchers{}),
				get("a", map[string]string{"X-Mode": ""}, Matchers{}),
			},
		},
		{
			name: "a multipart capture skips a bodyless old call",
			previous: []Call{
				{Request: Request{Method: "POST", Path: "/files", Headers: map[string]string{"X-Absent": ""}}, Response: Response{Status: 200}},
				{Request: Request{Method: "POST", Path: "/files", Body: &Body{Multipart: []MultipartPart{{Name: "f", Body: &Body{Text: new("x")}}}}},
					Response: Response{Status: 200}},
			},
			captured: []Call{{Request: Request{Method: "POST", Path: "/files", Body: &Body{Multipart: []MultipartPart{{Name: "f", Body: &Body{Text: new("x")}}}}},
				Response: Response{Status: 200}}},
			want: []Call{{Request: Request{Method: "POST", Path: "/files", Body: &Body{Multipart: []MultipartPart{{Name: "f", Body: &Body{Text: new("x")}}}}},
				Response: Response{Status: 200}}},
		},
		{
			name:     "exact match wins over one that only ignores absence",
			previous: []Call{get("a", map[string]string{"X-Mode": ""}, Matchers{}), get("a", map[string]string{"X-Mode": "full"}, Matchers{})},
			captured: []Call{get("a", map[string]string{"X-Mode": "full"}, Matchers{}), get("a", nil, Matchers{})},
			want:     []Call{get("a", map[string]string{"X-Mode": "full"}, Matchers{}), get("a", map[string]string{"X-Mode": ""}, Matchers{})},
		},
		{
			name:     "other path keeps nothing",
			previous: []Call{{Request: Request{Method: "GET", Path: "/other", Headers: map[string]string{"X-Absent": ""}}, Response: Response{Status: 200}}},
			captured: []Call{get("a", nil, Matchers{})},
			want:     []Call{get("a", nil, Matchers{})},
		},
		{
			name:     "any_string matcher overrides the empty value",
			previous: []Call{get("a", map[string]string{"X-Request-Id": ""}, anyRequestID)},
			captured: []Call{get("a", map[string]string{"X-Request-Id": "new"}, Matchers{})},
			want:     []Call{get("a", map[string]string{"X-Request-Id": "new"}, anyRequestID)},
		},
		{
			name:     "capture sends the header",
			previous: []Call{get("a", map[string]string{"X-Absent": ""}, Matchers{})},
			captured: []Call{get("a", map[string]string{"X-Absent": "value"}, Matchers{})},
			wantErr:  &absentHeaderSentError{call: 1, method: "GET", path: "/items", header: "X-Absent", oldCall: 1},
		},
		{
			name:     "capture sends the header empty",
			previous: []Call{get("a", map[string]string{"x-absent": ""}, Matchers{})},
			captured: []Call{get("a", map[string]string{"X-Absent": ""}, Matchers{})},
			wantErr:  &absentHeaderSentError{call: 1, method: "GET", path: "/items", header: "X-Absent", oldCall: 1},
		},
		{
			name:     "a repeated capture takes the old call no earlier capture took",
			previous: []Call{get("a", map[string]string{"X-Mode": "full"}, Matchers{}), get("a", map[string]string{"X-Mode": ""}, Matchers{})},
			captured: []Call{get("a", map[string]string{"X-Mode": "full"}, Matchers{}), get("a", map[string]string{"X-Mode": "full"}, Matchers{})},
			wantErr:  &absentHeaderSentError{call: 2, method: "GET", path: "/items", header: "X-Mode", oldCall: 2},
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			err := PreserveMatchers(tc.captured, tc.previous)
			if tc.wantErr != nil {
				var got *absentHeaderSentError
				require.ErrorAs(t, err, &got)
				require.Equal(t, tc.wantErr, got)
				return
			}
			require.NoError(t, err)
			require.Equal(t, tc.want, tc.captured)
		})
	}
}

package daos

import "testing"

func TestStripImageQueryString(t *testing.T) {
	cases := []struct {
		name string
		in   string
		want string
	}{
		{
			name: "empty",
			in:   "",
			want: "",
		},
		{
			name: "no_query_no_fragment",
			in:   "https://bucket.s3.amazonaws.com/file.jpg",
			want: "https://bucket.s3.amazonaws.com/file.jpg",
		},
		{
			name: "cache_bust_query",
			in:   "https://bucket.s3.amazonaws.com/file.jpg?date=1735692112345",
			want: "https://bucket.s3.amazonaws.com/file.jpg",
		},
		{
			name: "multi_param_query",
			in:   "https://bucket.s3.amazonaws.com/file.jpg?v=2&x=y",
			want: "https://bucket.s3.amazonaws.com/file.jpg",
		},
		{
			name: "fragment_only",
			in:   "https://bucket.s3.amazonaws.com/file.jpg#anchor",
			want: "https://bucket.s3.amazonaws.com/file.jpg",
		},
		{
			name: "query_and_fragment",
			in:   "https://bucket.s3.amazonaws.com/file.jpg?v=2#anchor",
			want: "https://bucket.s3.amazonaws.com/file.jpg",
		},
		{
			name: "nested_path_with_query",
			in:   "https://bucket.s3.amazonaws.com/path/to/file.jpg?v=2",
			want: "https://bucket.s3.amazonaws.com/path/to/file.jpg",
		},
		{
			name: "malformed_passes_through",
			// url.Parse is very permissive — but a control character triggers an
			// error and we should leave the value untouched rather than lose it.
			in:   "http://bad url with space and\x7fctrl",
			want: "http://bad url with space and\x7fctrl",
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got := stripImageQueryString(tc.in)
			if got != tc.want {
				t.Errorf("stripImageQueryString(%q) = %q, want %q", tc.in, got, tc.want)
			}
		})
	}
}

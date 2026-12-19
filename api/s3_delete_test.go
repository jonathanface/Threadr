package api

import "testing"

func TestS3DeleteKeyForURL(t *testing.T) {
	const customBucket = "richdocter-custom-portraits"

	cases := []struct {
		name      string
		url       string
		bucket    string
		wantKey   string
		wantOK    bool
		whyMatter string
	}{
		{
			name:      "empty_url_skipped",
			url:       "",
			bucket:    customBucket,
			wantKey:   "",
			wantOK:    false,
			whyMatter: "empty-portrait associations must not trigger any S3 call",
		},
		{
			name:      "default_in_filename_skipped",
			url:       "/img/default_association_portrait.jpg",
			bucket:    customBucket,
			wantKey:   "",
			wantOK:    false,
			whyMatter: "the filename-based default guard must still fire",
		},
		{
			name:    "default_pool_url_skipped_by_bucket_mismatch",
			url:     "https://richdocterportraits.s3.amazonaws.com/3.jpg",
			bucket:  customBucket,
			wantKey: "",
			wantOK:  false,
			whyMatter: "default-pool portraits (numbered, no 'default' in name) " +
				"must be protected by the bucket-ownership check",
		},
		{
			name:      "custom_bucket_url_returns_key",
			url:       "https://richdocter-custom-portraits.s3.us-east-1.amazonaws.com/jface-user_story_assoc_character.jpg",
			bucket:    customBucket,
			wantKey:   "jface-user_story_assoc_character.jpg",
			wantOK:    true,
			whyMatter: "normal uploaded portraits must be deletable on replace",
		},
		{
			name: "cache_bust_query_stripped_from_key",
			url: "https://richdocter-custom-portraits.s3.us-east-1.amazonaws.com" +
				"/jface_story_assoc_character.jpg?date=1735692112345",
			bucket:  customBucket,
			wantKey: "jface_story_assoc_character.jpg",
			wantOK:  true,
			whyMatter: "cache-busted URLs stored in DynamoDB must still produce the real S3 key " +
				"on delete; otherwise old objects orphan",
		},
		{
			name:      "fragment_stripped_from_key",
			url:       "https://richdocter-custom-portraits.s3.us-east-1.amazonaws.com/file.jpg#anchor",
			bucket:    customBucket,
			wantKey:   "file.jpg",
			wantOK:    true,
			whyMatter: "URL fragments must never be part of the S3 key",
		},
		{
			name:      "nested_path_preserved",
			url:       "https://richdocter-custom-portraits.s3.us-east-1.amazonaws.com/path/to/file.jpg",
			bucket:    customBucket,
			wantKey:   "path/to/file.jpg",
			wantOK:    true,
			whyMatter: "subpath keys must survive key extraction intact",
		},
		{
			name:      "empty_path_skipped",
			url:       "https://richdocter-custom-portraits.s3.us-east-1.amazonaws.com/",
			bucket:    customBucket,
			wantKey:   "",
			wantOK:    false,
			whyMatter: "a URL with no path is not a valid delete target",
		},
		{
			name:      "host_bucket_mismatch_skipped",
			url:       "https://evil-bucket.s3.amazonaws.com/file.jpg",
			bucket:    customBucket,
			wantKey:   "",
			wantOK:    false,
			whyMatter: "cross-bucket URLs must never be deleted",
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			gotKey, gotOK := s3DeleteKeyForURL(tc.url, tc.bucket)
			if gotKey != tc.wantKey || gotOK != tc.wantOK {
				t.Errorf("s3DeleteKeyForURL(%q, %q) = (%q, %v), want (%q, %v) — %s",
					tc.url, tc.bucket, gotKey, gotOK, tc.wantKey, tc.wantOK, tc.whyMatter)
			}
		})
	}
}

// deleteS3Image's guard paths must never invoke AWS. The real DeleteObject
// call needs AWS credentials which aren't present in CI; this test proves
// that skipped URLs return nil cleanly.
func TestDeleteS3Image_GuardPathsNoop(t *testing.T) {
	cases := []struct {
		name   string
		url    string
		bucket string
	}{
		{"empty", "", "any-bucket"},
		{"default_name", "/img/default_association_portrait.jpg", "any-bucket"},
		{"wrong_bucket", "https://richdocterportraits.s3.amazonaws.com/1.jpg", "richdocter-custom-portraits"},
		{
			"empty_path",
			"https://richdocter-custom-portraits.s3.us-east-1.amazonaws.com/",
			"richdocter-custom-portraits",
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if err := deleteS3Image(tc.url, tc.bucket); err != nil {
				t.Errorf("deleteS3Image(%q, %q) = %v, want nil — guard path should have skipped before AWS call",
					tc.url, tc.bucket, err)
			}
		})
	}
}

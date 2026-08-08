package main

import "testing"

func TestTargetNameFor(t *testing.T) {
	cases := []struct {
		name string
		path string
		want string
	}{
		{
			name: "strips the OCR suffix and restores the pdf extension",
			path: "../static/newsletters/1974-spring_OCR.txt",
			want: "newsletters/1974-spring.pdf",
		},
		{
			name: "keeps nested directories",
			path: "../static/a/b/c/doc_OCR.txt",
			want: "a/b/c/doc.pdf",
		},
		{
			name: "a file directly in static keeps no directory prefix",
			path: "../static/doc_OCR.txt",
			want: "doc.pdf",
		},
		{
			name: "underscores elsewhere in the name survive",
			path: "../static/annual_report_1974_OCR.txt",
			want: "annual_report_1974.pdf",
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := targetNameFor(tc.path); got != tc.want {
				t.Errorf("targetNameFor(%q) = %q, want %q", tc.path, got, tc.want)
			}
		})
	}
}

func TestTargetNameForRequiresAStaticRelativePath(t *testing.T) {
	// Documented limitation: the Makefile always feeds this `../static/...`
	// paths, and anything else (an absolute path, say) panics rather than
	// silently indexing a document under the wrong ID.
	defer func() {
		if recover() == nil {
			t.Error("expected a panic for a path outside ../static/")
		}
	}()
	targetNameFor("/home/user/tonk.ca/static/newsletters/x_OCR.txt")
}

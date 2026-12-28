package tree_sitter_fsharp

import "testing"

func TestLanguage(t *testing.T) {
	if Language() == nil {
		t.Fatal("missing F# grammar")
	}
}

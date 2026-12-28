// Package tree_sitter_fsharp provides the Tree-sitter grammar for F#.
package tree_sitter_fsharp

// #cgo CFLAGS: -I${SRCDIR}/../../fsharp/src -std=c11 -fPIC
// #cgo windows CFLAGS: -DTREE_SITTER_HIDE_SYMBOLS
// #include "../../fsharp/src/parser.c"
// #include "../../fsharp/src/scanner.c"
import "C"

import "unsafe"

// Language returns the compiled F# grammar as a TSLanguage pointer.
func Language() unsafe.Pointer {
	return unsafe.Pointer(C.tree_sitter_fsharp())
}

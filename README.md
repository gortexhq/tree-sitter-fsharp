# tree-sitter-fsharp

[ionide/tree-sitter-fsharp](https://github.com/ionide/tree-sitter-fsharp)
(MIT, see `LICENSE`), packaged for Go and used by
[Gortex](https://github.com/zzet/gortex).

Upstream release: 0.3.13 (commit `12ed86cfef3ed8c7106a6e599dafe5de911d01b3`, 2026-11-18).

## What is from upstream

`LICENSE`, and these files copied unchanged: `fsharp/src/` (`parser.c`, `scanner.c`, `tree_sitter/*.h`) and
`common/scanner.h`, which the scanner includes.

## What is ours

`go.mod`, `bindings/go/` and this file.

## Refresh

```sh
git clone https://github.com/ionide/tree-sitter-fsharp upstream
git -C upstream checkout <release tag>
mkdir -p fsharp/src/tree_sitter common
cp upstream/fsharp/src/parser.c upstream/fsharp/src/scanner.c fsharp/src/
cp upstream/fsharp/src/tree_sitter/*.h fsharp/src/tree_sitter/
cp upstream/common/scanner.h common/
cp upstream/LICENSE .
```

Read the scanner changes, put the new release and commit in this file, and
test with Gortex through a local `replace` before tagging.

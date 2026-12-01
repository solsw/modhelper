# modhelper

[![Go Reference](https://pkg.go.dev/badge/github.com/solsw/modhelper.svg)](https://pkg.go.dev/github.com/solsw/modhelper)
[![GitHub](https://img.shields.io/badge/github--green?logo=github)](https://github.com/solsw/modhelper)

Find the local Go module cache, prune extracted module versions, and read
module paths and versions from files and directory names.

## Installation

Requires Go 1.27 or later. Run this command in the module that will import the package.

```sh
go get github.com/solsw/modhelper
```

```go
import "github.com/solsw/modhelper"
```

## API

### `ModuleCache() (string, error)`

Returns the [module cache](https://go.dev/ref/mod#module-cache) directory.

A nonempty `GOMODCACHE` environment variable selects the cache directly.
Otherwise, `ModuleCache` runs `go env GOMODCACHE`, so the `go` executable
must be on `PATH`. This honors settings saved with `go env -w`. The resolved
path must be absolute and point to an existing directory.

```go
dir, err := modhelper.ModuleCache()
if err != nil {
	log.Fatal(err)
}
fmt.Println("module cache:", dir)
```

### `ModCacheClear(modPathPattern string, versionsToKeep int, removeAllVersions bool, dryRun bool, printSkipped bool, w io.Writer) error`

Prunes extracted module directories under `GOMODCACHE`. It decodes the module
path from each cache directory name, so a fork has its own retention count
even if its `go.mod` declares the upstream path. Legacy modules without a
`go.mod` file are eligible too.

Versions are ordered by semantic version within each matching module path.
Cleanup skips unparseable versions and the top-level `cache/` directory, which
holds download archives and metadata. When deleting a version, it relaxes
read-only permissions and removes empty parent directories below the cache root.

| Parameter | Effect |
| --- | --- |
| `modPathPattern` | Regular expression matched against the decoded module path. An empty pattern matches every module. |
| `versionsToKeep` | Keep the newest N versions per matching module. Zero or a negative number keeps every version unless `removeAllVersions` is set. |
| `removeAllVersions` | Select every eligible version of each matching module, regardless of `versionsToKeep`. |
| `dryRun` | Report which version directories would be deleted. |
| `printSkipped` | Include module paths excluded by the pattern in the report. |
| `w` | Destination for the report. Pass `nil` to suppress output. |

```go
// Preview pruning example.com modules to their two newest versions.
const dryRun = true // Set to false to apply the same selection.
if err := modhelper.ModCacheClear(`^example\.com/`, 2, false, dryRun, false, os.Stdout); err != nil {
	log.Fatal(err)
}
```

### `ModulePathFromGoMod(gomod string) (string, error)`

Reads the `module` directive using Go's module-file parser. It accepts quoted
paths, parenthesized directives, and trailing `//` comments, then checks the
decoded path with `ValidModulePath`. A missing directive or a parse error
returns an empty path and an error. If path validation fails, the function
returns the parsed path alongside the validation error.

```go
path, err := modhelper.ModulePathFromGoMod("go.mod")
if err != nil {
	log.Fatal(err)
}
fmt.Println(path) // e.g. github.com/solsw/modhelper
```

### `ValidModulePath(modPath string) error`

Checks the syntax of slash-separated path elements and returns `nil` on
success. Each element must be nonempty and contain only ASCII letters,
digits, or `- . _ ~`. A leading or trailing dot is invalid.

The portion before the first dot is checked for reserved Windows names and
short-name suffixes. For example, `example.com/lib~1beta` is accepted, while
`example.com/lib~12.ext` is rejected because the prefix ends in a tilde
followed entirely by digits.

```go
if err := modhelper.ValidModulePath("example.com/foo"); err != nil {
	log.Fatal(err)
}
```

### `SemVerFromDirPath(dirPath string) (semver.SemVer, error)`

Extracts a [`semver.SemVer`](https://pkg.go.dev/github.com/solsw/semver) from a
directory path by parsing the version after `@v` in the final directory name.
It decodes Go cache escapes such as `!r!c1` for `RC1`.

```go
v, err := modhelper.SemVerFromDirPath("example.com/foo@v1.2.3-!r!c1")
if err != nil {
	log.Fatal(err)
}
fmt.Println(v) // 1.2.3-RC1
```

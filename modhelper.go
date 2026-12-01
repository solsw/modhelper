package modhelper

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"

	"github.com/solsw/oshelper"
	"github.com/solsw/semver"
	"golang.org/x/mod/modfile"
	"golang.org/x/mod/module"
)

// ModuleCache returns the [module cache] directory.
//
// [module cache]: https://go.dev/ref/mod#module-cache
func ModuleCache() (string, error) {
	modCache := os.Getenv("GOMODCACHE")
	if modCache == "" {
		out, err := exec.Command("go", "env", "GOMODCACHE").Output()
		if err != nil {
			return "", fmt.Errorf("go env GOMODCACHE: %w", err)
		}
		modCache = strings.TrimSuffix(strings.TrimSuffix(string(out), "\n"), "\r")
	}
	if !filepath.IsAbs(modCache) {
		return modCache, fmt.Errorf("module cache directory must be absolute: %q", modCache)
	}
	modCacheExists, err := oshelper.DirExists(modCache)
	if err != nil {
		return modCache, err
	}
	if !modCacheExists {
		return modCache, fmt.Errorf("no module cache directory '%s'", modCache)
	}
	return modCache, nil
}

// ModulePathFromGoMod retrieves the [module path] from the [go.mod] file.
//
// [module path]: https://go.dev/ref/mod#module-path
// [go.mod]: https://go.dev/ref/mod#go-mod-file
func ModulePathFromGoMod(gomod string) (string, error) {
	data, err := os.ReadFile(gomod)
	if err != nil {
		return "", err
	}
	f, err := modfile.ParseLax(gomod, data, nil)
	if err != nil {
		return "", err
	}
	if f.Module == nil {
		return "", fmt.Errorf("no module path in %q", gomod)
	}
	path := f.Module.Mod.Path
	return path, ValidModulePath(path)
}

// SemVerFromDirPath extracts [semver.SemVer] from the directory path.
func SemVerFromDirPath(dirPath string) (semver.SemVer, error) {
	_, version, found := strings.Cut(filepath.Base(dirPath), "@")
	if !found || !strings.HasPrefix(version, "v") {
		return semver.SemVer{}, fmt.Errorf("no SemVer in directory path '%s'", dirPath)
	}
	if strings.Contains(version, "!") {
		var err error
		version, err = module.UnescapeVersion(version)
		if err != nil {
			return semver.SemVer{}, err
		}
	}
	return semver.Parse(version[1:])
}

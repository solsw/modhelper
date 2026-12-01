package modhelper

import (
	"os"
	"path/filepath"
	"reflect"
	"testing"

	"github.com/solsw/semver"
)

func TestModuleCache(t *testing.T) {
	cache := t.TempDir()
	config := filepath.Join(t.TempDir(), "goenv")
	if err := os.WriteFile(config, []byte("GOMODCACHE="+cache+"\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	t.Setenv("GOENV", config)
	t.Setenv("GOMODCACHE", "")
	if got, err := ModuleCache(); got != cache || err != nil {
		t.Fatalf("ModuleCache() = %q, %v; want persisted cache %q", got, err, cache)
	}
	override := t.TempDir()
	t.Setenv("GOMODCACHE", override)
	if got, err := ModuleCache(); got != override || err != nil {
		t.Fatalf("ModuleCache() = %q, %v; want environment override %q", got, err, override)
	}
}

func TestModulePathFromGoModSyntax(t *testing.T) {
	for _, directive := range []string{"module example.com/one//comment\n", "module (\n \"example.com/one\"\n)\n"} {
		file := filepath.Join(t.TempDir(), "go.mod")
		if err := os.WriteFile(file, []byte(directive), 0o600); err != nil {
			t.Fatal(err)
		}
		if got, err := ModulePathFromGoMod(file); got != "example.com/one" || err != nil {
			t.Errorf("directive %q: got %q, %v", directive, got, err)
		}
	}
}

func TestModulePathFromGoMod(t *testing.T) {
	type args struct {
		goModPath string
	}
	tests := []struct {
		name    string
		args    args
		want    string
		wantErr bool
	}{
		{name: "1",
			args:    args{goModPath: "testdata/go.test.1.mod"},
			want:    "github.com/solsw/modhelper",
			wantErr: false,
		},
		{name: "2",
			args:    args{goModPath: "testdata/go.test.2.mod"},
			want:    "github.com/solsw/modhelper",
			wantErr: false,
		},
		{name: "3",
			args:    args{goModPath: "testdata/go.test.3.mod"},
			want:    "github.com/solsw/modhelper",
			wantErr: true,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := ModulePathFromGoMod(tt.args.goModPath)
			if (err != nil) != tt.wantErr {
				t.Errorf("ModulePathFromGoMod() error = %v, wantErr %v", err, tt.wantErr)
				return
			}
			if tt.wantErr {
				return
			}
			if got != tt.want {
				t.Errorf("ModulePathFromGoMod() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestSemVerFromDirPath(t *testing.T) {
	type args struct {
		dirPath string
	}
	tests := []struct {
		name    string
		args    args
		want    semver.SemVer
		wantErr bool
	}{
		{name: "empty path",
			args:    args{dirPath: ""},
			wantErr: true,
		},
		{name: "no @v",
			args:    args{dirPath: "qwerty"},
			wantErr: true,
		},
		{name: "empty SemVer",
			args:    args{dirPath: "qwerty@v"},
			wantErr: true,
		},
		{name: "wrong SemVer",
			args:    args{dirPath: "qwerty@vasdfgh"},
			wantErr: true,
		},
		{name: "valid SemVer",
			args: args{dirPath: "qwerty@v1.2.3"},
			want: semver.SemVer{Major: 1, Minor: 2, Patch: 3},
		},
		{name: "escaped prerelease in versioned parent",
			args: args{dirPath: "cache@v2/pkg@v1.2.3-!r!c1"},
			want: semver.SemVer{Major: 1, Minor: 2, Patch: 3, PreRelease: "RC1"},
		},
		{name: "unescaped prerelease",
			args: args{dirPath: "pkg@v1.2.3-RC1"},
			want: semver.SemVer{Major: 1, Minor: 2, Patch: 3, PreRelease: "RC1"},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := SemVerFromDirPath(tt.args.dirPath)
			if (err != nil) != tt.wantErr {
				t.Errorf("SemVerFromDirPath() error = %v, wantErr %v", err, tt.wantErr)
				return
			}
			if !reflect.DeepEqual(got, tt.want) {
				t.Errorf("SemVerFromDirPath() = %v, want %v", got, tt.want)
			}
		})
	}
}

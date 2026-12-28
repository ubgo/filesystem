package webp_test

import (
	"debug/elf"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

// dynamicLoaders are the packages that make a Go program load shared
// libraries at run time: purego links the dynamic loader into every
// program that imports it, CGO_ENABLED=0 included, so the program does not
// start where there is none (Alpine's musl, a scratch image).
// gen2brain/webp imports purego unless built with -tags nodynamic, which a
// module cannot set for its users.
var dynamicLoaders = []string{"github.com/ebitengine/purego", "github.com/gen2brain/webp"}

// loaderDeps returns the dynamicLoaders packages (and their sub-packages)
// in a list of import paths.
func loaderDeps(deps []string) []string {
	var out []string
	for _, d := range deps {
		for _, l := range dynamicLoaders {
			if d == l || strings.HasPrefix(d, l+"/") {
				out = append(out, d)
			}
		}
	}
	return out
}

// goTool runs the go command in this module for Linux without cgo, as a
// static build is made, with the caller's environment otherwise.
func goTool(t *testing.T, args ...string) string {
	t.Helper()
	if testing.Short() {
		t.Skip("runs the go command")
	}
	gobin, err := exec.LookPath("go")
	if err != nil {
		t.Skip("no go command on PATH")
	}
	cmd := exec.Command(gobin, args...)
	cmd.Env = append(os.Environ(), "CGO_ENABLED=0", "GOOS=linux", "GOARCH=amd64")
	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("go %s: %v\n%s", strings.Join(args, " "), err, out)
	}
	return string(out)
}

func TestGuard_NoDynamicLoaderInTheBuild(t *testing.T) {
	deps := strings.Fields(goTool(t, "list", "-deps", "-f", "{{.ImportPath}}", ".", "./testdata/staticprobe"))
	if !slices.Contains(deps, "github.com/ubgo/filesystem/contrib/imaging/webp") {
		t.Fatalf("this package is not among the dependencies; the guard would pass vacuously: %v", deps)
	}
	for _, d := range loaderDeps(deps) {
		t.Errorf("the build imports %s; a CGO_ENABLED=0 program would be dynamically linked", d)
	}
}

func TestGuard_DetectsADynamicLoader(t *testing.T) {
	got := loaderDeps([]string{"image", "github.com/ebitengine/purego/internal/cgo", "github.com/gen2brain/webp", "github.com/ebitengine/puregox"})
	if len(got) != 2 {
		t.Fatalf("planted loaders not detected: %v", got)
	}
}

// TestGuard_StaticLinuxBinary builds a program using the module with
// CGO_ENABLED=0 for Linux and checks it asks for no program interpreter
// and no shared library, so it starts on Alpine and in a scratch image.
func TestGuard_StaticLinuxBinary(t *testing.T) {
	bin := filepath.Join(t.TempDir(), "staticprobe")
	goTool(t, "build", "-o", bin, "./testdata/staticprobe")
	f, err := elf.Open(bin)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = f.Close() }() // read-only; a close error changes nothing
	for _, p := range f.Progs {
		if p.Type == elf.PT_INTERP || p.Type == elf.PT_DYNAMIC {
			t.Errorf("the binary has a %v program header; it is dynamically linked", p.Type)
		}
	}
	libs, err := f.ImportedLibraries()
	if err != nil {
		t.Fatal(err)
	}
	if len(libs) != 0 {
		t.Errorf("the binary needs shared libraries %v", libs)
	}
}

func TestGuard_GoModRequiresNoDynamicLoader(t *testing.T) {
	var mods []string
	for m := range requirements(t, "go.mod") {
		mods = append(mods, m)
	}
	for _, m := range loaderDeps(mods) {
		t.Errorf("go.mod requires %s; an application adding this module would link a dynamic loader", m)
	}
}

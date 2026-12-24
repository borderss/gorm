package schema_test

import (
	"os"
	"os/exec"
	"regexp"
	"testing"
)

// Go's linker drops the exported methods a program never uses, unless something
// in the program calls reflect's Method or MethodByName with a name that is not a
// constant. Then it keeps every exported method of every type.
// See https://github.com/go-gorm/gorm/issues/7622
func TestLinkerDropsUnusedMethods(t *testing.T) {
	// -dumpdep prints what the linker keeps, and marks functions with such a call with <ReflectMethod>.
	out, err := exec.Command("go", "build", "-ldflags=-dumpdep", "-o", os.DevNull, "./testdata/deadcode").CombinedOutput()
	if err != nil {
		t.Fatalf("failed to build ./testdata/deadcode: %v\n%.2000s", err, out)
	}

	if !regexp.MustCompile(`(?m)^gorm\.io/gorm/schema\.ParseWithSpecialTableName `).Match(out) {
		t.Fatal("./testdata/deadcode should link schema.ParseWithSpecialTableName")
	}

	reported := map[string]bool{}
	for _, match := range regexp.MustCompile(`(?m)^(gorm\.io/gorm\S*) <ReflectMethod>`).FindAllSubmatch(out, -1) {
		if name := string(match[1]); !reported[name] {
			reported[name] = true
			t.Errorf("%s makes the linker keep every exported method, call MethodByName with a constant instead", name)
		}
	}
}

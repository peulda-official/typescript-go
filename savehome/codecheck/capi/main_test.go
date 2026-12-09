package main

import (
	"os"
	"strings"
	"testing"
)

// cgo는 _test.go에서 못 써서 C 문자열 변환은 helper(capi_test_helper.go)가 한다
func TestCAPI(t *testing.T) {
	api, err := os.ReadFile("../testdata/sandbox-api.d.ts")
	if err != nil {
		t.Fatal(err)
	}
	if testCheck("await page.title();", "", 0) != "" {
		t.Fatal("not initialized should be empty")
	}
	if status := testInit(string(api)); status != 0 {
		t.Fatalf("init %d", status)
	}
	if out := testCheck("const t = await page.title(); console.log(t);", "", 0); out != "" {
		t.Fatalf("valid code: %q", out)
	}
	out := testCheck("const tabs = context.pages();\nconst p = tabs.find((x) => x.url());", "", 2)
	if !strings.HasPrefix(out, "Code check failed before running") || !strings.Contains(out, "exec line 4, column 16") {
		t.Fatalf("%s", out)
	}
}

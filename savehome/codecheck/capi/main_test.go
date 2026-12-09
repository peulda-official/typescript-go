package main

import (
	"fmt"
	"os"
	"strings"
	"sync"
	"testing"
)

// cgo는 _test.go에서 못 써서 C 문자열 변환은 helper(capi_test_helper.go)가 한다
func TestCAPI(t *testing.T) {
	api, err := os.ReadFile("../testdata/sandbox-api.d.ts")
	if err != nil {
		t.Fatal(err)
	}
	if testCheck("await page.title();", 0) != "" {
		t.Fatal("not initialized should be empty")
	}
	if status := testInit(string(api)); status != 0 {
		t.Fatalf("init %d", status)
	}
	if out := testCheck("const t = await page.title(); console.log(t);", 0); out != "" {
		t.Fatalf("valid code: %q", out)
	}
	out := testCheck("const tabs = context.pages();\nconst p = tabs.find((x) => x.url());", 2)
	if !strings.HasPrefix(out, "Code check failed before running") || !strings.Contains(out, "exec line 4, column 16") {
		t.Fatalf("%s", out)
	}
}

// 앱이 여러 스레드에서 불러도(Go 쪽 잠금) 깨지지 않는다. go test -race로 돌린다.
func TestCAPIConcurrent(t *testing.T) {
	api, err := os.ReadFile("../testdata/sandbox-api.d.ts")
	if err != nil {
		t.Fatal(err)
	}
	if status := testInit(string(api)); status != 0 {
		t.Fatalf("init %d", status)
	}
	var wg sync.WaitGroup
	for g := range 8 {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for i := range 50 {
				out := testCheck(fmt.Sprintf("const t%d_%d = page.title(); t%d_%d.trim();", g, i, g, i), 0)
				if !strings.Contains(out, "TS2339") {
					t.Errorf("goroutine %d: %q", g, out)
					return
				}
				if g == 0 && i == 25 {
					// 검사 중에 다시 만들어도 된다
					testInit(string(api))
				}
			}
		}()
	}
	wg.Wait()
}

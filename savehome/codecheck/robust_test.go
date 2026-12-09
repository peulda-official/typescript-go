package codecheck

import (
	"fmt"
	"os"
	"runtime"
	"strings"
	"testing"
	"time"
)

// 앱 프로세스 안에서 도는 검사기라 죽거나(panic·스택·메모리) 멈추면 안 된다. 이상한 입력을 넣어 본다.

func newChecker(tb testing.TB) *Checker {
	tb.Helper()
	api, err := os.ReadFile("testdata/sandbox-api.d.ts")
	if err != nil {
		tb.Fatal(err)
	}
	c, err := New(string(api))
	if err != nil {
		tb.Fatal(err)
	}
	return c
}

// 실제 모양의 코드와 문법·의미가 깨진 코드. 퍼징의 시작 재료로도 쓴다.
var seedInputs = []string{
	"await page.getByRole('link', { name: '청약하기' }).nth(92).click();",
	"const tabs = context.pages(); tabs.find((x) => x.url());",
	"page.getByRole('link', { ['name']: '청약하기' }).nth(92)",
	"",
	"\x00",
	"�\xff\xfe 잘린 UTF-8 \xed\xa0\x80",
	"😀😀 await page.waitForSelector('😀')",
	"}}}})))]]]",
	"/*",
	"`${`${`${",
	"class A extends A {}; new A()",
	"/** @type {import('x')} */ let a",
	"/** @typedef {T[]} T */ /** @type {T} */ let t",
	"import x from 'node:fs'; require('fs')",
	"export default 1; return; await 1",
	"#!/bin/sh\nawait page.title()",
	"<div>{page}</div>",
	"let a = /[/; let b = /(?<x>a)\\k<x>/v",
	"with (page) { title() }",
	"function* g() { yield* g() } for await (const x of g()) {}",
	"const p = new Proxy({}, {}); p.x.y.z()",
	"label: for (;;) { continue label }",
	"var page = 1; page.title()",
	"delete page; page = null; page.title()",
	"Object.defineProperty(globalThis, 'page', {})",
}

func TestSeedsDoNotCrash(t *testing.T) {
	c := newChecker(t)
	for _, code := range seedInputs {
		_ = FormatProblems(code, c.Check(code), 3)
	}
	// 망가진 입력 뒤에도 그대로 맞게 검사한다
	if got := c.Check("const t = page.title(); t.trim();"); len(got) != 1 {
		t.Fatalf("after seeds: %+v", got)
	}
}

// 병적 입력: 깊은 중첩·아주 긴 코드. 끝나야 하고(시간) 죽지 않아야 한다.
func TestPathologicalInputs(t *testing.T) {
	deep := func(open, close string, n int) string {
		return strings.Repeat(open, n) + "1" + strings.Repeat(close, n)
	}
	cases := []struct{ name, code string }{
		{"parens 5000", "const x = " + deep("(", ")", 5000) + ";"},
		{"arrays 5000", "const x = " + deep("[", "]", 5000) + ";"},
		{"objects 3000", "const x = " + deep("{a:", "}", 3000) + ";"},
		{"arrows 2000", "const f = " + strings.Repeat("() => ", 2000) + "1;"},
		{"blocks 3000", deep("{", "}", 3000)},
		{"ifs 2000", strings.Repeat("if (a) ", 2000) + "1;"},
		{"chain 5000", "await page" + strings.Repeat(".locator('a')", 5000) + ".click();"},
		{"promise chain 3000", "page.title()" + strings.Repeat(".then((x) => x)", 3000) + ".trim()"},
		{"binary 20000", "const x = 1" + strings.Repeat(" + 1", 20000) + ";"},
		{"template 2000", strings.Repeat("`${", 2000) + "1" + strings.Repeat("}`", 2000)},
		{"1MB code", "// " + strings.Repeat("가", 350000) + "\nawait page.title();"},
		{"many statements", strings.Repeat("await page.getByRole('button', { name: '확인' }).click();\n", 5000)},
		{"many errors", strings.Repeat("page.title().trim();\n", 5000)},
		{"unterminated", strings.Repeat("'", 10000)},
		{"generic explosion", "const a = [[[[[[[[[[1]]]]]]]]]]; const b = a.map(x => x.map(y => y.map(z => z.map(w => [w, w, w]))));"},
	}
	// 건너뛰지 않는(실제로 검사하는) 가장 깊은 중첩(MaxNesting)도 빨리 끝나야 한다
	for _, k := range [][2]string{{"(", ")"}, {"[", "]"}, {"{a:", "}"}, {"[{a:", "}]"}, {"() => [", "]"}, {"f(", ")"}, {"`${", "}`"}} {
		n := 1
		for nesting(deep(k[0], k[1], n+1)) <= MaxNesting {
			n++
		}
		cases = append(cases, struct{ name, code string }{"max " + k[0], "const x = " + deep(k[0], k[1], n) + ";"})
	}
	c := newChecker(t)
	for _, in := range cases {
		t.Run(in.name, func(t *testing.T) {
			started := time.Now()
			problems := c.Check(in.code)
			_ = FormatProblems(in.code, problems, 0)
			took := time.Since(started)
			t.Logf("%v, %d problems, skip=%q nesting=%d", took, len(problems), Skip(in.code), nesting(in.code))
			if took > time.Second {
				t.Errorf("took %v", took)
			}
		})
	}
	if got := c.Check("const t = page.title(); t.trim();"); len(got) != 1 {
		t.Fatalf("after pathological: %+v", got)
	}
}

// 오래 써도 메모리가 계속 늘지 않는다(Program을 계속 갱신한다)
func TestMemoryStaysFlat(t *testing.T) {
	if testing.Short() {
		t.Skip()
	}
	c := newChecker(t)
	codes := []string{
		"const tabs = context.pages(); tabs.find((x) => x.url());",
		"await page.getByRole('link', { name: '청약하기' }).nth(9).click();",
		"const r = await userInfo.autofill(page); for (const s of r.skipped) console.log(s.ref);",
	}
	heap := func() uint64 {
		runtime.GC()
		var m runtime.MemStats
		runtime.ReadMemStats(&m)
		return m.HeapAlloc
	}
	run := func(n, offset int) {
		for i := range n {
			// 매번 다른 코드(같은 글이면 캐시로 빠질 수 있다)
			c.Check(fmt.Sprintf("%s\nconst v%d = %d;", codes[i%len(codes)], i+offset, i))
		}
	}
	run(500, 0)
	before := heap()
	run(5000, 1000)
	after := heap()
	t.Logf("heap after 500: %d KB, after 5500: %d KB", before/1024, after/1024)
	if after > before*2 && after-before > 20<<20 {
		t.Fatalf("heap grew %d KB → %d KB", before/1024, after/1024)
	}
}

func FuzzCheck(f *testing.F) {
	for _, code := range seedInputs {
		f.Add(code, 0)
	}
	c := newChecker(f)
	f.Fuzz(func(t *testing.T, code string, lineOffset int) {
		done := make(chan struct{})
		go func() {
			defer close(done)
			problems := c.Check(code)
			text := FormatProblems(code, problems, lineOffset)
			for _, p := range problems {
				if p.Line < 1 || p.Column < 1 || p.Code == "" || p.Message == "" {
					t.Errorf("bad problem %+v for %q", p, code)
				}
			}
			if len(problems) > 0 && !strings.HasPrefix(text, "Code check failed before running") {
				t.Errorf("bad text %q", text)
			}
		}()
		select {
		case <-done:
		case <-time.After(10 * time.Second):
			t.Fatalf("hang on %q", code)
		}
	})
}

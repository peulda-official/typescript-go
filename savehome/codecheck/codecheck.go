// Package codecheck: 집지켜 에이전트가 쓴 exec 코드(run_code)를 기기에서 실행하기 전에 TypeScript 7로 검사한다.
//
// 앱(iOS·Android)이 이 패키지를 C 라이브러리(capi)로 묶어 쓴다. 웹(Web Worker)·서버에 있던 검사기(checker.ts)를 옮긴 것으로
// 타입 검사만 한다(우리 코드는 TypeScript 진단을 번호로 거르는 것뿐, AST를 직접 다루지 않는다). 잡는 것:
//   - await를 빠뜨려 Promise를 값처럼 쓰는 코드(조용히 틀리는 비교·조건 포함)
//   - 샌드박스에 없는 메서드, 없는 역할(AriaRole)
//
// 타입은 앱이 넘기는 sandbox-api.d.ts(앱 버전에 묶인 샌드박스 API)와 여기 묶은 lib ES2022뿐이다(DOM 없음).
package codecheck

import (
	"context"
	"embed"
	"fmt"
	"regexp"
	"strconv"
	"strings"

	"github.com/microsoft/typescript-go/internal/ast"
	"github.com/microsoft/typescript-go/internal/compiler"
	"github.com/microsoft/typescript-go/internal/core"
	"github.com/microsoft/typescript-go/internal/diagnosticwriter"
	"github.com/microsoft/typescript-go/internal/locale"
	"github.com/microsoft/typescript-go/internal/scanner"
	"github.com/microsoft/typescript-go/internal/tsoptions"
	"github.com/microsoft/typescript-go/internal/tspath"
	"github.com/microsoft/typescript-go/internal/vfs"
	"github.com/microsoft/typescript-go/internal/vfs/vfstest"
)

const (
	codePath = "/exec.js"
	apiPath  = "/sandbox-api.d.ts"
	libDir   = "/libs"
	// 사용자 코드는 async 함수 몸통으로 실행된다(return, 최상위 await 가능). 첫 줄이 감싸기라 0부터 센 줄 번호가 곧 코드 줄(1부터)이다.
	prefix = "(async () => {\n"
	suffix = "\n})();\n"
)

// lib.es2022.d.ts와 그것이 부르는 lib(copy-libs.sh)
//
//go:embed libs/*.d.ts
var libFS embed.FS

// Problem: 검사가 막은 곳 하나
type Problem struct {
	// exec 코드 기준(1부터)
	Line int `json:"line"`
	// 1부터, UTF-16 단위(JS 검사기와 같다)
	Column int `json:"column"`
	// "TS2339" 같은 TS 진단 번호
	Code    string `json:"code"`
	Message string `json:"message"`
}

// Checker: 한 번 만들고 계속 쓴다(두 번째부터는 바뀐 코드 파일만 다시 검사해 빠르다). 동시에 부르면 안 된다.
type Checker struct {
	fs      vfs.FS
	opts    *core.CompilerOptions
	program *compiler.Program
}

// New: api는 sandbox-api.d.ts 내용. 처음 검사를 한 번 돌려 lib 타입을 미리 만들어 둔다.
func New(api string) (*Checker, error) {
	fs := vfstest.FromMap[any](nil, true)
	entries, err := libFS.ReadDir("libs")
	if err != nil {
		return nil, err
	}
	for _, e := range entries {
		text, err := libFS.ReadFile("libs/" + e.Name())
		if err != nil {
			return nil, err
		}
		if err := fs.WriteFile(libDir+"/"+e.Name(), string(text)); err != nil {
			return nil, err
		}
	}
	if err := fs.WriteFile(apiPath, api); err != nil {
		return nil, err
	}
	if err := fs.WriteFile(codePath, prefix+"await page.title();"+suffix); err != nil {
		return nil, err
	}
	c := &Checker{fs: fs, opts: &core.CompilerOptions{
		AllowJs:       core.TSTrue,
		CheckJs:       core.TSTrue,
		NoEmit:        core.TSTrue,
		Strict:        core.TSTrue,
		NoImplicitAny: core.TSFalse,
		Target:        core.ScriptTargetES2022,
		Lib:           []string{"lib.es2022.d.ts"},
		Types:         []string{},
		SkipLibCheck:  core.TSTrue,
	}}
	c.program = compiler.NewProgram(compiler.ProgramOptions{
		Config: &tsoptions.ParsedCommandLine{ParsedConfig: &core.ParsedOptions{
			FileNames:       []string{codePath, apiPath},
			CompilerOptions: c.opts,
		}},
		Host:           c.host(),
		SingleThreaded: core.TSTrue,
	})
	c.semantic()
	return c, nil
}

func (c *Checker) host() compiler.CompilerHost {
	return compiler.NewCompilerHost("/", c.fs, libDir, nil, nil)
}

func (c *Checker) semantic() []*ast.Diagnostic {
	return c.program.GetSemanticDiagnostics(context.Background(), c.program.GetSourceFile(codePath))
}

// API_TYPES: 샌드박스 객체 이름. 이 타입에 없는 속성은 기기에서도 'not a function'이 된다.
var apiTypes = regexp.MustCompile(`on type '(Promise<.*>|Page|Locator|FrameLocator|Download|BrowserContext|Consents|UserInfo|Page\[\])'`)

// relevant: 막을 만한 진단만 고른다. 모델 코드는 느슨한 JS라 그 밖의 타입 오류는 기기에 맡긴다.
func relevant(code int32, message string) bool {
	switch code {
	case 2339, 2551: // Property 'x' does not exist on type 'T' (... Did you mean 'y'?)
		return apiTypes.MatchString(message)
	case 2345: // Argument of type '"rows"' is not assignable to parameter of type 'AriaRole'
		// 없는 역할을 글자로 쓴 경우만 막는다. string 변수는 기기에 맡긴다.
		return strings.Contains(message, "'AriaRole'") && strings.HasPrefix(message, `Argument of type '"`)
	case 2367: // This comparison appears to be unintentional ... no overlap
		return strings.Contains(message, "Promise<")
	case 2801, 2802: // This condition will always return true since this 'Promise<...>' is always defined
		return true
	}
	return false
}

// 검사하지 않고 넘기는 코드(막지 않는다). TypeScript 검사는 한 식 안에서는 멈출 수 없고(취소는 문장 사이에서만 본다),
// 깊게 중첩한 배열·객체 리터럴은 타입 추론이 급격히 느려진다(이 Mac: 깊이 100 3ms, 200 1.4초, 400 32초).
// 모델이 쓰는 코드는 이보다 훨씬 얕고 짧다.
const (
	MaxNesting   = 64
	MaxCodeBytes = 256 << 10
)

// Skip: 검사하지 않고 넘길 코드면 그 까닭, 아니면 ""
func Skip(code string) string {
	if strings.TrimSpace(code) == "" {
		return "empty"
	}
	if len(code) > MaxCodeBytes {
		return "too long"
	}
	if nesting(code) > MaxNesting {
		return "too deep"
	}
	return ""
}

// nesting: 괄호((, [, {, ${)가 가장 깊이 겹친 수. 문자열·주석 안의 괄호도 센다(많이 세면 검사를 건너뛸 뿐이다).
func nesting(code string) int {
	depth, deepest := 0, 0
	for i := 0; i < len(code); i++ {
		switch code[i] {
		case '(', '[', '{':
			depth++
			deepest = max(deepest, depth)
		case ')', ']', '}':
			depth = max(depth-1, 0)
		}
	}
	return deepest
}

// Check: 문제가 없으면 빈 목록. 문법 오류·빈 코드는 막지 않는다(기기가 실행하며 위치와 함께 알려 준다).
// Skip이 까닭을 주는 코드도 검사하지 않는다.
func (c *Checker) Check(code string) []Problem {
	if Skip(code) != "" {
		return []Problem{}
	}
	text := prefix + code + suffix
	_ = c.fs.WriteFile(codePath, text)
	next, _, _ := c.program.UpdateProgram(tspath.Path(codePath), c.host(), nil)
	c.program = next
	file := c.program.GetSourceFile(codePath)
	found := []Problem{}
	for _, d := range c.semantic() {
		if d.File() == nil {
			continue
		}
		message := diagnosticwriter.FlattenDiagnosticMessage(diagnosticwriter.WrapASTDiagnostic(d), " ", locale.Default)
		if !relevant(d.Code(), message) {
			continue
		}
		// 코드가 감싸기를 닫아 버리면(`}` 등) 진단이 감싸기에 붙는다. 사용자 코드 밖은 버린다(문법 오류는 기기가 알려 준다)
		if d.Pos() < len(prefix) || d.Pos() > len(prefix)+len(code) {
			continue
		}
		line, column := position(file, d.Pos())
		found = append(found, Problem{Line: line, Column: column, Code: "TS" + strconv.Itoa(int(d.Code())), Message: message})
	}
	return found
}

func position(file *ast.SourceFile, pos int) (line, column int) {
	l, ch := scanner.GetECMALineAndUTF16CharacterOfPosition(file, pos)
	return l, int(ch) + 1
}

// FormatProblems: 검사가 막았을 때 모델에 돌려줄 글. 'Code check failed before running'으로 시작해야 한다(agent-server가 이 글을
// max_output_tokens로 자르지 않는다: CODE_CHECK_FAILED). lineOffset: 모델이 보낸 원문의 pragma 줄 수(codeLineOffset).
func FormatProblems(code string, problems []Problem, lineOffset int) string {
	lines := strings.Split(code, "\n")
	promise := false
	var b strings.Builder
	b.WriteString("Code check failed before running (nothing ran on the device):\n")
	for _, p := range problems {
		if strings.Contains(p.Message, "Promise<") {
			promise = true
		}
		source := ""
		if p.Line >= 1 && p.Line <= len(lines) {
			source = sliceUTF16(strings.TrimSpace(lines[p.Line-1]), 200)
		}
		fmt.Fprintf(&b, "- exec line %d, column %d: %s (%s)\n  > %s\n", p.Line+lineOffset, p.Column, p.Message, p.Code, source)
	}
	if promise {
		b.WriteString("Browser calls such as page.title(), page.snapshot(), context.pages() and locator reads return Promises: await them first, e.g. `const tabs = await context.pages();` or `const title = await page.title();`. page.url() is synchronous (a string, like Playwright): `tabs.find((t) => t.url().includes('…'))`.\n")
	}
	b.WriteString("Fix the code and call exec again.")
	return b.String()
}

// sliceUTF16: JS의 s.slice(0, n)처럼 UTF-16 단위로 자른다(서로게이트 쌍 가운데서 자르지 않게 한 글자 덜 자를 수 있다)
func sliceUTF16(s string, n int) string {
	count := 0
	for i, r := range s {
		w := 1
		if r >= 0x10000 {
			w = 2
		}
		if count+w > n {
			return s[:i]
		}
		count += w
	}
	return s
}

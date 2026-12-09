// Package codecheck: 집지켜 에이전트가 쓴 exec 코드(run_code)를 기기에서 실행하기 전에 TypeScript 7로 검사한다.
//
// 앱(iOS·Android)이 이 패키지를 C 라이브러리(capi)로 묶어 쓴다. 웹(Web Worker)·서버에 있던 검사기(checker.ts)를 옮긴 것으로
// 잡는 것과 모델에 돌려주는 글은 같다:
//   - await를 빠뜨려 Promise를 값처럼 쓰는 코드(조용히 틀리는 비교·조건 포함)
//   - 샌드박스에 없는 메서드, 없는 역할(AriaRole)
//   - 직전 스냅샷의 ref 번호(e93)를 순번으로 읽은 nth(92)·nth(93)(틀려도 오류 없이 다른 줄을 누른다)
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
	"unicode/utf16"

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
	// "TS2339" 같은 TS 진단 번호 또는 "ref-nth"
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

// Check: 문제가 없으면 빈 목록. snapshot은 이 대화에서 마지막으로 본 스냅샷 글(ref 번호를 nth로 바꾼 코드를 잡는다, 없으면 "").
// 문법 오류·빈 코드는 막지 않는다(기기가 실행하며 위치와 함께 알려 준다).
func (c *Checker) Check(code, snapshot string) []Problem {
	if strings.TrimSpace(code) == "" {
		return []Problem{}
	}
	text := prefix + code + suffix
	_ = c.fs.WriteFile(codePath, text)
	next, _, _ := c.program.UpdateProgram(tspath.Path(codePath), c.host(), nil)
	c.program = next
	file := c.program.GetSourceFile(codePath)
	found := []Problem{}
	// ref를 nth로 바꾼 코드만 찾으니, nth가 없으면 스냅샷을 읽지 않는다.
	if strings.Contains(code, "nth") {
		found = append(found, refAsNth(file, SnapshotRefs(snapshot))...)
	}
	for _, d := range c.semantic() {
		if d.File() == nil {
			continue
		}
		message := diagnosticwriter.FlattenDiagnosticMessage(diagnosticwriter.WrapASTDiagnostic(d), " ", locale.Default)
		if !relevant(d.Code(), message) {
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

// 스냅샷 한 줄: `  - link "청약하기" [ref=e93]` (프레임 안은 ref=f1:e3)
var (
	snapshotLine = regexp.MustCompile(`^(\s*)- ([\w-]+)(?: "((?:[^"\\]|\\.)*)")?.*\[ref=((?:f\d+:)?e(\d+))\]`)
	rowLine      = regexp.MustCompile(`^\s*- row:`)
	textLine     = regexp.MustCompile(`^\s*- (?:text: |[\w-]+ )"((?:[^"\\]|\\.)*)"`)
	leadingSpace = regexp.MustCompile(`^\s*`)
)

// SnapshotRef: 스냅샷의 ref 한 줄
type SnapshotRef struct {
	Ref  string
	Role string
	Name string
	Line string
	// ref 줄의 부모가 `- row:`이면 그 줄 묶음의 글자
	Row string
}

// rowText: lines[start]가 `- row:`이면 그 아래(들여쓰기가 더 깊은) 줄들의 글자(text·이름)를 이어 붙인다.
func rowText(lines []string, indents []int, start int) string {
	if !rowLine.MatchString(lines[start]) {
		return ""
	}
	own := indents[start]
	var parts []string
	for i := start + 1; i < len(lines) && indents[i] > own; i++ {
		if m := textLine.FindStringSubmatch(lines[i]); m != nil && m[1] != "" {
			parts = append(parts, m[1])
		}
	}
	return sliceUTF16(strings.Join(parts, " · "), 200)
}

// Refs: 스냅샷의 ref들. 번호로 찾고, 스냅샷 순서(처음 나온 줄 순서)도 둔다.
type Refs struct {
	byNumber map[int]SnapshotRef
	order    []int
}

func (r Refs) Get(number int) (SnapshotRef, bool) {
	entry, ok := r.byNumber[number]
	return entry, ok
}

func (r Refs) Len() int { return len(r.order) }

// SnapshotRefs: 스냅샷 글에서 ref 번호 → ref. 부모는 들여쓰기 스택으로 한 번에 찾는다.
func SnapshotRefs(snapshot string) Refs {
	refs := map[int]SnapshotRef{}
	var order []int
	if !strings.Contains(snapshot, "[ref=") {
		return Refs{byNumber: refs}
	}
	lines := strings.Split(snapshot, "\n")
	indents := make([]int, len(lines))
	for i, line := range lines {
		indents[i] = utf16Len(leadingSpace.FindString(line))
	}
	rows := map[int]string{}
	var stack []int
	for i, line := range lines {
		for len(stack) > 0 && indents[stack[len(stack)-1]] >= indents[i] {
			stack = stack[:len(stack)-1]
		}
		parent := 0
		if len(stack) > 0 {
			parent = stack[len(stack)-1]
		}
		stack = append(stack, i)
		m := snapshotLine.FindStringSubmatch(line)
		if m == nil {
			continue
		}
		number, err := strconv.Atoi(m[5])
		if err != nil {
			continue
		}
		if _, seen := refs[number]; seen {
			continue
		}
		row := ""
		if i > 0 {
			var ok bool
			if row, ok = rows[parent]; !ok {
				row = rowText(lines, indents, parent)
				rows[parent] = row
			}
		}
		refs[number] = SnapshotRef{Ref: m[4], Role: m[2], Name: m[3], Line: strings.TrimPrefix(strings.TrimSpace(line), "- "), Row: row}
		order = append(order, number)
	}
	return Refs{byNumber: refs, order: order}
}

type target struct {
	role, name *string
}

func literal(node *ast.Node) *string {
	if node != nil && ast.IsStringLiteralLike(node) {
		text := node.Text()
		return &text
	}
	return nil
}

// chainTarget: locator 사슬(page.getByRole(...).filter(...).nth)에서 마지막으로 찾은 역할·이름(getByText는 글자). 모르는 것은 빠진다.
func chainTarget(expression *ast.Node) target {
	for node := expression; ast.IsCallExpression(node) && ast.IsPropertyAccessExpression(node.Expression()); node = node.Expression().Expression() {
		method := node.Expression().Name().Text()
		args := node.Arguments()
		var first, second *ast.Node
		if len(args) > 0 {
			first = args[0]
		}
		if len(args) > 1 {
			second = args[1]
		}
		switch method {
		case "getByRole":
			var name *string
			if second != nil && ast.IsObjectLiteralExpression(second) {
				for _, p := range second.Properties() {
					if ast.IsPropertyAssignment(p) && p.Name() != nil && p.Name().Text() == "name" {
						name = literal(p.Initializer())
					}
				}
			}
			return target{role: literal(first), name: name}
		case "getByText":
			return target{name: literal(first)}
		case "locator", "getByLabel", "getByPlaceholder", "frameLocator":
			return target{}
		}
	}
	return target{}
}

// refAsNth: nth(숫자)가 직전 스냅샷의 ref 번호를 순번으로 바꾼 것처럼 보이면 문제
func refAsNth(file *ast.SourceFile, refs Refs) []Problem {
	if refs.Len() == 0 || file == nil {
		return nil
	}
	var found []Problem
	var visit func(node *ast.Node) bool
	visit = func(node *ast.Node) bool {
		if ast.IsCallExpression(node) && ast.IsPropertyAccessExpression(node.Expression()) &&
			node.Expression().Name().Text() == "nth" && len(node.Arguments()) == 1 && ast.IsNumericLiteral(node.Arguments()[0]) {
			arg := node.Arguments()[0]
			index, err := strconv.ParseFloat(arg.Text(), 64)
			// nth(0)·nth(1)은 흔한 정상 코드이고 e1·e2는 어느 스냅샷에나 있다.
			if err == nil && index == float64(int(index)) && index >= 2 {
				if p, ok := checkNth(file, arg, int(index), chainTarget(node.Expression().Expression()), refs); ok {
					found = append(found, p)
				}
			}
		}
		node.ForEachChild(visit)
		return false
	}
	file.AsNode().ForEachChild(visit)
	return found
}

func checkNth(file *ast.SourceFile, arg *ast.Node, index int, t target, refs Refs) (Problem, bool) {
	fits := func(entry SnapshotRef) bool {
		return (t.role == nil || entry.Role == *t.role) &&
			(t.name == nil || strings.Contains(entry.Name, *t.name)) &&
			(t.role != nil || t.name != nil || index >= 10)
	}
	var hits []SnapshotRef
	for _, n := range []int{index + 1, index} {
		if entry, ok := refs.Get(n); ok && fits(entry) {
			hits = append(hits, entry)
		}
	}
	if len(hits) == 0 {
		return Problem{}, false
	}
	// 스냅샷 순서로 index번째 후보가 바로 그 ref면 nth가 맞게 고른다(작은 화면에서 번호가 우연히 겹친 경우).
	if t.role != nil || t.name != nil {
		var listed []SnapshotRef
		for _, n := range refs.order {
			if entry := refs.byNumber[n]; fits(entry) {
				listed = append(listed, entry)
			}
		}
		if index < len(listed) {
			for _, h := range hits {
				if h.Ref == listed[index].Ref {
					return Problem{}, false
				}
			}
		}
	}
	first := hits[0]
	seen := make([]string, len(hits))
	for i, h := range hits {
		seen[i] = h.Ref + " = " + h.Line
		if h.Row != "" {
			seen[i] += ` (row: "` + h.Row + `")`
		}
	}
	line, column := position(file, scanner.GetTokenPosOfNode(arg, file, false))
	return Problem{
		Line:   line,
		Column: column,
		Code:   "ref-nth",
		Message: fmt.Sprintf("nth(%d) looks like a snapshot ref read as a position. The last snapshot has %s. ", index, strings.Join(seen, "; ")) +
			fmt.Sprintf("A ref number is not a position: nth(%d) is match #%d on the whole page, usually a different row, and it clicks without any error. ", index, index+1) +
			fmt.Sprintf("Use the ref you saw: page.locator('%s').click(), or scope to the row: page.getByRole('row').filter({ hasText: '<text in that row>' }).getByRole('%s', { name: '%s' }).", first.Ref, first.Role, strings.ReplaceAll(first.Name, "'", `\'`)),
	}, true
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
	b.WriteString("Fix the code and call exec again. Only if you are sure this check is wrong (the sandbox really has that API), start the input with `// @exec: {\"language\": \"js\"}` to run it without the check.")
	return b.String()
}

func utf16Len(s string) int { return len(utf16.Encode([]rune(s))) }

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

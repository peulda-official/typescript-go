package codecheck

import (
	"os"
	"regexp"
	"slices"
	"strings"
	"sync"
	"testing"
)

// 웹 검사기(checker.test.ts)에서 옮긴 시험. testdata/sandbox-api.d.ts는 앱 modules/agent-browser/sandbox의 것을 복사해 둔다.
var (
	once    sync.Once
	checker *Checker
)

func check(t *testing.T, code, snapshot string) []Problem {
	t.Helper()
	once.Do(func() {
		api, err := os.ReadFile("testdata/sandbox-api.d.ts")
		if err != nil {
			t.Fatal(err)
		}
		if checker, err = New(string(api)); err != nil {
			t.Fatal(err)
		}
	})
	return checker.Check(code, snapshot)
}

func codes(t *testing.T, code string) []string { return codesWith(t, code, "") }

func codesWith(t *testing.T, code, snapshot string) []string {
	t.Helper()
	out := []string{}
	for _, p := range check(t, code, snapshot) {
		out = append(out, p.Code)
	}
	return out
}

func expect(t *testing.T, code string, want ...string) {
	t.Helper()
	if want == nil {
		want = []string{}
	}
	if got := codes(t, code); !slices.Equal(got, want) {
		t.Errorf("%s\n  got %v, want %v\n  %v", code, got, want, check(t, code, ""))
	}
}

func TestPageURLIsSync(t *testing.T) {
	expect(t, "const tabs=await context.pages(); const p=tabs.find(x=>x.url().includes('addrSrch_pop')); console.log(await p.snapshot());")
	expect(t, "if (page.url() === 'https://x.test/login') console.log('login');")
	expect(t, "const host = page.url().split('/')[2]; if (/detail/.test(page.url())) console.log(host);")
	expect(t, "const u = await page.url(); console.log(u.includes('a'));")
}

func TestMissingAwait(t *testing.T) {
	code := "const tabs = context.pages(); const p = tabs.find((x) => x.url().includes('addrSrch_pop'));"
	problems := check(t, code, "")
	if len(problems) != 1 || problems[0].Code != "TS2339" || problems[0].Line != 1 {
		t.Fatalf("%v", problems)
	}
	text := FormatProblems(code, problems, 0)
	for _, want := range []string{"nothing ran on the device", "await them first", "page.url() is synchronous", `// @exec: {"language": "js"}`} {
		if !strings.Contains(text, want) {
			t.Errorf("missing %q in %s", want, text)
		}
	}
	expect(t, "if (page.title() === '로그인') console.log('login');", "TS2367")
	expect(t, "if (page.title()) console.log('has title');", "TS2801")
	expect(t, "const last = context.pages().at(-1);", "TS2339")
	expect(t, "const t = page.title(); console.log(t.trim());", "TS2339")
}

func TestUnknownMethods(t *testing.T) {
	expect(t, "await page.locator('#a').getByTitle('x').click();", "TS2339")
	expect(t, "await page.getByRole('rows').click();", "TS2345")
	expect(t, "await page.waitForSelector('#a');", "TS2339")
	expect(t, "await page.getByRole('button').hover();", "TS2339")
	expect(t, "await userInfo.fil(page.locator('e1'), 'NAME');", "TS2551")
	expect(t, "console.log(await userInfo.get('SSN'));", "TS2339")
	expect(t, "await consents.captur(page);", "TS2551")
	expect(t, "console.log(await consents.text('x'));", "TS2339")
}

func TestValidCode(t *testing.T) {
	for _, code := range []string{
		"const r = await consents.capture(page.locator('#terms'), { title: '개인정보 수집·이용' }); console.log(r.id, r.chars, r.quality);",
		"const tabs = await context.pages(); await consents.capture(tabs[1]); console.log((await consents.list()).length);",
		"const u = await page.url(); console.log(u.includes('a'));",
		"const tabs = await context.pages(); for (const t of tabs) if ((await t.url()).includes('pop')) console.log(await t.snapshot());",
		"const tabs = await context.pages(); const pop = tabs.find((t) => t.url().includes('pop')); if (pop) console.log(pop.url());",
		"const tabs = await context.pages(); const last = tabs[tabs.length - 1]; await last.bringToFront();",
		"await page.getByRole('link', { name: /청약/ }).first().click({ timeout: 5000 });",
		"const pop = page.waitForEvent('popup'); await page.getByText('열기').click(); const p = await pop; console.log(await p.url());",
		"const dl = page.waitForEvent('download'); await page.locator('#print').click(); const d = await dl; await d.rename('증명서');",
		"console.log(await page.locator('body').innerText());",
		"const f = page.frameLocator('iframe'); await userInfo.fill(f.getByRole('textbox', { name: '주민번호 앞자리' }), 'SSN', { part: 'front' });",
		"await userInfo.select(page.getByRole('combobox', { name: '휴대폰번호 앞자리 선택' }), 'PHONE', { part: 'prefix' }); await userInfo.pickDate(page.locator('e5'), 'BIRTH');",
		"const r = await userInfo.autofill(page); for (const s of r.skipped) console.log(s.ref, s.reason); console.log((await userInfo.list()).filter((x) => x.allowed).length);",
		"await documents.fillHwp('d1', [{ label: '성명', userInfo: 'NAME' }, { label: '주민등록번호', userInfo: 'SSN', part: 'front' }, { check: '□ 무주택자' }]);",
		"await page.locator('ref=f1:e17').selectOption({ label: '010' });",
		"const docs = await documents.list(); await page.locator('input[type=file]').setInputFiles(docs[0].id);",
		"const dl = page.waitForEvent('download'); await page.locator('#print').click(); const d = await dl; await d.rename('가족관계증명서(일반)'); const info = await d.markOfficial(); console.log(info.issued, info.validFor3Months);",
		"const docs = await documents.list(); const hit = docs.find((x) => x.official && x.validFor3Months && x.title.includes('초본')); if (hit) console.log(hit.ageDays); else await documents.markOfficial(docs[0].id, { issuedAt: '2026-11-20' });",
		"const n = await page.locator('tr').count(); return n;",
		"const row = page.getByRole('row').filter({ hasText: 'A' }).filter({ hasText: 'B' }); await row.getByRole('link', { name: '청약하기' }).click();",
		"await page.locator('#list').locator('li').getByText('보기').first().click();",
		"await page.frameLocator('iframe').getByRole('row').nth(1).getByRole('cell').first().innerText();",
		"globalThis.saved = 1; console.log(JSON.stringify({ a: 1 }));",
		"const page2 = await context.newPage('https://apply.lh.or.kr', { isMobile: false }); await page2.waitForURL(/lh/);",
		"const d = await page.dialog(); if (d && d.message().includes('로그인')) await d.accept();",
		"const box = page.getByRole('checkbox', { name: 'SMS' }); if (await box.isChecked()) await box.uncheck(); await box.setChecked(true);",
		"const go = page.getByRole('link', { name: '다음' }).or(page.getByRole('button', { name: '다음' })); if (await go.isEnabled() && !(await go.isDisabled())) await go.first().click();",
		"await skills.run('lh-apply', 'login.js', { method: 'kakao' });",
		// 문법 오류·빈 코드는 기기가 위치와 함께 알려 준다
		"const = ;",
		"",
		// evaluate 콜백은 페이지 안에서 돈다(DOM lib 없이도 막지 않는다)
		"const title = await page.evaluate(() => document.title);",
		"const value = await page.frameLocator('iframe').locator('input').evaluate((el, x) => { el.value = x; return el.value; }, 'a');",
	} {
		expect(t, code)
	}
	expect(t, "if (page.evaluate(() => true)) console.log('missing await');", "TS2801")
}

// #181: 스냅샷 ref(e93)를 순번으로 읽어 nth(92)로 누르면 다른 줄이 눌린다.
var list = strings.Join([]string{
	"- row:",
	`  - text: "공급구분 : 일반 [B동] (39A) - 서울특별시 관악구 신림로21길 79 공급호수 : 2"`,
	`  - link "청약하기" [ref=e92]`,
	"- row:",
	`  - text: "공급구분 : 일반 [STAY온 II] (26B) - 서울특별시 관악구 남부순환로 1519 공급호수 : 4"`,
	`  - link "청약하기" [ref=e93]`,
	`- link "다음" [ref=e94]`,
}, "\n")

func TestRefAsNth(t *testing.T) {
	for _, code := range []string{
		"await page.getByRole('link', { name: '청약하기' }).nth(92).click();",
		"await page.getByRole('link', { name: '청약하기' }).nth(93).click();",
		"await page.getByText('청약하기').nth(92).click();",
		"await page.locator('a').nth(92).click();",
	} {
		if got := codesWith(t, code, list); !slices.Equal(got, []string{"ref-nth"}) {
			t.Errorf("%s: %v", code, got)
		}
	}
	code := "const b = page.getByRole('link', { name: '청약하기' });\nawait b.nth(92).click();"
	problems := check(t, code, list)
	if len(problems) != 1 || problems[0].Line != 2 || problems[0].Column != 13 {
		t.Fatalf("%+v", problems)
	}
	text := FormatProblems(code, problems, 3)
	for _, re := range []string{
		`- exec line 5, column 13: `,
		`\(ref-nth\)`,
		`e93 = link "청약하기" \[ref=e93\] \(row: "공급구분 : 일반 \[STAY온 II\]`,
		`page\.locator\('e93'\)\.click\(\)`,
		`  > await b\.nth\(92\)\.click\(\);`,
	} {
		if !regexp.MustCompile(re).MatchString(text) {
			t.Errorf("missing %s in\n%s", re, text)
		}
	}
}

func TestNthLeftAlone(t *testing.T) {
	for _, code := range []string{
		"await page.getByRole('link', { name: '청약하기' }).nth(1).click();",
		"await page.getByRole('link', { name: '청약하기' }).nth(40).click();",
		"await page.getByRole('button', { name: '청약하기' }).nth(92).click();",
		"await page.locator('e93').click();",
		"const i = 92; await page.getByRole('link', { name: '청약하기' }).nth(i).click();",
		"await page.getByRole('row').filter({ hasText: 'STAY온 II' }).getByRole('link', { name: '청약하기' }).click();",
	} {
		if got := codesWith(t, code, list); len(got) != 0 {
			t.Errorf("%s: %v", code, got)
		}
	}
	if got := codes(t, "await page.getByRole('link', { name: '청약하기' }).nth(92).click();"); len(got) != 0 {
		t.Errorf("no snapshot: %v", got)
	}
	small := "- button \"선택\" [ref=e1]\n- button \"선택\" [ref=e2]\n- button \"선택\" [ref=e3]"
	if got := codesWith(t, "await page.getByRole('button', { name: '선택' }).nth(2).click();", small); len(got) != 0 {
		t.Errorf("small: %v", got)
	}
	mixed := "- link \"홈\" [ref=e1]\n- button \"선택\" [ref=e2]\n- button \"선택\" [ref=e3]"
	if got := codesWith(t, "await page.getByRole('button', { name: '선택' }).nth(2).click();", mixed); !slices.Equal(got, []string{"ref-nth"}) {
		t.Errorf("mixed: %v", got)
	}
}

func TestColumnIsUTF16(t *testing.T) {
	problems := check(t, "const s = '가나다'; await page.waitForSelector(s);", "")
	if len(problems) != 1 || problems[0].Column != 29 {
		t.Fatalf("%+v", problems)
	}
}

func BenchmarkCheck(b *testing.B) {
	api, _ := os.ReadFile("testdata/sandbox-api.d.ts")
	c, _ := New(string(api))
	for i := 0; b.Loop(); i++ {
		c.Check("const tabs = context.pages(); const p = tabs.find((x) => x.url().includes('a'));", "")
	}
}

// exec 코드가 쓰는 기기 샌드박스 API의 타입(기기 대화 웹이 실행 전에 검사한다. 서버는 GET /api/codecheck/files로 준다).
// 원본: AgentBrowserLab/AgentBrowser/Resources/sandbox.js (Android: android/app/src/main/assets/sandbox.js).
// 메서드를 더하거나 빼면 여기도 맞춘다 — scripts/check-sandbox-api.mjs가 어긋남을 잡는다.
// 데이터 값(스냅샷 문자열 말고 돌려받는 객체 등)은 any로 둔다: 잡으려는 것은 await 빠뜨림과 없는 메서드다.

type TextMatch = string | RegExp;
interface ActionOptions { timeout?: number; force?: boolean; noWaitAfter?: boolean; [key: string]: unknown }
/** getByRole이 찾는 역할. 버튼·링크·입력칸 등은 태그로도 잡히고, 표·목록은 tr=row, td=cell, th=columnheader,
 *  thead/tbody/tfoot=rowgroup, table=table, ul/ol=list, li=listitem으로 잡힌다. 나머지는 role 속성이 있는 요소만.
 *  'clickable'은 스냅샷에서 역할 없이 누를 수 있는 요소(onclick 등). */
type AriaRole =
  | "alert" | "alertdialog" | "application" | "article" | "banner" | "button" | "cell" | "checkbox" | "clickable"
  | "columnheader" | "combobox" | "complementary" | "contentinfo" | "dialog" | "document" | "file-input" | "form"
  | "grid" | "gridcell" | "group" | "heading" | "iframe" | "img" | "link" | "list" | "listbox" | "listitem" | "main"
  | "menu" | "menubar" | "menuitem" | "menuitemcheckbox" | "menuitemradio" | "navigation" | "option" | "presentation"
  | "progressbar" | "radio" | "radiogroup" | "region" | "row" | "rowgroup" | "rowheader" | "search" | "searchbox"
  | "separator" | "slider" | "spinbutton" | "status" | "switch" | "tab" | "table" | "tablist" | "tabpanel" | "textbox"
  | "toolbar" | "tooltip" | "tree" | "treegrid" | "treeitem";
interface RoleOptions { name?: TextMatch; exact?: boolean; [key: string]: unknown }
interface TextOptions { exact?: boolean }
interface DocumentRef { id: string }

interface Locator {
  filter(options?: { hasText?: TextMatch }): Locator;
  first(): Locator;
  last(): Locator;
  /** 위치(0부터). 스냅샷의 ref 번호(e93)는 순번이 아니다. 스냅샷에서 본 요소는 locator('e93')로 누른다.
   *  같은 후보가 많은 목록에서 nth(i).click()을 하면 결과에 [nth] 줄로 몇 개 중 몇 번째, 그 줄의 글자가 나온다. */
  nth(index: number): Locator;
  /** 어느 쪽에든 맞는 요소(문서 순서, Playwright처럼). 예: page.getByRole('link', { name: '확인' }).or(page.getByRole('button', { name: '확인' })).first() */
  or(locator: Locator): Locator;
  /** 이 요소 안에서 찾는다(Playwright처럼). 예: page.getByRole('row').filter({ hasText: '<단지명>' }).getByRole('link', { name: '<버튼>' }) */
  locator(css: string): Locator;
  getByRole(role: AriaRole, options?: RoleOptions): Locator;
  getByText(text: TextMatch, options?: TextOptions): Locator;
  getByLabel(label: TextMatch, options?: TextOptions): Locator;
  getByPlaceholder(placeholder: TextMatch, options?: TextOptions): Locator;
  evaluate<R = any, Arg = any>(fn: string | ((element: any, arg: Arg) => R | Promise<R>), arg?: Arg): Promise<R>;
  click(options?: ActionOptions): Promise<any>;
  fill(value: string | number, options?: ActionOptions): Promise<any>;
  type(value: string | number, options?: ActionOptions): Promise<any>;
  pressSequentially(value: string | number, options?: ActionOptions): Promise<any>;
  press(key: string, options?: ActionOptions): Promise<any>;
  check(options?: ActionOptions): Promise<any>;
  /** 체크를 끈다(라디오는 끌 수 없다). 눌러도 안 바뀌면 던진다. */
  uncheck(options?: ActionOptions): Promise<any>;
  setChecked(checked: boolean, options?: ActionOptions): Promise<any>;
  selectOption(value: string | { label?: string; value?: string }, options?: ActionOptions): Promise<any>;
  /** Playwright: this element's subtree in page.snapshot() format (same [ref=eN] ids). */
  ariaSnapshot(options?: { maxLines?: number }): Promise<string>;
  textContent(options?: ActionOptions): Promise<string | null>;
  innerText(options?: ActionOptions): Promise<string>;
  inputValue(options?: ActionOptions): Promise<string>;
  allInnerTexts(): Promise<string[]>;
  allTextContents(): Promise<string[]>;
  getAttribute(name: string, options?: ActionOptions): Promise<string | null>;
  isVisible(options?: ActionOptions): Promise<boolean>;
  /** 체크박스·라디오가 체크돼 있는지. 다른 요소면 던진다. */
  isChecked(options?: ActionOptions): Promise<boolean>;
  isEnabled(options?: ActionOptions): Promise<boolean>;
  isDisabled(options?: ActionOptions): Promise<boolean>;
  /** 달력 위젯에 날짜('2026-11-19')를 고른다. 생년월일은 userInfo.pickDate(locator, 'BIRTH'). */
  pickDate(date: string): Promise<any>;
  setInputFiles(files: string | DocumentRef | Download | Array<string | DocumentRef | Download>): Promise<any>;
  screenshot(options?: { scale?: number; [key: string]: unknown }): Promise<any>;
  count(): Promise<number>;
  waitFor(options?: { state?: "visible" | "attached" | "hidden" | "detached"; timeout?: number }): Promise<void>;
}

interface FrameLocator {
  locator(css: string): Locator;
  getByRole(role: AriaRole, options?: RoleOptions): Locator;
  getByText(text: TextMatch, options?: TextOptions): Locator;
  getByLabel(label: TextMatch, options?: TextOptions): Locator;
  getByPlaceholder(placeholder: TextMatch, options?: TextOptions): Locator;
}

/** Text of a viewer PDF kept on the device (savePdfFromViewer({ textOnly: true })). Only its size is visible. */
interface ViewerText {
  readonly pages: number;
  readonly chars: number;
}

interface Download {
  readonly id: string;
  readonly title: string;
  readonly pages: number;
  readonly warnings: string[];
  suggestedFilename(): string;
  rename(title: string): Promise<void>;
  /** 공문서로 표시한다. issuedAt 'YYYY-MM-DD'(생략하면 오늘). 갱신된 보관함 항목을 돌려준다. */
  markOfficial(options?: { issuedAt?: string }): Promise<DocumentEntry>;
  /** Attaches text kept by savePdfFromViewer({ textOnly: true }) to this document (hidden in the 보관함; readText and the residence history read it). */
  attachText(text: ViewerText): Promise<void>;
  saveAs(path?: string): never;
  path(): never;
  toJSON(): any;
}

/** documents.list()의 한 항목. official일 때만 issued·ageDays·validFor3Months가 있다. */
interface DocumentEntry {
  id: string;
  title: string;
  kind: string;
  pages: number;
  bytes: number;
  source: string;
  date: string;
  official: boolean;
  issued?: string;
  ageDays?: number;
  validFor3Months?: boolean;
  [key: string]: any;
}

interface PrintOptions {
  paper?: string | { width: number; height: number };
  margin?: number | { top?: number; right?: number; bottom?: number; left?: number };
  expectPages?: number;
  strict?: boolean;
  navigatorVendor?: string;
}

interface Dialog {
  message(): string;
  type(): string;
  defaultValue(): string;
  /** confirm·prompt 확인. prompt면 promptText를 넣는다. */
  accept(promptText?: string): Promise<any>;
  dismiss(): Promise<any>;
}

interface Page {
  readonly keyboard: { press(key: string, options?: ActionOptions): Promise<any> };
  readonly mouse: { wheel(deltaX: number, deltaY: number): Promise<any> };
  goto(url: string, options?: ActionOptions): Promise<string>;
  debugEval(code: string, frame?: number): Promise<any>;
  savePdfFromViewer(): Promise<Download>;
  /** Keeps only the viewer document's text on the device (not saved to the 보관함, contents never returned). Attach it with download.attachText(text). */
  savePdfFromViewer(options: { textOnly: true }): Promise<ViewerText>;
  /** Playwright처럼 동기: 지금 주소(이동·pushState·#해시 반영). await 없이 문자열로 쓴다. */
  url(): string;
  title(): Promise<string>;
  /** 접근성 트리 비슷한 글. 표의 한 줄은 `- row:`로 묶인다. maxLines 기본 2000. */
  /**
   * diff: only what changed since this tab's last snapshot (unified diff, 0 context); the whole page on a new URL.
   * interactive: only controls and structure (no text lines).
   */
  snapshot(options?: { maxLines?: number; diff?: boolean; interactive?: boolean }): Promise<string>;
  content(): Promise<string>;
  /** 스냅샷 ref('e12', 'f1:e3', 'ref=e12') 또는 CSS 선택자. 스냅샷에서 본 요소는 ref로 누른다. */
  locator(css: string): Locator;
  frameLocator(selector: string): FrameLocator;
  getByRole(role: AriaRole, options?: RoleOptions): Locator;
  getByText(text: TextMatch, options?: TextOptions): Locator;
  getByLabel(label: TextMatch, options?: TextOptions): Locator;
  getByPlaceholder(placeholder: TextMatch, options?: TextOptions): Locator;
  click(selector: string, options?: ActionOptions): Promise<any>;
  fill(selector: string, value: string | number, options?: ActionOptions): Promise<any>;
  press(selector: string, key: string, options?: ActionOptions): Promise<any>;
  goBack(options?: ActionOptions): Promise<any>;
  reload(options?: ActionOptions): Promise<any>;
  waitForLoadState(state?: string, options?: ActionOptions): Promise<any>;
  waitForURL(pattern: TextMatch, options?: { timeout?: number }): Promise<void>;
  waitForTimeout(ms: number): Promise<void>;
  /** 떠 있는 alert·confirm·prompt(Playwright Dialog 모양) 또는 null. 예: const d = await page.dialog(); if (d && d.message().includes('로그인')) await d.accept(); */
  dialog(): Promise<Dialog | null>;
  acceptDialog(text?: string): Promise<any>;
  dismissDialog(): Promise<any>;
  setPrintOptions(options?: PrintOptions): Promise<any>;
  /** platform: navigator.platform shown on desktop tabs (e.g. 'Win32') for sites that check it; session-wide, '' clears. */
  setDesktopMode(enabled?: boolean, options?: { userAgent?: string; platform?: string }): Promise<string>;
  userAgent(): Promise<string>;
  bringToFront(): Promise<any>;
  close(): Promise<void>;
  isClosed(): boolean;
  waitForEvent(event: "popup", options?: { timeout?: number } | number): Promise<Page>;
  waitForEvent(event: "download", options?: { timeout?: number } | number): Promise<Download>;
  evaluate<R = any, Arg = any>(fn: string | ((arg: Arg) => R | Promise<R>), arg?: Arg): Promise<R>;
}

interface BrowserContext {
  pages(): Promise<Page[]>;
  newPage(url?: string, options?: { isMobile?: boolean; userAgent?: string; platform?: string }): Promise<Page>;
  newPage(options: { isMobile?: boolean; userAgent?: string; platform?: string }): Promise<Page>;
  waitForEvent(event: "page", options?: { timeout?: number }): Promise<Page>;
  waitForEvent(event: "download", options?: { timeout?: number }): Promise<Download>;
}

declare const page: Page;
declare const context: BrowserContext;
declare const skills: { run(name: string, script: string, args?: unknown): Promise<any> };
declare const documents: {
  list(): Promise<DocumentEntry[]>;
  markOfficial(documentId: string, options?: { issuedAt?: string }): Promise<DocumentEntry>;
  readText(documentId: string, options?: { offset?: number }): Promise<string>;
  convertToPdf(documentId: string, options?: { title?: string }): Promise<Download>;
  signPdf(documentId: string, options?: { anchors?: string[]; title?: string }): Promise<Download>;
  fillHwp(documentId: string, ops: HwpOp[], options?: { title?: string }): Promise<any>;
};
/** documents.fillHwp의 op 하나. 개인정보 칸은 value 대신 userInfo(+part)로 지정하면 기기가 값을 넣는다.
 *  value에 개인정보를 글자로 쓰지 않는다. */
type HwpOp =
  | { label: string; value: string; direction?: "below"; mode?: "append" }
  | { label: string; userInfo: UserInfoKey; part?: UserInfoPart; direction?: "below"; mode?: "append" }
  | { check: string }
  | { after: string; value: string }
  | { replace: string; value: string }
  | Record<string, unknown>;

/** 개인정보 항목. 'NAME' | 'SSN' | 'BIRTH' | 'PHONE', 또는 request_user_info extra_fields로 받은 추가 항목의 key 그대로
 *  (FATHER_SSN_FRONT, MOTHER_NAME, APPLY_PW, TAIL4 …; 추가 항목은 part 없음). */
type UserInfoKey = "NAME" | "SSN" | "BIRTH" | "PHONE" | (string & {});
/** SSN: 'front' 앞 6 / 'back' 뒤 7 / 'gender' 뒤 첫 자리(생략하면 13자리 전체).
 *  BIRTH: 'yymmdd' | 'yyyymmdd' | 'year' | 'month' | 'day'(fill·select는 반드시 지정, pickDate는 기본 'yyyymmdd').
 *  PHONE: 'prefix' 010 / 'rest' 뒤 8자리 / 'mid' 가운데 / 'last' 끝 4자리(생략하면 전체 숫자). */
type UserInfoPart =
  | "front" | "back" | "gender"
  | "yymmdd" | "yyyymmdd" | "year" | "month" | "day"
  | "prefix" | "rest" | "mid" | "last";
interface UserInfoOptions { part?: UserInfoPart }
/** 개인정보 입력(Aside Vault처럼): 값은 코드에 오지 않는다. 어느 칸에 어느 항목인지만 지정하면 기기가 넣는다.
 *  먼저 request_user_info로 허락을 받는다. 개인정보를 글자로 fill하거나 문자열에 넣지 않는다. codecheck가 이름(UserInfo)으로 없는 메서드를 잡는다. */
interface UserInfo {
  /** 저장·허락 상태만. 값은 절대 안 나온다. */
  list(): Promise<{ key: string; label: string; saved: boolean; allowed: boolean }[]>;
  /** 그 칸(input/textarea)에 기기가 값을 넣는다. TransKey 보안 키패드 칸도 기기가 누른다. */
  fill(locator: Locator, key: UserInfoKey, options?: UserInfoOptions): Promise<void>;
  /** 콤보박스(select)에서 그 값의 항목을 고른다(예: 휴대폰 앞자리 PHONE part 'prefix'). */
  select(locator: Locator, key: UserInfoKey, options?: UserInfoOptions): Promise<void>;
  /** 달력 위젯에 생년월일을 고른다(BIRTH, part 'yyyymmdd'가 기본). */
  pickDate(locator: Locator, key: "BIRTH" | (string & {}), options?: UserInfoOptions): Promise<void>;
  /** 페이지(또는 frameLocator·Locator 범위)의 빈 개인정보 칸을 기기가 찾아 한 번에 채운다. 허락된 항목만.
   *  skipped에 남은 칸은 fill/select로 하나씩 채운다. */
  autofill(target: Page | Locator | FrameLocator): Promise<{
    filled: { ref: string; label: string; key: string; part?: string }[];
    skipped: { ref: string; label: string; reason: string }[];
  }>;
}
declare const userInfo: UserInfo;
/** 활동내역의 한 항목(지금은 동의만). 약관 전문은 기기·서버에만 저장되고 여기엔 절대 오지 않는다. */
interface ConsentSummary {
  id: string;
  title: string;
  host: string;
  chars: number;
  quality: "full" | "partial" | "title";
  attachedTo?: string;
}
type ActivitySummary = ConsentSummary;
/** 동의 활동. codecheck가 이름(Consents)으로 없는 메서드를 잡는다. */
interface Consents {
  /** Saves the full text of an open terms layer, box, popup page or frame on the device. The text is never returned to you. */
  capture(target: Locator | Page | FrameLocator, options?: { title?: string }): Promise<ConsentSummary>;
  /** Consents recorded in this conversation (titles only, never the text). */
  list(): Promise<ConsentSummary[]>;
}
declare const consents: Consents;
/**
 * Call an agent tool from code and use its result in the same exec: `const r = await tools.search_workplace({ name: '...' })`.
 * Returns the tool's output, parsed as JSON when it is JSON, otherwise text. Throws when the tool fails.
 * Works for server and device tools (ask_user, search_memory, get_user_information, request_user_info, run_tasks, wait_tasks, …).
 * exec, load_skill and read_session_messages run only as direct calls, not from code.
 */
declare const tools: { [name: string]: (args?: Record<string, unknown>) => Promise<any> };
declare const console: { log(...values: unknown[]): void; info(...values: unknown[]): void; warn(...values: unknown[]): void; error(...values: unknown[]): void; debug(...values: unknown[]): void };
/** Appends text to this exec's output (non-strings are JSON-stringified). */
declare function text(...values: unknown[]): void;
/** Stores a JSON-serializable value under a key for later exec calls in this session. */
declare function store(key: string, value: unknown): void;
/** Returns the value stored under key, or undefined. */
declare function load(key: string): any;
/** Ends the current exec successfully right away. */
declare function exit(): never;
declare function setTimeout(fn: (...args: any[]) => void, ms?: number, ...args: any[]): number;

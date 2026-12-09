# savehome: 집지켜 앱의 기기 코드 검사기

[microsoft/typescript-go](https://github.com/microsoft/typescript-go)(TypeScript 7) 포크. 안정 태그 위에 `savehome/`만 더한다.
TypeScript 7은 아직 공개 Go API가 없어서(`internal/` 패키지) 같은 모듈 안에 두어야 쓸 수 있다. 그래서 포크한다.

- `codecheck/`: 에이전트 exec 코드(run_code)를 실행 전에 검사한다. await 빠뜨림, 샌드박스에 없는 메서드·역할, 타입 검사만 한다(TypeScript 진단을 번호로 거른다. AST를 직접 다루지 않는다).
  타입은 앱이 넘기는 `sandbox-api.d.ts`와 `codecheck/libs`(ES2022, `copy-libs.sh`)뿐이다.
- `codecheck/capi/`: 앱이 부르는 C ABI(`savehome_codecheck_init`·`savehome_codecheck`·`savehome_codecheck_free`).
- `build.sh <target> <out>`: iOS `.a`(c-archive)·Android `.so`(c-shared). 앱 빌드(podspec·gradle)가 이 저장소의 고정 커밋을 받아 부른다.

```sh
go test ./savehome/...
ANDROID_NDK_HOME=… savehome/build.sh android-arm64 out/arm64-v8a/libsavehomecodecheck.so
savehome/build.sh iossim-arm64 out/libsavehomecodecheck.a
```

## TypeScript를 올릴 때

1. 새 안정 태그(`typescript/v7.x.y`)에서 `savehome/v7.x.y` 브랜치를 만들고 `savehome/`를 옮긴다(cherry-pick).
2. `savehome/codecheck/copy-libs.sh`로 lib을 다시 복사하고 `go test ./savehome/...`.
   내부 API(`compiler.NewProgram`·`NewCompilerHost`·`UpdateProgram` 등)가 바뀌었으면 `codecheck.go`만 고치면 된다.
3. 앱(`savehome-app` `modules/agent-browser/codecheck/build.sh`)의 커밋을 바꾼다.

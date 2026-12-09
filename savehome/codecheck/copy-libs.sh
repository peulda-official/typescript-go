#!/bin/sh
# lib.es2022.d.ts와 그것이 /// <reference lib>로 부르는 lib만 internal/bundled/libs에서 libs/로 복사한다.
# TypeScript를 올린 뒤 다시 돌린다(DOM 등 나머지 lib은 넣지 않는다: 에이전트 코드는 DOM을 직접 쓰지 않는다).
set -e
cd "$(dirname "$0")"
src=../../internal/bundled/libs
rm -f libs/*.d.ts
copy() {
  [ -f "libs/lib.$1.d.ts" ] && return
  cp "$src/lib.$1.d.ts" libs/
  for dep in $(sed -n 's/^\/\/\/ *<reference lib="\([^"]*\)".*/\1/p' "$src/lib.$1.d.ts"); do copy "$dep"; done
}
copy es2022
ls libs | wc -l

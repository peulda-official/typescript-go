#!/bin/sh
# 앱에 넣을 검사기 라이브러리를 만든다. iOS는 정적(c-archive, .a), Android는 공유(c-shared, .so: Go가 android c-archive를 못 만든다).
#   savehome/build.sh <target> <out>
#   target: ios-arm64 | iossim-arm64 | iossim-amd64 | android-arm64 | android-arm | android-386 | android-amd64
# iOS는 Xcode(xcrun)가, Android는 ANDROID_NDK_HOME(NDK 폴더)이 있어야 한다. 최소 버전: iOS 16.4, Android API 24.
set -eu
target=$1
out=$2
root=$(cd "$(dirname "$0")/.." && pwd)
ios_min=${SAVEHOME_IOS_MIN:-16.4}
android_api=${SAVEHOME_ANDROID_API:-24}

ndk_cc() {
  : "${ANDROID_NDK_HOME:?ANDROID_NDK_HOME is not set}"
  host=$(uname -s | tr '[:upper:]' '[:lower:]')-x86_64
  echo "$ANDROID_NDK_HOME/toolchains/llvm/prebuilt/$host/bin/$1$android_api-clang"
}

case $target in
  ios-arm64)
    export GOOS=ios GOARCH=arm64
    export CC="$(xcrun --sdk iphoneos --find clang) -isysroot $(xcrun --sdk iphoneos --show-sdk-path) -arch arm64 -miphoneos-version-min=$ios_min" ;;
  iossim-arm64|iossim-amd64)
    arch=${target#iossim-}
    [ "$arch" = amd64 ] && carch=x86_64 || carch=arm64
    export GOOS=ios GOARCH=$arch
    export CC="$(xcrun --sdk iphonesimulator --find clang) -isysroot $(xcrun --sdk iphonesimulator --show-sdk-path) -arch $carch -mios-simulator-version-min=$ios_min" ;;
  android-arm64) export GOOS=android GOARCH=arm64 CC="$(ndk_cc aarch64-linux-android)" ;;
  android-arm) export GOOS=android GOARCH=arm GOARM=7 CC="$(ndk_cc armv7a-linux-androideabi)" ;;
  android-386) export GOOS=android GOARCH=386 CC="$(ndk_cc i686-linux-android)" ;;
  android-amd64) export GOOS=android GOARCH=amd64 CC="$(ndk_cc x86_64-linux-android)" ;;
  *) echo "unknown target: $target" >&2; exit 2 ;;
esac
case $target in
  ios*) mode=c-archive ldflags="-s -w" ;;
  # SONAME이 없으면 링크한 쪽(JNI 라이브러리)에 빌드 경로가 박힌다. 16KB 페이지 기기(Android 15+)도 올릴 수 있게 정렬한다.
  *) mode=c-shared ldflags="-s -w -extldflags '-Wl,-soname,libsavehomecodecheck.so -Wl,-z,max-page-size=16384'" ;;
esac
export CGO_ENABLED=1
mkdir -p "$(dirname "$out")"
cd "$root"
# noembed: TypeScript의 lib 전체(DOM 포함)를 넣지 않는다. 검사기는 savehome/codecheck/libs(ES2022)만 쓴다.
go build -trimpath -ldflags="$ldflags" -tags noembed -buildmode=$mode -o "$out" ./savehome/codecheck/capi
rm -f "${out%.*}.h"

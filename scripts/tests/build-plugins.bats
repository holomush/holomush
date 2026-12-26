#!/usr/bin/env bats
# SPDX-License-Identifier: Apache-2.0
# Copyright 2026 HoloMUSH Contributors

# Platform selection of `scripts/build-plugins.sh`. Each case runs the script
# on one plugin manifest with a recording substitute for `go` on PATH, so no
# compiler runs.

setup() {
  REPO="$PWD"
  TMP="$BATS_TEST_TMPDIR"
  mkdir -p "$TMP/stubs" "$TMP/plugins/example"
  printf 'type: binary\nbinary:\n  executable: example\n' >"$TMP/plugins/example/plugin.yaml"
  cat >"$TMP/stubs/go" <<'STUB'
#!/usr/bin/env bash
case "$1 $2" in
  "env GOOS") echo "$HOST_OS" ;;
  "env GOARCH") echo "$HOST_ARCH" ;;
  "build "*) echo "$GOOS-$GOARCH" >>"$BUILDS" ;;
esac
STUB
  chmod +x "$TMP/stubs/go"
  export BUILDS="$TMP/builds" PLUGINS_DIR="$TMP/plugins" BUILD_DIR="$TMP/out"
}

built() {
  PATH="$TMP/stubs:$PATH" bash "$REPO/scripts/build-plugins.sh" >/dev/null
  sort "$BUILDS" | tr '\n' ' '
}

@test "the host build compiles the native platform only" {
  export HOST_OS=darwin HOST_ARCH=arm64 PLUGIN_PLATFORMS=host
  [ "$(built)" = "darwin-arm64 " ]
}

@test "the cross build compiles both Linux platforms on another system" {
  export HOST_OS=darwin HOST_ARCH=arm64 PLUGIN_PLATFORMS=cross
  [ "$(built)" = "linux-amd64 linux-arm64 " ]
}

@test "the cross build does not compile the native platform again" {
  export HOST_OS=linux HOST_ARCH=amd64 PLUGIN_PLATFORMS=cross
  [ "$(built)" = "linux-arm64 " ]
}

@test "the default build compiles the native platform and both Linux platforms" {
  export HOST_OS=darwin HOST_ARCH=arm64
  unset PLUGIN_PLATFORMS
  [ "$(built)" = "darwin-arm64 linux-amd64 linux-arm64 " ]
}

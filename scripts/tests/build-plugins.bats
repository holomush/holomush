#!/usr/bin/env bats
# SPDX-License-Identifier: Apache-2.0
# Copyright 2026 HoloMUSH Contributors

# Platform selection of `scripts/build-plugins.sh`. Each case runs the script
# on one plugin manifest with a recording substitute for `go` on PATH, so no
# compiler runs.

setup_file() {
  if [ ! -f "mise.toml" ]; then
    echo "ERROR: bats must be invoked from the repo root (try 'mise run test:bats')." >&2
    exit 1
  fi
}

setup() {
  REPO="$PWD"
  TMP="$BATS_TEST_TMPDIR"
  mkdir -p "$TMP/stubs" "$TMP/plugins/example/migrations"
  touch "$TMP/plugins/example/migrations/001.up.sql"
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

@test "the cross build compiles the other Linux platform on linux/arm64" {
  export HOST_OS=linux HOST_ARCH=arm64 PLUGIN_PLATFORMS=cross
  [ "$(built)" = "linux-amd64 " ]
}

@test "the host build and the cross build together compile each platform once" {
  export HOST_OS=linux HOST_ARCH=amd64
  PLUGIN_PLATFORMS=host built >/dev/null
  PLUGIN_PLATFORMS=cross built >/dev/null
  [ "$(sort "$BUILDS" | tr '\n' ' ')" = "linux-amd64 linux-arm64 " ]
}

@test "a second run replaces the copy of the migrations" {
  export HOST_OS=darwin HOST_ARCH=arm64
  PLUGIN_PLATFORMS=host built >/dev/null
  PLUGIN_PLATFORMS=cross built >/dev/null
  [ -f "$BUILD_DIR/example/migrations/001.up.sql" ]
  [ ! -e "$BUILD_DIR/example/migrations/migrations" ]
}

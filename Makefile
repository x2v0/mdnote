# mdnote — static Android build + APK packaging
# Mirrors ~/gowrk/filestash structure. See GOALS.md.
#
# Targets:
#   build    — static Android binary -> dist/mdnote (fileblob + memblob only)
#   full     — desktop binary with all blob drivers (S3/GCS) -> dist/mdnote-full
#   so       — copy dist/mdnote -> jniLibs/libmdnote-server.so
#   apk      — package APK via wta (requires android/ + wta in PATH)
#   install  — adb install -r build/mdnote.apk
#   clean    — remove dist/ and build/

SHELL := /bin/sh
.DEFAULT_GOAL := build

GO           ?= go
LD_FLAGS     := -s -w
GO_BUILD     := $(GO) build -trimpath -ldflags="$(LD_FLAGS)"
CGO          := 0
TARGET_OS    := android
TARGET_ARCH  := arm64

DIST         := dist
BUILD        := build
BIN          := $(DIST)/mdnote
BIN_FULL     := $(DIST)/mdnote-full

JNILIBS      := android/app/src/main/jniLibs/arm64-v8a
SO           := $(JNILIBS)/libmdnote-server.so

APK          := $(BUILD)/mdnote.apk

.PHONY: build full so apk install clean

build:
	@mkdir -p $(DIST)
	CGO_ENABLED=$(CGO) GOOS=$(TARGET_OS) GOARCH=$(TARGET_ARCH) \
		$(GO_BUILD) -o $(BIN) ./cmd/mdnote
	@ls -lh $(BIN)
	@command -v llvm-strip >/dev/null 2>&1 && llvm-strip --strip-unneeded $(BIN) || true
	@ls -lh $(BIN)  # after strip

full:
	@mkdir -p $(DIST)
	CGO_ENABLED=$(CGO) $(GO_BUILD) -tags full_drivers -o $(BIN_FULL) ./cmd/mdnote
	@ls -lh $(BIN_FULL)

so: build
	@mkdir -p $(JNILIBS)
	cp $(BIN) $(SO)
	@command -v llvm-strip >/dev/null 2>&1 && llvm-strip --strip-unneeded $(SO) || true
	@ls -lh $(SO)

apk: so
	@mkdir -p $(BUILD)
	@command -v wta >/dev/null 2>&1 || { \
		echo "ERROR: wta not found in PATH. Build from ~/gowrk/w2a."; \
		exit 1; \
	}
	@test -f wta.yaml || { echo "ERROR: wta.yaml missing (see GOALS.md Phase 5)."; exit 1; }
	wta build -out $(APK)
	@ls -lh $(APK)

install: apk
	adb install -r $(APK)

clean:
	rm -rf $(DIST) $(BUILD)

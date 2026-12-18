.PHONY: run build app test db demo

# Les objets Wails visent macOS 15 : on aligne la cible pour éviter les avertissements du lieur.
export MACOSX_DEPLOYMENT_TARGET := 15.0
export CGO_CFLAGS := -mmacosx-version-min=15.0
export CGO_LDFLAGS := -mmacosx-version-min=15.0

APP := $(HOME)/Applications/MultiClaude.app

run:
	go run .

build:
	go build -o bin/MultiClaude .

# Construit MultiClaude.app dans ~/Applications (lançable depuis Spotlight ou le Dock).
app: build
	mkdir -p "$(APP)/Contents/MacOS"
	cp bin/MultiClaude "$(APP)/Contents/MacOS/MultiClaude"
	cp packaging/Info.plist "$(APP)/Contents/Info.plist"
	codesign --force --deep -s - "$(APP)"

test:
	go test ./...

db:
	createdb -p 5433 multiclaude || true

demo:
	mkdir -p $(HOME)/MultiClaude/status
	cp docs/exemples/*.json $(HOME)/MultiClaude/status/

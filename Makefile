UNAME := $(shell uname -s)
IS_WSL := $(shell grep -qi microsoft /proc/version && echo "WSL" || echo "Linux")

PREFIX ?= $(HOME)/maze-install
XENV = 
EXT = 

# Если мы компилируем внутри WSL (или просто на Linux для Windows)
ifeq ($(IS_WSL), WSL)
    # Настраиваем переменные окружения Go для сборки под Windows (64-бит)
    XENV += GOOS=windows GOARCH=amd64 CGO_ENABLED=1 CC=x86_64-w64-mingw32-gcc
    EXT = .exe
endif

.PHONY: all install uninstall clean dvi dist tests

# Применяем переменные окружения XENV и расширение EXT к сборке
all:
	$(XENV) go build -o build/maze$(EXT) ./cmd/maze

install: all
	mkdir -p $(PREFIX)/bin
	cp build/maze* $(PREFIX)/bin/

uninstall:
	rm -f $(PREFIX)/bin/maze $(PREFIX)/bin/maze.exe

clean:
	rm -rf build maze-1.0.tar.gz

dvi:
	mkdir -p build/doc
	echo "=== PROJECT DOCUMENTATION ===" > build/doc/maze_project.txt
	go doc -all ./internal/model >> build/doc/maze_project.txt
	go doc -all ./internal/creation/generator >> build/doc/maze_project.txt
	go doc -all ./internal/creation/load >> build/doc/maze_project.txt
	go doc -all ./internal/creation/save >> build/doc/maze_project.txt
	go doc -all ./internal/validate >> build/doc/maze_project.txt
	go doc -all ./internal/visual/render >> build/doc/maze_project.txt
	go doc -all ./internal/visual/ui >> build/doc/maze_project.txt

dist:
	rm -rf build/maze-1.0
	mkdir -p build/maze-1.0
	cp -r cmd internal go.mod go.sum Makefile build/maze-1.0/
	tar -czf maze-1.0.tar.gz -C build maze-1.0

tests:
	$(XENV) go test -cover ./...

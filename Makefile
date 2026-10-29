UNAME := $(shell uname -s)

# сначала смотрим, Linux ли это, потом проверяем /proc/version
IS_WSL := Linux
ifeq ($(UNAME), Linux)
    IS_WSL := $(shell grep -qi microsoft /proc/version && echo "WSL" || echo "Linux")
endif

PREFIX ?= $(HOME)/maze-install
XENV = 
EXT = 

ifeq ($(IS_WSL), WSL)
    # Настраиваем переменные окружения Go для сборки под Windows
    XENV += GOOS=windows GOARCH=amd64 CGO_ENABLED=1 CC=x86_64-w64-mingw32-gcc
    EXT = .exe
endif

.PHONY: all install uninstall clean dvi dist tests web server

all:
ifeq ($(UNAME), Darwin)
	CGO_LDFLAGS="-Wl,-no_warn_duplicate_libraries" $(XENV) go build -o build/maze$(EXT) ./cmd/maze
else
	$(XENV) go build -o build/maze$(EXT) ./cmd/maze
endif

install: all
	mkdir -p $(PREFIX)/bin
	cp build/maze* $(PREFIX)/bin/

uninstall:
	rm -f $(PREFIX)/bin/maze $(PREFIX)/bin/maze.exe

clean:
	rm -rf build maze-1.0.tar.gz coverage.out coverage-core.out

dvi:
	mkdir -p build/doc
	echo "=== PROJECT DOCUMENTATION ===" > build/doc/maze_project.txt
	go doc -all ./internal/model >> build/doc/maze_project.txt
	go doc -all ./internal/creation/generator >> build/doc/maze_project.txt
	go doc -all ./internal/creation/caves >> build/doc/maze_project.txt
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

# -coverprofile переключает Go в классический режим генерации покрытия и отключает проблемный вызов covdata для пустых пакетов
tests:
	go test -coverprofile=coverage.out \
		./internal/api \
		./internal/creation/caves \
		./internal/creation/generator \
		./internal/creation/load \
		./internal/model \
		./internal/validate \
		./internal/visual/render

web:
	cd web && npm install && npm run build

server: web
	go build -o build/maze-server ./cmd/server
PREFIX ?= $(HOME)/maze-install

.PHONY: all install uninstall clean dvi dist tests

all:
	go build -o build/ ./cmd/maze

install: all
	mkdir -p $(PREFIX)/bin
	cp build/maze* $(PREFIX)/bin/

uninstall:
	rm -f $(PREFIX)/bin/maze $(PREFIX)/bin/maze.exe

clean:
	rm -rf build maze-1.0.tar.gz

dvi:
	mkdir -p build/doc
	go doc -all ./maze > build/doc/maze.txt
	go doc -all ./render > build/doc/render.txt

dist:
	rm -rf build/maze-1.0
	mkdir -p build/maze-1.0
	cp -r cmd maze render go.mod go.sum Makefile build/maze-1.0/
	tar -czf maze-1.0.tar.gz -C build maze-1.0

tests:
	go test -cover ./...

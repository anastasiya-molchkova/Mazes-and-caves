# Mazes & Caves

Cross-platform desktop and web application written in Go for generating, solving, and visualizing ideal mazes and cellular-automaton caves.

## Tech Stack
* **Core & Backend:** Go 1.26, Standard Library (`net/http`, `embed`, `math/rand/v2`)
* **Desktop GUI:** Fyne v2
* **Web Frontend:** React 19, TypeScript, HTML5 Canvas, Vite
* **Build & Testing:** GNU Make (with cross-compilation for Linux, macOS, and Windows via MinGW), Go testing

## Key Engineering Highlights
* **Maze Generation & Pathfinding:** Implemented Eller’s algorithm (`internal/creation/generator`) to generate perfect mazes in O(N) space, paired with a Breadth-First Search (BFS) solver (`internal/model`) for guaranteed shortest-path discovery.
* **Cellular Automaton Simulation:** Built a cave generator (`internal/creation/caves`) using configurable birth/death thresholds and non-blocking background execution (`goroutines` + `fyne.Do`) for real-time step-by-step visualization.
* **Clean Modular Architecture:** Decoupled core domain models, file parsing/serialization, geometry rendering, and UI layers (`internal/visual/render` vs. `internal/visual/ui`), allowing the same core logic to power both the Fyne desktop app and the HTTP REST API.
* **Build Automation & Quality:** Configured a multi-target `Makefile` supporting cross-platform builds (including WSL-to-Windows), automated documentation generation (`go doc`), and unit test suites with coverage reporting.

## Quick Start

### Desktop Application (Fyne)
```bash
make all
./build/maze
```

### Web Interface & REST API
```bash
make server
./build/maze-server -addr localhost:8080
```
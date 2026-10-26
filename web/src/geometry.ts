import type { Maze, Point, Rect } from './types'

export function wallRects(maze: Maze, size: number, width: number): Rect[] {
  const hw = width / 2
  const cw = size / maze.cols
  const ch = size / maze.rows

  const hline = (x1: number, x2: number, y: number): Rect => ({
    x: x1 - hw,
    y: y - hw,
    w: x2 - x1 + width,
    h: width,
  })
  const vline = (x: number, y1: number, y2: number): Rect => ({
    x: x - hw,
    y: y1 - hw,
    w: width,
    h: y2 - y1 + width,
  })

  const walls: Rect[] = [
    hline(hw, size - hw, hw),
    hline(hw, size - hw, size - hw),
    vline(hw, hw, size - hw),
    vline(size - hw, hw, size - hw),
  ]
  for (let r = 0; r < maze.rows; r++) {
    for (let c = 0; c < maze.cols; c++) {
      const x = c * cw
      const y = r * ch
      if (maze.right[r][c] === 1 && c < maze.cols - 1) {
        walls.push(vline(x + cw, y, y + ch))
      }
      if (maze.down[r][c] === 1 && r < maze.rows - 1) {
        walls.push(hline(x, x + cw, y + ch))
      }
    }
  }
  return walls
}

export function cellCenter(maze: Maze, size: number, p: Point): { x: number; y: number } {
  const cw = size / maze.cols
  const ch = size / maze.rows
  return { x: p.col * cw + cw / 2, y: p.row * ch + ch / 2 }
}

export function pathPoints(maze: Maze, size: number, path: Point[]): { x: number; y: number }[] {
  return path.map((p) => cellCenter(maze, size, p))
}

export function cellAt(maze: Maze, size: number, x: number, y: number): Point | null {
  if (x < 0 || y < 0 || x >= size || y >= size) {
    return null
  }
  return {
    row: Math.floor(y / (size / maze.rows)),
    col: Math.floor(x / (size / maze.cols)),
  }
}

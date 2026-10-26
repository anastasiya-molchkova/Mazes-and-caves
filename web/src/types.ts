export const MAX_SIZE = 50
export const FIELD_SIZE = 500
export const WALL_WIDTH = 2

export interface Maze {
  rows: number
  cols: number
  right: number[][]
  down: number[][]
}

export interface Point {
  row: number
  col: number
}

export interface Rect {
  x: number
  y: number
  w: number
  h: number
}

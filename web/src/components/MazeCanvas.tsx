import { useEffect, useRef } from 'react'
import { cellAt, cellCenter, pathPoints, wallRects } from '../geometry'
import { FIELD_SIZE, WALL_WIDTH, type Maze, type Point } from '../types'

interface Props {
  maze: Maze | null
  path: Point[] | null
  start: Point | null
  finish: Point | null
  onCellClick: (cell: Point) => void
}

const FIELD_COLOR = '#ffffff'
const WALL_COLOR = '#000000'
const PATH_COLOR = '#d81b60'
const START_COLOR = '#1e88e5'
const FINISH_COLOR = '#43a047'

export function MazeCanvas({ maze, path, start, finish, onCellClick }: Props) {
  const ref = useRef<HTMLCanvasElement>(null)

  useEffect(() => {
    const canvas = ref.current
    const ctx = canvas?.getContext('2d')
    if (!canvas || !ctx) return

    const dpr = window.devicePixelRatio || 1
    canvas.width = FIELD_SIZE * dpr
    canvas.height = FIELD_SIZE * dpr
    ctx.setTransform(dpr, 0, 0, dpr, 0, 0)

    ctx.fillStyle = FIELD_COLOR
    ctx.fillRect(0, 0, FIELD_SIZE, FIELD_SIZE)
    if (!maze) return

    ctx.fillStyle = WALL_COLOR
    for (const r of wallRects(maze, FIELD_SIZE, WALL_WIDTH)) {
      ctx.fillRect(r.x, r.y, r.w, r.h)
    }

    if (path && path.length > 1) {
      const pts = pathPoints(maze, FIELD_SIZE, path)
      ctx.strokeStyle = PATH_COLOR
      ctx.lineWidth = WALL_WIDTH
      ctx.lineJoin = 'round'
      ctx.beginPath()
      ctx.moveTo(pts[0].x, pts[0].y)
      for (const p of pts.slice(1)) ctx.lineTo(p.x, p.y)
      ctx.stroke()
    }

    const radius = Math.max(2, Math.min(FIELD_SIZE / maze.cols, FIELD_SIZE / maze.rows) / 4)
    const marker = (cell: Point | null, color: string) => {
      if (!cell) return
      const c = cellCenter(maze, FIELD_SIZE, cell)
      ctx.fillStyle = color
      ctx.beginPath()
      ctx.arc(c.x, c.y, radius, 0, Math.PI * 2)
      ctx.fill()
    }
    marker(start, START_COLOR)
    marker(finish, FINISH_COLOR)
  }, [maze, path, start, finish])

  const handleClick = (e: React.MouseEvent<HTMLCanvasElement>) => {
    if (!maze) return
    const box = e.currentTarget.getBoundingClientRect()
    const scale = FIELD_SIZE / box.width
    const cell = cellAt(maze, FIELD_SIZE, (e.clientX - box.left) * scale, (e.clientY - box.top) * scale)
    if (cell) onCellClick(cell)
  }

  return (
    <canvas
      ref={ref}
      className="maze-canvas"
      style={{ width: FIELD_SIZE, height: FIELD_SIZE }}
      onClick={handleClick}
      aria-label="Maze"
    />
  )
}

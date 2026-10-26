import { useMemo, useRef, useState } from 'react'
import { exportMaze, generateMaze, parseMaze, solveMaze } from './api'
import { MazeCanvas } from './components/MazeCanvas'
import { MAX_SIZE, type Maze, type Point } from './types'

interface Coords {
  startRow: string
  startCol: string
  finishRow: string
  finishCol: string
}

interface Status {
  text: string
  error: boolean
}

const NO_COORDS: Coords = { startRow: '', startCol: '', finishRow: '', finishCol: '' }

// Coordinates in the form are 1-based; the API and the canvas use 0-based cells.
function toPoint(row: string, col: string, maze: Maze | null): Point | null {
  if (!maze) return null
  const r = Number(row)
  const c = Number(col)
  if (row.trim() === '' || col.trim() === '') return null
  if (!Number.isInteger(r) || !Number.isInteger(c)) return null
  if (r < 1 || r > maze.rows || c < 1 || c > maze.cols) return null
  return { row: r - 1, col: c - 1 }
}

export default function App() {
  const [maze, setMaze] = useState<Maze | null>(null)
  const [path, setPath] = useState<Point[] | null>(null)
  const [coords, setCoords] = useState<Coords>(NO_COORDS)
  const [size, setSize] = useState({ rows: '25', cols: '25' })
  const [status, setStatus] = useState<Status>({ text: '', error: false })
  const [busy, setBusy] = useState(false)
  const fileInput = useRef<HTMLInputElement>(null)

  const start = useMemo(() => toPoint(coords.startRow, coords.startCol, maze), [coords, maze])
  const finish = useMemo(() => toPoint(coords.finishRow, coords.finishCol, maze), [coords, maze])

  const fail = (e: unknown) => setStatus({ text: e instanceof Error ? e.message : String(e), error: true })
  const ok = (text = '') => setStatus({ text, error: false })

  const showMaze = (m: Maze) => {
    setMaze(m)
    setPath(null)
    setCoords(NO_COORDS)
  }

  const run = async (action: () => Promise<void>) => {
    setBusy(true)
    try {
      await action()
    } catch (e) {
      fail(e)
    } finally {
      setBusy(false)
    }
  }

  const handleGenerate = () =>
    run(async () => {
      const rows = Number(size.rows)
      const cols = Number(size.cols)
      if (!Number.isInteger(rows) || !Number.isInteger(cols)) {
        throw new Error('Rows and columns must be whole numbers')
      }
      showMaze(await generateMaze(rows, cols))
      ok()
    })

  const handleFile = (file: File | undefined) => {
    if (!file) return
    run(async () => {
      showMaze(await parseMaze(await file.text()))
      ok(`Loaded ${file.name}`)
    })
  }

  const handleSave = () =>
    run(async () => {
      if (!maze) throw new Error('There is no maze to save')
      const text = await exportMaze(maze)
      const url = URL.createObjectURL(new Blob([text], { type: 'text/plain' }))
      const link = document.createElement('a')
      link.href = url
      link.download = `maze_${maze.rows}x${maze.cols}.txt`
      link.click()
      URL.revokeObjectURL(url)
      ok('Maze saved')
    })

  const handleSolve = () =>
    run(async () => {
      if (!maze) throw new Error('Load or generate a maze first')
      if (!start || !finish) {
        throw new Error(`Set the start and the finish: rows 1-${maze.rows}, columns 1-${maze.cols}`)
      }
      const result = await solveMaze(maze, start, finish)
      setPath(result)
      if (result) ok(`Path length: ${result.length} cells`)
      else setStatus({ text: 'Solution not found', error: true })
    })

  const handleCellClick = (cell: Point) => {
    setPath(null)
    const row = String(cell.row + 1)
    const col = String(cell.col + 1)
    setCoords((c) =>
      start && !finish
        ? { ...c, finishRow: row, finishCol: col }
        : { startRow: row, startCol: col, finishRow: '', finishCol: '' },
    )
  }

  const setCoord = (key: keyof Coords, value: string) => {
    setPath(null)
    setCoords((c) => ({ ...c, [key]: value }))
  }

  const coordInput = (key: keyof Coords, label: string, max: number | undefined) => (
    <label>
      {label}
      <input
        type="number"
        min={1}
        max={max}
        value={coords[key]}
        disabled={!maze}
        onChange={(e) => setCoord(key, e.target.value)}
      />
    </label>
  )

  return (
    <main className="app">
      <h1>Maze</h1>

      <section className="panel">
        <div className="row">
          <button onClick={() => fileInput.current?.click()} disabled={busy}>
            Load maze
          </button>
          <input
            ref={fileInput}
            type="file"
            accept=".txt,text/plain"
            hidden
            onChange={(e) => {
              handleFile(e.target.files?.[0])
              e.target.value = ''
            }}
          />
          <button onClick={handleSave} disabled={busy || !maze}>
            Save maze
          </button>
        </div>

        <div className="row">
          <label>
            Rows
            <input
              type="number"
              min={1}
              max={MAX_SIZE}
              value={size.rows}
              onChange={(e) => setSize({ ...size, rows: e.target.value })}
            />
          </label>
          <label>
            Columns
            <input
              type="number"
              min={1}
              max={MAX_SIZE}
              value={size.cols}
              onChange={(e) => setSize({ ...size, cols: e.target.value })}
            />
          </label>
          <button onClick={handleGenerate} disabled={busy}>
            Generate ideal maze
          </button>
        </div>

        <div className="row">
          <span className="group">Start</span>
          {coordInput('startRow', 'Row', maze?.rows)}
          {coordInput('startCol', 'Col', maze?.cols)}
          <span className="group">Finish</span>
          {coordInput('finishRow', 'Row', maze?.rows)}
          {coordInput('finishCol', 'Col', maze?.cols)}
          <button onClick={handleSolve} disabled={busy || !maze}>
            Solve maze
          </button>
        </div>
        <p className="hint">Click a cell to set the start, click another one to set the finish.</p>
      </section>

      <MazeCanvas maze={maze} path={path} start={start} finish={finish} onCellClick={handleCellClick} />

      <p className={status.error ? 'status error' : 'status'} role="status">
        {status.text}
      </p>
    </main>
  )
}

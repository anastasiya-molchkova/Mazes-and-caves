import type { Maze, Point } from './types'

async function request(path: string, body: unknown): Promise<Response> {
  const res = await fetch(path, {
    method: 'POST',
    headers: { 'Content-Type': 'application/json' },
    body: JSON.stringify(body),
  })
  if (!res.ok) {
    let message = `Request failed (${res.status})`
    try {
      const data = await res.json()
      if (typeof data.error === 'string') message = data.error
    } catch {
      // keep the generic message
    }
    throw new Error(message)
  }
  return res
}

export async function generateMaze(rows: number, cols: number): Promise<Maze> {
  return (await request('/api/generate', { rows, cols })).json()
}

export async function parseMaze(text: string): Promise<Maze> {
  return (await request('/api/parse', { text })).json()
}

export async function solveMaze(maze: Maze, start: Point, finish: Point): Promise<Point[] | null> {
  const res = await request('/api/solve', { maze, start, finish })
  const data: { found: boolean; path: Point[] } = await res.json()
  return data.found ? data.path : null
}

export async function exportMaze(maze: Maze): Promise<string> {
  return (await request('/api/export', maze)).text()
}

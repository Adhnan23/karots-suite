/** The slideshow's room (CSC-8): MB used of 500, and whether it's full. */
export function used(media: { size: number }[]) {
  const bytes = media.reduce((n, m) => n + m.size, 0)
  return { text: `${Math.round(bytes / 1048576)} MB of 500 MB used`, full: bytes >= 500 * 1048576 }
}

/** The ids with the one at index moved one place (dir −1 up, +1 down); at an end it stays. */
export function moved(ids: number[], index: number, dir: -1 | 1) {
  const to = index + dir
  if (to < 0 || to >= ids.length) return ids
  const out = [...ids]
  ;[out[index], out[to]] = [out[to], out[index]]
  return out
}

/** No colours of its own: every one follows the shop's palette again. */
export const resetColours = (): Record<string, string> => ({})

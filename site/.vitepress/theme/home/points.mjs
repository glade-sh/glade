// The outer cubic path in logo-mark-topo.svg, centred on the projection origin.
export const markPoints = [
  [3.8, -23.8],
  [10.8, -21.1],
  [13.6, -11.3],
  [17.6, -3.4],
  [21.5, 4.3],
  [23.8, 11.1],
  [18.9, 15.6],
  [14.1, 20],
  [5.9, 15.9],
  [-0.9, 15.3],
  [-8.2, 14.6],
  [-17.4, 20.6],
  [-20.6, 14.3],
  [-23.7, 8.1],
  [-17.9, -1],
  [-14.3, -8.7],
  [-10.8, -16.2],
  [-2.8, -26.5],
  [3.8, -23.8]
]

// At each crest the shoulder and ripple vanish, so the first paint can
// project the same four curves without generating the entire point cloud.
export const crests = [1, 0.77, 0.54, 0.31]
export const elevation = (s) => 190 * Math.exp((-s * s) / 0.32)

// The neutral poster and the live points share a seeded sample of the mark.
export function sampleRelief(points, emit) {
  const { sin, cos, PI } = Math
  let seed = 3756
  function rand() {
    seed = (Math.imul(1664525, seed) + 1013904223) >>> 0
    return seed / 4294967296
  }
  function at(t) {
    const seg = Math.floor(t),
      i = (seg % 6) * 3,
      u = t - seg,
      v = 1 - u
    return [0, 1].map(
      (k) =>
        points[i][k] * v * v * v +
        points[i + 1][k] * 3 * u * v * v +
        points[i + 2][k] * 3 * u * u * v +
        points[i + 3][k] * u * u * u
    )
  }
  function pos(s, t) {
    const [x, y] = at(t),
      theta = (PI * t) / 3
    const level = ((s - 0.77) * 2 * PI) / 0.23
    const shoulder = (1 - cos(level)) * 0.5
    const slope = Math.min(1, Math.max(0, (s - 0.16) * 5.7))
    const z =
      elevation(s) +
      slope * (-shoulder * (10 + 5 * cos(theta * 3 + s * 7)) + 8.6 * sin(theta * 2 + s * 4) * sin(level))
    return [305 + s * (x * 10.2 - y * 3.5), 292 + s * (y * 5.9 + x * 0.96) - z]
  }
  function dot(x, y, r, heat, a, s, t, ridge = 0) {
    const [u, v] = at(t + 6)
    emit(x, y, r, heat, Math.min(1, Math.max(0, a)), s, t, ridge, 305 + s * u * 8.52, 250 + s * v * 8.52)
  }
  for (let i = 0; i < 159; i++) {
    const s = 0.126 + i * 0.00582,
      n = Math.round(607 * s + 19)
    const u = ((s - 0.77) * PI * 2) / 0.23
    const light = Math.pow((1 + cos(u)) * 0.5, 5)
    for (let j = 0; j < n; j++) {
      const t = (6 * (j + 0.2 * sin(i * 0.53) + 0.06 * rand())) / n
      const [x, y] = pos(s, t + 6)
      const front = 0.5 + 0.5 * cos(t * 1.047 - 3.05)
      const jitter = rand() < 0.075 ? 12 * rand() : 0.54
      // The front edge stays bright. The intervening slopes recede.
      const stratum = 0.5 + 0.5 * cos(u)
      const edge = i % 6 === 0 ? 1 : 0.43
      const density =
        front * (0.17 + 0.54 * light + 0.105 * sin(u + 0.12) + 0.18 * stratum) + (1 - front) * (0.077 + 0.21 * light)
      const glint = rand() > 0.972 && s < 1.012
      const peak = Math.max(0, 1 - s / 0.23)
      const alpha =
        Math.min(1, 1 + 9 * (1 - s)) * (0.049 + density * (0.27 + rand() * 0.92) * (0.62 + edge * 0.68)) * (1 - peak)
      dot(
        x + (rand() - 0.5) * jitter,
        y + (rand() - 0.5) * jitter,
        glint ? 0.72 + rand() * 0.45 : rand() * 0.49 + 0.255 + light * 0.135,
        glint ? 2 : light,
        glint ? Math.min(0.92, alpha * 1.55 + 0.07) : alpha,
        s,
        t
      )
    }
  }
  for (const s of crests) {
    const n = Math.round(558 * s)
    for (let j = 0; j < n; j++) {
      const t = (j * 6) / n
      const [x, y] = pos(s, t)
      const col = 0.9
      const lit = 0.66 + 0.3 * sin(t * 2 + s * 3)
      dot(x, y, 3.7, col, lit * 0.052, s, t, 1)
      dot(x, y, 0.8 + rand() * 0.32, col, lit * 0.96, s, t, 1)
      if (rand() < 0.18) dot(x, y, 0.5, 2, 0.56, s, t, 1)
    }
  }
}

// Illustrations for the cover picker and status banners, generated once on this device.
const { sin, cos, PI, pow } = Math,
  tau = 2 * PI
export const covers = ['mountains', 'orbit', 'shore']
const cache = {}
export function artwork(kind) {
  if (cache[kind]) return cache[kind]
  const cv = document.createElement('canvas'),
    w = 1000,
    h = 250
  cv.width = w * 2
  cv.height = h * 2
  const g = cv.getContext('2d')
  g.scale(2, 2)
  let seed = 5823
  function r() {
    seed = (seed * 16807) % 2147483647
    return seed / 2147483647
  }
  function stops(grad, cols) {
    cols.forEach((c, i) => grad.addColorStop(i / (cols.length - 1), c))
    return grad
  }
  const grad = (cols, y1 = 0, y2 = h) => stops(g.createLinearGradient(0, y1, 0, y2), cols)
  const radial = (x, y, sz, ...cols) => stops(g.createRadialGradient(x, y, 0, x, y, sz), cols)
  const dot = (x, y, r, c) => {
    g.fillStyle = c
    g.beginPath()
    g.arc(x, y, r, 0, tau)
    g.fill()
  }
  function path(v, c, b = 0, close = false) {
    g.beginPath()
    v.forEach(([x, y], i) => (i ? g.lineTo(x, y) : g.moveTo(x, y)))
    if (close) g.closePath()
    if (b) {
      g.strokeStyle = c
      g.lineWidth = b
      g.stroke()
    } else {
      g.fillStyle = c
      g.fill()
    }
  }
  function stars(n, space = 145) {
    for (let i = 0; i < n; i++) {
      let x = r() * w,
        y = r() * space,
        s = pow(r(), 6) * 0.85 + 0.23
      g.globalAlpha = r() * 0.72 + 0.19
      dot(x, y, s, '#fff')
      if (s > 1) {
        dot(x, y, 6, radial(x, y, 6, '#feffff70', '#ffffff00'))
        path(
          [
            [x - 3, y],
            [x + 3, y],
          ],
          '#fff',
          0.5,
        )
        path(
          [
            [x, y - 3],
            [x, y + 3],
          ],
          '#fff',
          0.5,
        )
      }
    }
    g.globalAlpha = 1
  }
  // Layered silhouettes with recursive ridgelines and light on the windward facets.
  function range(points, fg, light, scale = 1, rough = 1) {
    const pts = []
    function ridge(x, y, u, v) {
      if (u - x < 1.25) {
        pts.push([x, y])
        return
      }
      let b = (x + u) / 2,
        m = (y + v) / 2 + (r() - 0.5) * Math.min((u - x) * 0.45, 15) * rough
      ridge(x, y, b, m)
      ridge(b, m, u, v)
    }
    points.slice(1).forEach(([u, v], i) => ridge(...points[i], u, v))
    pts.push(points.at(-1))
    g.save()
    path([...pts, [w, h], [0, h]], fg)
    g.clip()
    if (light) {
      for (let i = 1; i < pts.length - 1; i++) {
        const [x, y] = pts[i],
          next = pts[Math.min(pts.length - 1, i + 9)],
          slope = (y - next[1]) / (next[0] - x)
        let len = (15 + r() * 24 + sin(x * 0.18) * 10 + sin(x * 0.051) * 12) * scale
        let m = -0.35 + sin(x * 0.1) * 0.25,
          p = [[x, y - 1]],
          last = x
        for (let j = 0; j < len; j += 2) {
          last += m * 2 + (r() - 0.65) * 3
          p.push([last, y + j])
        }
        g.globalAlpha = Math.min(0.7, Math.max(0.04, 0.06 + slope * 0.46)) * r()
        path(p, grad([light, light + '00'], y, y + len), 0.45 + r() * 2.6)
        if (i % 13 === 0 && slope > 0.05) {
          g.globalAlpha = 0.14
          path(
            [pts[i - 1], ...p, [x - 8, y + len * 0.49], [x - 1, y + 6]],
            grad([light, light + '00'], y, y + len),
          )
        }
      }
      g.globalAlpha = 0.54
      path(pts, light, 0.6)
    }
    g.restore()
  }
  if (kind === 'mountains') {
    g.fillStyle = grad(['#18183f', '#434293', '#a27bed', '#f7adcc', '#4a4491', '#100f30'])
    g.fillRect(0, 0, w, h)
    dot(652, 129, 260, radial(652, 129, 260, '#ffe7efc9', '#d580ff3b', '#8759ff00'))
    stars(365, 107)
    for (let i = 0; i < 220; i++) {
      const x = r() * w,
        y = 96 + sin(x / 80) * 14 + (r() - 0.5) * 32
      g.globalAlpha = r() * 0.16
      g.fillStyle = '#fff4fc'
      g.beginPath()
      g.ellipse(x, y, r() * 84, 0.2 + r() * 1.7, -0.045, 0, tau)
      g.fill()
    }
    g.globalAlpha = 1
    dot(676, 93, 64, radial(676, 93, 64, '#ffeaf6a6', '#ffffff00'))
    dot(676, 93, 14, '#fff5fa')
    range(
      [
        [0, 154],
        [310, 82],
        [510, 138],
        [631, 96],
        [704, 140],
        [872, 83],
        [1000, 126],
      ],
      grad(['#9665cf', '#f1a7ce'], 70, 168),
      '#fff2ed',
      0.6,
    )
    range(
      [
        [0, 120],
        [350, 101],
        [450, 139],
        [542, 76],
        [591, 110],
        [625, 130],
        [657, 122],
        [715, 139],
        [903, 64],
        [930, 87],
        [1000, 71],
      ],
      grad(['#513dac', '#c589e0'], 68, 173),
      '#ffaeea',
      1.5,
    )
    range(
      [
        [0, 112],
        [360, 143],
        [430, 113],
        [542, 160],
        [654, 151],
        [766, 83],
        [794, 77],
        [823, 43],
        [837, 58],
        [857, 71],
        [900, 103],
        [945, 94],
        [1000, 118],
      ],
      grad(['#302377', '#5242b5', '#9566d3', '#d594e4'], 43, 190),
      '#ffd8f4',
      2.9,
      1.2,
    )
    range(
      [
        [0, 120],
        [380, 126],
        [546, 176],
        [620, 161],
        [735, 178],
        [795, 135],
        [842, 94],
        [940, 147],
        [1000, 110],
      ],
      grad(['#251776', '#41369e', '#9464d4'], 100, 200),
      '#c194ff',
      1.2,
    )
    range(
      [
        [0, 102],
        [330, 90],
        [441, 145],
        [518, 160],
        [673, 204],
        [820, 179],
        [902, 141],
        [1000, 103],
      ],
      grad(['#2f2674', '#332980', '#7150ba'], 130, 228),
      '#9986ff',
      0.7,
      0.6,
    )
    range(
      [
        [0, 132],
        [399, 146],
        [490, 192],
        [630, 220],
        [705, 212],
        [792, 184],
        [910, 169],
        [1000, 117],
      ],
      grad(['#17134a', '#413193'], 141, 250),
      '#8084ec',
      0.67,
      0.9,
    )
    range(
      [
        [0, 154],
        [373, 119],
        [455, 158],
        [583, 179],
        [723, 238],
        [821, 209],
        [930, 186],
        [1000, 162],
      ],
      grad(['#161039', '#221456'], 134, 250),
      '#482a8b',
      0.5,
      0.5,
    )
    for (let i = 0; i < 1000; i++) {
      let x = r() * w,
        y = 210 - 35 * cos((x - 440) / 104) - 37 * Math.max(0, (x - 800) / 200) + r() * 28,
        s = 2 + pow(r(), 4) * 13
      for (let j = 0; j < 4; j++) {
        let z = y - s + j * s * 0.22,
          b = s * (0.07 + j * 0.034)
        path(
          [
            [x - b, z + s * 0.45],
            [x, z],
            [x + b, z + s * 0.45],
          ],
          '#141038',
        )
      }
    }
    range(
      [
        [0, 154],
        [420, 182],
        [565, 211],
        [717, 262],
        [900, 214],
        [1000, 194],
      ],
      '#100f30',
      null,
      1,
      0.4,
    )
  } else if (kind === 'orbit') {
    g.fillStyle = grad(['#041b39', '#054471', '#063762'])
    g.fillRect(0, 0, w, h)
    stars(460, 250)
    const cx = 760,
      cy = 198,
      R = 160
    dot(cx, cy, R * 1.72, radial(cx, cy, R * 1.72, '#20b5fb', '#1f9dff60', '#071a4200'))
    for (let z = 0; z < 4; z++) {
      g.beginPath()
      g.ellipse(cx, cy, R + 14 + z * 17, R + 14 + z * 17, 0, 0, tau)
      g.strokeStyle = '#7ddfff42'
      g.lineWidth = 0.65
      g.stroke()
    }
    dot(cx, cy, R, radial(cx - 36, cy + 25, R + 24, '#031639', '#073977', '#08599b', '#3389d9', '#62edff'))
    g.save()
    g.beginPath()
    g.arc(cx, cy, R, 0, tau)
    g.clip()
    for (let i = 0; i < 68; i++) {
      let lat = -PI / 2 + (i * PI) / 68,
        n = Math.floor(cos(lat) * 148)
      for (let k = 0; k < n; k++) {
        let q = (k / n) * tau - PI / 2,
          x = cos(lat) * sin(q),
          y = sin(lat),
          z = cos(lat) * cos(q)
        if (z < 0) continue
        let filled =
          sin(q * 7 + sin(lat * 8)) * cos(lat * 8 + x) +
          0.47 * sin(19 * lat + 9 * q) +
          0.32 * sin(lat * 23 - q * 15)
        dot(
          cx + R * (x * 0.943 - y * 0.33),
          cy + R * (x * 0.33 + y * 0.943),
          filled > 0 ? 1.45 : 0.79,
          filled > 0 ? '#76f7ffbd' : '#7dfaff4c',
        )
      }
    }
    g.restore()
    for (let i = 0; i < 3; i++) {
      const a = -0.37 + i * 0.35
      g.beginPath()
      g.ellipse(cx, cy, 264 + i * 6, 70, a, 0, tau)
      g.strokeStyle = '#9eeeefab'
      g.lineWidth = 0.8
      g.stroke()
      const q = 3.75 + i * 1.01,
        x = cx + cos(a) * cos(q) * (264 + i * 6) - sin(a) * sin(q) * 70,
        y = cy + sin(a) * cos(q) * (264 + i * 6) + cos(a) * sin(q) * 70
      dot(x, y, 16, radial(x, y, 16, '#31efff', '#37f9ff00'))
      dot(x, y, 3, 'white')
    }
  } else {
    g.fillStyle = grad(['#4e3169', '#f38982', '#ffba7c', '#f5826c', '#4d2d69'])
    g.fillRect(0, 0, w, h)
    stars(106, 57)
    dot(724, 128, 168, radial(724, 128, 168, '#ffdd94', '#ffb58000'))
    dot(724, 128, 48, '#fff0be')
    range(
      [
        [0, 137],
        [530, 118],
        [680, 153],
        [818, 144],
        [1000, 103],
      ],
      '#a04f74',
      null,
      1,
      0.45,
    )
    g.fillStyle = grad(['#ffb98f', '#de7391', '#402758'], 152, 250)
    g.fillRect(0, 152, 1000, 100)
    for (let i = 0; i < 1600; i++) {
      const x = 390 + r() * 650,
        y = 152 + r() * 105
      g.globalAlpha = r() * 0.8
      g.fillStyle =
        Math.abs(x - 724) < (y - 112) * r() * 0.93 ? '#ffebb2' : r() > 0.5 ? '#ffbbb4' : '#7f4377'
      g.fillRect(x, y, 2 + r() * 30, r() * 1.4)
    }
    g.globalAlpha = 1
    range(
      [
        [0, 170],
        [458, 207],
        [715, 258],
        [812, 196],
        [824, 151],
        [849, 143],
        [878, 144],
        [942, 166],
        [1000, 124],
      ],
      '#301e50',
      '#f395a3',
      0.75,
    )
    const black = '#22183c'
    path(
      [
        [833, 148],
        [842, 69],
        [860, 69],
        [869, 148],
      ],
      black,
    )
    path(
      [
        [833, 145],
        [842, 69],
        [847, 69],
        [842, 144],
      ],
      '#ffab85',
    )
    g.fillStyle = black
    g.fillRect(837, 68, 28, 5)
    g.fillRect(841, 54, 20, 15)
    g.fillRect(850, 38, 2, 14)
    path(
      [
        [837, 54],
        [851, 43],
        [865, 54],
      ],
      black,
    )
    g.fillStyle = '#ffecb6'
    g.fillRect(844, 56, 14, 10)
    g.fillRect(846, 101, 3, 7)
    g.fillRect(849, 82, 3, 6)
    path(
      [
        [850, 61],
        [477, 7],
        [477, 76],
      ],
      stops(g.createLinearGradient(477, 0, 850, 0), ['#ffebaa00', '#ffffcbba']),
    )
    dot(851, 61, 30, radial(851, 61, 30, '#ffeb8fcc', '#ffad5300'))
    for (let i = 0; i < 9; i++) {
      let x = 550 + r() * 179,
        y = 38 + r() * 46
      path(
        [
          [x - 6, y - 2],
          [x - 3, y - 2],
          [x, y],
          [x + 3, y - 3],
          [x + 5, y - 4],
        ],
        black,
        1.3,
      )
    }
    range(
      [
        [0, 216],
        [415, 132],
        [581, 222],
        [650, 266],
        [818, 227],
        [887, 172],
        [1000, 145],
      ],
      '#1b1735',
      null,
      1,
      0.9,
    )
  }
  // Fine, deterministic screen grain keeps the illustration legible at both sizes.
  const pix = g.getImageData(0, 0, cv.width, cv.height)
  for (let i = 0; i < pix.data.length; i += 4) {
    const f = r() * 9 - 4.5
    for (let j = 0; j < 3; j++) pix.data[i + j] += f
  }
  g.putImageData(pix, 0, 0)
  return (cache[kind] = 'url(' + cv.toDataURL('image/jpeg', 0.96) + ')')
}

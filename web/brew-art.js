function drawBrew(canvas, b, t, reduced, stream) {
  const ctx = canvas.getContext('2d'),
    r = b.recipe
  const stage = ['grind', 'bloom', 'pour', 'draw', 'taste', 'receipt'].indexOf(b.phase)
  const angle = reduced ? -0.4 : b.angle - 0.4,
    turns = (b.ground / r.dose) * 12
  const grams = r.water || r.bloom
  if (reduced) t = 0
  const ink = '#f7e5c1',
    light = '#ffe7bd',
    copper = '#db7141',
    orange = '#ff995a',
    gold = '#ffc181',
    black = '#100f11',
    iron = '#463a38',
    steel = '#76625a',
    glass = '#433733',
    sage = '#adc9a4'
  const rect = (x, y, w, h, c) => {
    ctx.fillStyle = c
    ctx.fillRect(Math.round(x), Math.round(y), Math.round(w), Math.round(h))
  }
  function line(x, y, X, Y, c, w = 1) {
    const n = Math.max(Math.abs(X - x), Math.abs(Y - y), 1)
    for (let i = 0; i <= n; i++) rect(x + ((X - x) * i) / n, y + ((Y - y) * i) / n, w, w, c)
  }
  function plate(x, y, w, h, c, d = 2) {
    rect(x + d, y, w - 2 * d, h, c)
    rect(x, y + d, w, h - 2 * d, c)
  }
  function bean(x, y) {
    plate(x, y, 7, 5, black, 1)
    rect(x + 1, y + 1, 5, 3, ['#c57644', '#985133', '#5b352d'][r.roast - 1])
    line(x + 1, y + 3, x + 5, y + 1, '#421e1b')
    rect(x + 1, y + 1, 2, 1, orange)
  }
  function grinder(t) {
    const x = 76 + Math.cos(angle) * 37,
      y = 23 + Math.sin(angle) * 5
    rect(74, 21, 7, 19, black)
    rect(76, 21, 3, 19, steel)
    line(75, 21, x, y, black, 6)
    line(76, 22, x + 1, y + 1, steel, 3)
    line(76, 22, x + 1, y + 1, ink)
    plate(74, 20, 7, 7, black, 1)
    rect(76, 22, 3, 3, gold)
    plate(x - 6, y - 12, 18, 17, black)
    plate(x - 4, y - 10, 14, 12, '#893b29')
    rect(x - 4, y - 8, 11, 7, copper)
    rect(x - 3, y - 9, 8, 2, gold)
    rect(x + 6, y - 7, 2, 5, orange)
    plate(48, 32, 59, 11, black)
    rect(50, 34, 55, 5, iron)
    rect(51, 34, 43, 1, light)
    rect(54, 36, 41, 1, steel)
    rect(53, 41, 49, 21, black)
    rect(55, 41, 45, 19, glass)
    for (let i = 0; i < Math.ceil(r.dose - b.ground); i++)
      bean(56 + (i % 6) * 7 + (i % 2), 55 - Math.floor(i / 6) * 4 - (i % 2))
    rect(57, 42, 2, 15, ink)
    rect(61, 42, 1, 8, steel)
    rect(97, 42, 1, 14, steel)
    plate(47, 59, 61, 38, black)
    rect(49, 61, 57, 32, '#9b472b')
    rect(52, 61, 46, 32, copper)
    rect(56, 61, 35, 32, orange)
    rect(54, 61, 3, 32, gold)
    rect(60, 61, 1, 32, light)
    rect(103, 62, 2, 29, copper)
    rect(49, 64, 57, 6, iron)
    for (let i = 0; i < 14; i++) rect(51 + 4 * i, 65, 1, i % 3 === 0 ? 4 : 2, ink)
    const mark = 52 + (r.grind - 1) * 5.7
    rect(mark, 69, 5, 2, black)
    rect(mark + 1, 71, 3, 1, black)
    plate(67, 74, 21, 14, black)
    rect(71, 77, 9, 6, ink)
    rect(80, 78, 3, 4, ink)
    rect(80, 79, 2, 2, black)
    rect(72, 83, 7, 1, ink)
    rect(50, 90, 54, 3, '#804025')
    plate(50, 94, 55, 29, black)
    rect(53, 96, 49, 24, glass)
    const h = turns * 1.7
    rect(53, 120 - h, 49, h, '#743e29')
    for (let i = 0; i < turns * 14; i++)
      rect(
        54 + ((i * 23) % 46),
        119 - ((i * 11) % Math.max(1, Math.floor(h))),
        r.grind > 5 ? 2 : 1,
        1,
        i % 3 ? '#ae5d34' : '#4d281e',
      )
    if (!reduced && b.speed > 0.08)
      for (let i = 0; i < 11; i++) rect(62 + ((i * 13) % 32), 96 + ((i * 17 + t * 0.04) % 23), 1, 1, orange)
    rect(55, 97, 2, 20, light)
    rect(59, 97, 1, 11, steel)
    rect(98, 98, 1, 18, steel)
    plate(50, 120, 55, 6, black, 1)
    rect(53, 121, 48, 1, steel)
  }
  function mug(fill, t, hot) {
    plate(99, 93, 18, 22, black)
    plate(101, 95, 14, 18, copper)
    plate(102, 98, 10, 12, black)
    plate(50, 88, 55, 37, black, 4)
    plate(52, 90, 51, 33, copper, 3)
    rect(54, 90, 41, 30, orange)
    rect(55, 92, 3, 24, gold)
    rect(60, 92, 1, 24, ink)
    rect(65, 94, 25, 23, '#6a3a2b')
    rect(65, 117 - fill * 22, 25, fill * 22, '#281b1a')
    for (let i = 0; i < 5; i++) rect(65, 96 + 5 * i, i % 2 ? 3 : 6, 1, gold)
    rect(51, 89, 53, 2, ink)
    if (hot) {
      rect(54, 88, 47, 2, '#7a422d')
      for (let j = 0; j < 3; j++)
        for (let i = 0; i < 26; i++) {
          const y = i + (Math.floor(t / 160) % 6)
          if ((i + j) % 7 > 1)
            rect(64 + 12 * j + Math.sin(y / 4 + t / 370 + j) * 3, 81 - y, 2, 1, i < 15 ? ink : steel)
        }
    }
  }
  function drawScene(t) {
    ctx.clearRect(0, 0, 156, 140)
    for (let i = 0; i < 285; i++) {
      const x = (i * 73) % 151,
        y = (i * i * 31 + 27 * i + 1) % 127
      if ((x - 78) ** 2 + (y - 73) ** 2 < 3400) rect(x, y, 1, 1, '#392d29')
    }
    rect(8, 123, 140, 1, iron)
    rect(16, 126, 120, 1, iron)
    plate(28, 122, 100, 8, black, 3)
    bean(32, 119)
    bean(40, 123)
    bean(26, 124)
    bean(120, 122)
    if (stage === 0) return grinder(t)
    const fill = b.result
      ? stage >= 4
        ? b.remaining / b.result.cup
        : 1 - (b.result.pending * (1 - b.elapsed / b.result.drain) ** 2) / b.result.cup
      : stage === 1
        ? 0
        : Math.max(0, (r.water - r.bloom) / r.dose / 39)
    if (stage >= 4) {
      // Keep the gauge and steam tied to this cup, even on the receipt.
      ctx.save()
      ctx.translate(-24, -35)
      ctx.scale(1.3, 1.3)
      mug(fill, t, b.temperature > 45 && fill > 0)
      ctx.restore()
      rect(70, 92, 3, 3, ink)
      rect(86, 92, 3, 3, ink)
      rect(76, 98, 7, 2, gold)
      return
    }
    mug(fill, t, false)
    for (let i = 0; i < 31; i++) {
      const w = 34 - Math.floor(i * 0.8)
      rect(77 - w, 38 + i, w * 2, 1, black)
      rect(79 - w, 38 + i, w * 2 - 4, 1, i % 5 ? sage : '#8a9d85')
      rect(82 - w, 38 + i, 3, 1, ink)
      rect(69 + w, 38 + i, 4, 1, '#71826f')
    }
    plate(40, 34, 74, 7, black, 1)
    rect(42, 36, 70, 2, ink)
    rect(45, 34, 64, 2, '#99532e')
    // Wet grounds expand, then the visible head falls through the paper.
    const swell = stage === 1 ? Math.min(1, b.age / 12) : 1
    const head =
      stage === 3
        ? (1 - b.elapsed / b.result.drain) ** 2
        : stage === 2
          ? Math.min(1, (grams - r.bloom) / (b.target - r.bloom))
          : 0
    const top = 34 - Math.round(swell * 2 + head * 5)
    for (let j = 0; j < 35 - top; j++) rect(47 - j, top + j, 60 + 2 * j, 1, j < 2 ? '#b67643' : '#633c2e')
    for (let j = 0; j < 40; j++)
      rect(49 + ((j * 31) % 56), top + (j % 3), 1, 1, j % 3 ? '#583628' : '#f2b76f')
    if (stage === 1 && grams)
      for (let j = 0; j < 8; j++)
        rect(57 + ((j * 27) % 46), top - 1 - Math.round(Math.sin(t / 200 + j) * 2), 2, 1, ink)
    plate(57, 68, 40, 6, black, 1)
    rect(59, 69, 36, 2, sage)
    if (grams > r.dose * 1.85 && !reduced) rect(77, 74 + (Math.floor(t / 55) % 13), 2, 3, '#c57844')
    if (stage === 1 || stage === 2) {
      plate(128, 7, 11, 12, black, 2)
      plate(129, 9, 7, 8, iron, 1)
      plate(100, 4, 30, 18, black)
      plate(102, 6, 26, 14, steel)
      rect(104, 7, 4, 11, ink)
      rect(99, 4, 31, 2, iron)
      rect(113, 1, 5, 3, copper)
      rect(111, 11, 13, 1, light)
      rect(111, 13, 6, 1, light)
      line(102, 15, 90, 15, black, 5)
      line(90, 15, 83, 8, black, 5)
      line(83, 8, 76, 8, black, 5)
      line(102, 16, 90, 16, ink, 2)
      line(90, 16, 83, 9, ink, 2)
      line(83, 9, 76, 9, ink, 2)
      if ((b.auto || stream) && !reduced) line(77, 13, 77 + Math.sin(t / 80) * 3, 34, '#a4cbd1', 2)
    }
  }
  drawScene(t)
}

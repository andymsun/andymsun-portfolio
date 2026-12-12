// Pixels are in desk coordinates, shared with the links in the room.
function drawRoom(canvas, t, light = true, screen = '', hot = true, objects = 0, mug = null) {
  const c = canvas.getContext('2d'),
    D = '#211b27',
    S = '#372838',
    B = '#734036',
    O = '#e78348',
    Y = '#ffca76',
    W = '#ffedb9',
    R = '#a4553b'
  let seed = 67
  function rand() {
    seed = (seed * 16807) % 2147483647
    return seed / 2147483647
  }
  function r(x, y, w, h, color) {
    c.fillStyle = color
    c.fillRect(Math.floor(x), Math.floor(y), w, h)
  }
  function line(x, y, u, v, col, w = 1) {
    let n = Math.max(Math.abs(u - x), Math.abs(v - y))
    for (let i = 0; i <= n; i++)
      r(Math.round(x + ((u - x) * i) / n), Math.round(y + ((v - y) * i) / n), w, w, col)
  }
  function disc(x, y, n, col) {
    for (let j = -n; j <= n; j++) {
      let k = Math.floor(Math.sqrt(n * n - j * j))
      r(x - k, y + j, k * 2 + 1, 1, col)
    }
  }
  function halo(x, y, n, col) {
    let g = c.createRadialGradient(x, y, 0, x, y, n)
    g.addColorStop(0, col)
    g.addColorStop(1, 'transparent')
    r(0, 0, 200, 152, g)
  }
  function sprite(x, y, a, p) {
    a.split('/').forEach((row, j) =>
      [...row].forEach((s, i) => {
        if (p[s]) r(x + i, y + j, 1, 1, p[s])
      }),
    )
  }
  r(0, 0, 200, 152, '#482b30')
  for (let i = 0; i < 200; i += 8) {
    r(i, 0, 1, 110, '#38242c')
    r(i + 1, 0, 1, 110, '#573332')
  }
  if (light) halo(34, 75, 65, '#fa7d38')
  r(32, 0, 140, 99, D)
  r(35, 0, 134, 96, R)
  r(37, 0, 130, 94, D)
  for (let i = 0; i < 9; i++)
    r(
      39,
      i * 10,
      126,
      10,
      ['#27243f', '#302c4d', '#3a3356', '#513c60', '#70465e', '#99535b', '#cd6d54', '#fa995c', '#ffbd69'][
        i
      ],
    )
  for (let i = 0; i < 72; i++) r(40 + rand() * 123, rand() * 55, 1, 1, rand() < 0.8 ? '#ae8994' : W)
  for (let i = 0; i < 24; i++)
    r(40 + rand() * 98, 26 + rand() * 36, 3 + Math.floor(rand() * 18), 1, '#ffad8538')
  halo(132, 25, 25, '#ffbf7844')
  disc(132, 25, 8, W)
  disc(129, 22, 7, '#433755')
  for (let i = 0; i < 2; i++)
    for (let x = 39; x < 160;) {
      let w = 4 + Math.floor(rand() * 10),
        y = 48 + Math.floor(rand() * 26) + 10 * i
      r(x, y, Math.min(165 - x, w), 91 - y, i ? '#392e48' : '#624055')
      for (let j = x + 1; j < Math.min(164, x + w); j += 3)
        for (let k = y + 2; k < 90; k += 4)
          if (rand() < 0.45) r(j, k, 1, 2, rand() < 0.5 ? '#e49262' : '#b36a59')
      x += w + 1
    }
  for (let [x, y, w] of [
    [82, 34, 13],
    [78, 48, 8],
    [91, 52, 7],
    [145, 43, 10],
    [46, 49, 11],
  ]) {
    r(x, y, w, 85 - y, '#2a263d')
    r(x, y, 2, 84 - y, '#493450')
    for (let j = y + 2; j < 82; j += 3)
      for (let k = x + 2; k < x + w - 1; k += 3)
        if (rand() < 0.6) r(k, j, 2, 1, rand() < 0.5 ? Y : '#966064')
  }
  for (let x of [84, 92]) {
    r(x, 21, 1, 13, D)
    r(x - 1, 29, 3, 5, D)
    r(x, 20, 1, 1, t % 18 < 11 ? '#ff805c' : '#aa5952')
  }
  r(39, 84, 126, 8, D)
  for (let i = 0; i < 125; i += 6) r(39 + i, 85, 3, 2, '#644052')
  c.save()
  c.beginPath()
  c.rect(39, 0, 126, 86)
  c.clip()
  // The L passes behind the sill and the screen.
  for (let i = 0; i < 5; i++) {
    const x = ((t * 2 + 82) % 500) - 182 + i * 36
    r(x, 71, 35, 12, D)
    r(x + 1, 70, 33, 11, '#a68580')
    r(x + 1, 71, 33, 1, '#ffd6a2')
    r(x, 79, 35, 1, '#d65742')
    r(x + 2, 82, 6, 2, S)
    r(x + 26, 82, 6, 2, S)
    for (let j = 0; j < 6; j++) {
      const k = x + 2 + j * 5
      r(k, 73, 4, 5, S)
      r(k, 73, 3, 4, (i + j) % 3 ? Y : '#e4a35f')
      if ((j + 2 * i) % 4 === 1) {
        r(k + 1, 75, 1, 2, D)
        r(k, 76, 2, 1, D)
      }
      if (j === 1 || j === 4) r(k + 3, 73, 1, 9, D)
    }
    if (i === 4) {
      r(x + 33, 77, 2, 2, W)
      r(x + 31, 72, 3, 1, '#ea5f50')
    }
  }
  c.restore()
  for (let x of [64, 112]) {
    r(x, 0, 4, 94, D)
    r(x, 0, 1, 93, '#704042')
  }
  r(39, 13, 126, 3, D)
  r(39, 16, 126, 1, B)
  for (let i = 0; i < 4; i++) {
    r(36, 3 * i, 132, 2, '#392430')
    r(36, 3 * i, 132, 1, '#734039')
  }
  r(157, 6, 1, 36, B)
  r(156, 41, 3, 5, Y)
  r(29, 93, 145, 5, D)
  r(29, 93, 145, 1, '#cf7348')
  for (let x of [0, 172]) {
    r(x, 18, 28, 3, D)
    r(x, 18, 28, 1, O)
    for (let j = x; j < x + 25; j += 5) {
      let y = 2 + Math.floor(rand() * 7)
      r(j, y, 4, 18 - y, [B, '#6f7261', R, S, Y][(j - x) / 5])
      r(j, 14, 4, 1, '#e29366')
    }
  }
  r(0, 104, 200, 48, B)
  r(0, 104, 200, 2, O)
  for (let i = 0; i < 100; i++)
    r(rand() * 200, 107 + rand() * 44, Math.floor(rand() * 21), 1, rand() < 0.5 ? '#583036' : '#8e4938')
  if (light) halo(42, 107, 66, '#ff8a32bc')
  r(0, 139, 200, 13, D)
  r(0, 139, 200, 2, R)
  r(0, 142, 200, 3, '#512c2c')
  // articulated desk lamp
  for (let [x, y, u, v] of [
    [15, 106, 7, 70],
    [7, 70, 30, 44],
    [30, 44, 39, 53],
  ]) {
    line(x, y, u, v, D, 5)
    line(x + 1, y, u + 1, v, '#c26c42', 2)
    disc(x + 2, y + 2, 4, D)
    disc(x + 2, y + 2, 2, R)
  }
  r(5, 106, 25, 4, D)
  r(9, 104, 17, 3, S)
  if (light) halo(46, 68, 33, '#ffad43aa')
  disc(43, 64, 5, light ? W : '#836357')
  disc(41, 57, 9, '#be5736')
  for (let i = 0; i < 7; i++) {
    r(32 - i, 57 + i, 19 + i * 2, 1, i < 5 ? '#dc6937' : D)
  }
  r(28, 62, 27, 1, light ? Y : B)
  r(35, 52, 4, 2, '#ff9c52')
  // books
  for (let [i, w, col] of [
    [0, 37, '#653039'],
    [1, 32, '#47706b'],
    [2, 34, '#aa5034'],
  ]) {
    let y = 119 - i * 6
    r(2, y, w, 7, D)
    r(3, y, w - 2, 5, col)
    r(8, y + 1, w - 9, 3, '#e2aa72')
    r(12, y + 2, w - 15, 1, '#ad6b46')
  }
  // greenery
  for (let i = 0; i < 17; i++) {
    let x = 153 + Math.floor(rand() * 47),
      y = 35 + Math.floor(rand() * 41)
    line(183, 88, x, y, '#393931', 2)
    for (let j = 0; j < 12; j++)
      r(
        x + ((x < 182 ? 1 : -1) * j) / 2,
        y + j,
        1 + Math.floor(6 * Math.sin(j * 0.26)),
        2,
        ['#39534c', '#607453', '#8a9557', '#4a604d'][i % 4],
      )
  }
  r(170, 85, 26, 5, D)
  r(171, 85, 24, 3, O)
  r(173, 89, 20, 17, D)
  r(174, 89, 17, 15, R)
  r(174, 89, 6, 15, '#df7644')
  r(175, 92, 15, 1, Y)
  // Cords, photos and shadows on the desk.
  line(9, 104, 1, 102, D, 2)
  r(123, 123, 42, 2, '#48272d')
  r(40, 126, 90, 1, '#49292e')
  r(118, 127, 23, 1, '#ad5e45')
  r(172, 132, 25, 2, '#51272f')
  r(3, 127, 14, 1, '#43242b')
  r(174, 25, 15, 11, '#2b1b2c')
  r(174, 24, 14, 11, '#fddca1')
  r(175, 25, 12, 7, '#6b6279')
  disc(178, 27, 1, Y)
  r(175, 30, 12, 2, '#563547')
  r(181, 28, 3, 3, S)
  r(185, 27, 1, 4, S)
  r(180, 23, 3, 2, '#cf5937')
  r(16, 31, 11, 13, '#302130')
  r(15, 30, 11, 13, '#edbb81')
  r(16, 31, 9, 9, '#564058')
  r(16, 36, 9, 3, '#f07950')
  r(18, 36, 2, 4, S)
  r(20, 29, 2, 2, '#64a28c')
  // laptop
  r(52, 117, 87, 9, '#4c292c')
  r(57, 68, 71, 48, D)
  r(58, 68, 69, 1, '#dfa066')
  r(59, 70, 67, 43, '#654446')
  r(61, 72, 63, 39, '#171921')
  r(64, 75, 3, 1, O)
  r(68, 75, 2, 1, Y)
  r(71, 75, 2, 1, '#93bc8a')
  const icons = {
    coffee:
      'bbbbbbbbbb../.acccccca.../..acccca..../...aaaa...../....bb....../.....c....../bbbbbbbbbb../bcdccccdcb.b/bccccccccbbb/bcceeeeccb./.bbbbbbbb.',
    about:
      '..bbbbb...../..bcccb...../bbbbbbbbbbbb/bccccccccccb/bccbdddbcccb/bcbddcddbccb/bcbdcaddbccb/bcbdddddbccb/bccbdddbcccb/bccccccccccb/bbbbbbbbbbbb',
    why: 'bbbbbbbbbbbb/bccceccccccb/bddddddddddb/bdcddddddddb/bddcdddddddb/bdddcddddddb/bddcdddddddb/bdcddccccddb/bddddddddddb/bbbbbbbbbbbb',
    contact:
      'bbbbbbbbbbbb/bccccccccccb/bdbccccccbdb/bcdbccccbdcb/bccdbccbdccb/bcccdbbdcccb/bccccddccccb/bccccccccccb/bbbbbbbbbbbb',
  }
  if (icons[screen]) sprite(83, 82, icons[screen], { a: '#bc9178', b: Y, c: W, d: D, e: R })
  else
    sprite(
      83,
      82,
      '..a..a..a./.a..a..a../..a..a..a./........../bbbbbbbbbb../bccccccccbbb/bccccccccb.b/bcdccccdcb.b/bccccccccbbb/bcceeeeccb./.bbbbbbbb.',
      { a: '#bc9178', b: Y, c: W, d: D, e: R },
    )
  for (let i = 0; i < 5; i++) r(75 + i * 7, 99, 6, 1, [O, Y, '#b6cba5', '#9195af', W][i])
  r(87, 104, 2, 1, O)
  r(89, 105, 2, 1, O)
  r(87, 106, 2, 1, O)
  if (t % 10 < 6) r(93, 106, 4, 1, W)
  for (let i = 0; i < 9; i++) r(57 - i, 114 + i, 71 + i * 2, 1, '#936055')
  for (let y = 0; y < 3; y++) for (let x = 0; x < 13; x++) r(61 - y * 2 + x * 5, 115 + y * 2, 4, 1, D)
  r(49, 123, 87, 2, D)
  r(80, 121, 23, 2, '#c0886b')
  r(49, 122, 87, 1, '#dda374')
  // Dinner slip, then the long strip of thermal paper under the mug.
  if (objects & 1) {
    for (let j = 0; j < 12; j++)
      r(105 + Math.floor(j / 3), 125 + j, 37, 1, j === 11 ? '#664039' : '#d4d299')
    r(109, 126, 2, 9, '#829256')
    r(113, 127, 16, 1, '#654330')
    r(114, 129, 9, 1, '#967053')
    for (let i = 0; i < 6; i++) r(115 + 3 * i, 132, 2, 2, '#567251')
  }
  if (objects & 2) {
    for (let j = 0; j < 20; j++) {
      const x = 121 - Math.floor(j / 2)
      r(x + 1, 118 + j, 30, 1, '#563236')
      r(x, 117 + j, 30, 1, '#f3cea0')
      if (j % 3 === 1) r(x + 4, 117 + j, 12 + (j % 7), 1, '#9d6047')
    }
    for (let i = 0; i < 10; i++) r(112 + 3 * i, 137, 2, 1, '#f3cea0')
    r(119, 134, 11, 1, '#653e35')
    r(132, 134, 6, 1, '#653e35')
  }
  // A ring stays where the mug was.
  if (mug) {
    for (let i = 0; i < 26; i++) r(148 + Math.sin(i / 4) * 9, 118 + Math.cos(i / 4) * 3, 2, 1, '#572b2d70')
    c.save()
    c.translate(mug.dx, mug.dy)
  }
  r(139, 119, 28, 4, '#532b2e')
  r(157, 105, 8, 11, W)
  r(157, 107, 6, 7, B)
  r(139, 102, 20, 17, D)
  r(141, 118, 16, 3, D)
  r(140, 103, 18, 14, '#e6a76c')
  r(140, 103, 13, 14, W)
  r(142, 117, 14, 2, '#e6a76c')
  r(141, 103, 16, 2, B)
  r(142, 103, 8, 1, O)
  r(143, 110, 2, 2, D)
  r(150, 110, 2, 2, D)
  r(146, 113, 3, 1, R)
  if (hot)
    for (let i = 0; i < 2; i++)
      for (let j = 0; j < 12; j++)
        r(146 + i * 6 + Math.sin(j * 0.6 + t * 0.45 + i) * 1.6, 100 - j, 2, 1, '#fce2b488')
  if (mug) c.restore()
  // paper + pen
  for (let i = 0; i < 10; i++) r(20 - i, 128 + i, 32, 1, '#edc28c')
  for (let i = 0; i < 3; i++) r(24 - i * 2, 130 + i * 2, 12 - i * 2, 1, '#b17b5d')
  line(35, 136, 53, 127, D, 2)
  line(37, 135, 53, 127, O)
  r(172, 116, 28, 16, D)
  r(176, 113, 10, 3, D)
  r(173, 118, 26, 4, '#86615b')
  disc(185, 124, 8, D)
  disc(185, 124, 6, '#626068')
  disc(185, 124, 5, '#26212c')
  disc(184, 123, 2, '#4b5a72')
  r(182, 121, 2, 2, W)

  // A cork shuttle beside the camera.
  sprite(
    144,
    125,
    '.......aa..../......abbba./.....abbbaa./....abbabbb./...abbabbba./..abbabbba../.cbbbbbaa.../cccbbaa...../dcca......../.dd.........',
    { a: '#be7549', b: '#f7d296', c: '#ffefb0', d: '#422636' },
  )
  r(163, 129, 11, 4, D)
  r(164, 129, 9, 3, '#567776')
  r(168, 130, 3, 1, Y)
  if (!light) {
    r(0, 0, 200, 152, '#15143366')
    halo(90, 98, 46, '#79abdc2a')
    halo(132, 27, 44, '#ffe9ba3d')
  }
}

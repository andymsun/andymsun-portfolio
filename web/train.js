exhibits.train = function train(root, state) {
  root.innerHTML = `
    <div class="caption">last local / qwen studio · an illustrated comparison</div>
    <div class="film">
      <canvas width="336" height="92" role="img" aria-label="A train passing a wet Chicago platform. Cut B has a faster train and a brighter reflection."></canvas>
      <div class="split-mark" hidden></div>
    </div>
    <div class="film-time">
      <label class="visually-hidden" for="scrub">Playhead in seconds</label>
      <input type="range" id="scrub" min="0" max="15" step="0.05">
      <output for="scrub" aria-live="off"></output>
    </div>
    <div class="actions film-actions">
      <button class="primary" id="play"></button>
      <button data-cut="a">a · quiet</button>
      <button data-cut="b">b · glare</button>
      <button data-cut="both">split</button>
      <button id="cue">jump to train</button>
    </div>
    <div class="compare" hidden>
      <label for="divide">a</label><input id="divide" type="range" aria-label="Split position, percent shown as cut A" min="5" max="95" value="50"><span>b</span>
    </div>
    <div class="footnote">← → scrub · space plays / pauses · enter switches cuts · s splits the frame</div>`
  const canvas = root.querySelector('canvas'),
    c = canvas.getContext('2d')
  const scrub = root.querySelector('#scrub'),
    play = root.querySelector('#play')
  const shots = [...root.querySelectorAll('[data-cut]')]
  const slider = root.querySelector('#divide'),
    mark = root.querySelector('.split-mark')
  const compare = root.querySelector('.compare'),
    clock = root.querySelector('output')
  const cue = 7.55,
    motion = matchMedia('(prefers-reduced-motion: reduce)')
  let t = cue,
    selected = 'a',
    playing = state.motion,
    frame = 0,
    previous = 0
  function box(x, y, w, h, color) {
    c.fillStyle = color
    c.fillRect(Math.round(x), Math.round(y), Math.round(w), Math.round(h))
  }
  function paint(t, glare) {
    const edge = '#171b2a',
      amber = '#ffac59',
      lamp = '#fff6b3'
    for (let i = 0; i < 16; i++) box(0, i * 4, 336, 4, `rgb(${23 + i * 3},${30 + i * 3},${54 + i * 3})`)
    for (let i = 0; i < 80; i++) box((i * 83) % 336, (i * i) % 37, 1, 1, i % 4 ? '#555d75' : '#cab9a3')
    for (let i = 0; i < 30; i++) {
      const y = 15 + ((i * 173) % 26),
        x = i * 12
      box(x, y, 11, 55 - y, '#212b40')
      box(x + 6, y - 3, 2, 3, '#212b40')
      for (let j = 0; j < 18; j++)
        if ((i * j + 3 * j + i) % 13 < 4)
          box(x + 1 + (j % 3) * 3, y + 2 + 4 * ((j / 3) | 0), 2, 2, j % 3 ? '#ab886c' : '#61667b')
    }
    // Water tower, overhead cables and the two antennae to the west.
    box(88, 11, 11, 34, edge)
    box(84, 20, 5, 25, edge)
    box(99, 23, 4, 24, edge)
    for (let x of [89, 97]) {
      box(x, 4, 1, 8, edge)
      box(x, 3, 1, 1, t % 1.5 < 0.9 ? '#fb7258' : '#974e4e')
    }
    for (let j = 0; j < 15; j++)
      box(89 + 3 * (j % 3), 13 + 3 * Math.floor(j / 3), 1, 1, j % 4 ? '#99776a' : lamp)
    box(202, 13, 9, 8, edge)
    for (let i = 0; i < 4; i++) box(202 + i, 12 - i, 9 - 2 * i, 1, edge)
    box(203, 20, 1, 6, edge)
    box(209, 20, 1, 6, edge)
    for (let i = 0; i < 336; i++) {
      box(i, 3 + 11 * Math.sin(i * 0.009 + 0.35), 1, 1, '#191e2d')
      box(i, 4 + 12 * Math.sin(i * 0.009 + 0.5), 1, 1, '#191e2d')
    }
    box(0, 46, 336, 46, edge)
    for (let i = 0; i < 6; i++) box(0, 48 + 3 * i, 336, 1, i % 2 ? '#414858' : '#272733')
    box(249, 21, 2, 31, edge)
    box(246, 20, 8, 13, edge)
    box(248, t < 4.8 ? 22 : 27, 4, 4, t < 4.8 ? '#ff6354' : '#93ffd3')
    const nose = -92 + (t - 5.25) * (glare ? 157 : 133),
      tail = nose - 460
    for (let car = 0; car < 5; car++) {
      const x = nose - car * 92 - 92
      box(x, 23, 91, 36, edge)
      box(x + 2, 21, 87, 2, '#7e8898')
      box(x + 1, 24, 89, 29, '#848b93')
      box(x + 1, 26, 89, 2, '#c2bbae')
      box(x + 1, 29, 89, 13, '#2e3443')
      box(x + 1, 44, 89, 2, '#c86544')
      for (let i = 0; i < 7; i++) {
        const u = x + 4 + i * 12
        box(u, 30, 10, 10, (car + i) % 4 ? '#ffd58c' : '#b78054')
        box(u, 37, 10, 3, '#936148')
        if ((car + i) % 3) {
          box(u + 4, 33, 3, 3, edge)
          box(u + 3, 36, 5, 4, edge)
        }
        if (i === 2 || i === 5) {
          box(u - 1, 28, 1, 25, edge)
          box(u + 5, 29, 1, 24, edge)
        }
      }
      box(x + 3, 51, 86, 1, '#515361')
      box(x + 55, 26, 13, 3, edge)
      box(x + 57, 27, 9, 1, amber)
      if (car === 0) {
        box(x + 85, 29, 6, 14, edge)
        box(x + 85, 31, 4, 8, '#7f7173')
      }
      for (let j = 0; j < 4; j++) box(x + 6 + 22 * j, 54, 9, 6, '#0e1321')
    }
    if (nose > 0 && nose < 336) {
      c.globalAlpha = 0.16
      for (let i = 0; i < 34; i++) box(nose + i, 43 - i / 6, 1, 4 + i / 3, amber)
      c.globalAlpha = 1
      box(nose - 4, 43, 5, 4, lamp)
    }
    if (tail > 0 && t < 14.75) {
      const f = Math.min(1, Math.max(0, 1 - (t - 10.5) / 4.25)),
        x = Math.min(tail, 270) + 30 * (1 - f)
      for (let i = 0; i < 2; i++) box(x + 12 * f * i, 47 + 4 * f, 1 + 2 * f, 1 + 2 * f, '#ff5740')
    }
    box(0, 60, 336, 32, '#343443')
    box(0, 61, 336, 2, '#bf925f')
    for (let i = 0; i < 35; i++) box(i * 10, 61, 1, 2, edge)
    for (let i = 0; i < 175; i++)
      box((i * 41) % 336, 65 + ((i * 13) % 28), 2 + (i % 19), 1, i % 2 ? '#242736' : '#4c4c5c')
    const strength = Math.min(1, Math.max(0, (nose - 15) / 95), Math.max(0, (340 - tail) / 130))
    for (let i = 0; i < 125; i++) {
      const x = (i * 83 + nose * 0.33) % 336
      if (x > nose + 36 || x < tail - 22) continue
      c.globalAlpha = strength * (glare ? 0.92 : 0.26)
      box(x, 66 + ((i * 7) % 25), glare ? (i % 20) + 4 : (i % 9) + 1, glare ? 2 : 1, i % 3 ? amber : lamp)
    }
    c.globalAlpha = 1
    for (let i = 10; i > 0; i--) {
      c.globalAlpha = 0.045
      c.fillStyle = amber
      c.beginPath()
      c.arc(61, 16, i * 3, 0, Math.PI * 2)
      c.fill()
    }
    c.globalAlpha = 1
    box(27, 8, 5, 65, edge)
    box(30, 7, 33, 3, edge)
    box(60, 10, 2, 5, edge)
    box(55, 14, 12, 2, edge)
    box(56, 16, 10, 2, amber)
    box(58, 17, 6, 2, lamp)
    for (let i = 0; i < 14; i++)
      box(49 + ((i * 11) % 15), 64 + i * 2, 6 + (i % 9), 1, i % 4 ? '#b56f4a' : amber)
    box(302, 0, 4, 77, edge)
    box(299, 74, 10, 5, edge)
    box(284, 9, 40, 12, '#d4c4a0')
    box(285, 10, 38, 10, '#353342')
    box(285, 18, 38, 2, '#c66247')
    const sign = [
      '1000011100111001110',
      '1000100011000101001',
      '1000100011000101110',
      '1000100011000101000',
      '1110011100111001000',
    ]
    sign.forEach((row, y) =>
      [...row].forEach((pixel, x) => {
        if (pixel === '1') box(295 + x, 12 + y, 1, 1, '#ead6a3')
      }),
    )
    for (let i = 0; i < 25; i++) box(299 + (i % 3) * 2, 78 + (i % 12), 1 + (i % 4), 1, edge)
    if (t < 4) box(0, 0, 75 * (1 - t / 4) ** 2, 92, '#11151e')
  }
  function render() {
    const split = selected === 'both'
    paint(t, selected === 'b')
    if (split) {
      const x = Math.round((canvas.width * slider.value) / 100)
      c.save()
      c.beginPath()
      c.rect(x, 0, canvas.width - x, canvas.height)
      c.clip()
      paint(t, true)
      c.restore()
      mark.style.left = slider.value + '%'
    }
    scrub.value = t
    clock.textContent = '0:' + t.toFixed(2).padStart(5, '0') + ' / 15s'
  }
  function tick(now) {
    if (!previous) previous = now
    if (now - previous >= 40) {
      t = (t + (now - previous) / 1000) % 15
      previous = now
      render()
    }
    frame = requestAnimationFrame(tick)
  }
  function pause() {
    cancelAnimationFrame(frame)
    previous = 0
  }
  function sync() {
    pause()
    const split = selected === 'both'
    play.textContent = playing ? 'Ⅱ pause' : '▷ play'
    mark.hidden = compare.hidden = !split
    shots.forEach((b) => b.setAttribute('aria-pressed', b.dataset.cut === selected))
    render()
    if (playing && !document.hidden) frame = requestAnimationFrame(tick)
  }
  function seek(value) {
    playing = false
    t = Math.min(15, Math.max(0, value))
    sync()
  }
  function visibility() {
    if (document.hidden) pause()
    else sync()
  }
  function reduce() {
    if (motion.matches) {
      playing = false
      sync()
    }
  }
  play.onclick = () => {
    playing = !playing
    sync()
  }
  shots.forEach(
    (b) =>
      (b.onclick = () => {
        selected = b.dataset.cut
        sync()
      }),
  )
  scrub.oninput = () => seek(+scrub.value)
  slider.oninput = render
  function slide(e) {
    const bounds = canvas.getBoundingClientRect()
    slider.value = 100 * (e.clientX - bounds.left) / bounds.width
    render()
  }
  canvas.onpointerdown = e => {
    if (selected !== 'both' || e.button !== 0) return
    canvas.setPointerCapture(e.pointerId)
    slide(e)
  }
  canvas.onpointermove = e => {
    if (canvas.hasPointerCapture(e.pointerId)) slide(e)
  }
  root.querySelector('#cue').onclick = () => seek(cue)
  return {
    pause() {
      pause()
      document.removeEventListener('visibilitychange', visibility)
      motion.removeEventListener('change', reduce)
    },
    resume() {
      if (!state.motion) playing = false
      document.addEventListener('visibilitychange', visibility)
      motion.addEventListener('change', reduce)
      sync()
    },
    key(k) {
      switch (k) {
        case ' ':
          playing = !playing
          break
        case 'Enter':
          selected = selected === 'b' ? 'a' : 'b'
          break
        case 's':
          selected = selected === 'both' ? 'a' : 'both'
          break
        case 'a':
        case 'b':
          selected = k
          break
        case 'ArrowLeft':
        case 'ArrowRight':
          seek(t + (k === 'ArrowLeft' ? -0.25 : 0.25))
          return true
        case 'r':
          seek(cue)
          return true
        default:
          return false
      }
      sync()
      return true
    },
  }
}

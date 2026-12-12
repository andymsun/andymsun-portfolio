exhibits.coffee = function coffee(root, state) {
  const b = state.brew
  const $ = (s) => root.querySelector(s)
  const phases = ['grind', 'bloom', 'pour', 'draw', 'taste', 'receipt']
  const titles = [
    'grind the beans',
    'let it bloom',
    'pour slowly',
    'drawdown',
    'take a sip',
    'one pour-over.',
  ]
  const formatTime = (s) =>
    Math.floor(Math.round(s) / 60) + ':' + String(Math.round(s) % 60).padStart(2, '0')
  const lastKey = 'andy-home-pour-v1'
  let lastRecipe
  try {
    lastRecipe = handBrew.parse(localStorage.getItem(lastKey) || '')
  } catch {}
  let timeout,
    hold,
    previous,
    lastPour = -1000,
    visible = false
  const original = root.parentElement
  const notes = original.querySelector('.more details')
  notes.querySelector('summary').textContent = 'brew notes'
  notes.querySelector('summary').after(original.querySelector(':scope > p'))
  const method = document.createElement('p')
  method.textContent =
    'this is a simulation. some water stays in the grounds. the rest drains faster when there’s more above the bed. the model estimates how much coffee dissolves from contact time, grind, roast and heat. taste notes are my guesses.'
  notes.append(method)
  root.innerHTML = `
    <div class="brew-room">
      <div class="still">
        <button class="apparatus" type="button"><canvas width="156" height="140" aria-hidden="true"></canvas></button>
        <div class="instrument" aria-hidden="true"></div>
      </div>
      <div class="brew-panel">
        <div class="brew-path"><span></span><button class="reset">reset</button></div>
        <h3 tabindex="-1"></h3>
        <div class="dials"></div>
        <div class="reading"><strong></strong><span></span></div>
        <div class="meter" aria-hidden="true"><i></i><b></b></div>
        <p class="guide"></p>
        <div class="ticket" hidden></div>
        <div class="actions brew-actions">
          <button class="act"></button><button class="advance"></button>
          <button class="wait"></button><button class="fill">fill to target</button>
          <button class="tweak">adjust recipe</button>
          <button class="copy-recipe">copy recipe</button>
        </div>
        <div class="sub"></div>
        <div class="carry-row" hidden>
          <a href="#under">look under the cup</a>
          <button class="carry">carry this cup</button>
          <p class="pocket-code" role="status"></p>
        </div>
        <a class="save-receipt" download="andy-home-receipt.txt" hidden>save receipt with tasting notes</a>
        <div class="actions recall">
          <button class="last">repeat last cup</button>
          <button class="load">paste a recipe</button>
        </div>
        <div class="visually-hidden" role="status"></div>
      </div>
    </div>`
  const canvas = $('canvas'),
    picture = $('.apparatus'),
    guide = $('.guide'),
    sub = $('.sub')
  const act = $('.act'),
    next = $('.advance'),
    wait = $('.wait'),
    fill = $('.fill')
  const dialGroup = $('.dials')
  const dialLabels = ['grind', 'dose', 'kettle', 'roast', 'flow']
  const dials = dialLabels.map((name, i) => {
    const row = document.createElement('div')
    row.className = 'dial'
    row.innerHTML = `<button aria-label="Decrease ${name}">−</button><span><small>${name}</small><b></b></span><button aria-label="Increase ${name}">+</button>`
    row.querySelectorAll('button').forEach(
      (btn, j) =>
        (btn.onclick = () => {
          b.dial = i
          b.adjust(j ? 1 : -1)
          update()
          if (btn.disabled) row.querySelector('button:enabled').focus({ preventScroll: true })
        }),
    )
    dialGroup.append(row)
    return row
  })
  function knobs() {
    const r = b.recipe,
      grind = b.phase === 'grind'
    dialGroup.hidden = !grind && b.phase !== 'pour'
    if (dialGroup.hidden) return
    const locked = grind ? b.ground > 0 || b.speed > 0 || b.auto : r.water > r.bloom || b.auto
    const values = [
      r.grind + ' / 9',
      r.dose + ' g',
      r.temp + '°c',
      handBrew.roasts[r.roast - 1],
      r.rate + ' g/s',
    ]
    dialGroup.classList.toggle('locked', locked)
    dials.forEach((row, i) => {
      row.hidden = grind ? i === 4 : i !== 4
      if (row.hidden) return
      row.classList.toggle('adjusting', !locked && (grind ? b.dial === i : true))
      const [key, lo, hi] = [...PourOver.dials, ['rate', 3, 9]][i]
      row.querySelector('b').textContent = values[i]
      row.firstElementChild.disabled = locked || r[key] === lo
      row.lastElementChild.disabled = locked || r[key] === hi
    })
  }
  function reading(main, right, fraction, mark = 1) {
    $('.reading strong').textContent = main
    $('.reading span').textContent = right
    $('.meter i').style.width = Math.min(100, 100 * fraction) + '%'
    $('.meter b').style.left = 100 * mark + '%'
  }
  function button(el, text, primary = false) {
    el.hidden = !text
    el.classList.toggle('primary', primary)
    if (text) el.textContent = text
  }
  function receipt() {
    const r = b.recipe,
      o = b.result
    const rows = [
      ['beans', r.dose + ' g · ' + handBrew.roasts[r.roast - 1] + ' · grind ' + r.grind],
      ['bloom', r.bloom + ' g · ' + r.seconds + ' s'],
      ['pour', r.water + ' g total · ' + r.temp + '°c · ' + r.rate + ' g/s'],
      ['12 s rests', r.rests.length ? r.rests.join(' / ') + ' g' : 'none'],
      ['ratio', '1 : ' + (r.water / r.dose).toFixed(1)],
      ['brew time', formatTime(o.elapsed) + ' · ' + formatTime(o.drain) + ' drain'],
      ['in the cup', o.cup.toFixed(1) + ' g · ' + o.tds.toFixed(2) + '% solids'],
      ['extraction', o.soluble.toFixed(1) + '% · ' + handBrew.verdict(o)],
    ]
    $('.ticket').innerHTML =
      rows.map(([k, v]) => `<div><span>${k}</span><span>${v}</span></div>`).join('') +
      `<code>brew ${handBrew.code(r)}</code>`
    const text = [
      'andy@home   /   simulated pour-over',
      '',
      ...rows.map((row) => row.join('   ')),
      '',
      'brew ' + handBrew.code(r),
      handBrew.advice(r, o),
      '',
      ...b.cup.sips.map((s) => formatTime(s.time) + '   ' + s.temp + '°c   ' + s.note),
    ]
    $('.save-receipt').href = 'data:text/plain;charset=utf-8,' + encodeURIComponent(text.join('\n'))
  }
  function update() {
    const p = b.phase,
      r = b.recipe,
      idx = phases.indexOf(p)
    const changed = root.dataset.phase !== p || (p === 'taste' && lastRecipe !== r)
    if (changed) {
      release()
      root.dataset.phase = p
      $('.brew-path span').textContent = 'hand brew / 0' + (idx + 1) + ' of 06'
      $('h3').textContent = titles[idx]
      $('.meter').hidden = $('.reading').hidden = p === 'receipt'
      $('.ticket').hidden = $('.save-receipt').hidden = p !== 'receipt'
      if (p === 'receipt')
        $('.save-receipt').textContent = b.cup.sips.length
          ? 'save receipt with tasting notes'
          : 'save receipt'
      $('.tweak').hidden = $('.copy-recipe').hidden = p !== 'receipt'
      $('.copy-recipe').textContent = 'copy recipe'
      $('.recall').hidden = p !== 'grind'
      if (p === 'taste') {
        lastRecipe = r
        try {
          localStorage.setItem(lastKey, handBrew.code(r))
        } catch {}
      }
      $('.carry-row').hidden = !b.cup
      $('.carry').textContent = 'carry this cup'
      $('.pocket-code').textContent = ''
      if (p === 'receipt') receipt()
      if (b.cup || p === 'grind') state.papers.save()
      $('.last').hidden = !lastRecipe
      $('.visually-hidden[role=status]').textContent = titles[idx]
    }
    knobs()
    let label = '',
      primary = '',
      rest = '',
      tip = '',
      help = '',
      instrument = ''
    let actionMain = true
    fill.hidden = true
    switch (p) {
      case 'grind':
        reading(b.ground.toFixed(1) + ' g', 'of ' + r.dose + ' g', b.ground / r.dose)
        instrument =
          b.speed > 0
            ? ((b.speed * 2.6) / (2 * Math.PI)).toFixed(1) + ' turns/s'
            : b.full
              ? 'dose ready'
              : 'hand grinder'
        if (!b.full && !b.auto) label = 'crank'
        primary = b.full ? 'bloom' : b.auto ? 'stop' : 'finish dose'
        tip = b.full
          ? 'all in. next up, the first ' + 3 * r.dose + ' g of water.'
          : b.ground
            ? 'let go and the burrs keep turning. the dial locks on the first turn.'
            : 'tap or hold the crank. 1 is fine, 9 is coarse. the dial locks on the first turn.'
        help = b.ground ? '' : '↑ ↓ setting · ← → adjust'
        break
      case 'bloom':
        reading(r.bloom + ' g', Math.floor(b.age) + ' s / 30 s', r.bloom / (4 * r.dose), 0.75)
        instrument = r.temp + '°c · 8× clock'
        if (!b.stop) label = 'wet grounds'
        primary =
          r.bloom < r.dose * 2 ? 'wet to ' + 3 * r.dose + ' g' : b.age < 30 ? 'pour early' : 'main pour'
        if (r.bloom && b.age < 90) rest = b.age < 30 ? 'wait to 30 s' : '+10 s'
        tip = !r.bloom
          ? 'aim for ' + 3 * r.dose + ' g. the 30 second clock starts when the water hits.'
          : b.age < 30
            ? 'see those bubbles? that’s gas leaving the grounds. give it a second.'
            : 'all puffed up. keep this water on the scale for the next pour.'
        actionMain = r.bloom < r.dose * 2
        help = '6 g per tap'
        break
      case 'pour':
        reading(r.water + ' g', '1 : ' + (r.water / r.dose).toFixed(1), r.water / (20 * r.dose), 0.8)
        instrument =
          formatTime(r.seconds + (r.water - r.bloom) / r.rate + 12 * r.rests.length) +
          ' · ' +
          r.rests.length +
          (r.rests.length === 1 ? ' rest' : ' rests')
        if (!b.stop && !b.auto) label = 'pour'
        primary = b.auto ? 'pause pour' : r.water < r.dose * 12 ? 'fill to ' + b.target + ' g' : 'draw down'
        fill.hidden = b.auto || r.water < 12 * r.dose || r.water >= b.target
        if (b.canRest) rest = 'rest 12 s'
        tip =
          r.water === b.target
            ? 'a 1:16. this is where i’d stop.'
            : r.water > b.target
              ? 'you’re past the mark. let’s see what a little more water does.'
              : 'aim for ' + b.target + ' g including the bloom. one tap pours for one brew second.'
        actionMain = r.water < b.target
        if (r.water === r.bloom && !b.auto) help = '← → set flow'
        else if (b.canRest) help = 'w rests · four max'
        break
      case 'draw': {
        const left = 1 - b.elapsed / b.result.drain
        const pending = b.result.pending * left ** 2
        const flow = (2 * b.result.pending * left) / b.result.drain
        reading((b.result.cup - pending).toFixed(1) + ' g', flow.toFixed(2) + ' g/s', 1 - left ** 2)
        instrument = formatTime(b.result.elapsed - b.result.drain + b.elapsed) + ' · 14× clock'
        primary = 'skip the wait'
        tip =
          'watch the flow slow down as the water level drops. about ' +
          Math.round(pending) +
          ' g left to drain.'
        help = 'the grounds hold on to ' + (1.85 * r.dose).toFixed(1) + ' g of water.'
        break
      }
      case 'taste': {
        const latest = b.cup.sips.at(-1)
        reading(
          b.temperature.toFixed(1) + '°c',
          b.warmth +
            ' · ' +
            (b.seconds >= 86400
              ? Math.floor(b.seconds / 86400) + 'd ago'
              : b.seconds >= 3600
                ? Math.floor(b.seconds / 3600) + 'h ago'
                : formatTime(b.seconds)),
          b.temperature / 100,
          0.6,
        )
        instrument = b.remaining.toFixed(1) + ' g left'
        label = b.stop ? '' : 'sip'
        primary = 'receipt'
        if (!b.stop && b.temperature > 23) rest = 'wait 2 min'
        tip = b.stop
          ? 'last drop.'
          : latest
            ? 'last sip, ' + latest.temp + '°c · ' + latest.note
            : 'give it a taste. then let it cool and see what changes.'
        help = pocket.sipCount(b.cup.sips.length) + (rest ? ' · w waits' : '')
        break
      }
      case 'receipt':
        primary = 'repeat'
        instrument = Math.round(b.temperature) + '°c · ' + b.warmth
        tip = handBrew.advice(r, b.result)
        help = 'repeat starts hot. carry keeps the clock and your sips.'
        break
    }
    $('.instrument').textContent = instrument
    button(act, label, actionMain)
    button(next, primary, !label || !actionMain)
    button(wait, rest)
    guide.textContent = tip
    sub.textContent =
      (label ? 'space ' + label + '  ·  ' : '') + 'enter ' + primary + (help ? '  ·  ' + help : '')
    picture.disabled = !label
    picture.setAttribute(
      'aria-label',
      label
        ? label + ' with the ' + (p === 'grind' ? 'grinder' : p === 'taste' ? 'cup' : 'kettle')
        : titles[idx],
    )
    draw()
  }
  function draw() {
    const t = performance.now()
    drawBrew(canvas, b, t, !state.motion, t - lastPour < 230)
  }
  function frame() {
    clearTimeout(timeout)
    if (!visible || document.hidden) return
    const now = performance.now()
    const dt = Math.min(0.12, (now - previous) / 1000)
    previous = now
    if (b.active) {
      b.advance(dt)
      update()
    } else if (b.cup && Math.floor(b.seconds) !== b.cup.lastSecond) {
      b.cup.lastSecond = Math.floor(b.seconds)
      update()
    } else draw()
    const moving = b.active || now - lastPour < 250
    if (moving) timeout = setTimeout(frame, state.motion ? 40 : 90)
    else if (b.phase === 'taste' || b.phase === 'receipt')
      timeout = setTimeout(frame, state.motion && b.temperature > 45 ? 165 : 1000)
  }
  function paint() {
    update()
    previous = performance.now()
    frame()
  }
  function release() {
    clearInterval(hold)
    hold = 0
  }
  function change(fn) {
    release()
    const phase = b.phase
    fn()
    if (b.cup) state.papers.save()
    paint()
    if (phase !== b.phase) $('h3').focus({ preventScroll: true })
  }
  function impulse() {
    const r = b.recipe
    if (b.auto) release()
    b.act()
    if (b.cup) state.papers.save()
    lastPour = performance.now()
    if (
      b.stop ||
      b.phase === 'taste' ||
      (b.phase === 'pour' && r.water === b.target) ||
      (b.phase === 'bloom' && r.bloom === 3 * r.dose)
    )
      release()
    paint()
  }
  for (const btn of [act, picture]) {
    btn.onpointerdown = (e) => {
      if (e.button !== 0 || !e.isPrimary) return
      // Holding the grinder or kettle shouldn't steal Enter from the next step.
      e.preventDefault()
      release()
      btn.setPointerCapture(e.pointerId)
      hold = setInterval(impulse, 140)
      impulse()
    }
    btn.onlostpointercapture = btn.onpointerup = btn.onpointercancel = release
    btn.onclick = (e) => {
      if (e.detail === 0) impulse()
    }
  }
  next.onclick = () => change(() => b.next())
  wait.onclick = () => change(() => b.rest())
  fill.onclick = () => change(() => b.fill())
  $('.reset').onclick = () => change(() => b.reset())
  $('.tweak').onclick = () => change(() => b.tweak())
  $('.last').onclick = () => change(() => b.repeat(lastRecipe))
  $('.load').onclick = () => document.querySelector('#quick').click()
  $('.copy-recipe').onclick = async () => {
    const code = $('.ticket code')
    try {
      await navigator.clipboard.writeText(code.textContent)
      $('.copy-recipe').textContent = 'copied!'
      $('.visually-hidden[role=status]').textContent = 'recipe copied'
    } catch {
      const range = new Range()
      range.selectNodeContents(code)
      getSelection().removeAllRanges()
      getSelection().addRange(range)
      $('.copy-recipe').textContent = 'selected · copy manually'
    }
  }
  function visibility() {
    release()
    previous = performance.now()
    frame()
  }
  window.addEventListener('blur', release)
  $('.carry').onclick = () => copyCup(b, state.papers, $('.carry'), $('.pocket-code'))
  return {
    load(recipe) {
      change(() => b.repeat(recipe))
    },
    resume() {
      visible = true
      document.addEventListener('visibilitychange', visibility)
      paint()
    },
    pause() {
      visible = false
      document.removeEventListener('visibilitychange', visibility)
      release()
      clearTimeout(timeout)
    },
    key(k, event) {
      switch (k) {
        case ' ':
          if (!event.repeat) {
            release()
            hold = setInterval(impulse, 140)
            impulse()
          }
          return true
        case 'Enter':
          if (!event.repeat) next.click()
          return true
        case 'r':
          $('.reset').click()
          return true
        case 'w':
          if (!wait.hidden) wait.click()
          return true
        case 'f':
          if (b.phase === 'pour') fill.click()
          return true
        case 'ArrowLeft':
        case 'ArrowRight':
          b.adjust(k === 'ArrowLeft' ? -1 : 1)
          update()
          return true
        case 'ArrowUp':
        case 'ArrowDown':
          if (b.phase !== 'grind' || b.ground) return false
          b.dial = (b.dial + (k === 'ArrowUp' ? 3 : 1)) % 4
          update()
          return true
        default:
          return false
      }
    },
    release,
  }
}

;(() => {
  const $ = (s) => document.querySelector(s)
  const $$ = (s) => Array.from(document.querySelectorAll(s))
  const pages = new Map($$('.page').map((p) => [p.id, p]))
  const root = document.documentElement
  const main = $('#main')
  const back = $('#back')
  const keys = $('#keys')
  const clock = $('#clock')
  const scene = $('.scene')
  const canvas = $('canvas')
  const reduced = matchMedia('(prefers-reduced-motion: reduce)')
  const query = new URLSearchParams(location.search)
  const chicago = new Intl.DateTimeFormat('en-US', {
    timeZone: 'America/Chicago',
    hour: 'numeric',
    minute: '2-digit',
  })
  const redirects = {
    readme: 'home',
    experience: 'resume',
    now: 'research',
    dinner: 'when2eat',
    brew: 'coffee',
    badminton: 'courts',
    sshfolio: 'why',
    cells: 'terminal',
  }
  const state = {
    page: '',
    ruling: '',
    selected: 0,
    motion: !reduced.matches && !query.has('fast'),
    light: true,
    frame: 55,
  }
  const stages = new Map()
  let active,
    timer,
    menu = []

  $('.print').onclick = () => window.print()
  for (const button of $$('[data-copy]')) {
    button.dataset.label = button.textContent
    button.onclick = async () => {
      const label = button.dataset.label
      try {
        await navigator.clipboard.writeText(button.dataset.copy)
        button.textContent = 'copied!'
        $('#message').textContent = label + ' · copied'
        setTimeout(() => {
          button.textContent = label
        }, 2000)
      } catch {
        const range = document.createRange()
        range.selectNodeContents(button.previousElementSibling)
        getSelection().removeAllRanges()
        getSelection().addRange(range)
        button.textContent = 'selected · copy manually'
        $('#message').textContent = 'copy the selected text manually'
      }
    }
  }
  if (query.has('read') || !canvas.getContext('2d')) {
    const returnLink = $('.room-view')
    returnLink.hidden = false
    const sync = () => {
      const hash = location.hash || '#home'
      returnLink.href = $('.desk-link').href = 'index.html' + hash
      if (hash === '#home') window.scrollTo(0, 0)
    }
    sync()
    addEventListener('hashchange', sync)
    return
  }

  state.papers = deskPapers(state)
  function updateClock() {
    state.papers.clock()
    clock.textContent = 'chicago ' + chicago.format(new Date()).toLowerCase()
  }
  function draw() {
    if (state.page === 'home')
      drawRoom(
        canvas,
        state.frame,
        state.light,
        menu[state.selected]?.hash.slice(1),
        !state.brew.cup || (state.brew.temperature > 42 && state.brew.remaining > 0),
        state.papers.objects,
        state.mug,
      )
  }
  function animate() {
    clearInterval(timer)
    root.classList.toggle('motion', state.motion)
    if (state.motion && state.page === 'home' && !document.hidden) {
      timer = setInterval(() => {
        state.frame++
        draw()
      }, 115)
    }
  }
  function toggleMotion(value) {
    state.motion = value
    animate()
    const button = $('#motion')
    if (button) {
      button.textContent = state.motion ? 'pause' : 'play'
      button.setAttribute('aria-label', button.textContent + ' room motion')
      button.title = button.getAttribute('aria-label')
    }
  }
  reduced.onchange = () => toggleMotion(!reduced.matches)
  document.addEventListener('visibilitychange', () => {
    updateClock()
    draw()
    animate()
  })

  for (const [id, label, x, y, w, h] of [
    ['train', 'last local', 39, 17, 122, 49],
    ['projects', 'projects', 55, 68, 76, 57],
    ['coffee', 'make coffee', 136, 96, 30, 26],
    ['research', 'research', 1, 105, 37, 19],
    ['contact', 'get in touch', 9, 126, 44, 13],
    ['about', 'about me', 171, 111, 29, 25],
    ['courts', 'badminton', 141, 124, 23, 15],
    ['under', 'under the cup', 102, 125, 39, 14],
    ['lamp', 'turn off lamp', 3, 42, 48, 36],
  ]) {
    const target = document.createElement(id === 'lamp' ? 'button' : 'a')
    target.className = 'spot'
    target.style.cssText =
      'left:' + x / 2 + '%;top:' + y / 1.52 + '%;width:' + w / 2 + '%;height:' + h / 1.52 + '%'
    target.setAttribute('aria-label', label)
    if (id === 'lamp') {
      target.dataset.lamp = ''
      target.onclick = () => {
        state.light = !state.light
        target.setAttribute('aria-label', state.light ? 'turn off lamp' : 'turn on lamp')
        draw()
      }
    } else target.href = '#' + id
    scene.append(target)
  }

  const mug = $('.spot[href="#coffee"]')
  mug.draggable = false
  let origin,
    dragged = false
  mug.onclick = (e) => {
    if (dragged && e.detail) e.preventDefault()
    dragged = false
  }
  mug.onpointerdown = (e) => {
    if (!e.isPrimary || e.button !== 0 || e.metaKey || e.ctrlKey) return
    dragged = false
    origin = { x: e.clientX, y: e.clientY }
    mug.setPointerCapture(e.pointerId)
  }
  mug.onpointermove = (e) => {
    if (!origin || !mug.hasPointerCapture(e.pointerId)) return
    const x = e.clientX - origin.x,
      y = e.clientY - origin.y
    if (!state.mug && Math.hypot(x, y) < 10) return
    const scale = 200 / canvas.getBoundingClientRect().width
    state.mug = {
      dx: Math.round(Math.max(-135, Math.min(32, x * scale))),
      dy: Math.round(Math.max(-82, Math.min(17, y * scale))),
    }
    mug.classList.add('moving')
    draw()
  }
  function drop() {
    origin = null
    state.mug = null
    mug.classList.remove('moving')
    draw()
  }
  mug.onpointercancel = mug.onlostpointercapture = drop
  mug.onpointerup = () => {
    const moved = !!state.mug
    drop()
    if (moved) {
      dragged = true
      go('under', mug)
    }
  }

  function pick(index, focus = false) {
    if (!menu.length) return
    state.selected = (index + menu.length) % menu.length
    menu.forEach((a, i) => a.classList.toggle('picked', i === state.selected))
    if (state.page === 'projects') {
      const object = $('#projects .object')
      const selected = menu[state.selected]
      object.href = selected.hash
      object.setAttribute('aria-label', 'open ' + selected.querySelector('b').textContent)
    }
    if (focus) menu[state.selected].focus({ preventScroll: true })
    draw()
  }
  for (const a of $$('.menu a')) {
    a.addEventListener('focus', () => pick(menu.indexOf(a)))
    a.addEventListener('pointerenter', (e) => {
      if (e.pointerType === 'mouse' && !document.activeElement.closest('.menu')) pick(menu.indexOf(a))
    })
  }
  function toolbar() {
    const desk = state.page === 'home'
    back.hidden = desk
    keys.innerHTML =
      (menu.length
        ? '<span class="desktop"><kbd>↑ ↓</kbd> move</span><span class="desktop"><kbd>enter</kbd> open</span>'
        : '') +
      '<button id="quick"><kbd>/</kbd><span>quick index</span></button>' +
      (desk
        ? '<a href="#terminal" id="terminal-link"><kbd>t</kbd><span>terminal</span></a><button id="motion"></button>'
        : '<button class="desktop" id="escape"><kbd>esc</kbd><span>back</span></button>')
    $('#quick').onclick = () => prompt.show()
    if (desk) {
      $('#motion').onclick = () => toggleMotion(!state.motion)
      toggleMotion(state.motion)
    } else $('#escape').onclick = previous
    if (state.page === 'terminal') {
      $('#quick').innerHTML = '<kbd>ctrl k</kbd><span>quick index</span>'
      keys.insertAdjacentHTML(
        'afterbegin',
        '<span class="desktop">↑↓ history</span><span class="desktop">tab complete</span>',
      )
    }
    $('.reader').href = '?read#' + (state.page === 'terminal' ? 'home' : state.page)
  }
  function show(id, returning = false, initial = false) {
    active?.pause?.()
    const page = pages.get(id)
    state.page = id
    state.selected = history.state?.index || 0
    for (const p of pages.values()) p.hidden = p !== page
    const heading = page.querySelector('h1,h2')
    if (heading.tagName === 'H2') heading.setAttribute('aria-level', '1')
    document.title = (id === 'home' ? 'Andy Sun' : page.dataset.label) + ' · andy@home'
    state.papers.clock()
    if (exhibits[id] && !stages.has(id)) stages.set(id, setupExhibit(page, state))
    for (const h of page.querySelectorAll('h3')) h.setAttribute('aria-level', '2')
    active = stages.get(id)
    active?.resume?.()
    menu = active || id === 'terminal' ? [] : [...page.querySelectorAll('.menu a')]
    pick(state.selected)
    toolbar()
    if (id !== 'home') animate()
    const target = returning && history.state?.focus && document.getElementById(history.state.focus)
    if (id === 'projects') $('#used').hidden = !state.typed
    if (id === 'terminal') terminal.focus()
    else if (id === 'tapdance') $('#practice').focus({ preventScroll: true })
    else if (!initial) (target || heading).focus({ preventScroll: true })
    window.scrollTo(0, returning ? history.state?.y || 0 : 0)
  }
  function go(id, source = document.activeElement) {
    if (!pages.has(id)) return
    if (state.page === id) {
      pages.get(id).querySelector('h1,h2').focus({ preventScroll: true })
      window.scrollTo(0, 0)
      return
    }
    const depth = history.state?.depth || 0
    history.replaceState({ depth, index: state.selected, y: scrollY, focus: source?.id }, '')
    history.pushState({ depth: depth + 1 }, '', '#' + id)
    show(id)
  }
  function previous() {
    if (state.page === 'home') return
    if (history.state?.depth) history.back()
    else {
      history.replaceState({ depth: 0 }, '', '#home')
      show('home')
    }
  }
  function route(initial) {
    const name = location.hash.slice(1).replace(/^p-/, '')
    if (name === 'machine') {
      location.replace('editor.html#machine')
      return
    }
    const id = redirects[name] || (pages.has(name) ? name : 'home')
    show(id, !initial, initial)
  }
  const prompt = commandMenu({
    pages,
    go,
    previous,
    state,
    suspend() {
      active?.pause?.()
    },
    resume() {
      active?.resume?.()
    },
    shell(text) {
      go('terminal')
      terminal.run(text)
    },
    carry(snapshot) {
      state.papers.importCup(snapshot)
      go('coffee')
      active.resume()
    },
    replay(recipe) {
      go('coffee')
      active.load(recipe)
    },
  })
  const terminal = roomShell({ pages, go, previous, match: prompt.match })
  back.onclick = previous
  $$('#shell a[href^="#"]').forEach((a, i) => {
    if (!a.id) a.id = 'link-' + i
  })
  document.addEventListener('click', (e) => {
    const a = e.target.closest('a[href^="#"]')
    if (!a || e.ctrlKey || e.metaKey || e.altKey || e.shiftKey || e.button || e.defaultPrevented) return
    e.preventDefault()
    if (a.classList.contains('skip')) {
      main.focus()
      return
    }
    go(a.hash.slice(1), a)
  })
  document.addEventListener('keydown', (e) => {
    if (e.defaultPrevented || e.isComposing || prompt.open) return
    const k = e.key
    if (
      (e.ctrlKey && k === '`') ||
      (state.page === 'home' && k === 't' && !e.altKey && !e.ctrlKey && !e.metaKey)
    ) {
      e.preventDefault()
      if (state.page === 'terminal') previous()
      else go('terminal')
      return
    }
    if ((e.metaKey || e.ctrlKey) && k.toLowerCase() === 'k') {
      e.preventDefault()
      prompt.show()
      return
    }
    if (e.altKey || e.ctrlKey || e.metaKey || k === 'Tab') return
    if (k === 'Escape') {
      e.preventDefault()
      previous()
      return
    }
    if (e.target.matches('input,textarea,select,[contenteditable]')) return
    if (k === 't' && state.page === 'projects') {
      e.preventDefault()
      go('tapdance')
      return
    }
    if (k === 'm' && ['home', 'coffee', 'when2eat'].includes(state.page) && state.papers.objects) {
      e.preventDefault()
      go('under')
      return
    }
    if (k === '/' || k === '?') {
      e.preventDefault()
      prompt.show()
      return
    }
    if (
      ['Enter', ' '].includes(k) &&
      e.target.closest('a,button,summary') &&
      !e.target.matches('[data-slot],.tiles button')
    )
      return
    if (active?.key(k, e)) {
      e.preventDefault()
      return
    }
    if (menu.length && !e.target.closest('.menu') && ['ArrowDown', 'ArrowUp', ' '].includes(k)) {
      const top = menu[0].getBoundingClientRect().top
      if ((top > innerHeight && state.page !== 'home') || (k === 'ArrowUp' && scrollY > 0)) return
    }
    if (menu.length && ['ArrowDown', 'ArrowUp', 'j', 'k'].includes(k)) {
      e.preventDefault()
      pick(state.selected + (['ArrowUp', 'k'].includes(k) ? -1 : 1), true)
      menu[state.selected].scrollIntoView({ block: 'nearest' })
      return
    }
    if (menu.length && (/^[1-9]$/.test(k) || k === 'Enter' || k === ' ')) {
      const item = menu[Number(k) ? Number(k) - 1 : state.selected]
      if (item) {
        e.preventDefault()
        item.click()
      }
      return
    }
    if (k.length === 1 && /[a-z]/i.test(k)) {
      e.preventDefault()
      prompt.show(k)
    }
  })
  document.addEventListener('keyup', (e) => {
    if (e.key === ' ') active?.release?.()
  })
  addEventListener('popstate', () => {
    prompt.close()
    route(false)
  })
  history.scrollRestoration = 'manual'
  draftChallenge()
  root.classList.add('interactive')
  updateClock()
  setInterval(updateClock, 15000)
  route(true)
})()

function commandMenu({ pages, go, previous, state, carry, replay, suspend, resume, shell }) {
  const dialog = document.createElement('dialog')
  dialog.id = 'commands'
  dialog.setAttribute('aria-labelledby', 'ask')
  dialog.innerHTML = `
    <form autocomplete="off">
      <div class="cmd-head"><label for="query" id="ask">where to?</label><button type="button" id="close">esc · close</button></div>
      <div class="cmd-line"><span aria-hidden="true">~/</span>
        <input id="query" type="text" name="command" maxlength="384" placeholder="try coffee or who are you?" autocapitalize="off"
          role="combobox" aria-expanded="true" aria-controls="choices" aria-autocomplete="list" autocomplete="off" spellcheck="false">
        <button aria-label="Run command">↵</button>
      </div>
      <div id="choices" role="listbox" aria-label="Destinations"></div>
      <p role="status"></p>
      <div class="feedback">↑ ↓ move · tab complete · enter open</div>
    </form>`
  document.body.append(dialog)
  const input = dialog.querySelector('input')
  const list = dialog.querySelector('#choices')
  const status = dialog.querySelector('[role=status]')
  const clean = (s) => (s.toLowerCase().match(/[\p{L}\p{N}]+/gu) || []).join(' ')
  const commands = [...pages.values()].map((page) => {
    const aliases = [
      page.id,
      page.dataset.label,
      page.querySelector('h1,h2').textContent,
      ...page.dataset.aliases.split('|'),
      ...[...page.querySelectorAll('.links a')].map((link) => link.getAttribute('href')),
    ]
    return { id: page.id, title: page.dataset.label, aliases: aliases.map(clean), run: () => go(page.id) }
  })
  commands.push(
    {
      id: 'read',
      title: 'plain text',
      aliases: ['read', 'text', 'linear', 'plain'],
      run: () => (location.href = '?read#' + state.page),
    },
    {
      id: 'espresso',
      title: 'pull a shot in the editor',
      aliases: ['machine', 'espresso', 'opus', 'tonic'],
      run: () => (location.href = 'editor.html#machine'),
    },
    {
      id: 'editor',
      title: 'the original editor',
      aliases: ['classic', 'editor'],
      run: () => (location.href = 'editor.html'),
    },
    { id: 'back', title: 'go back', aliases: ['back', 'exit', 'quit'], run: previous },
  )
  const history = []
  let matches = [],
    index = 0,
    recent = -1
  function select(n) {
    if (!matches.length) {
      input.removeAttribute('aria-activedescendant')
      return
    }
    index = (n + matches.length) % matches.length
    const active = list.children[index]
    for (const el of list.children) el.setAttribute('aria-selected', el === active)
    input.setAttribute('aria-activedescendant', active.id)
    active.scrollIntoView({ block: 'nearest' })
  }
  function match(value) {
    if (cupQuery(value)) {
      const snapshot = pocket.unpack(value)
      return snapshot
        ? [
            {
              id: 'cup',
              score: 6,
              title:
                'pick up cup · ' +
                snapshot.times.length +
                ' sips' +
                (snapshot.slot >= 0 ? ' + dinner slip' : ''),
              run: () => carry(snapshot),
            },
          ]
        : []
    }
    const q = clean(value.trim().replace(/\.md$/i, ''))
      .replace(/^(?:cat|open|cd|less) /, '')
      .replace(/^projects /, '')
    const scores = commands.map((c) => {
      const terms = c.aliases
      if (!q || q === 'help') return 1
      if (q === c.id) return 6
      if (terms.includes(q)) return 5
      if (terms.some((t) => t.startsWith(q))) return 4
      if (
        !['you', 'is', 'are', 'the', 'who', 'i', 'how', 'what'].includes(q) &&
        terms.some((t) => t.split(' ').some((w) => w.startsWith(q)))
      )
        return 3
      if (
        terms.some(
          (t) =>
            t.length > 2 && !['hello', 'hey', 'who'].includes(t) && (' ' + q + ' ').includes(' ' + t + ' '),
        )
      )
        return 2
      return 0
    })
    let matches = commands
      .map((c, i) => ({ ...c, score: scores[i] }))
      .filter((c) => c.score && (q || c.id !== state.page))
      .sort((a, b) => b.score - a.score)
    const isRecipe = recipeQuery(value)
    if (isRecipe) {
      const recipe = handBrew.parse(value)
      matches = recipe
        ? [
            {
              id: 'brew',
              score: 6,
              title: 'repeat ' + recipe.dose + ' g / ' + recipe.water + ' g',
              run: () => replay(recipe),
            },
          ]
        : []
    }
    return matches
  }
  function cupQuery(value) {
    return /^(?:\/?cup\s+)?c\d+\./i.test(value.trim())
  }
  function recipeQuery(value) {
    return /^(?:\/?(?:brew|coffee)\s+)?v[0-9]+-/i.test(value.trim())
  }
  function filter() {
    const value = input.value.trim()
    const isRecipe = recipeQuery(value)
    matches = match(value)
    if (/^\/?(?:grep|find|pwd|history|tree|help|check)(?:\s|$)/i.test(value)) {
      matches = [{ id: 'terminal', title: 'run in the portfolio terminal', run: () => shell(value) }]
    }
    list.replaceChildren()
    for (const [i, c] of matches.entries()) {
      const el = document.createElement('div')
      el.id = 'cmd-' + c.id
      el.setAttribute('role', 'option')
      const name = document.createElement('b')
      name.textContent = '/' + c.id
      el.append(name, document.createTextNode(c.title))
      el.onclick = () => run(i)
      el.onpointermove = (e) => {
        if (e.pointerType === 'mouse' && index !== i) select(i)
      }
      list.append(el)
    }
    status.textContent = matches.length ? '' : 'no match. try /projects, /research or /contact.'
    if (isRecipe && !matches.length)
      status.textContent = 'invalid recipe. paste the complete v1 code from a receipt.'
    if (cupQuery(value) && !matches.length)
      status.textContent = 'incomplete cup. copy the full c1 code, including the last two characters.'
    select(0)
  }
  function run(n) {
    const item = matches[n]
    if (!item) return
    if (input.value.trim()) {
      history.unshift(input.value.trim())
      if (history.length > 50) history.pop()
    }
    dialog.close()
    item.run()
  }
  function show(initial = '') {
    input.value = initial
    recent = -1
    suspend()
    dialog.showModal()
    input.focus()
    filter()
  }
  dialog.onclose = resume
  dialog.querySelector('#close').onclick = () => dialog.close()
  dialog.querySelector('form').onsubmit = (e) => {
    e.preventDefault()
    run(index)
  }
  dialog.addEventListener('click', (e) => {
    if (e.target === dialog) dialog.close()
  })
  input.oninput = () => {
    recent = -1
    filter()
  }
  input.onkeydown = (e) => {
    const k = e.key
    if (e.isComposing) return
    if (k === 'ArrowUp' || k === 'ArrowDown') {
      e.preventDefault()
      if (e.ctrlKey && history.length) {
        recent = Math.max(-1, Math.min(history.length - 1, recent + (k === 'ArrowUp' ? 1 : -1)))
        input.value = history[recent] || ''
        filter()
      } else select(index + (k === 'ArrowUp' ? -1 : 1))
    } else if (
      k === 'Tab' &&
      !e.shiftKey &&
      input.value &&
      !cupQuery(input.value) &&
      !recipeQuery(input.value) &&
      !/^(?:grep|find|check)\s/i.test(input.value) &&
      matches[index] &&
      input.value !== matches[index].id
    ) {
      e.preventDefault()
      input.value = matches[index].id
      filter()
    } else if (e.ctrlKey && k === 'u') {
      e.preventDefault()
      input.value = ''
      filter()
    }
  }
  return {
    show,
    match,
    close: () => dialog.close(),
    get open() {
      return dialog.open
    },
  }
}

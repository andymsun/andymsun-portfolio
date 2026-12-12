function commandMenu({ pages, go, previous, state, replay, suspend, resume }) {
  const dialog = document.createElement('dialog')
  dialog.id = 'commands'
  dialog.setAttribute('aria-labelledby', 'ask')
  dialog.innerHTML = `
    <form autocomplete="off">
      <div class="cmd-head"><label for="query" id="ask">where to?</label><button type="button" id="close">esc · close</button></div>
      <div class="cmd-line"><span aria-hidden="true">~/</span>
        <input id="query" type="text" name="command" placeholder="try coffee or who are you?" autocapitalize="off"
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
      aliases: ['classic', 'shell', 'editor', 'terminal'],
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
  function filter() {
    const q = clean(input.value.trim().replace(/\.md$/i, ''))
      .replace(/^(?:cat|open|cd|less) /, '')
      .replace(/^projects /, '')
    const scores = commands.map((c) => {
      const terms = c.aliases
      if (!q || q === 'help') return 1
      if (q === c.id) return 6
      if (terms.includes(q)) return 5
      if (terms.some((t) => t.startsWith(q))) return 4
      if (terms.some((t) => t.split(' ').some((w) => w.startsWith(q)))) return 3
      if (terms.some((t) => t.length > 2 && (' ' + q + ' ').includes(' ' + t + ' '))) return 2
      return 0
    })
    matches = commands
      .map((c, i) => ({ ...c, score: scores[i] }))
      .filter((c) => c.score && (q || c.id !== state.page))
      .sort((a, b) => b.score - a.score)
    const isRecipe = /^(?:\/?(?:brew|coffee)\s+)?v[0-9]+-/i.test(input.value.trim())
    if (isRecipe) {
      const recipe = handBrew.parse(input.value)
      matches = recipe
        ? [
            {
              id: 'brew',
              title: 'repeat ' + recipe.dose + ' g / ' + recipe.water + ' g',
              run: () => replay(recipe),
            },
          ]
        : []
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
    select(0)
  }
  function run(n) {
    const item = matches[n]
    if (!item) return
    if (input.value.trim()) history.unshift(input.value.trim())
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
      !input.value.includes('v1-') &&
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
    close: () => dialog.close(),
    get open() {
      return dialog.open
    },
  }
}

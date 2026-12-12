// The shell reads the same public pages as the room. Its working directory,
// scrollback and history belong to this tab only.
function roomShell({ pages, go, previous, match }) {
  const root = pages.get('terminal')
  const prompt = root.querySelector('input')
  const output = root.querySelector('[role="log"]')
  const viewport = root.querySelector('.scrollback')
  const intro = root.querySelector('.greeting')
  const menu = pages.get('home').querySelector('.menu').cloneNode(true)
  const links = [...menu.querySelectorAll('a')]
  links.forEach((a) => a.removeAttribute('id'))
  intro.querySelector('nav').append(menu)
  const projects = [...pages.get('projects').querySelectorAll('.menu a')].map((a) => a.hash.slice(1))
  projects.push('tapdance')
  const name = (id) => (id === 'home' ? 'README.md' : id + '.md')
  const docs = [...pages.values()]
    .filter((p) => p !== root)
    .map((page) => {
      const id = page.id
      const lines = [...page.querySelectorAll('h1,h2,h3,p,.links a,.byline a,code,.menu a')].map((n) => {
        if (n.closest('.menu')) return n.hash.slice(1) + '   ' + n.querySelector('b').textContent
        return [...n.childNodes]
          .filter((part) => !part.hidden)
          .map((part) => part.textContent.trim())
          .filter(Boolean)
          .join(' ')
      })
      return {
        id,
        file: name(id),
        folder: projects.includes(id) ? 'projects/' : '',
        lines,
        title: page.dataset.label,
      }
    })
  const history = []
  let dir = '',
    at = 0,
    recall = 0,
    draft = ''
  function select(n) {
    at = (n + links.length) % links.length
    links.forEach((a, i) => a.classList.toggle('picked', i === at))
  }
  function link(id, label) {
    const a = document.createElement('a')
    a.href = '#' + id
    a.textContent = label
    return a
  }
  function clear() {
    output.replaceChildren()
    intro.hidden = true
    select(0)
  }
  function file(input) {
    const path = input.replace(/^~?\//, '').replace(/^\.\//, '').replace(/\/$/, '')
    return docs.find(
      (d) =>
        d.file.toLowerCase() === path ||
        d.folder + d.file.toLowerCase() === path ||
        d.id === path ||
        d.folder + d.id === path ||
        d.title.toLowerCase() === path,
    )
  }
  function run(raw) {
    const text = raw.trim()
    prompt.value = ''
    recall = 0
    if (/^[1-5]$/.test(text) && !intro.hidden) {
      go(links[Number(text) - 1].hash.slice(1))
      return
    }
    if (!text) {
      if (!output.children.length && !intro.hidden) go(links[at].hash.slice(1))
      return
    }
    const normalized = text.toLowerCase().replace(/^\//, '')
    const [cmd, ...args] = normalized.split(/\s+/)
    const path = args.join(' ')
    const entry = document.createElement('div')
    const line = document.createElement('b')
    line.textContent = '~/' + dir + ' $ ' + text
    entry.append(line)
    const say = (...content) => {
      const row = document.createElement('p')
      row.append(...content)
      entry.append(row)
    }
    let destination
    const missing = () => say('no such page. try ls or ls projects.')
    switch (cmd) {
      case 'help':
      case '?':
        say('ls projects    ·  look inside a folder')
        say('cat about.md   ·  read a page here')
        say('grep coffee    ·  search the portfolio')
        say('open when2eat  ·  try a project')
        say('check <draft>  ·  try to fool the two checks in research')
        say('cd projects, pwd, history, clear, exit')
        say('ask “why ssh?” or paste a brew code. nothing here runs on a host.')
        break
      case 'ls':
      case 'dir':
      case 'tree': {
        let folder = path
          .replace(/^-\w+\s*/, '')
          .replace(/^~?\//, '')
          .replace(/\/$/, '')
        if (['ls', 'dir'].includes(cmd) && (!path || path === '.' || (path.startsWith('-') && !folder)))
          folder = dir.replace('/', '')
        if (!['', 'projects', '~', '..'].includes(folder)) {
          missing()
          break
        }
        const all = cmd === 'tree'
        if (!all && !folder) say(link('projects', 'projects/'), '  interactive exhibits')
        for (const d of docs) {
          if (!all && d.folder !== (folder === 'projects' ? 'projects/' : '')) continue
          say(link(d.id, (all ? d.folder : '') + d.file), '  ' + d.title)
        }
        break
      }
      case 'cd': {
        const target = path.replace(/\/$/, '')
        if (['..', '~', ''].includes(target)) dir = ''
        else if (target === 'projects' || target === '~/projects') dir = 'projects/'
        else if (target !== '.') {
          say('try cd projects, or open a page.')
          break
        }
        root.querySelector('.cwd').textContent = '~/' + dir
        break
      }
      case 'pwd':
        say('~/' + dir)
        break
      case 'cat':
      case 'less': {
        const doc = file(path)
        if (!doc) {
          missing()
          break
        }
        for (const s of doc.lines) say(s)
        say(link(doc.id, 'open ' + doc.id))
        break
      }
      case 'grep':
      case 'find': {
        const term = path.replace(/^-i /, '').replace(/^["']|["']$/g, '')
        if (!term) {
          say('try grep badminton')
          break
        }
        let found = 0
        for (const d of docs) {
          const hit = d.lines.find((s) => s.toLowerCase().includes(term))
          if (hit) {
            say(link(d.id, d.folder + d.file), '  ' + hit)
            found++
          }
        }
        if (!found) say('no matches. try grep coffee.')
        break
      }
      case 'check':
        say(checkDraft(path))
        say('these checks look for two phrases. ', link('research', 'what did they miss?'))
        break
      case 'history':
        history.forEach((s, i) => say(i + 1 + '  ' + s))
        break
      case 'clear':
        clear()
        return
      case 'exit':
      case 'quit':
        previous()
        return
      case 'projects/':
        destination = () => go('projects')
        break
      case 'whoami':
        say('you’re a visitor. i’m ', link('about', 'andy'), '.')
        break
      default: {
        const q = cmd === 'open' ? path : normalized
        const target = file(q)
        const hits = match(q)
        if (target) destination = () => go(target.id)
        else if (hits.length && hits[0].score >= 2 && hits[0].score !== 3) destination = hits[0].run
        else if (hits.length) say('did you mean ' + hits[0].id + '? try tab to complete.')
        else say('no match. try help, ls, or / for the index.')
      }
    }
    history.push(text)
    if (history.length > 50) history.shift()
    output.append(entry)
    if (output.children.length > 40) output.firstElementChild.remove()
    viewport.scrollTop = viewport.scrollHeight
    if (entry.offsetHeight > viewport.clientHeight) viewport.scrollTop = entry.offsetTop
    if (destination) destination()
  }
  function complete() {
    const line = prompt.value.toLowerCase(),
      prefix = line.slice(0, line.lastIndexOf(' ') + 1)
    const term = line.slice(prefix.length)
    let names = [
      'help',
      'ls',
      'cat',
      'cd',
      'open',
      'grep',
      'pwd',
      'history',
      'clear',
      'exit',
      ...docs.map((d) => d.id),
    ]
    if (['cd ', 'ls ', 'tree '].includes(prefix)) names = ['projects/']
    else if (prefix) names = docs.flatMap((d) => [d.file, d.folder + d.file])
    const found = names.find((s) => s.toLowerCase().startsWith(term))
    if (!found || found === term) return false
    prompt.value = prefix + found
    return true
  }
  prompt.onkeydown = (e) => {
    if (e.isComposing || (e.ctrlKey && e.key === 'c' && prompt.selectionStart !== prompt.selectionEnd))
      return
    const k = e.key
    if (k === 'Tab' && !e.shiftKey && prompt.value && complete()) {
      e.preventDefault()
      return
    }
    if (k === 'Escape' && prompt.value) {
      prompt.value = ''
      recall = 0
    } else if (e.ctrlKey && k === 'l') clear()
    else if (e.ctrlKey && (k === 'u' || k === 'c')) {
      prompt.value = ''
      recall = 0
    } else if (e.ctrlKey && k === 'd' && !prompt.value) previous()
    else if (['ArrowUp', 'ArrowDown'].includes(k) || (e.ctrlKey && ['p', 'n'].includes(k))) {
      const up = k === 'ArrowUp' || k === 'p'
      if (!history.length && !intro.hidden) select(at + (up ? -1 : 1))
      else {
        if (!recall) draft = prompt.value
        recall = Math.max(0, Math.min(history.length, recall + (up ? 1 : -1)))
        prompt.value = recall ? history[history.length - recall] : draft
      }
    } else return
    e.preventDefault()
  }
  links.forEach((a, i) => {
    a.onpointerenter = () => select(i)
    a.onfocus = () => select(i)
  })
  root.querySelector('form').onsubmit = (e) => {
    e.preventDefault()
    run(prompt.value)
  }
  if (matchMedia('(max-width:24rem)').matches) prompt.placeholder = 'try help or ls'
  select(0)
  return {
    run,
    focus() {
      prompt.focus({ preventScroll: true })
    },
  }
}

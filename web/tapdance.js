exhibits.tapdance = function tapdance(root, state) {
  const original = document.querySelector('#one-user').textContent
  let target = original,
    previous = '',
    missed = new Set(),
    pasted = false
  const intro = root.parentElement.querySelector(':scope > p')
  const lead = intro.textContent
  root.innerHTML = `
    <div class="type-line" aria-hidden="true"></div>
    <label for="practice" class="visually-hidden">type “${original}”</label>
    <input id="practice" type="text" spellcheck="false" autocapitalize="off" autocorrect="off" autocomplete="off" placeholder="type the line here">
    <div class="off-key" role="status"></div>
    <div class="actions">
      <button class="primary" hidden></button><button class="restart">start over</button>
    </div>
    <div class="footnote">this exercise stays in this tab. esc goes back.</div>`
  const field = root.querySelector('input'),
    status = root.querySelector('[role=status]'),
    retry = root.querySelector('.primary')
  const line = root.querySelector('.type-line')
  const restart = root.querySelector('.restart')
  const done = () => field.value === target

  function render() {
    const value = field.value
    line.replaceChildren()
    for (const [i, c] of [...target].entries()) {
      const span = document.createElement('span')
      span.textContent = c === ' ' ? '·' : c
      if (i < value.length) span.className = value[i] === c ? 'hit' : 'miss'
      else if (i === value.length) span.className = 'caret'
      line.append(span)
    }
    retry.hidden = true
    if (done()) {
      if (target === original && !pasted) state.typed = true
      const words = [...missed].join(' ')
      status.textContent = target === original ? 'well. you just used it.' : 'got it.'
      if (pasted) status.textContent = 'pasted. try typing the line for a practice round.'
      else if (words) {
        status.textContent += ' one more go at “' + words + '”?'
        retry.hidden = false
        retry.textContent = 'just the missed words ↵'
      } else status.textContent += ' nothing to practice on that line.'
      restart.textContent = 'whole line again'
    } else {
      restart.textContent = 'start over'
      status.textContent = target.startsWith(value) ? '' : 'the underlined part needs another look.'
    }
  }
  function start(text) {
    target = text
    field.value = previous = ''
    field.maxLength = target.length
    root.querySelector('label').textContent = 'type “' + target + '”'
    missed.clear()
    pasted = false
    intro.textContent = target === original ? lead : 'same test. just the words you had to fix.'
    render()
    field.focus({ preventScroll: true })
  }
  field.onpaste = () => {
    pasted = true
  }
  field.oninput = () => {
    const value = field.value
    if (!value && pasted) {
      pasted = false
      missed.clear()
    }
    if (value.length >= previous.length && !pasted) {
      for (let i = 0; i < value.length; i++) {
        if (value[i] === previous[i] || value[i] === target[i]) continue
        const at = target[i] === ' ' ? i - 1 : i
        const start = target.lastIndexOf(' ', at) + 1
        missed.add(target.slice(start).split(' ')[0].replace(/\.$/, ''))
      }
    }
    previous = value
    render()
  }
  field.onkeydown = (e) => {
    if (e.isComposing) return
    if (e.key === 'Enter' && done()) {
      e.preventDefault()
      if (!retry.hidden) retry.click()
      else restart.click()
    }
    if (e.ctrlKey && e.key === 'u') {
      e.preventDefault()
      start(target)
    }
  }
  retry.onclick = () => start([...missed].join(' '))
  restart.onclick = () => start(original)
  start(original)
  return {
    key(k) {
      if (k !== 'Enter') return false
      field.focus()
      return true
    },
  }
}

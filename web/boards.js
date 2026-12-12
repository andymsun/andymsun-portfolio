exhibits.courts = function courts(root, state) {
  const sample = samples.courts
  let playing, queue, selected
  const history = []
  root.innerHTML = `
    <div class="caption notice"><span></span> · <a href="#samoa">edit the announcement</a></div>
    <div class="courts">${[1, 2]
      .map(
        (n) => `
      <button class="court"><span>court ${n}</span>
      <span class="floor"><i></i><i></i><i></i><i></i></span></button>`,
      )
      .join('')}
    </div>
    <div class="sideline"><span>waiting</span><ol class="queue"></ol></div>
    <p class="waiting" role="status"></p>
    <div class="actions">
      <button class="primary"></button><button class="undo">undo</button><button class="restart">reset</button>
    </div>
    <div class="footnote">← → pick a court · enter finishes a game · u undo</div>`
  const courts = [...root.querySelectorAll('.court')]
  const finish = root.querySelector('.primary')
  const undo = root.querySelector('.undo')
  const waiting = root.querySelector('.waiting')
  const number = (n) => (n === sample.you ? 'you' : String(n).padStart(2, '0'))
  let lastRuling = ''
  function courtLabel(i) {
    return i === 0 ? 'court 1' : state.ruling ? samples.samoa.b[3] : samples.samoa.original[3]
  }
  function render() {
    const day =
      state.ruling === 'a'
        ? samples.samoa.a[1]
        : state.ruling === 'b'
          ? samples.samoa.conflict[1]
          : samples.samoa.original[1]
    if (lastRuling !== state.ruling) selected = 1
    lastRuling = state.ruling
    root.querySelector('.notice span').textContent =
      'sample · ' + day + ' 6 pm' + (state.ruling ? ' · court 2 → 4' : '')
    courts.forEach((court, i) => {
      court.setAttribute('aria-pressed', i === selected)
      court.firstElementChild.textContent = courtLabel(i)
      court.querySelectorAll('i').forEach((node, pos) => {
        const n = playing[i][pos]
        node.textContent = number(n)
        node.classList.toggle('you', n === sample.you)
      })
    })
    root.querySelector('.queue').innerHTML = queue
      .map((n) => `<li class="${n === sample.you ? 'you' : ''}">${number(n)}</li>`)
      .join('')
    const place = queue.indexOf(sample.you)
    const on = playing.findIndex((team) => team.includes(sample.you))
    let note
    if (on !== -1)
      note =
        'you’re on ' +
        courtLabel(on) +
        ' with ' +
        playing[on]
          .filter((n) => n !== sample.you)
          .map(number)
          .join(', ') +
        '.'
    else if (place < 4) note = 'you’re up next, whichever court finishes first.'
    else note = 'one group ahead of you. finish two games to get on court.'
    waiting.textContent = note
    finish.textContent = 'finish ' + courtLabel(selected)
    undo.disabled = !history.length
  }
  function swap(i, backwards = false) {
    const group = backwards ? queue.splice(-4) : queue.splice(0, 4)
    if (backwards) queue.unshift(...playing[i])
    else queue.push(...playing[i])
    playing[i] = group
    selected = i
    render()
  }
  function reset() {
    playing = sample.playing.map((team) => team.slice())
    queue = sample.queue.slice()
    history.length = 0
    selected = 0
    render()
  }
  function rotate() {
    history.push(selected)
    swap(selected)
  }
  function rewind() {
    if (!history.length) return
    const wasFocused = document.activeElement === undo
    swap(history.pop(), true)
    if (wasFocused && undo.disabled) finish.focus()
  }
  courts.forEach(
    (btn, i) =>
      (btn.onclick = () => {
        selected = i
        render()
      }),
  )
  finish.onclick = rotate
  undo.onclick = rewind
  root.querySelector('.restart').onclick = reset
  reset()
  return {
    resume: render,
    key(k) {
      switch (k) {
        case 'ArrowLeft':
        case 'ArrowRight':
          selected = 1 - selected
          render()
          break
        case '1':
        case '2':
        case '4':
          if (k !== '1' && k !== (state.ruling ? '4' : '2')) return false
          selected = k === '1' ? 0 : 1
          render()
          break
        case 'Enter':
        case ' ':
          rotate()
          break
        case 'u':
          rewind()
          break
        case 'r':
          reset()
          break
        default:
          return false
      }
      if (courts.includes(document.activeElement)) courts[selected].focus()
      return true
    },
  }
}

exhibits.lawvics = function audit(root) {
  const { tiles, changes } = samples.lawvics
  const states = tiles
    .map((row) => row.split(' '))
    .flat()
    .filter((s) => s !== '..')
  function inspect(code) {
    const row = { link: true, citation: 'TEST ' + code, repeal: false, ...changes[code] }
    const tests = [
      ['link opens', row.link, 'the sample link failed.'],
      [
        'citation format',
        row.citation === 'TEST ' + code,
        'expected TEST ' + code + ', got “' + row.citation + '”.',
      ],
      ['repeal check', !row.repeal, 'i can still open a page about a rule that’s no longer in effect.'],
    ]
    return { tests, flag: tests.find(([, passed]) => !passed)?.[2] }
  }
  const byState = Object.fromEntries(states.map((s) => [s, inspect(s)]))
  let checked = 0,
    at = 0
  root.innerHTML = `
    <div class="caption">sample data · no live lookups or legal answers</div>
    <div class="audit">
      <div><div class="tiles" role="group" aria-label="State results">
        ${tiles
          .map((row) =>
            row
              .split(' ')
              .map((code) => (code === '..' ? '<i></i>' : '<button>' + code + '</button>'))
              .join(''),
          )
          .join('')}
      </div><div class="legend"><span>· waiting</span><span>✓ passed</span><span>! review</span></div></div>
      <div class="inspection">
        <div role="status"><h3></h3><ul></ul><p></p></div>
        <div class="actions">
          <button class="illinois primary">try illinois</button><button class="batch"></button>
          <button class="flagged">next flag</button><button class="restart">reset</button>
        </div>
      </div>
    </div>
    <div class="footnote">← → inspect · enter checks ten · f next flag · i illinois</div>
    <a class="break-check" href="#research">i can get 2/2 with a wrong answer. can you?</a>`
  const buttons = [...root.querySelectorAll('.tiles button')]
  const next = root.querySelector('.batch'),
    flag = root.querySelector('.flagged')
  function render(focus = false) {
    let held = 0
    buttons.forEach((button, i) => {
      const code = states[i]
      const state = i >= checked ? 'waiting' : byState[code].flag ? 'review' : 'passed'
      if (state === 'review') held++
      button.dataset.status = state
      button.setAttribute('aria-pressed', i === at)
      button.setAttribute('aria-label', code + ' · ' + state)
      button.tabIndex = i === at ? 0 : -1
    })
    root.querySelector('.inspection h3').textContent = checked + '/50 checked · ' + held + ' flagged'
    const code = states[at]
    const record = byState[code]
    root.querySelector('.inspection ul').innerHTML = record.tests
      .map(([label, ok]) => {
        const symbol = at >= checked ? '·' : ok ? '✓' : '!'
        const status = at >= checked ? 'waiting' : ok ? 'passed' : 'review'
        return `<li class="${status}"><b aria-hidden="true">${symbol}</b> ${label}<span class="visually-hidden"> ${status}</span></li>`
      })
      .join('')
    const why =
      at >= checked
        ? 'waiting for batch ' + (Math.floor(at / 10) + 1) + '.'
        : record.flag || 'passed all three. you’d still have to read it.'
    root.querySelector('.inspection p').textContent = code + ' · ' + why
    const inspectIL = code === 'IL' && at < checked
    root.querySelector('.illinois').hidden = inspectIL
    next.classList.toggle('primary', inspectIL)
    next.textContent = checked === 50 ? 'review flags' : 'check batch ' + (1 + checked / 10)
    flag.disabled = !held
    flag.hidden = checked === 50
    if (focus || buttons.includes(document.activeElement)) buttons[at].focus({ preventScroll: true })
  }
  function review() {
    for (let i = 1; i <= checked; i++) {
      const n = (at + i) % checked
      if (byState[states[n]].flag) {
        at = n
        render()
        return
      }
    }
  }
  function batch() {
    if (checked === 50) return review()
    const first = checked
    checked += 10
    at = first
    for (let i = first; i < checked; i++)
      if (byState[states[i]].flag) {
        at = i
        break
      }
    render()
  }
  function reset() {
    checked = at = 0
    render()
  }
  buttons.forEach(
    (b, i) =>
      (b.onclick = () => {
        at = i
        render()
      }),
  )
  function illinois() {
    at = states.indexOf('IL')
    checked = Math.max(checked, Math.ceil((at + 1) / 10) * 10)
    render()
    next.focus({ preventScroll: true })
  }
  root.querySelector('.illinois').onclick = illinois
  next.onclick = batch
  flag.onclick = review
  root.querySelector('.restart').onclick = reset
  reset()
  return {
    key(k) {
      switch (k) {
        case 'ArrowRight':
        case 'ArrowLeft':
          at = (at + (k === 'ArrowLeft' ? 49 : 1)) % 50
          render(true)
          break
        case 'Enter':
        case ' ':
          batch()
          break
        case 'i':
          illinois()
          break
        case 'e':
          root.querySelector('.break-check').click()
          break
        case 'f':
          review()
          break
        case 'r':
          reset()
          break
        default:
          return false
      }
      return true
    },
  }
}

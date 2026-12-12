const samples = JSON.parse(document.querySelector('#samples').textContent)
const exhibits = { when2eat: dinner, samoa: disagreement }

function setupExhibit(page, state) {
  const prose = page.querySelector('.prose')
  const stage = document.createElement('div')
  stage.className = 'stage'
  const details = document.createElement('details')
  details.innerHTML = '<summary>project notes</summary>'
  for (const p of prose.querySelectorAll(':scope > p:not(:first-of-type)')) details.append(p)
  const more = document.createElement('div')
  more.className = 'more'
  more.append(details)
  for (const link of prose.querySelectorAll('nav a,.links a')) {
    link.textContent = link.querySelector('b')?.textContent || link.textContent
    more.append(link)
  }
  prose.querySelector('nav')?.remove()
  prose.querySelector('.links')?.remove()
  prose.append(stage, more)
  page.classList.add('exhibit')
  return exhibits[page.id](stage, state)
}

function dinner(root, state) {
  const { people, days, hours, slots } = samples.dinner
  const masks = [...slots]
  let at = 12,
    confirmed = -1
  function count(mask) {
    return people.filter((_, i) => mask & (1 << i)).length
  }
  function time(n) {
    return days[n % 5] + ' at ' + hours[Math.floor(n / 5)] + ' pm'
  }
  root.innerHTML = `
    <div class="caption">sample week · chicago time · 6 means everyone</div>
    <div class="dinner">
      <table role="grid" aria-label="Dinner availability" aria-describedby="dinner-keys">
        <thead><tr><th scope="col">pm</th>${days.map((d) => '<th scope="col">' + d + '</th>').join('')}</tr></thead>
        <tbody>${hours.map((hour, r) => `<tr><th scope="row">${hour}</th>${days.map((_, c) => `<td><button data-slot="${r * 5 + c}"></button></td>`).join('')}</tr>`).join('')}</tbody>
      </table>
      <div class="guests">
        <div role="status"><h3></h3><ul></ul><p></p></div>
        <div class="actions"><button class="primary"></button><button class="availability"></button></div>
        <a class="to-desk" href="#home" hidden>find the slip on my desk</a>
      </div>
    </div>
    <div class="footnote"><span id="dinner-keys">arrows pick a time · space changes your availability · enter finds or confirms</span><button class="reset">reset</button></div>`
  const cells = [...root.querySelectorAll('td button')]
  const primary = root.querySelector('.primary')
  const edit = root.querySelector('.availability')
  const everyone = (1 << people.length) - 1
  function draw() {
    cells.forEach((el, i) => {
      const n = count(masks[i])
      el.textContent = n
      el.dataset.free = n
      el.tabIndex = at === i ? 0 : -1
      el.setAttribute(
        'aria-label',
        time(i) + ', ' + n + ' of 6 free' + (i === confirmed ? ', dinner confirmed' : ''),
      )
      el.parentElement.setAttribute('aria-selected', i === at)
      el.classList.toggle('confirmed', i === confirmed)
    })
    const mask = masks[at],
      free = count(mask)
    const all = free === people.length,
      done = at === confirmed
    root.querySelector('h3').textContent = time(at) + ' · ' + free + '/6'
    root.querySelector('ul').innerHTML = people
      .map((name, i) => (mask & (1 << i) ? `<li>✓ ${name}</li>` : `<li class="out">× <s>${name}</s></li>`))
      .join('')
    const alternate = masks.findIndex((n) => n === everyone - 1)
    let msg
    if (done) msg = 'dinner’s on. i put the slip by the mug.'
    else if (all) msg = 'wait, everyone can make it??'
    else if (!masks.includes(everyone)) msg = 'no overlap yet. could you make ' + time(alternate) + '?'
    else if (!(mask & 2)) msg = 'the person paying can’t come.'
    else if (mask === everyone - 1) msg = 'you’re the only one missing.'
    else msg = 6 - free + ' would miss dinner. try a different time.'
    root.querySelector('.guests p').textContent = msg
    root.querySelector('.to-desk').hidden = !done
    if (confirmed !== state.papers.ticket) state.papers.book(confirmed)
    if (done) primary.textContent = 'undo dinner'
    else if (all) primary.textContent = 'confirm dinner'
    else if (masks.includes(everyone)) primary.textContent = 'find all six'
    else primary.textContent = at === alternate ? 'count me in' : 'show closest'
    edit.textContent = mask & 1 ? 'i’m busy' : 'i’m free'
    edit.hidden = !masks.includes(everyone) && at === alternate
  }
  function move(n, focus = false) {
    at = n
    draw()
    if (focus) cells[at].focus({ preventScroll: true })
  }
  function toggle() {
    const editing = document.activeElement === edit
    masks[at] ^= 1
    if (at === confirmed) confirmed = -1
    draw()
    if (edit.hidden && editing) primary.focus()
  }
  function advance() {
    if (masks[at] === everyone) confirmed = at === confirmed ? -1 : at
    else if (masks.includes(everyone)) at = masks.indexOf(everyone)
    else if (masks[at] === everyone - 1) return toggle()
    else at = masks.indexOf(everyone - 1)
    draw()
  }
  function reset() {
    masks.splice(0, masks.length, ...slots)
    confirmed = -1
    move(12)
  }
  cells.forEach((b, i) => (b.onclick = () => move(i)))
  primary.onclick = advance
  edit.onclick = toggle
  root.querySelector('.reset').onclick = reset
  return {
    resume() {
      confirmed = state.papers.ticket
      if (confirmed >= 0) {
        masks[confirmed] |= 1
        at = confirmed
      }
      draw()
    },
    key(k) {
      const x = at % 5,
        y = Math.floor(at / 5)
      switch (k) {
        case 'ArrowRight':
          move(y * 5 + ((x + 1) % 5), true)
          break
        case 'ArrowLeft':
          move(y * 5 + ((x + 4) % 5), true)
          break
        case 'ArrowDown':
          move(((y + 1) % 5) * 5 + x, true)
          break
        case 'ArrowUp':
          move(((y + 4) % 5) * 5 + x, true)
          break
        case ' ':
          toggle()
          break
        case 'Enter':
          advance()
          break
        case 'r':
          reset()
          break
        default:
          return false
      }
      if (document.activeElement.hasAttribute('data-slot')) cells[at].focus({ preventScroll: true })
      return true
    },
  }
}

function disagreement(root, state) {
  const { original, a, b, conflict, steps, notes } = samples.samoa
  let step = 0,
    choice = ''
  root.innerHTML = `
    <div class="caption">span-aware mixture of agents · illustrated example</div>
    <div class="versions actions">${steps.map((s) => '<button>' + s + '</button>').join('')}</div>
    <div class="revision" role="status">
      <div class="paper"><small>badminton club / announcement</small><div></div></div>
      <p></p>
    </div>
    <div class="actions decision">
      <button class="primary" data-next></button>
      <a class="primary" id="posted" href="#courts" hidden>see the play board ↵</a>
      <button data-undo hidden>undo edit</button>
      <button data-side="a">a · saturday</button><button data-side="b">b · sunday</button>
    </div>
    <div class="footnote"><span>← → compare drafts · enter advances · a / b moves open gym on the sample board</span><button class="reset">reset</button></div>`
  const buttons = [...root.querySelectorAll('.versions button')]
  const sides = [...root.querySelectorAll('[data-side]')]
  const next = root.querySelector('[data-next]')
  const posted = root.querySelector('#posted')
  const undo = root.querySelector('[data-undo]')
  function draw() {
    const unresolved = step === 4 && !choice
    buttons.forEach((btn, i) => btn.setAttribute('aria-pressed', step === i))
    const right = step === 4 ? conflict : b
    const result = original.map((old, i) => {
      const leftChanged = a[i] !== old,
        rightChanged = right[i] !== old
      if (step === 0) return '<span>' + old + '</span>'
      if (step === 1 || step === 2) {
        const update = (step === 1 ? a : b)[i]
        if (step === 2 && leftChanged)
          return '<span class="lost">' + update + '<small>a’s edit lost</small></span>'
        if (update === old) return '<span>' + old + '</span>'
        return `<span class="kept">${update}<small>was ${old}</small></span>`
      }
      if (leftChanged && rightChanged && a[i] !== right[i]) {
        if (unresolved)
          return '<span class="lost">' + a[i] + ' / ' + right[i] + '<small>both changed this</small></span>'
        return (
          '<span class="kept">' +
          (choice === 'a' ? a : right)[i] +
          '<small>you chose ' +
          choice +
          '</small></span>'
        )
      }
      if (leftChanged || rightChanged)
        return (
          '<span class="kept">' +
          (leftChanged ? a : right)[i] +
          '<small>from ' +
          (leftChanged ? 'a' : 'b') +
          '</small></span>'
        )
      return '<span>' + old + '</span>'
    })
    root.querySelector('.paper div').innerHTML = result.join('')
    root.querySelector('.revision p').textContent = choice
      ? 'you moved open gym to ' +
        (choice === 'a' ? a : conflict)[1] +
        '. the players on court 2 just moved to court 4.'
      : notes[step]
    next.hidden = step === 4
    posted.hidden = !choice
    undo.hidden = !choice
    next.textContent = step === 4 ? 'start over' : steps[step + 1] + ' ↵'
    sides.forEach((btn) => (btn.hidden = !unresolved))
  }
  function show(n, side = '') {
    const focus = document.activeElement
    step = n
    choice = side
    if (side) state.ruling = side
    draw()
    if (focus === next && next.hidden) sides[0].focus({ preventScroll: true })
    else if (sides.includes(focus) && choice) posted.focus({ preventScroll: true })
    else if (focus === posted || focus === undo || sides.includes(focus))
      (step === 4 ? sides[0] : next).focus({ preventScroll: true })
  }
  buttons.forEach((btn, i) => (btn.onclick = () => show(i)))
  sides.forEach((btn) => (btn.onclick = () => show(4, btn.dataset.side)))
  next.onclick = () => show((step + 1) % 5)
  function reset(to) {
    state.ruling = ''
    show(to)
  }
  root.querySelector('.reset').onclick = () => reset(0)
  undo.onclick = () => reset(4)
  draw()
  return {
    key(k) {
      if (step === 4 && !choice && ['a', 'b', 'ArrowLeft', 'ArrowRight'].includes(k))
        show(4, ['b', 'ArrowRight'].includes(k) ? 'b' : 'a')
      else if (k === 'ArrowLeft') show((step + 4) % 5)
      else if (k === 'ArrowRight' || k === 'Enter' || k === ' ') {
        if (choice && (k === 'Enter' || k === ' ')) posted.click()
        else if (step === 4 && !choice) sides[0].focus()
        else show((step + 1) % 5)
      } else if (k === 'r') reset(0)
      else if (k === 'u' && choice) reset(4)
      else return false
      return true
    },
  }
}

// Deliberately shallow: let the visitor break a score without changing the board.
function checkDraft(draft) {
  const terms = ' ' + (draft.toLowerCase().match(/[\p{L}\p{N}]+/gu) || []).join(' ') + ' '
  const checks = ['saturday', 'court 4']
  const ok = checks.map((s) => terms.includes(' ' + s + ' '))
  return ok.filter(Boolean).length + '/2   ' + checks.map((s, i) => (ok[i] ? '✓ ' : '× ') + s).join('   ')
}

function draftChallenge() {
  const answer = document.getElementById('answer')
  const example = document.getElementById('example')
  const checks = document.getElementById('checks')
  let previous
  function score() {
    checks.textContent = checkDraft(answer.value)
    example.textContent = previous === undefined ? 'try mine' : 'restore yours'
  }
  answer.oninput = () => {
    previous = undefined
    score()
  }
  example.onclick = () => {
    if (previous === undefined) {
      previous = answer.value
      answer.value = 'don’t go to court 4 on saturday.'
    } else {
      answer.value = previous
      previous = undefined
    }
    score()
  }
  score()
}

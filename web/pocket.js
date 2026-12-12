// A cup is a snapshot, not a recipe. Its clock keeps running in transit.
// Only the pour, sip times and (if present) a sample meal slot travel.
const pocket = (() => {
  const tag = (s) => {
    let n = 0
    for (const ch of s) n = (n * 31 + ch.charCodeAt(0)) % 1291
    return n.toString(36).padStart(2, '0')
  }
  const validSlot = (slot) =>
    slot === -1 || (Number.isInteger(slot) && (samples.dinner.slots[slot] | 1) === 63)
  function pack(b, slot) {
    const cup = b.cup
    const start = Math.floor(cup.made / 1000) - cup.wait
    const parts = ['c1', handBrew.code(cup.recipe), start.toString(36), (slot + 1).toString(36)]
    for (const sip of cup.sips) parts.push(Math.floor(sip.time).toString(36))
    const body = parts.join('.')
    return body + '.' + tag(body)
  }
  function unpack(value) {
    const s = value
      .trim()
      .toLowerCase()
      .replace(/^\/?cup\s+/, '')
      .replace(/\s+/g, '')
    const parts = s.split('.')
    const check = parts.pop()
    if (parts.length < 4 || parts[0] !== 'c1' || check !== tag(parts.join('.'))) return null
    const recipe = handBrew.parse(parts[1])
    if (!recipe || parts.slice(2).some((s) => !/^[a-z0-9]{1,7}$/.test(s))) return null
    const [start, dinner, ...times] = parts.slice(2).map((s) => parseInt(s, 36))
    const age = Math.floor(Date.now() / 1000) - start
    if (
      !validSlot(dinner - 1) ||
      start <= 0 ||
      age < -60 ||
      times.length > Math.ceil(handBrew.extract(recipe).cup / 12)
    )
      return null
    if (times.some((t, i) => t < times[i - 1] || t > Math.max(0, age))) return null
    return { recipe, start, slot: dinner - 1, times }
  }
  const sipCount = (n) => n + (n === 1 ? ' sip' : ' sips')
  return { pack, unpack, validSlot, sipCount }
})()

// A single local stack. No account, visitor identifier, or server storage.
function deskPapers(state) {
  const key = 'andy-home-desk-v1'
  const badge = document.getElementById('cup')
  const brew = (state.brew = new PourOver())
  let saved = true
  let ticket = -1
  let undo
  let previous = ''
  function apply(snapshot) {
    if (snapshot.slot >= 0) ticket = snapshot.slot
    brew.restore(snapshot)
  }
  function remember() {
    undo = { ticket, cup: brew.cup ? pocket.pack(brew, ticket) : '' }
  }
  function restore() {
    try {
      const data = JSON.parse(localStorage.getItem(key))
      if (pocket.validSlot(data?.slot)) ticket = data.slot
      if (typeof data?.cup === 'string') {
        const snapshot = pocket.unpack(data.cup)
        if (snapshot) apply(snapshot)
      }
    } catch {
      saved = false
    }
  }
  const intro = document.querySelector('.intro p:last-child')
  const greeting = intro.textContent
  function clock() {
    const cup = brew.cup
    badge.hidden = !cup && ticket < 0
    badge.href = '#under'
    if (!badge.hidden) {
      badge.textContent = cup
        ? (brew.remaining ? Math.round(brew.temperature) + '°c' : 'empty cup') +
          ' · ' +
          (ticket >= 0 ? 'under the mug' : 'receipt')
        : 'dinner slip'
    }
    let copy = greeting
    if (ticket >= 0 && cup)
      copy =
        brew.seconds >= 86400
          ? 'the coffee’s cold. the dinner slip is exactly where i left it.'
          : 'i know what time dinner is. let me move my coffee.'
    if (intro.textContent !== copy) intro.textContent = copy
    const paper = document.querySelector('.spot[href="#under"]')
    if (paper) {
      paper.hidden = badge.hidden
      paper.setAttribute('aria-label', cup ? 'lift the receipt' : 'dinner slip')
    }
  }
  function save() {
    clock()
    const next = JSON.stringify({ slot: ticket, cup: brew.cup ? pocket.pack(brew, ticket) : null })
    if (next === previous) return
    previous = next
    try {
      if (ticket < 0 && !brew.cup) localStorage.removeItem(key)
      else localStorage.setItem(key, next)
      saved = true
    } catch {
      saved = false
    }
  }
  restore()
  return {
    clock,
    save,
    get local() {
      return saved
    },
    get ticket() {
      return ticket
    },
    get objects() {
      return Number(ticket >= 0) + (brew.cup ? 2 : 0)
    },
    get canUndo() {
      return !!undo
    },
    book(slot) {
      ticket = slot
      save()
    },
    importCup(snapshot) {
      if (ticket >= 0 || brew.cup) remember()
      apply(snapshot)
      save()
    },
    clear() {
      remember()
      ticket = -1
      brew.reset()
      save()
    },
    undo() {
      if (!undo) return
      ticket = undo.ticket
      const snapshot = undo.cup && pocket.unpack(undo.cup)
      if (snapshot) apply(snapshot)
      else brew.reset()
      undo = null
      save()
    },
  }
}

async function copyCup(b, d, button, status) {
  const code = 'cup ' + pocket.pack(b, d.ticket)
  try {
    await navigator.clipboard.writeText(code)
    button.textContent = 'cup copied'
    status.textContent = 'paste into / on web or ssh. this copy keeps cooling, even in transit.'
  } catch {
    status.textContent = code
    const range = document.createRange()
    range.selectNodeContents(status)
    getSelection().removeAllRanges()
    getSelection().addRange(range)
    button.textContent = 'selected · copy manually'
  }
}

exhibits.under = function papers(root, state) {
  const d = state.papers,
    b = state.brew
  const $ = (s) => root.querySelector(s)
  const title = root.parentElement.querySelector('h2')
  const intro = root.parentElement.querySelector(':scope > p')
  let lifted = false,
    lastCup,
    lastTicket,
    timer
  root.innerHTML = `
    <div class="blotter">
      <button class="papers" aria-label="lift the receipt">
        <span class="ring" aria-hidden="true"></span>
        <span class="slip invitation">
          <b>when2eat</b><strong></strong><span>6 people · 1 bill</span>
          <i aria-hidden="true">● ● ● ● ● ●</i><span>chicago time</span>
        </span>
        <span class="slip thermal">
          <b>one pour-over</b><span class="order"></span><span class="balance"></span>
          <i aria-hidden="true">* * * * * *</i><span class="stamp"></span>
        </span>
      </button>
      <div class="slip-text">
        <div class="discovery" role="status"><h3 aria-level="2"></h3><p></p></div>
        <div class="actions"><button class="lift primary"></button><a href="#when2eat">dinner grid</a><a href="#coffee">make coffee</a></div>
        <button class="carry">carry this cup</button>
        <p class="pocket-code" role="status"></p>
        <div class="footnote"><span class="saved"></span>
          <button class="previous reset">restore previous desk</button>
          <button class="clear reset"></button>
        </div>
      </div>
    </div>`
  const stack = $('.papers'),
    lift = $('.lift'),
    previous = $('.previous'),
    clear = $('.clear'),
    carry = $('.carry')
  const ticket = $('.invitation'),
    receipt = $('.thermal')
  function updateTemperature() {
    if (!b.cup) return
    $('.balance').textContent = b.remaining.toFixed(1) + ' g · ' + Math.round(b.temperature) + '°c'
    $('.stamp').textContent = pocket.sipCount(b.cup.sips.length) + ' / ' + b.warmth
  }
  function paint() {
    if (lastCup !== b.cup || lastTicket !== d.ticket) lifted = false
    lastCup = b.cup
    lastTicket = d.ticket
    const logged = d.ticket >= 0,
      cupped = !!b.cup,
      both = logged && cupped
    const day = logged ? samples.dinner.days[d.ticket % 5] : ''
    const time = logged ? samples.dinner.hours[Math.floor(d.ticket / 5)] + ' pm' : ''
    const date = day + ' · ' + time
    const old = cupped && b.seconds >= 86400
    title.textContent = both && lifted ? 'told you.' : 'under the cup'
    intro.hidden = true
    root.parentElement.querySelector('.more').hidden = true
    stack.classList.toggle('raised', lifted)
    stack.classList.toggle('stacked', both)
    ticket.hidden = !logged
    ticket.setAttribute('aria-hidden', both && !lifted)
    receipt.hidden = !cupped
    receipt.setAttribute('aria-hidden', lifted && both)
    stack.disabled = lift.hidden = !both
    if (logged) ticket.querySelector('strong').textContent = date
    if (cupped) {
      $('.order').textContent = b.recipe.dose + ' g in · ' + b.recipe.water + ' g water'
      updateTemperature()
    }
    let heading, copy
    if (both && lifted) {
      heading = date
      copy = 'all six can make it. including the person paying.'
    } else if (both) {
      heading = 'what time was dinner again?'
      copy = old
        ? 'the coffee’s cold. i know exactly where i put the time.'
        : 'give me a second. i wrote it down.'
    } else if (cupped) {
      heading = old ? 'you left this here.' : b.warmth === 'cold' ? 'room temperature.' : 'still here.'
      copy = old
        ? 'the cup’s cold. the recipe still works.'
        : 'the coffee cools while you’re away. the receipt stays put. there’s room underneath for a dinner slip.'
    } else if (logged) {
      heading = date
      copy = 'six people, one time. i put the slip by the mug. try making coffee.'
    } else {
      heading = d.canUndo ? 'where was everything?' : 'the ring stays.'
      copy = d.canUndo
        ? 'see, this is why i don’t clean my desk.'
        : 'pick a time in when2eat. i’ll put the slip here. then make a cup of coffee.'
    }
    $('.discovery h3').textContent = heading
    $('.discovery p').textContent = copy
    lift.textContent = lifted ? 'put it back' : 'lift the receipt ↵'
    stack.setAttribute('aria-label', both ? lift.textContent : heading)
    $('.actions a[href="#coffee"]').textContent = cupped ? 'pick up cup' : 'make coffee'
    carry.hidden = !cupped
    $('.saved').textContent = d.objects ? (d.local ? 'saved in this browser' : 'this tab only') : ''
    clear.hidden = !d.objects && !d.canUndo
    clear.textContent = d.objects ? 'clear desk' : 'undo'
    previous.hidden = !d.objects || !d.canUndo
    $('.pocket-code').textContent = ''
    carry.textContent = 'carry this cup'
  }
  function flip() {
    if (d.objects !== 3) return
    lifted = !lifted
    paint()
  }
  let dragX = null
  stack.onpointerdown = (e) => {
    if (!e.isPrimary || e.button !== 0) return
    dragX = e.clientX
    stack.setPointerCapture(e.pointerId)
  }
  stack.onpointermove = (e) => {
    if (dragX === null || !stack.hasPointerCapture(e.pointerId)) return
    const dx = Math.max(-stack.offsetWidth / 2, Math.min(stack.offsetWidth / 2, e.clientX - dragX))
    receipt.style.translate = dx + 'px'
  }
  stack.onlostpointercapture = stack.onpointercancel = () => {
    dragX = null
    receipt.style.translate = ''
  }
  stack.onclick = lift.onclick = flip
  function restoreDesk() {
    d.undo()
    lifted = false
    paint()
    const target = b.cup ? '#coffee' : '#when2eat'
    const focus = lift.hidden ? $('.actions a[href="' + target + '"]') : lift
    focus.focus({ preventScroll: true })
  }
  previous.onclick = restoreDesk
  clear.onclick = () => {
    if (!d.objects) return restoreDesk()
    d.clear()
    lifted = false
    paint()
  }
  carry.onclick = () => copyCup(b, d, carry, $('.pocket-code'))
  return {
    resume() {
      clearInterval(timer)
      paint()
      timer = setInterval(updateTemperature, 10000)
    },
    pause() {
      clearInterval(timer)
    },
    key(k) {
      if (k === 'u' && d.canUndo) {
        restoreDesk()
        return true
      }
      if (k === 'Enter' || k === ' ' || k === 'ArrowRight' || k === 'ArrowLeft') {
        flip()
        return true
      }
      return false
    },
  }
}

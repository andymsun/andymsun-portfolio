// A recipe records what happened at the scale. Virtual time only advances
// during a pour, an explicit rest, the bloom or drawdown.
const handBrew = (() => {
  const empty = () => ({
    dose: 18,
    grind: 5,
    temp: 94,
    roast: 2,
    bloom: 0,
    seconds: 0,
    water: 0,
    rate: 6,
    rests: [],
  })
  const roasts = ['light', 'medium', 'dark']
  const between = (n, a, b) => n >= a && n <= b
  function code(r) {
    return ['v1', r.dose, r.grind, r.temp, r.roast, r.bloom, r.seconds, r.water, r.rate, ...r.rests].join(
      '-',
    )
  }
  function parse(text) {
    const raw = text
      .trim()
      .toLowerCase()
      .replace(/^\/?(?:coffee|brew)\s+/, '')
      .replace(/\s+/g, '')
    if (!/^v1(?:-[0-9]{1,3}){8,12}$/.test(raw)) return null
    const [dose, grind, temp, roast, bloom, seconds, water, rate, ...rests] = raw
      .slice(3)
      .split('-')
      .map(Number)
    if (
      !between(dose, 12, 24) ||
      !between(grind, 1, 9) ||
      !between(temp, 85, 99) ||
      !between(roast, 1, 3) ||
      !between(bloom, 2 * dose, 4 * dose) ||
      !between(seconds, Math.ceil(bloom / 6), 90) ||
      !between(water, 12 * dose, 20 * dose) ||
      !between(rate, 3, 9) ||
      rests.some((g, i) => g <= (i ? rests[i - 1] : bloom) || g > water)
    )
      return null
    return { dose, grind, temp, roast, bloom, seconds, water, rate, rests }
  }

  // Retained water stays in the bed. Flow is proportional to the square
  // root of the water above it. Integrate per gram, independent of frame rate.
  function extract(r) {
    const permeability =
      0.21 * Math.exp(0.155 * (r.grind - 5)) * (18 / r.dose) ** 0.4 * (r.temp / 94) ** 0.85
    const capacity = 1.85 * r.dose
    let retained = 0,
      pool = 0,
      elapsed = 0,
      contact = 0
    function flow(dt) {
      const after = Math.max(0, Math.sqrt(pool) - (permeability * dt) / 2) ** 2
      const head = (pool + after) / 2
      const wet = retained / capacity
      contact += dt * wet * (0.22 + (0.78 * head) / (head + 18))
      pool = after
      elapsed += dt
    }
    function pour(g, rate) {
      const absorbed = Math.min(1, capacity - retained)
      retained += absorbed
      pool += 1 - absorbed
      flow(1 / rate)
      if (r.rests.includes(g)) flow(12)
    }
    for (let g = 1; g <= r.bloom; g++) pour(g, 6)
    flow(Math.max(0, r.seconds - elapsed))
    for (let g = r.bloom + 1; g <= r.water; g++) pour(g, r.rate)
    const pending = pool,
      drain = (2 * Math.sqrt(pool)) / permeability
    for (let s = 0; s < Math.floor(drain); s++) flow(1)
    flow(drain - Math.floor(drain))
    const energy = contact * Math.exp(0.055 * (5 - r.grind) + 0.026 * (r.temp - 94) + 0.125 * (r.roast - 2))
    const bloomFactor =
      0.86 + 0.09 * Math.min(1, r.seconds / 30) + 0.05 * Math.min(1, r.bloom / (3 * r.dose))
    const soluble =
      (11.5 * (1 - Math.exp(-energy / 14)) + 15.5 * (1 - Math.exp(-energy / 150))) * bloomFactor
    const solids = (r.dose * soluble) / 100
    const cup = r.water - retained + solids
    const tds = (solids / cup) * 100
    const temperature = 22 + (r.temp - 22) * 0.89 * Math.exp(-elapsed / ((890 * cup) / 250))
    return { pending, drain, elapsed, soluble, cup, tds, temperature }
  }
  function verdict(result) {
    if (result.soluble < 18) return 'sharp'
    if (result.soluble > 22) return 'dry'
    if (result.tds < 1.15) return 'thin'
    if (result.tds > 1.65) return 'heavy'
    return 'sweet'
  }
  function advice(r, result) {
    if (r.seconds < 22 && result.soluble < 20)
      return 'let it bloom for 30 s. see if the sharp edge softens.'
    if (r.bloom < r.dose * 2.5) return 'wet the whole bed. try ' + 3 * r.dose + ' g for the bloom.'
    switch (verdict(result)) {
      case 'sharp':
        return r.grind < 3
          ? 'try hotter water on the next cup.'
          : 'go a click finer. give the water more time.'
      case 'dry':
        return r.grind > 7 ? 'try a cooler kettle.' : 'go a click coarser. let the bed drain faster.'
      case 'thin':
        return 'same grind, less water. i’d try a 1:16.'
      case 'heavy':
        return 'try a little more water with the same dose.'
      default:
        return 'save this one. i would absolutely forget the settings.'
    }
  }

  return { empty, roasts, code, parse, extract, verdict, advice }
})()

class PourOver {
  constructor() {
    this.reset()
  }
  reset() {
    this.cup = null
    this.phase = 'grind'
    this.recipe = handBrew.empty()
    this.dial = 0
    this.ground = this.speed = this.angle = this.age = this.elapsed = this.fraction = 0
    this.auto = false
    this.result = null
  }
  get target() {
    return this.recipe.dose * 16
  }
  get full() {
    return this.ground === this.recipe.dose
  }
  get stop() {
    const r = this.recipe
    switch (this.phase) {
      case 'grind':
        return this.full
      case 'bloom':
        return r.bloom >= 4 * r.dose
      case 'pour':
        return r.water >= 20 * r.dose
      case 'taste':
        return this.remaining === 0
      default:
        return true
    }
  }
  get active() {
    switch (this.phase) {
      case 'grind':
        return this.speed > 0 || this.auto
      case 'bloom':
        return this.recipe.bloom > 0 && this.age < 90
      case 'pour':
        return this.auto
      case 'draw':
        return true
      default:
        return false
    }
  }
  get remaining() {
    return Math.max(0, this.result.cup - 12 * this.cup.sips.length)
  }
  get seconds() {
    return Math.max(0, (Date.now() - this.cup.made) / 1000) + this.cup.wait
  }
  get temperature() {
    return this.cup ? this.at(this.seconds) : 0
  }
  at(seconds) {
    const { temperature, cup } = this.cup.result
    return 22 + (temperature - 22) * Math.exp(-seconds / (610 * (cup / 250) ** 0.65))
  }
  get warmth() {
    return this.warmthAt(this.temperature)
  }
  warmthAt(t) {
    return t >= 65 ? 'hot' : t >= 50 ? 'warm' : t >= 35 ? 'cool' : 'cold'
  }
  get canRest() {
    const r = this.recipe
    return r.rests.length < 4 && r.water > (r.rests.at(-1) || r.bloom)
  }
  adjust(direction) {
    const r = this.recipe
    if (this.phase === 'pour' && r.water === r.bloom && !this.auto) {
      r.rate = Math.max(3, Math.min(9, r.rate + direction))
    } else if (this.phase === 'grind' && !this.ground && !this.speed && !this.auto) {
      const [key, min, max] = PourOver.dials[this.dial]
      r[key] = Math.max(min, Math.min(max, r[key] + direction))
    }
  }
  static dials = [
    ['grind', 1, 9],
    ['dose', 12, 24],
    ['temp', 85, 99],
    ['roast', 1, 3],
  ]
  advance(dt) {
    const r = this.recipe
    switch (this.phase) {
      case 'grind': {
        const drag = 4.2
        if (this.auto) this.speed = Math.max(this.speed, 5.5)
        const elapsed = Math.min(this.speed / drag, dt)
        const turns = elapsed * (this.speed - (drag * elapsed) / 2)
        this.angle += turns * 2.6
        this.ground = Math.min(r.dose, this.ground + turns * (0.8 + 0.04 * r.grind))
        this.speed = this.full ? 0 : Math.max(0, this.speed - drag * dt)
        if (this.full) this.auto = false
        break
      }
      case 'bloom':
        if (r.bloom) this.age = Math.min(90, this.age + dt * 8)
        break
      case 'pour':
        if (this.auto) {
          this.fraction += dt * 8 * r.rate
          const grams = Math.floor(this.fraction)
          this.fraction -= grams
          r.water = Math.min(this.target, r.water + grams)
          if (r.water === this.target) this.auto = false
        }
        break
      case 'draw':
        this.elapsed = Math.min(this.result.drain, this.elapsed + dt * 14)
        if (this.elapsed >= this.result.drain) this.serve()
    }
  }
  pour() {
    const r = this.recipe
    if (this.phase === 'bloom') {
      const stop = r.bloom < 3 * r.dose ? 3 : 4
      r.bloom = Math.min(stop * r.dose, r.bloom + 6)
      this.age = Math.max(this.age, r.bloom / 6)
    } else {
      const stop = r.water < this.target ? 16 : 20
      r.water = Math.min(stop * r.dose, r.water + r.rate)
    }
  }
  act() {
    if (this.stop) return
    if (this.auto) {
      this.auto = false
      return
    }
    if (this.phase === 'grind') this.speed = Math.min(8, this.speed + 3.65)
    else if (this.phase === 'taste') {
      this.cup.sips.push(this.sipAt(Math.floor(this.seconds)))
    } else this.pour()
  }
  rest() {
    const r = this.recipe
    if (this.phase === 'bloom' && r.bloom) this.age = Math.min(90, this.age < 30 ? 30 : this.age + 10)
    if (this.phase === 'pour' && this.canRest) {
      this.auto = false
      r.rests.push(r.water)
    }
    if (this.phase === 'taste') this.cup.wait += 120
  }
  next() {
    const r = this.recipe
    switch (this.phase) {
      case 'grind':
        if (this.full) this.phase = 'bloom'
        else this.auto = !this.auto
        break
      case 'bloom':
        if (r.bloom < 2 * r.dose) {
          r.bloom = 3 * r.dose
          this.age = Math.max(this.age, r.bloom / 6)
        } else {
          r.seconds = Math.max(Math.ceil(r.bloom / 6), Math.round(this.age))
          r.water = r.bloom
          this.phase = 'pour'
        }
        break
      case 'pour':
        if (this.auto || r.water < 12 * r.dose) this.auto = !this.auto
        else {
          this.result = handBrew.extract(r)
          this.phase = 'draw'
        }
        break
      case 'draw':
        this.serve()
        break
      case 'taste':
        this.phase = 'receipt'
        break
      case 'receipt':
        this.repeat()
    }
  }
  fill() {
    if (this.phase === 'pour' && this.recipe.water < this.target) this.auto = true
  }
  serve() {
    this.phase = 'taste'
    this.cup = { made: Date.now(), wait: 0, sips: [], recipe: this.recipe, result: this.result }
  }
  repeat(recipe = this.recipe) {
    this.reset()
    this.recipe = { ...recipe, rests: [...recipe.rests] }
    this.result = handBrew.extract(this.recipe)
    this.serve()
  }
  tweak() {
    const { dose, grind, temp, roast, rate } = this.recipe
    this.reset()
    Object.assign(this.recipe, { dose, grind, temp, roast, rate })
  }
  restore({ recipe, start, times }) {
    this.repeat(recipe)
    this.cup.made = start * 1000
    this.cup.sips = times.map((time) => this.sipAt(time))
  }
  sipAt(time) {
    const t = this.at(time)
    return { time, temp: Math.round(t), note: this.taste(this.warmthAt(t)) }
  }
  taste(warmth) {
    const flavor = handBrew.verdict(this.result)
    if (warmth === 'hot') return 'mostly heat right now. try it two minutes later.'
    const notes = {
      sharp: 'lemon pith. i’d like a little more sweetness.',
      dry: 'strong black tea. that dry finish hangs around.',
      thin: 'a little hollow. i keep looking for the finish.',
      heavy: 'almost syrupy. i’d add a splash of water.',
      sweet: ['peach and honey.', 'orange and brown sugar.', 'cocoa and toasted nuts.'][
        this.recipe.roast - 1
      ],
    }
    if (warmth === 'cold')
      return flavor === 'sweet' ? 'still sweet, even cold. i’ll take that.' : 'cold now. ' + notes[flavor]
    if (warmth === 'cool')
      return flavor === 'sweet'
        ? 'less aroma, more fruit. this is my favorite sip.'
        : 'the edges stand out now. ' + notes[flavor]
    return notes[flavor]
  }
}

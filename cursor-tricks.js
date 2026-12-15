(() => {
  const dots = [...document.querySelectorAll('[data-trick]')];
  const canPlay = matchMedia('(hover: hover) and (pointer: fine) and (prefers-reduced-motion: no-preference)');
  let active;

  function stop() {
    if (!active) return;
    active.dot.removeAttribute('data-playing');
    active.animations.forEach(animation => animation.cancel());
    active.stage.remove();
    active = undefined;
  }

  function sync() {
    stop();
    for (const dot of dots) dot.disabled = !canPlay.matches;
  }

  function play(dot, event) {
    if (!canPlay.matches || event.pointerType === 'touch') return;
    stop();
    const bounds = dot.getBoundingClientRect();
    const x = event.detail ? event.clientX : bounds.left + bounds.width / 2;
    const y = event.detail ? event.clientY : bounds.top + bounds.height / 2;
    const stage = document.createElement('div');
    stage.className = 'cursor-trick';
    stage.dataset.scene = dot.dataset.trick;
    stage.setAttribute('aria-hidden', 'true');
    stage.innerHTML = '<svg viewBox="0 0 20 24"><path d="M1 1L1 19L5.5 14.5L10 22L13 20L8.5 12H16Z" fill="white" stroke="#151413" stroke-width="1.5" stroke-linejoin="round"/></svg>';
    const cursor = stage.firstElementChild;
    cursor.style.left = `${x}px`;
    cursor.style.top = `${y}px`;
    document.body.append(stage);
    const scene = { dot, stage, animations: [] };
    active = scene;
    dot.dataset.playing = '';

    const emoji = (text, dx, dy) => {
      const el = document.createElement('span');
      el.textContent = text;
      el.style.left = `${x + dx}px`;
      el.style.top = `${y + dy}px`;
      stage.append(el);
      return el;
    };
    const animate = (target, frames, duration) => {
      scene.animations.push(target.animate(frames, { duration, fill: 'both', easing: 'ease-in-out' }));
    };
    const drop = innerHeight - y + 60;

    if (dot.dataset.trick === 'fling') {
      const direction = x < innerWidth / 2 ? 1 : -1;
      const distance = Math.min(290, Math.max(75, innerWidth * 0.3)) * direction;
      const rise = Math.min(145, y / 2);
      animate(emoji('✊', -32, -18), [
        { opacity: 0, transform: 'translateY(-65px) rotate(-35deg)' },
        { opacity: 1, transform: 'rotate(-12deg)', offset: 0.24 },
        { opacity: 1, transform: `translate(${-16 * direction}px, 9px)`, offset: 0.39 },
        { opacity: 0, transform: `translate(${15 * direction}px, -6px)`, offset: 0.43 },
        { opacity: 0 }
      ], 1200);
      animate(emoji('🖐️', -32, -18), [
        { opacity: 0, transform: 'rotate(6deg)' },
        { opacity: 0, offset: 0.38 },
        { opacity: 1, transform: `translateX(${36 * direction}px) rotate(${60 * direction}deg)`, offset: 0.49 },
        { opacity: 0, transform: 'translateY(-52px)' }
      ], 1200);
      animate(cursor, [
        { transform: 'none' },
        { transform: `translate(${-16 * direction}px, 9px)`, offset: 0.37 },
        { opacity: 1, transform: `translate(${distance}px, ${-rise}px) rotate(${540 * direction}deg)`, offset: 0.67 },
        { opacity: 0, transform: `translate(${distance}px, ${drop}px) rotate(${715 * direction}deg)` }
      ], 1600);
    } else if (dot.dataset.trick === 'squash') {
      const hammer = emoji('🔨', -10, -50);
      hammer.style.transformOrigin = 'bottom right';
      animate(hammer, [
        { opacity: 0, transform: 'translate(22px, -22px) rotate(25deg)' },
        { opacity: 1, transform: 'translate(22px, -22px) rotate(25deg)', offset: 0.26 },
        { opacity: 1, transform: 'translateY(28px) rotate(-52deg)', offset: 0.40 },
        { opacity: 1, transform: 'translateY(14px) rotate(-30deg)', offset: 0.63 },
        { opacity: 0, transform: 'translate(25px, -50px) rotate(25deg)' }
      ], 1050);
      animate(cursor, [
        { transform: 'none' },
        { transform: 'none', offset: 0.28 },
        { transform: 'translateY(9px) scale(1.5, 0.2)', offset: 0.34 },
        { opacity: 1, transform: 'translateY(9px) scale(1.5, 0.2)', offset: 0.53 },
        { opacity: 0, transform: `translateY(${drop}px) scale(1.5, 0.2)` }
      ], 1450);
    } else {
      const spread = Math.min(155, innerWidth / 4);
      for (const direction of [-1, 1]) {
        const mirror = direction === -1 ? 1 : -1;
        animate(emoji('🤏', direction === -1 ? -46 : 9, 1), [
          { opacity: 0, transform: `translateX(${direction * 50}px) scaleX(${mirror})` },
          { opacity: 1, transform: `scaleX(${mirror})`, offset: 0.18 },
          { opacity: 1, transform: `translateX(${direction * spread}px) scaleX(${mirror})`, offset: 0.78 },
          { opacity: 0, transform: `translate(${direction * (spread + 35)}px, -50px) scaleX(${mirror})` }
        ], 2300);
      }
      animate(cursor, [
        { transform: 'none' },
        { transform: 'none', offset: 0.18 },
        { transform: 'translate(-55px, -52px) scale(7, 3)', offset: 0.54 },
        { opacity: 1, transform: `translate(${-spread}px, -90px) scale(19, 7)`, offset: 0.72 },
        { opacity: 0, transform: `translate(${-spread}px, ${drop}px) scale(19, 7)` }
      ], 2600);
    }

    Promise.allSettled(scene.animations.map(animation => animation.finished)).then(() => {
      if (active === scene) stop();
    });
  }

  for (const dot of dots) dot.addEventListener('click', event => play(dot, event));
  canPlay.addEventListener('change', sync);
  document.documentElement.addEventListener('pointerleave', stop);
  document.addEventListener('visibilitychange', () => {
    if (document.hidden) stop();
  });
  window.addEventListener('blur', stop);
  window.addEventListener('pagehide', stop);
  sync();
})();

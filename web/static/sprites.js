'use strict';

// Все картинки нарисованы кодом (SVG): ни внешних файлов, ни библиотек.
// Это строки с разметкой. На вход попадают только id из справочника,
// пользовательский текст сюда не подставляется.
const Sprites = (() => {
  const INK = '#15151a';
  const shadow = '<ellipse cx="60" cy="112" rx="30" ry="5" fill="#000" opacity=".35"/>';

  // Общая обёртка: тень под ногами и тёмный контур у всех фигур.
  const wrap = (body, extra = '') =>
    `<svg viewBox="0 0 120 120" xmlns="http://www.w3.org/2000/svg" aria-hidden="true">${shadow}` +
    `<g stroke="${INK}" stroke-width="2" stroke-linejoin="round">${body}</g>${extra}</svg>`;

  // Как выглядит экипировка (ключ — id предмета из каталога).
  const WEAPONS = {
    wooden_sword: { blade: '#b98b53', edge: '#8a6338', guard: '#6b4a2b' },
    iron_sword: { blade: '#d5dbe1', edge: '#8e98a3', guard: '#4b5563' },
    dragon_blade: { blade: '#ff6a4d', edge: '#b3261e', guard: '#e6b422', glow: '#ffb347' },
  };
  const ARMORS = {
    leather_armor: { body: '#8b5a2b', trim: '#5a3a1a', kind: 'leather' },
    chain_mail: { body: '#9aa5b1', trim: '#5f6b78', kind: 'chain', helmet: true },
    plate_armor: { body: '#d7dde5', trim: '#7d8896', kind: 'plate', helmet: true },
  };

  // Меч нарисован остриём вверх, рукоять в точке (0,0); transform ставит его в нужное место.
  function sword(id, transform) {
    const w = WEAPONS[id];
    if (!w) return '';
    const glow = w.glow
      ? `<rect x="-6" y="-60" width="12" height="62" rx="6" fill="${w.glow}" opacity=".4" stroke="none"/>`
      : '';
    return `<g transform="${transform}">${glow}` +
      `<polygon points="-3.5,-46 0,-58 3.5,-46" fill="${w.blade}"/>` +
      `<rect x="-3.5" y="-46" width="7" height="44" fill="${w.blade}"/>` +
      `<rect x="-0.8" y="-44" width="1.6" height="40" fill="${w.edge}" stroke="none"/>` +
      `<rect x="-9" y="-4" width="18" height="4" rx="1.5" fill="${w.guard}"/>` +
      `<rect x="-2.5" y="0" width="5" height="9" rx="2" fill="#5a3a22"/></g>`;
  }

  // Герой смотрит вправо. Внешний вид зависит от надетого оружия и брони.
  function hero(p) {
    const a = ARMORS[p.armor];
    const body = a ? a.body : '#3b6ea8';
    const trim = a ? a.trim : '#27496f';
    const skin = '#f1c9a0';
    let s = '';
    // дальняя рука, ноги
    s += `<rect x="33" y="56" width="10" height="29" rx="5" fill="${body}"/><circle cx="38" cy="88" r="5.5" fill="${skin}"/>`;
    s += `<rect x="47" y="84" width="11" height="22" rx="3" fill="#3a3f55"/><rect x="62" y="84" width="11" height="22" rx="3" fill="#3a3f55"/>`;
    s += `<rect x="45" y="102" width="15" height="9" rx="3" fill="#5a3a22"/><rect x="60" y="102" width="17" height="9" rx="3" fill="#5a3a22"/>`;
    // торс и детали брони
    s += `<rect x="41" y="52" width="38" height="36" rx="9" fill="${body}"/>`;
    if (a?.kind === 'leather') {
      s += `<path d="M60 54V78" stroke="${trim}" stroke-width="2" stroke-dasharray="3 3" fill="none"/>`;
    }
    if (a?.kind === 'chain') {
      for (let r = 0; r < 3; r++) {
        for (let c = 0; c < 4; c++) {
          s += `<circle cx="${48 + c * 8 + (r % 2) * 4}" cy="${58 + r * 7}" r="3" fill="none" stroke="${trim}" stroke-width="1.2"/>`;
        }
      }
    }
    if (a?.kind === 'plate') {
      s += `<path d="M48 58Q60 70 72 58" fill="none" stroke="${trim}" stroke-width="2"/>` +
        `<circle cx="43" cy="57" r="7" fill="${body}"/><circle cx="77" cy="57" r="7" fill="${body}"/>`;
    }
    s += `<rect x="41" y="78" width="38" height="6" fill="#2a2118"/><rect x="57" y="77" width="6" height="8" rx="1" fill="#e6b422"/>`;
    // голова
    s += `<circle cx="60" cy="34" r="15" fill="${skin}"/>`;
    if (a?.helmet) {
      s += `<path d="M44 34Q43 14 60 14Q77 14 76 34L76 28Q60 21 44 28Z" fill="${body}"/>` +
        `<rect x="58" y="14" width="4" height="12" fill="${trim}" stroke="none"/>`;
    } else {
      s += `<path d="M45 33Q44 17 60 18Q76 17 75 33Q68 25 60 26Q52 25 45 33Z" fill="#4a2f1a"/>`;
    }
    s += `<circle cx="67" cy="37" r="2.2" fill="${INK}" stroke="none"/>` +
      `<path d="M63 44Q67 46 70 44" fill="none" stroke="${INK}" stroke-width="1.5"/>`;
    // ближняя рука с мечом
    s += `<rect x="75" y="56" width="10" height="31" rx="5" fill="${body}"/>`;
    s += sword(p.weapon, 'translate(80 88) rotate(16)');
    s += `<circle cx="80" cy="89" r="5.5" fill="${skin}"/>`;
    return wrap(s);
  }

  // Монстры смотрят влево (на героя). scale — относительный размер на арене.
  const MONSTERS = {
    rat: {
      scale: 0.8,
      art: () => wrap(
        `<path d="M90 92Q114 96 108 66" fill="none" stroke="#e8a3a3" stroke-width="5" stroke-linecap="round"/>` +
        `<ellipse cx="64" cy="92" rx="32" ry="18" fill="#8a8f99"/>` +
        `<ellipse cx="62" cy="101" rx="22" ry="8" fill="#b8bcc4" stroke="none"/>` +
        `<ellipse cx="46" cy="109" rx="8" ry="4" fill="#e8a3a3"/><ellipse cx="80" cy="109" rx="8" ry="4" fill="#e8a3a3"/>` +
        `<ellipse cx="38" cy="86" rx="18" ry="14" fill="#8a8f99"/>` +
        `<path d="M22 80L8 90L24 98Z" fill="#9aa0aa"/>` +
        `<circle cx="42" cy="70" r="9" fill="#8a8f99"/><circle cx="42" cy="70" r="5" fill="#f2b6c0" stroke="none"/>` +
        `<circle cx="9" cy="90" r="3" fill="#f08aa0"/>` +
        `<circle cx="32" cy="82" r="3" fill="${INK}" stroke="none"/><circle cx="31" cy="81" r="1" fill="#fff" stroke="none"/>` +
        `<rect x="14" y="96" width="4" height="6" fill="#fff"/>` +
        `<path d="M14 90L0 84M14 93L0 98" stroke="#ddd" stroke-width="1" fill="none"/>`),
    },
    goblin: {
      scale: 0.95,
      art: () => wrap(
        `<path d="M42 38L10 30L40 54Z" fill="#7cb85a"/><path d="M78 38L110 30L80 54Z" fill="#7cb85a"/>` +
        `<rect x="46" y="86" width="10" height="20" rx="3" fill="#6aa44a"/><rect x="64" y="86" width="10" height="20" rx="3" fill="#6aa44a"/>` +
        `<rect x="44" y="102" width="14" height="8" rx="3" fill="#4a3220"/><rect x="62" y="102" width="14" height="8" rx="3" fill="#4a3220"/>` +
        `<rect x="76" y="62" width="9" height="26" rx="4.5" fill="#7cb85a"/>` +
        `<rect x="42" y="58" width="36" height="34" rx="10" fill="#7a5230"/>` +
        `<rect x="42" y="80" width="36" height="5" fill="#3a2614" stroke="none"/>` +
        `<rect x="35" y="62" width="9" height="26" rx="4.5" fill="#7cb85a"/>` +
        `<g transform="translate(38 88) rotate(-28)"><polygon points="-2.5,-24 0,-32 2.5,-24" fill="#cbd2d9"/>` +
        `<rect x="-2.5" y="-24" width="5" height="22" fill="#cbd2d9"/><rect x="-6" y="-3" width="12" height="3" fill="#6b4a2b"/>` +
        `<rect x="-2" y="0" width="4" height="7" rx="1.5" fill="#4a3220"/></g>` +
        `<circle cx="38" cy="90" r="5" fill="#7cb85a"/>` +
        `<circle cx="60" cy="40" r="20" fill="#7cb85a"/>` +
        `<circle cx="52" cy="38" r="5" fill="#ffe14d"/><circle cx="68" cy="38" r="5" fill="#ffe14d"/>` +
        `<circle cx="51" cy="38.5" r="2.2" fill="${INK}" stroke="none"/><circle cx="67" cy="38.5" r="2.2" fill="${INK}" stroke="none"/>` +
        `<path d="M45 31L56 35M75 31L64 35" stroke="${INK}" stroke-width="2.5" fill="none"/>` +
        `<path d="M60 40L56 50L63 50Z" fill="#6aa44a"/>` +
        `<path d="M50 54Q60 61 70 54Z" fill="#3b1a1a"/><path d="M53 54L55 59L57 54Z" fill="#fff" stroke="none"/><path d="M63 54L65 59L67 54Z" fill="#fff" stroke="none"/>`),
    },
    wolf: {
      scale: 1.05,
      art: () => wrap(
        `<path d="M96 72Q118 62 110 40" fill="none" stroke="#6b7684" stroke-width="10" stroke-linecap="round"/>` +
        `<rect x="84" y="88" width="10" height="20" rx="4" fill="#5f6a77"/><rect x="70" y="88" width="10" height="20" rx="4" fill="#5f6a77"/>` +
        `<ellipse cx="68" cy="76" rx="34" ry="20" fill="#7b8794"/>` +
        `<ellipse cx="46" cy="86" rx="14" ry="11" fill="#b5bec8" stroke="none"/>` +
        `<rect x="38" y="88" width="10" height="20" rx="4" fill="#6b7684"/><rect x="52" y="88" width="10" height="20" rx="4" fill="#6b7684"/>` +
        `<ellipse cx="42" cy="109" rx="8" ry="3.5" fill="#4d5762"/><ellipse cx="57" cy="109" rx="8" ry="3.5" fill="#4d5762"/>` +
        `<ellipse cx="40" cy="62" rx="17" ry="15" fill="#8794a1"/>` +
        `<path d="M34 50L36 30L48 46Z" fill="#6b7684"/><path d="M46 48L54 30L58 50Z" fill="#6b7684"/>` +
        `<path d="M28 58L4 68L10 76L30 76Z" fill="#a3adb8"/>` +
        `<circle cx="5" cy="68" r="3.5" fill="${INK}"/>` +
        `<path d="M14 76L16 84L19 76Z" fill="#fff"/><path d="M23 76L25 83L28 76Z" fill="#fff"/>` +
        `<ellipse cx="33" cy="58" rx="3.5" ry="2.5" fill="#ffd23f"/><circle cx="32" cy="58" r="1.4" fill="${INK}" stroke="none"/>`),
    },
    orc: {
      scale: 1.15,
      art: () => wrap(
        `<rect x="42" y="88" width="16" height="20" rx="4" fill="#3d6130"/><rect x="62" y="88" width="16" height="20" rx="4" fill="#3d6130"/>` +
        `<rect x="40" y="102" width="20" height="9" rx="3" fill="#2a2118"/><rect x="60" y="102" width="20" height="9" rx="3" fill="#2a2118"/>` +
        `<rect x="88" y="58" width="14" height="30" rx="7" fill="#4f7a3a"/><circle cx="95" cy="90" r="8" fill="#4f7a3a"/>` +
        `<rect x="30" y="50" width="60" height="44" rx="14" fill="#4f7a3a"/>` +
        `<path d="M34 56L60 52L86 56L82 92L38 92Z" fill="#6b4a2b"/>` +
        `<path d="M44 54L76 92" stroke="#3a2a18" stroke-width="4" fill="none"/>` +
        `<circle cx="88" cy="56" r="11" fill="#555c66"/><path d="M84 48L88 38L92 48Z" fill="#8b949e"/>` +
        `<circle cx="60" cy="34" r="17" fill="#5c8d44"/>` +
        `<path d="M46 29L58 34M74 29L62 34" stroke="${INK}" stroke-width="3" fill="none"/>` +
        `<circle cx="53" cy="36" r="3" fill="#ff4d4d" stroke="none"/><circle cx="67" cy="36" r="3" fill="#ff4d4d" stroke="none"/>` +
        `<path d="M49 44Q60 52 71 44Z" fill="#3b1a1a"/>` +
        `<path d="M51 45L48 35L56 44Z" fill="#fff"/><path d="M69 45L72 35L64 44Z" fill="#fff"/>` +
        `<g transform="translate(24 92) rotate(-20)"><rect x="-3" y="-54" width="6" height="66" rx="2" fill="#6b4a2b"/>` +
        `<path d="M-3 -52L-26 -60L-26 -28L-3 -34Z" fill="#aeb6bf"/></g>` +
        `<rect x="17" y="58" width="14" height="30" rx="7" fill="#4f7a3a"/><circle cx="24" cy="92" r="8" fill="#4f7a3a"/>` +
        `<circle cx="32" cy="56" r="11" fill="#555c66"/><path d="M28 48L32 38L36 48Z" fill="#8b949e"/>`),
    },
    troll: {
      scale: 1.25,
      art: () => wrap(
        `<rect x="40" y="86" width="18" height="22" rx="6" fill="#6a7f5a"/><rect x="62" y="86" width="18" height="22" rx="6" fill="#6a7f5a"/>` +
        `<rect x="84" y="52" width="14" height="40" rx="7" fill="#7d9468"/><circle cx="91" cy="94" r="9" fill="#7d9468"/>` +
        `<ellipse cx="60" cy="72" rx="34" ry="30" fill="#7d9468"/>` +
        `<ellipse cx="60" cy="80" rx="22" ry="18" fill="#a3b38d" stroke="none"/>` +
        `<path d="M42 90L78 90L72 104L48 104Z" fill="#7a5230"/>` +
        `<circle cx="60" cy="36" r="17" fill="#7d9468"/>` +
        `<path d="M48 22L52 8L56 20L62 6L66 20L72 10L72 24Z" fill="#4c6b3a"/>` +
        `<circle cx="56" cy="41" r="7" fill="#8fa77a"/>` +
        `<circle cx="52" cy="32" r="3" fill="#ffe14d" stroke="none"/><circle cx="68" cy="32" r="3" fill="#ffe14d" stroke="none"/>` +
        `<circle cx="52" cy="32" r="1.2" fill="${INK}" stroke="none"/><circle cx="68" cy="32" r="1.2" fill="${INK}" stroke="none"/>` +
        `<path d="M48 49Q58 55 71 47" fill="none" stroke-width="2.5"/><path d="M52 50L50 57L56 51Z" fill="#fff"/>` +
        `<circle cx="70" cy="40" r="2" fill="#5b7448" stroke="none"/>` +
        `<rect x="22" y="52" width="14" height="40" rx="7" fill="#7d9468"/>` +
        `<g transform="translate(29 94) rotate(-35)"><rect x="-5" y="-62" width="10" height="66" rx="3" fill="#6b4a2b"/>` +
        `<ellipse cx="0" cy="-60" rx="13" ry="15" fill="#7b5836"/>` +
        `<path d="M-13 -62L-20 -64L-13 -57ZM13 -62L20 -64L13 -57ZM0 -75L-3 -82L3 -82Z" fill="#c9d1d9"/></g>` +
        `<circle cx="29" cy="95" r="9" fill="#7d9468"/>`),
    },
    dragon: {
      scale: 1.35,
      art: () => wrap(
        `<path d="M96 88Q120 92 114 110Q104 104 94 100Z" fill="#a52d25"/>` +
        `<path d="M66 62L88 12L96 38L108 20L110 64Z" fill="#7c1f1a"/>` +
        `<path d="M88 12L84 60M96 38L98 62" stroke="#5a1511" stroke-width="1.5" fill="none"/>` +
        `<rect x="52" y="88" width="12" height="20" rx="4" fill="#a52d25"/><rect x="78" y="88" width="12" height="20" rx="4" fill="#a52d25"/>` +
        `<path d="M50 108L52 112L56 108ZM58 108L60 112L64 108ZM80 108L82 112L86 108Z" fill="#f0e6d2"/>` +
        `<ellipse cx="72" cy="80" rx="34" ry="22" fill="#c43a2f"/>` +
        `<ellipse cx="68" cy="91" rx="24" ry="9" fill="#f0c36a" stroke="none"/>` +
        `<path d="M46 78Q34 60 42 44L58 50Q56 66 62 76Z" fill="#c43a2f"/>` +
        `<ellipse cx="34" cy="44" rx="20" ry="12" fill="#c43a2f"/>` +
        `<path d="M20 40L2 46L6 54L24 54Z" fill="#d2483c"/>` +
        `<path d="M40 34L48 16L51 36Z" fill="#f0e6d2"/><path d="M30 33L30 16L38 33Z" fill="#f0e6d2"/>` +
        `<circle cx="6" cy="45" r="1.5" fill="${INK}" stroke="none"/>` +
        `<ellipse cx="30" cy="41" rx="4" ry="3" fill="#ffd23f"/><rect x="29.3" y="38.5" width="1.6" height="5" fill="${INK}" stroke="none"/>` +
        `<path d="M8 54L10 60L13 54ZM15 54L17 59L20 54Z" fill="#fff"/>`,
        // пламя из пасти рисуется вне контурной группы и мерцает через CSS (.flame)
      ).replace('</svg>',
        `<g class="flame"><path d="M2 50Q-12 46 -18 36Q-4 38 -2 28Q4 40 12 44Z" fill="#ff9a3c"/>` +
        `<path d="M0 48Q-8 45 -12 40Q-3 41 -1 35Q3 43 8 45Z" fill="#ffe27a"/></g></svg>`),
    },
  };

  // Иконки предметов для магазина и инвентаря.
  function item(id) {
    let body = '';
    if (id === 'potion') {
      body = `<path d="M13 3h6v6l5 11a6.5 6.5 0 0 1-6 9h-4a6.5 6.5 0 0 1-6-9l5-11z" fill="#e24b4b" stroke="${INK}" stroke-width="1.6" stroke-linejoin="round"/>` +
        `<rect x="12.5" y="1.5" width="7" height="4" rx="1" fill="#b98b53" stroke="${INK}" stroke-width="1.2"/>` +
        `<circle cx="12" cy="21" r="2" fill="#fff" opacity=".5"/>`;
    } else if (WEAPONS[id]) {
      body = `<g stroke="${INK}" stroke-width="3" stroke-linejoin="round">${sword(id, 'translate(7 28) rotate(40) scale(.45)')}</g>`;
    } else if (ARMORS[id]) {
      body = `<path d="M9 6L13 4Q16 7 19 4L23 6L28 12L23 15V28H9V15L4 12Z" fill="${ARMORS[id].body}" stroke="${INK}" stroke-width="1.6" stroke-linejoin="round"/>` +
        `<path d="M16 8V26" stroke="${ARMORS[id].trim}" stroke-width="1.4" fill="none"/>`;
    }
    return `<svg viewBox="0 0 32 32" xmlns="http://www.w3.org/2000/svg" aria-hidden="true">${body}</svg>`;
  }

  return {
    hero,
    item,
    monster: (id) => (MONSTERS[id] ? MONSTERS[id].art() : ''),
    scale: (id) => MONSTERS[id]?.scale ?? 1,
  };
})();

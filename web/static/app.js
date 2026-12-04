'use strict';

// Клиент ничего не решает сам: он показывает состояние, которое прислал сервер,
// и отправляет действия игрока. Вся игровая логика живёт на сервере.
// Для боя сервер присылает список событий (удар, лечение, побег...),
// а клиент проигрывает их по очереди как анимацию.

const $ = (sel) => document.querySelector(sel);

const reduced = window.matchMedia('(prefers-reduced-motion: reduce)').matches;
const sleep = (ms) => new Promise((r) => setTimeout(r, reduced ? ms * 0.3 : ms));

let catalog = { items: [], monsters: [], rest_cost: 5, xp_per_level: 50 };
let player = null;
let busy = false; // пока играет анимация, новые действия не принимаются

const itemById = (id) => catalog.items.find((i) => i.id === id);
const monsterById = (id) => catalog.monsters.find((m) => m.id === id);

// Мини-помощник для создания элементов. Текст вставляется как текст (не как HTML),
// поэтому имена игроков не могут внедрить разметку.
function h(tag, props = {}, ...kids) {
  const el = document.createElement(tag);
  for (const [k, v] of Object.entries(props)) {
    if (k.startsWith('on')) el[k] = v;
    else el.setAttribute(k, v);
  }
  el.append(...kids);
  return el;
}

// Превращает готовую SVG-строку из sprites.js в элемент.
// Строки приходят только из нашего кода, не от пользователя.
function svgEl(markup) {
  const t = document.createElement('template');
  t.innerHTML = markup.trim();
  return t.content.firstElementChild;
}

function bar(value, max, cls = '') {
  const pct = Math.max(0, Math.min(100, (value / max) * 100));
  const fill = h('div');
  fill.style.width = pct + '%';
  return h('div', { class: 'bar ' + cls }, fill);
}

async function api(path, method = 'GET', body) {
  const res = await fetch('/api/' + path, {
    method,
    headers: { 'Content-Type': 'application/json' },
    body: body ? JSON.stringify(body) : undefined,
  });
  const data = await res.json().catch(() => ({}));
  if (!res.ok) throw new Error(data.error || 'Ошибка ' + res.status);
  return data;
}

function log(msg, cls = '') {
  const box = $('#log');
  box.append(h('div', cls ? { class: cls } : {}, msg));
  box.scrollTop = box.scrollHeight;
}

// ---------- арена и анимации ----------

// Перезапускает CSS-анимацию: снимаем класс, форсируем перерасчёт и ставим снова.
function play(el, cls, ms) {
  if (!el) return;
  el.classList.remove(cls);
  void el.offsetWidth;
  el.classList.add(cls);
  if (ms) setTimeout(() => el.classList.remove(cls), ms);
}

// Табличка над бойцом: имя и полоска здоровья.
function plate(id, name) {
  return h('div', { class: 'plate', id },
    h('div', { class: 'plate-top' }, h('span', {}, name), h('span', { class: 'num' })),
    h('div', { class: 'bar' }, h('div')));
}

function setBar(plateEl, value, max) {
  const v = Math.max(0, value);
  const pct = Math.min(100, (v / max) * 100);
  const fill = plateEl.querySelector('.bar > div');
  fill.style.width = pct + '%';
  fill.style.background = pct < 30 ? '#d9534f' : pct < 60 ? '#f0ad4e' : '#5cb85c';
  plateEl.querySelector('.num').textContent = `${v}/${max}`;
}

// Три вложенных слоя, чтобы анимации не мешали друг другу:
// .fighter — выпад, смерть, бегство; .sprite — тряска при ударе; svg — «дыхание».
function fighter(id, cls, sprite) {
  return h('div', { class: 'fighter ' + cls, id }, h('div', { class: 'sprite' }, sprite));
}

function fillMonster(slot, monsterId, hp, ghost = false) {
  const m = monsterById(monsterId);
  const mp = plate('m-plate', m.name);
  setBar(mp, hp, m.hp);
  const mf = fighter('f-monster', 'monster' + (ghost ? ' ghost' : ''), svgEl(Sprites.monster(monsterId)));
  mf.style.setProperty('--scale', Sprites.scale(monsterId));
  slot.replaceChildren(mp, mf);
}

function buildArena() {
  const pp = plate('p-plate', player.username);
  setBar(pp, player.hp, player.max_hp);
  const pf = fighter('f-player', 'player', svgEl(Sprites.hero(player)));
  const mslot = h('div', { class: 'slot', id: 'm-slot' });
  if (player.battle) fillMonster(mslot, player.battle.monster_id, player.battle.monster_hp);
  return h('div', { class: 'arena', id: 'arena' }, h('div', { class: 'slot' }, pp, pf), mslot);
}

// Всплывающая цифра урона/лечения над бойцом.
function floatText(target, text, cls) {
  const arena = $('#arena');
  if (!arena || !target) return;
  const a = arena.getBoundingClientRect();
  const t = target.getBoundingClientRect();
  const el = h('span', { class: 'float ' + cls }, text);
  el.style.left = t.left - a.left + t.width / 2 + 'px';
  el.style.top = t.top - a.top + t.height * 0.2 + 'px';
  arena.append(el);
  setTimeout(() => el.remove(), 1100);
}

// Белая «царапина» поверх цели в момент удара.
function slash(target) {
  const arena = $('#arena');
  if (!arena || !target) return;
  const a = arena.getBoundingClientRect();
  const t = target.getBoundingClientRect();
  const el = svgEl(
    '<svg class="slash" viewBox="0 0 64 64"><path d="M8 8L56 56M20 6L58 44M6 20L44 58" ' +
    'stroke="#fff" stroke-width="5" stroke-linecap="round" fill="none"/></svg>');
  el.style.left = t.left - a.left + t.width / 2 + 'px';
  el.style.top = t.top - a.top + t.height * 0.5 + 'px';
  arena.append(el);
  setTimeout(() => el.remove(), 400);
}

// Удар по цели: тряска, вспышка, царапина и цифра урона.
function impact(fighterEl, amount, cls) {
  play(fighterEl.querySelector('.sprite'), 'hit', 400);
  slash(fighterEl);
  floatText(fighterEl, '-' + amount, cls);
}

async function playEvents(before, after, events) {
  const pf = $('#f-player');
  const mf = $('#f-monster');
  const pPlate = $('#p-plate');
  const mPlate = $('#m-plate');
  const arena = $('#arena');
  const m = monsterById(before.battle.monster_id);
  let pHp = before.hp;
  let pMax = before.max_hp;
  let mHp = before.battle.monster_hp;

  // Дальность выпада = расстояние между бойцами.
  const reach = mf.getBoundingClientRect().left - pf.getBoundingClientRect().right + 24;
  arena.style.setProperty('--reach', Math.max(40, reach) + 'px');

  for (const ev of events) {
    switch (ev.kind) {
      case 'player_hit':
        play(pf, 'lunge-r', 460);
        await sleep(200);
        impact(mf, ev.amount, 'dmg');
        mHp -= ev.amount;
        setBar(mPlate, mHp, m.hp);
        log(ev.text);
        await sleep(450);
        break;
      case 'monster_hit':
        play(mf, 'lunge-l', 460);
        await sleep(200);
        impact(pf, ev.amount, 'dmg-p');
        pHp -= ev.amount;
        setBar(pPlate, pHp, pMax);
        log(ev.text, 'bad');
        await sleep(450);
        break;
      case 'heal':
        pHp = Math.min(pMax, pHp + ev.amount);
        setBar(pPlate, pHp, pMax);
        floatText(pf, '+' + ev.amount, 'heal');
        play(pf.querySelector('.sprite'), 'glow', 700);
        log(ev.text, 'good');
        await sleep(650);
        break;
      case 'flee_fail':
        floatText(pf, 'Не вышло!', 'info');
        log(ev.text);
        await sleep(600);
        break;
      case 'flee_ok':
        play(pf, 'flee');
        log(ev.text);
        await sleep(750);
        break;
      case 'win':
        play(mf, 'die');
        log(ev.text, 'good');
        await sleep(850);
        break;
      case 'levelup':
        pMax = after.max_hp;
        pHp = after.max_hp;
        setBar(pPlate, pHp, pMax);
        floatText(pf, 'УРОВЕНЬ ' + ev.amount + '!', 'level');
        play(pf, 'jump', 650);
        log(ev.text, 'good');
        await sleep(900);
        break;
      case 'lose':
        play(pf, 'die');
        log(ev.text, 'bad');
        await sleep(950);
        break;
      default:
        log(ev.text);
    }
  }
}

// Отправляет игровое действие, проигрывает анимацию и перерисовывает интерфейс по ответу сервера.
async function act(path, body) {
  if (busy) return;
  busy = true;
  document.body.classList.add('busy');
  try {
    const before = player;
    const d = await api(path, 'POST', body);
    const events = d.result?.events || [];
    if (before.battle && events.length) {
      await playEvents(before, d.player, events);
    } else {
      events.forEach((e) => log(e.text));
    }
    player = d.player;
    render();
    if (path === 'battle/start') {
      log(`Появляется ${monsterById(body.monster_id).name}!`);
      play($('#f-monster'), 'enter', 600);
    }
    if (d.result?.outcome === 'won') loadBoard();
  } catch (e) {
    log(e.message, 'bad');
  } finally {
    busy = false;
    document.body.classList.remove('busy');
  }
}

// ---------- интерфейс ----------

function totalAttack() {
  return player.attack + (itemById(player.weapon)?.power || 0);
}
function totalDefense() {
  return player.defense + (itemById(player.armor)?.power || 0);
}

function renderStats() {
  const need = player.level * catalog.xp_per_level;
  $('#stats').replaceChildren(
    h('div', { class: 'row' },
      h('strong', {}, `${player.username} — уровень ${player.level}`),
      h('span', {}, `Золото: ${player.gold}`),
      h('button', { class: 'secondary', onclick: logout }, 'Выйти')),
    h('div', {}, `Здоровье: ${player.hp} / ${player.max_hp}`),
    bar(player.hp, player.max_hp),
    h('div', {}, `Опыт: ${player.xp} / ${need}`),
    bar(player.xp, need, 'xp'),
    h('div', { class: 'muted' },
      `Атака: ${totalAttack()} · Защита: ${totalDefense()} · ` +
      `Оружие: ${itemById(player.weapon)?.name || '—'} · Броня: ${itemById(player.armor)?.name || '—'} · ` +
      `Победы: ${player.wins} · Поражения: ${player.deaths}`));
}

// При наведении на монстра в списке показываем его «призрак» на арене.
function previewMonster(id) {
  if (busy || player.battle) return;
  fillMonster($('#m-slot'), id, monsterById(id).hp, true);
}
function clearPreview() {
  if (busy || player.battle) return;
  $('#m-slot').replaceChildren();
}

function renderFight() {
  const box = $('#fight');
  const arena = buildArena();
  if (player.battle) {
    box.replaceChildren(
      arena,
      h('div', { class: 'controls' },
        h('button', { onclick: () => act('battle/action', { action: 'attack' }) }, 'Атаковать'),
        h('button', { onclick: () => act('battle/action', { action: 'potion' }) },
          `Зелье (${player.inventory.potion || 0})`),
        h('button', { class: 'danger', onclick: () => act('battle/action', { action: 'flee' }) }, 'Бежать')));
    return;
  }
  box.replaceChildren(
    arena,
    h('h2', {}, 'Выберите противника'),
    ...catalog.monsters.map((m) =>
      h('div', {
        class: 'row', onmouseenter: () => previewMonster(m.id), onmouseleave: clearPreview,
      },
      h('span', { class: 'with-icon' },
        h('span', { class: 'thumb' }, svgEl(Sprites.monster(m.id))),
        h('span', {}, `${m.name} `, h('span', { class: 'muted' }, `HP ${m.hp}, атака ${m.attack}, защита ${m.defense}`))),
      h('button', { onclick: () => act('battle/start', { monster_id: m.id }) }, 'В бой'))),
    h('div', { class: 'row' },
      h('span', { class: 'muted' }, `Отдых восстановит здоровье (${catalog.rest_cost} золота)`),
      h('button', { class: 'secondary', onclick: () => act('rest') }, 'Отдохнуть')));
}

function effectText(it) {
  if (it.kind === 'weapon') return `атака +${it.power}`;
  if (it.kind === 'armor') return `защита +${it.power}`;
  return `лечит ${it.power}`;
}

const icon = (id) => h('span', { class: 'icon' }, svgEl(Sprites.item(id)));

function renderInventory() {
  const ids = Object.keys(player.inventory);
  const box = $('#inventory');
  if (!ids.length) {
    box.replaceChildren(h('div', { class: 'muted' }, 'Пусто'));
    return;
  }
  box.replaceChildren(...ids.map((id) => {
    const it = itemById(id);
    const equipped = player.weapon === id || player.armor === id;
    const buttons = [];
    if (it.kind !== 'consumable') {
      buttons.push(h('button', { onclick: () => act('shop/equip', { item_id: id }) }, 'Надеть'));
    }
    buttons.push(h('button', { class: 'secondary', onclick: () => act('shop/sell', { item_id: id }) },
      `Продать (${Math.floor(it.price / 2)})`));
    return h('div', { class: 'row' },
      h('span', { class: 'with-icon' }, icon(id),
        h('span', {}, `${it.name} ×${player.inventory[id]}${equipped ? ' (надето)' : ''} `,
          h('span', { class: 'muted' }, effectText(it)))),
      h('span', {}, ...buttons));
  }));
}

function renderShop() {
  $('#shop').replaceChildren(...catalog.items.map((it) =>
    h('div', { class: 'row' },
      h('span', { class: 'with-icon' }, icon(it.id),
        h('span', {}, `${it.name} `, h('span', { class: 'muted' }, effectText(it)))),
      h('button', { onclick: () => act('shop/buy', { item_id: it.id }) }, `Купить (${it.price})`))));
}

function render() {
  $('#auth').hidden = !!player;
  $('#game').hidden = !player;
  if (!player) return;
  renderStats();
  renderFight();
  renderInventory();
  renderShop();
}

async function loadBoard() {
  try {
    const d = await api('leaderboard');
    $('#board').replaceChildren(...d.players.map((p, i) =>
      h('div', { class: 'row' },
        h('span', {}, `${i + 1}. ${p.username}`),
        h('span', { class: 'muted' }, `уровень ${p.level} · победы ${p.wins}`))));
  } catch (e) { /* таблица лидеров не критична */ }
}

async function authenticate(kind) {
  $('#autherr').textContent = '';
  try {
    const d = await api(kind, 'POST', { username: $('#u').value.trim(), password: $('#p').value });
    player = d.player;
    $('#p').value = '';
    $('#log').replaceChildren();
    log(kind === 'register' ? 'Добро пожаловать в игру!' : 'С возвращением!');
    render();
    loadBoard();
  } catch (e) {
    $('#autherr').textContent = e.message;
  }
}

async function logout() {
  await api('logout', 'POST').catch(() => {});
  player = null;
  render();
}

async function init() {
  $('#btn-login').onclick = () => authenticate('login');
  $('#btn-register').onclick = () => authenticate('register');
  catalog = await api('catalog');
  try { player = (await api('me')).player; } catch { player = null; }
  render();
  loadBoard();
}

init();

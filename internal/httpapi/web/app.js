'use strict';

const $ = id => document.getElementById(id);
const state = { resources: [], bookings: [], view: 'schedule', loaded: false, loading: false, editResource: null, editBooking: null };
const types = { room: 'Аудитория', equipment: 'Оборудование', workspace: 'Рабочее место' };
const typeIcons = { room: '▤', equipment: '▣', workspace: '▦' };
const viewMeta = {
  schedule: ['Расписание', 'Выберите дату и найдите подходящее время.'],
  resources: ['Ресурсы', 'Управляйте каталогом доступных для бронирования ресурсов.'],
  bookings: ['Бронирования', 'Просматривайте, редактируйте и отменяйте бронирования.']
};
const shortDate = new Intl.DateTimeFormat('ru-RU', { day: 'numeric', month: 'short', year: 'numeric' });
const longDate = new Intl.DateTimeFormat('ru-RU', { weekday: 'long', day: 'numeric', month: 'long', year: 'numeric' });
const timeFormat = new Intl.DateTimeFormat('ru-RU', { hour: '2-digit', minute: '2-digit', hourCycle: 'h23' });

function element(tag, className, text) {
  const el = document.createElement(tag);
  if (className) el.className = className;
  if (text !== undefined) el.textContent = text;
  return el;
}
function button(label, classes, fn) {
  const el = element('button', 'btn ' + classes, label);
  el.type = 'button';
  el.addEventListener('click', fn);
  return el;
}
function pad(n) { return String(n).padStart(2, '0'); }
function dateValue(d) { return d.getFullYear() + '-' + pad(d.getMonth() + 1) + '-' + pad(d.getDate()); }
function localValue(d) { return dateValue(d) + 'T' + pad(d.getHours()) + ':' + pad(d.getMinutes()); }
function dateFromInput(value) {
  if (!value) return new Date(NaN);
  return new Date(value + 'T00:00:00');
}
function dayRange(value) {
  const start = dateFromInput(value);
  const end = new Date(start);
  end.setDate(end.getDate() + 1);
  return [start.getTime(), end.getTime()];
}
function overlaps(b, start, end) { return new Date(b.start_time).getTime() < end && new Date(b.end_time).getTime() > start; }
function dayBookings(date) {
  const [start, end] = dayRange(date);
  return state.bookings.filter(b => overlaps(b, start, end));
}
function resourceName(id) { return state.resources.find(r => r.id === id)?.name || 'Ресурс №' + id; }
function timeLabel(value) { return timeFormat.format(new Date(value)); }
function fullTime(value) { const d = new Date(value); return shortDate.format(d) + ', ' + timeFormat.format(d); }
function notice(message, error = false) {
  const el = $('feedback');
  el.textContent = message;
  el.classList.toggle('error', error);
  el.hidden = !message;
}
function connection(online) {
  const el = $('connection');
  el.classList.toggle('online', online);
  el.classList.toggle('offline', !online);
  el.lastElementChild.textContent = online ? 'API подключён' : 'Ошибка подключения';
}
async function request(path, method = 'GET', body) {
  const options = { method, headers: { Accept: 'application/json' }, cache: 'no-store' };
  if (body !== undefined) {
    options.headers['Content-Type'] = 'application/json';
    options.body = JSON.stringify(body);
  }
  let response;
  try { response = await fetch(path, options); }
  catch (_) { throw new Error('Не удалось подключиться к серверу. Проверьте, запущен ли проект.'); }
  if (!response.ok) {
    const payload = await response.json().catch(() => null);
    const error = new Error(payload?.error?.message || 'Ошибка сервера (HTTP ' + response.status + ').');
    error.status = response.status;
    throw error;
  }
  return response.status === 204 ? null : response.json();
}
function errorMessage(error, context) {
  if (error.status === 409) {
    return context === 'resource' ? 'Нельзя удалить ресурс: у него есть бронирования. Сначала отмените их.' : 'Интервал уже занят. Выберите другое время или ресурс. (409 Conflict)';
  }
  if (error.status === 404) return 'Запись не найдена. Обновите список.';
  if (error.status === 400) {
    if (error.message.includes('end_time')) return 'Время окончания должно быть позже времени начала.';
    return 'Проверьте введённые данные: ' + error.message;
  }
  if (error.status >= 500) return 'Ошибка сервера. Проверьте подключение к PostgreSQL и повторите попытку.';
  return error.message || 'Не удалось выполнить операцию.';
}

function empty(container, heading, description, action) {
  const block = element('div', 'empty');
  block.append(element('strong', '', heading), element('div', '', description));
  if (action) { action.style.marginTop = '12px'; block.append(action); }
  container.replaceChildren(block);
}
function updateSelect(select, placeholder) {
  const old = select.value;
  const options = [];
  if (placeholder !== null) options.push(new Option(placeholder, ''));
  for (const r of state.resources) options.push(new Option(r.name + ' — ' + (types[r.type] || r.type), String(r.id)));
  select.replaceChildren(...options);
  if ([...select.options].some(o => o.value === old)) select.value = old;
}
function renderStats() {
  $('stat-resources').textContent = state.loaded ? state.resources.length : '—';
  $('stat-bookings').textContent = state.loaded ? state.bookings.length : '—';
  $('stat-day').textContent = state.loaded ? dayBookings($('schedule-date').value).length : '—';
  const d = dateFromInput($('schedule-date').value);
  $('stat-date').textContent = Number.isFinite(d.getTime()) ? shortDate.format(d) : 'Расписание';
}
function switchView(view) {
  if (!viewMeta[view]) return;
  state.view = view;
  for (const v of Object.keys(viewMeta)) $(v + '-view').hidden = view !== v;
  for (const nav of document.querySelectorAll('.sidebar .nav')) {
    const selected = nav.dataset.view === view;
    nav.classList.toggle('active', selected);
    if (selected) nav.setAttribute('aria-current', 'page'); else nav.removeAttribute('aria-current');
  }
  $('page-title').textContent = viewMeta[view][0];
  $('page-subtitle').textContent = viewMeta[view][1];
  $('primary-action').textContent = view === 'resources' ? '＋ Добавить ресурс' : '＋ Новое бронирование';
  notice('');
  renderAll();
}
function renderCalendar() {
  const container = $('calendar');
  if (!state.loaded) { empty(container, 'Загрузка расписания', 'Получаем данные с API.'); return; }
  if (!state.resources.length) {
    empty(container, 'Пока нет ресурсов', 'Создайте первый ресурс, чтобы начать бронирование.', button('＋ Добавить ресурс', 'primary', () => openResource()));
    return;
  }
  const filter = $('schedule-resource').value;
  const resources = state.resources.filter(r => !filter || String(r.id) === filter);
  const date = $('schedule-date').value;
  const [start, end] = dayRange(date);
  if (!Number.isFinite(start)) { empty(container, 'Выберите дату', 'Дата необходима для отображения календаря.'); return; }
  const duration = end - start;
  const day = dayBookings(date);
  const header = element('div', 'calendar-header');
  header.append(element('div', 'resource-label', 'Ресурс'));
  const hours = element('div', 'timeline-header');
  for (let i = 0; i < 8; i++) {
    hours.append(element('span', '', timeFormat.format(new Date(start + duration * i / 8))));
  }
  header.append(hours);
  const rows = [header];
  for (const r of resources) {
    const row = element('div', 'calendar-row');
    const label = element('div', 'resource-label');
    const title = element('strong', '', r.name); title.title = r.name;
    label.append(title, element('small', '', types[r.type] || r.type));
    const track = element('div', 'track');
    for (const b of day.filter(b => b.resource_id === r.id)) {
      const s = Math.max(start, new Date(b.start_time).getTime());
      const e = Math.min(end, new Date(b.end_time).getTime());
      const block = element('button', 'booking-block', b.user_name);
      block.type = 'button';
      block.style.left = ((s - start) / duration * 100) + '%';
      block.style.width = ((e - s) / duration * 100) + '%';
      block.title = b.user_name + ' · ' + fullTime(b.start_time) + ' — ' + fullTime(b.end_time);
      block.setAttribute('aria-label', 'Изменить бронирование: ' + block.title);
      block.append(element('small', '', timeLabel(b.start_time) + '–' + timeLabel(b.end_time)));
      block.addEventListener('click', () => openBooking(b));
      track.append(block);
    }
    row.append(label, track);
    rows.push(row);
  }
  container.replaceChildren(...rows);
}
function renderResources() {
  const container = $('resource-grid');
  if (!state.loaded) { empty(container, 'Загрузка ресурсов', 'Получаем данные с API.'); return; }
  const q = $('resource-search').value.trim().toLocaleLowerCase();
  const type = $('resource-type').value;
  const resources = state.resources.filter(r => (!type || r.type === type) && (!q || (r.name + ' ' + r.description + ' ' + (types[r.type] || r.type)).toLocaleLowerCase().includes(q)));
  if (!resources.length) {
    empty(container, 'Нет ресурсов', state.resources.length ? 'Измените критерии поиска.' : 'Добавьте первый ресурс.', state.resources.length ? null : button('＋ Добавить ресурс', 'primary', () => openResource()));
    return;
  }
  container.replaceChildren(...resources.map(r => {
    const card = element('article', 'resource-card');
    const heading = element('div', 'resource-card-header');
    heading.append(element('span', 'type-icon', typeIcons[r.type] || '▦'));
    const text = element('div');
    text.append(element('h3', '', r.name), element('span', 'type-tag', types[r.type] || r.type));
    heading.append(text);
    const count = state.bookings.filter(b => b.resource_id === r.id).length;
    const actions = element('div', 'card-actions');
    actions.append(button('Забронировать', 'primary', () => openBooking(null, r.id)), button('Изменить', 'secondary', () => openResource(r)), button('Удалить', 'danger', () => removeResource(r)));
    card.append(heading, element('p', 'resource-description', r.description || 'Описание не указано'), element('span', 'resource-meta', 'Бронирований: ' + count), actions);
    return card;
  }));
}
function bookingsTable(container, list, emptyText) {
  if (!state.loaded) { empty(container, 'Загрузка бронирований', 'Получаем данные с API.'); return; }
  if (!list.length) { empty(container, 'Бронирований нет', emptyText); return; }
  const wrapper = element('div', 'table-scroll');
  const table = element('table', 'data-table');
  const thead = element('thead'), header = element('tr');
  for (const label of ['Ресурс', 'Пользователь', 'Начало', 'Окончание', 'Действия']) {
    const th = element('th', '', label); th.scope = 'col'; header.append(th);
  }
  thead.append(header);
  const tbody = element('tbody');
  const sorted = [...list].sort((a,b) => new Date(a.start_time) - new Date(b.start_time) || a.id - b.id);
  for (const b of sorted) {
    const row = element('tr');
    const resource = element('td'); resource.append(element('span', 'row-name', resourceName(b.resource_id)), element('small', '', '№ ' + b.id));
    const user = element('td', '', b.user_name);
    const start = element('td', '', timeLabel(b.start_time)); start.append(element('small', '', shortDate.format(new Date(b.start_time))));
    const end = element('td', '', timeLabel(b.end_time)); end.append(element('small', '', shortDate.format(new Date(b.end_time))));
    const actions = element('td');
    const group = element('div', 'row-actions');
    group.append(button('Изменить', 'secondary', () => openBooking(b)), button('Отменить', 'danger', () => removeBooking(b)));
    actions.append(group); row.append(resource, user, start, end, actions); tbody.append(row);
  }
  table.append(thead, tbody); wrapper.append(table); container.replaceChildren(wrapper);
}
function renderBookings() {
  const selected = $('schedule-date').value, d = dateFromInput(selected);
  $('schedule-bookings-caption').textContent = Number.isFinite(d.getTime()) ? longDate.format(d) : 'Выберите дату';
  const filter = $('schedule-resource').value;
  bookingsTable($('day-bookings'), dayBookings(selected).filter(b => !filter || String(b.resource_id) === filter), 'На выбранную дату нет записей.');
  const q = $('booking-search').value.trim().toLocaleLowerCase();
  const res = $('booking-resource').value;
  const date = $('booking-date').value;
  const filtered = (date ? dayBookings(date) : state.bookings).filter(b => (!res || String(b.resource_id) === res) && (!q || (b.user_name + ' ' + resourceName(b.resource_id)).toLocaleLowerCase().includes(q)));
  bookingsTable($('booking-table'), filtered, 'Создайте бронирование или измените фильтры.');
}
function renderAll() {
  renderStats(); renderCalendar(); renderResources(); renderBookings();
}
async function load() {
  if (state.loading) return false;
  state.loading = true; $('refresh').disabled = true; $('primary-action').disabled = true;
  try {
    const [resources, bookings] = await Promise.all([request('/api/resources'), request('/api/bookings')]);
    if (!Array.isArray(resources) || !Array.isArray(bookings)) throw new Error('API вернул неожиданный формат данных.');
    state.resources = resources; state.bookings = bookings; state.loaded = true;
    updateSelect($('schedule-resource'), 'Все ресурсы'); updateSelect($('booking-resource'), 'Все ресурсы');
    connection(true); renderAll();
    return true;
  } catch (error) {
    connection(false);
    notice(errorMessage(error), true);
    if (!state.loaded) for (const id of ['calendar','day-bookings','resource-grid','booking-table']) empty($(id), 'Не удалось загрузить данные', 'Запустите сервер и нажмите «Обновить».');
    return false;
  } finally {
    state.loading = false; $('refresh').disabled = false; $('primary-action').disabled = !state.loaded;
  }
}
function dialogError(form, message = '') {
  const el = form.querySelector('.dialog-error');
  el.textContent = message; el.hidden = !message;
}
function openResource(resource = null) {
  const form = $('resource-form');
  form.reset(); dialogError(form);
  state.editResource = resource?.id ?? null;
  $('resource-dialog-title').textContent = resource ? 'Изменить ресурс' : 'Новый ресурс';
  if (resource) {
    form.elements.name.value = resource.name;
    form.elements.type.value = resource.type;
    form.elements.description.value = resource.description;
  }
  $('resource-dialog').showModal();
}
function openBooking(booking = null, resourceID = null) {
  if (!state.resources.length) {
    switchView('resources'); notice('Сначала добавьте ресурс, чтобы создать бронирование.', true); openResource(); return;
  }
  const form = $('booking-form');
  form.reset(); dialogError(form);
  state.editBooking = booking?.id ?? null;
  $('booking-dialog-title').textContent = booking ? 'Изменить бронирование' : 'Новое бронирование';
  updateSelect(form.elements.resource_id, null);
  if (booking) {
    form.elements.resource_id.value = String(booking.resource_id);
    form.elements.user_name.value = booking.user_name;
    form.elements.start_time.value = localValue(new Date(booking.start_time));
    form.elements.end_time.value = localValue(new Date(booking.end_time));
  } else {
    const id = resourceID || Number($('schedule-resource').value) || state.resources[0].id;
    form.elements.resource_id.value = String(id);
    const day = dateFromInput(state.view === 'bookings' && $('booking-date').value ? $('booking-date').value : $('schedule-date').value);
    const start = Number.isFinite(day.getTime()) ? day : new Date();
    start.setHours(9, 0, 0, 0);
    const end = new Date(start.getTime() + 60 * 60 * 1000);
    form.elements.start_time.value = localValue(start); form.elements.end_time.value = localValue(end);
  }
  updateBookingHint(); $('booking-dialog').showModal();
}
function updateBookingHint() {
  const form = $('booking-form');
  const s = new Date(form.elements.start_time.value).getTime(), e = new Date(form.elements.end_time.value).getTime();
  const id = Number(form.elements.resource_id.value);
  const overlapping = state.bookings.some(b => b.id !== state.editBooking && b.resource_id === id && overlaps(b, s, e));
  $('booking-hint').textContent = overlapping && s < e ? 'По текущим данным интервал занят. Сервер проверит окончательную доступность.' : 'Выберите свободный интервал. Сервер проверит пересечения.';
}
async function submitForm(form, kind, path, method, body, success, dialogId) {
  const submit = form.querySelector('button[type=submit]');
  if (submit.disabled) return;
  submit.disabled = true; dialogError(form);
  try {
    await request(path, method, body);
    $(dialogId).close();
    if (await load()) notice(success);
  } catch (error) {
    dialogError(form, errorMessage(error, kind));
  } finally { submit.disabled = false; }
}
$('resource-form').addEventListener('submit', event => {
  event.preventDefault();
  const form = event.currentTarget, id = state.editResource;
  const body = {name: form.elements.name.value.trim(), type: form.elements.type.value, description: form.elements.description.value.trim()};
  if (!body.name) { dialogError(form, 'Введите название ресурса.'); return; }
  submitForm(form, 'resource', '/api/resources' + (id === null ? '' : '/' + id), id === null ? 'POST' : 'PUT', body, id === null ? 'Ресурс создан.' : 'Ресурс обновлён.', 'resource-dialog');
});
$('booking-form').addEventListener('submit', event => {
  event.preventDefault();
  const form = event.currentTarget, id = state.editBooking;
  const start = new Date(form.elements.start_time.value), end = new Date(form.elements.end_time.value);
  if (!Number.isFinite(start.getTime()) || !Number.isFinite(end.getTime()) || end <= start) {
    dialogError(form, 'Время окончания должно быть позже времени начала.'); return;
  }
  const body = {resource_id: Number(form.elements.resource_id.value), user_name: form.elements.user_name.value.trim(), start_time: start.toISOString(), end_time: end.toISOString()};
  if (!body.user_name || !body.resource_id) { dialogError(form, 'Введите имя и выберите ресурс.'); return; }
  submitForm(form, 'booking', '/api/bookings' + (id === null ? '' : '/' + id), id === null ? 'POST' : 'PUT', body, id === null ? 'Бронирование создано.' : 'Бронирование обновлено.', 'booking-dialog');
});
async function removeResource(r) {
  if (!window.confirm('Удалить ресурс «' + r.name + '»?')) return;
  try {
    await request('/api/resources/' + r.id, 'DELETE');
    if (await load()) notice('Ресурс удалён.');
  } catch (error) { notice(errorMessage(error, 'resource'), true); }
}
async function removeBooking(b) {
  if (!window.confirm('Отменить бронирование ' + resourceName(b.resource_id) + ' для ' + b.user_name + '?')) return;
  try {
    await request('/api/bookings/' + b.id, 'DELETE');
    if (await load()) notice('Бронирование отменено.');
  } catch (error) { notice(errorMessage(error, 'booking'), true); }
}
function moveDay(delta) {
  let date = dateFromInput($('schedule-date').value);
  if (!Number.isFinite(date.getTime())) date = new Date();
  date.setDate(date.getDate() + delta);
  $('schedule-date').value = dateValue(date); renderAll();
}
$('schedule-date').value = dateValue(new Date());
document.querySelectorAll('[data-view]').forEach(el => el.addEventListener('click', () => switchView(el.dataset.view)));
document.querySelectorAll('[data-close]').forEach(el => el.addEventListener('click', () => $(el.dataset.close).close()));
$('primary-action').addEventListener('click', () => state.view === 'resources' ? openResource() : openBooking());
$('refresh').addEventListener('click', () => { notice(''); load(); });
$('day-prev').addEventListener('click', () => moveDay(-1));
$('day-next').addEventListener('click', () => moveDay(1));
$('day-today').addEventListener('click', () => { $('schedule-date').value = dateValue(new Date()); renderAll(); });
['schedule-date','schedule-resource','resource-type','booking-resource','booking-date'].forEach(id => $(id).addEventListener('change', renderAll));
['resource-search','booking-search'].forEach(id => $(id).addEventListener('input', renderAll));
$('clear-filters').addEventListener('click', () => { $('booking-search').value = ''; $('booking-resource').value = ''; $('booking-date').value = ''; renderAll(); });
$('booking-form').addEventListener('input', updateBookingHint);
renderAll();
load();

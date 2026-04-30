const API = '';
let editingId = null;

function filterQuery(extra) {
    const params = new URLSearchParams();
    const from = document.getElementById('qFrom').value;
    const to = document.getElementById('qTo').value;
    const type = document.getElementById('qType').value;
    const category = document.getElementById('qCategory').value.trim();

    if (from) params.set('from', from + 'T00:00:00Z');
    if (to) params.set('to', nextDayISO(to));
    if (type) params.set('type', type);
    if (category) params.set('category', category);

    if (extra) {
        for (const [key, value] of Object.entries(extra)) {
            if (value) params.set(key, value);
        }
    }
    return params.toString();
}

async function refresh() {
    await Promise.all([loadItems(), loadAnalytics()]);
}

async function loadItems() {
    const query = filterQuery({
        sort: document.getElementById('qSort').value,
        order: document.getElementById('qOrder').value,
    });
    try {
        const res = await fetch(`${API}/items?${query}`);
        const data = await res.json();
        renderItems(Array.isArray(data) ? data : []);
        document.getElementById('refreshInfo').textContent = 'Обновлено ' + new Date().toLocaleTimeString('ru-RU');
    } catch (e) {
        document.getElementById('itemsWrap').innerHTML = `<div class="empty">Ошибка: ${e.message}</div>`;
    }
}

function renderItems(items) {
    if (!items.length) {
        document.getElementById('itemsWrap').innerHTML = '<div class="empty">Записей нет</div>';
        return;
    }
    document.getElementById('itemsWrap').innerHTML = `<table>
        <thead><tr><th>Тип</th><th>Сумма</th><th>Категория</th><th>Дата</th><th>Заметка</th><th></th></tr></thead>
        <tbody>${items.map(item => `<tr>
            <td><span class="badge badge-${item.type}">${item.type === 'income' ? 'доход' : 'расход'}</span></td>
            <td class="num">${money(item.amount)}</td>
            <td>${esc(item.category)}</td>
            <td class="time-cell">${fmtDate(item.occurred_at)}</td>
            <td>${esc(item.note)}</td>
            <td class="row-actions">
              <button class="btn btn-sm" onclick='startEdit(${JSON.stringify(item)})'>Изм.</button>
              <button class="btn btn-danger" onclick="deleteItem('${item.id}')">Удал.</button>
            </td>
          </tr>`).join('')}</tbody></table>`;
}

async function submitItem() {
    const msg = document.getElementById('formMsg');
    msg.textContent = '';

    const amount = parseFloat(document.getElementById('fAmount').value);
    const date = document.getElementById('fDate').value;
    const body = {
        type: document.getElementById('fType').value,
        amount: amount,
        category: document.getElementById('fCategory').value.trim(),
        occurred_at: date ? date + 'T00:00:00Z' : '',
        note: document.getElementById('fNote').value.trim(),
    };

    if (!(amount > 0)) { msg.className = 'msg err'; msg.textContent = 'Сумма должна быть больше 0'; return; }
    if (!body.category) { msg.className = 'msg err'; msg.textContent = 'Укажите категорию'; return; }
    if (!date) { msg.className = 'msg err'; msg.textContent = 'Укажите дату'; return; }

    const url = editingId ? `${API}/items/${editingId}` : `${API}/items`;
    const method = editingId ? 'PUT' : 'POST';

    try {
        const res = await fetch(url, {
            method,
            headers: { 'Content-Type': 'application/json' },
            body: JSON.stringify(body),
        });
        const data = await res.json();
        if (!res.ok) { msg.className = 'msg err'; msg.textContent = data.error || 'Ошибка'; return; }

        resetForm();
        await refresh();
    } catch (e) {
        msg.className = 'msg err';
        msg.textContent = e.message;
    }
}

function startEdit(item) {
    editingId = item.id;
    document.getElementById('fType').value = item.type;
    document.getElementById('fAmount').value = item.amount;
    document.getElementById('fCategory').value = item.category;
    document.getElementById('fDate').value = item.occurred_at.slice(0, 10);
    document.getElementById('fNote').value = item.note;
    document.getElementById('formTitle').textContent = 'Редактирование записи';
    document.getElementById('cancelEdit').style.display = '';
    window.scrollTo({ top: 0, behavior: 'smooth' });
}

function resetForm() {
    editingId = null;
    document.getElementById('fAmount').value = '';
    document.getElementById('fCategory').value = '';
    document.getElementById('fNote').value = '';
    document.getElementById('formTitle').textContent = 'Новая запись';
    document.getElementById('cancelEdit').style.display = 'none';
    document.getElementById('formMsg').textContent = '';
}

async function deleteItem(id) {
    if (!confirm('Удалить запись?')) return;
    const res = await fetch(`${API}/items/${id}`, { method: 'DELETE' });
    if (!res.ok && res.status !== 204) { const d = await res.json().catch(() => ({})); alert(d.error || 'Ошибка'); return; }
    await refresh();
}

async function loadAnalytics() {
    try {
        const res = await fetch(`${API}/analytics?${filterQuery()}`);
        const a = await res.json();
        if (!res.ok) { document.getElementById('stats').innerHTML = `<div class="empty">${a.error || 'Ошибка'}</div>`; return; }
        document.getElementById('stats').innerHTML = `
            ${stat('Сумма', money(a.sum))}
            ${stat('Среднее', money(a.avg))}
            ${stat('Количество', a.count)}
            ${stat('Медиана', money(a.median))}
            ${stat('90-й перцентиль', money(a.p90))}`;
    } catch (e) {
        document.getElementById('stats').innerHTML = `<div class="empty">Ошибка: ${e.message}</div>`;
    }
}

async function loadGrouped() {
    const groupBy = document.getElementById('qGroupBy').value;
    const wrap = document.getElementById('groupedWrap');
    if (!groupBy) { wrap.innerHTML = ''; return; }

    try {
        const res = await fetch(`${API}/analytics/grouped?${filterQuery({ group_by: groupBy })}`);
        const rows = await res.json();
        if (!res.ok) { wrap.innerHTML = `<div class="empty">${rows.error || 'Ошибка'}</div>`; return; }
        if (!rows.length) { wrap.innerHTML = '<div class="empty">Нет данных</div>'; return; }
        wrap.innerHTML = `<table>
            <thead><tr><th>Группа</th><th>Сумма</th><th>Среднее</th><th>Кол-во</th><th>Медиана</th><th>p90</th></tr></thead>
            <tbody>${rows.map(b => `<tr>
                <td>${esc(b.label)}</td>
                <td class="num">${money(b.sum)}</td>
                <td class="num">${money(b.avg)}</td>
                <td class="num">${b.count}</td>
                <td class="num">${money(b.median)}</td>
                <td class="num">${money(b.p90)}</td>
            </tr>`).join('')}</tbody></table>`;
    } catch (e) {
        wrap.innerHTML = `<div class="empty">Ошибка: ${e.message}</div>`;
    }
}

function downloadCSV() {
    const query = filterQuery({
        sort: document.getElementById('qSort').value,
        order: document.getElementById('qOrder').value,
    });
    window.location = `${API}/export?${query}`;
}

function stat(label, value) {
    return `<div class="stat"><span class="stat-label">${label}</span><span class="stat-value">${value}</span></div>`;
}

function money(value) {
    return Number(value).toLocaleString('ru-RU', { minimumFractionDigits: 2, maximumFractionDigits: 2 });
}

function nextDayISO(date) {
    const d = new Date(date + 'T00:00:00Z');
    d.setUTCDate(d.getUTCDate() + 1);
    return d.toISOString().slice(0, 19) + 'Z';
}

function fmtDate(iso) {
    return new Date(iso).toLocaleDateString('ru-RU');
}

function esc(s) {
    return String(s).replace(/&/g, '&amp;').replace(/</g, '&lt;').replace(/>/g, '&gt;').replace(/"/g, '&quot;').replace(/'/g, '&#39;');
}

(function init() {
    document.getElementById('fDate').value = new Date().toISOString().slice(0, 10);
    refresh();
})();

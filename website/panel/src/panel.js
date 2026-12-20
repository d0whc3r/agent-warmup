const $ = selector => document.querySelector(selector)
const dialog = $('dialog')
const form = $('form')
const access = new URLSearchParams(location.hash.slice(1)).get('access')
if (access) {
  sessionStorage.setItem('access', access)
  history.replaceState(null, '', '/')
}
const token = sessionStorage.getItem('access')

let snapshot, editing, before
let busy = false
let sequence = 0

async function request(path, body) {
  const response = await fetch('/api/' + path, {
    method: path === 'status' ? 'GET' : 'POST',
    headers: { Authorization: 'Bearer ' + token, 'Content-Type': 'application/json' },
    body: JSON.stringify(body),
  })
  if (!response.ok) throw new Error(await response.text())
  return path === 'status' ? response.json() : response.text()
}

function showLogs() {
  const filter = $('input[type=search]').value.toLowerCase()
  const lines = (snapshot?.Lines || []).filter(line => line.toLowerCase().includes(filter))
  $('pre').textContent = lines.reverse().join('\n') || (filter ? 'No matching lines.' : 'No activity yet.')
}
$('input[type=search]').oninput = showLogs

function renderRow(id, settings, usage, hour) {
  let row = document.getElementById('agent-' + id)
  if (!row) {
    row = $('#row').content.firstElementChild.cloneNode(true)
    row.id = 'agent-' + id
    const edit = row.querySelector('button')
    edit.setAttribute('aria-label', 'Edit ' + id)
    edit.onclick = () => openSettings(id)
    $('#rows').append(row)
  }
  const { Model, Enabled, WorkStart, WorkEnd } = settings
  const label = n => String(n).padStart(2, '0') + ':00'
  row.querySelector('strong').textContent = id
  row.querySelector('.model').textContent = Model
  row.querySelector('.range').textContent = (Enabled ? '' : 'Off / ') + label(WorkStart) + '–' + label(WorkEnd)
  row.querySelectorAll('rect').forEach((rect, i) => {
    rect.classList.toggle('on', Enabled && i >= WorkStart && i < WorkEnd)
  })
  const marker = row.querySelector('line')
  marker.setAttribute('x1', hour * 12)
  marker.setAttribute('x2', hour * 12)
  const percent = block => block?.pct == null ? '—' : block.pct + '%'
  row.querySelector('.quota span').textContent = usage?.inferred ? 'Estimated' :
    percent(usage?.session) + ' / ' + percent(usage?.week)
  const detail = usage?.capturedAt ? new Date(usage.capturedAt).toLocaleString() : 'No reading'
  row.querySelector('.quota small').textContent = Enabled ? detail : 'Disabled'
}

async function refresh() {
  const current = ++sequence
  try {
    const data = await request('status')
    if (current !== sequence) return
    snapshot = data
    const active = data.Scheduler.Active
    const providers = data.Config.Providers
    const enabled = data.IDs.filter(id => providers[id].Enabled)
    $('#connection').textContent = ''
    const time = data.Now.slice(11, 16)
    $('#clock').textContent = time + ' local'
    $('#state').textContent = (active ? 'Active' : 'Stopped') + ' on ' + data.Scheduler.Backend +
      (data.Next ? ' / Next check ' + data.Next : ' / No checks scheduled')
    $('#toggle').dataset.action = active ? 'stop' : 'start'
    $('#toggle').textContent = active ? 'Stop scheduler' : 'Start scheduler'
    $('[data-action=restart]').hidden = !active
    $('#count').textContent = enabled.length + ' of ' + data.IDs.length + ' enabled'
    const [hours, minutes] = time.split(':').map(Number)
    for (const id of data.IDs) renderRow(id, providers[id], data.Cache.providers?.[id], hours + minutes / 60)
    showLogs()
    document.querySelectorAll('main button').forEach(button => {
      button.disabled = busy || (!enabled.length && ['usage','run','start'].includes(button.dataset.action))
    })
  } catch (error) {
    if (current !== sequence) return
    $('#connection').textContent = 'Cannot refresh. Check the CLI and its private link. ' + error.message
    document.querySelectorAll('main button').forEach(button => button.disabled = true)
  }
}

function openSettings(id) {
  editing = id
  before = snapshot.Config.Providers[id]
  $('#title').textContent = 'Configure ' + id
  $('#problem').textContent = ''
  for (const [key, value] of Object.entries(before)) {
    const input = form.elements[key]
    if (input.type === 'checkbox') input.checked = value
    else input.value = value
  }
  dialog.showModal()
}

async function perform(action, body) {
  if (busy) return
  const target = dialog.open ? $('#problem') : $('#result')
  busy = true
  document.querySelectorAll('button').forEach(button => button.disabled = true)
  target.textContent = 'Working…'
  try {
    const result = await request(action, body)
    target.textContent = ''
    if (action.startsWith('detect?')) {
      form.elements.Binary.value = result
      return
    }
    dialog.close()
    $('#result').textContent = result || 'Done.'
  } catch (error) {
    target.textContent = 'Action failed. ' + error.message
  } finally {
    busy = false
    form.querySelectorAll('button').forEach(button => button.disabled = false)
    await refresh()
  }
}

$('main').addEventListener('click', event => {
  const action = event.target.dataset.action
  if (!action) return
  const ids = snapshot.IDs.filter(id => snapshot.Config.Providers[id].Enabled)
  if (action === 'run' && !confirm('Run ' + ids.join(', ') + ' now? This spends real quota.')) return
  perform(action, action === 'run' ? snapshot.Config : undefined)
})
$('#cancel').onclick = () => dialog.close()
dialog.oncancel = event => { if (busy) event.preventDefault() }
$('#detect').onclick = () => perform('detect?id=' + editing)
form.onsubmit = event => {
  event.preventDefault()
  const after = {}
  for (const key of Object.keys(before)) {
    const input = form.elements[key]
    after[key] = input.type === 'checkbox' ? input.checked :
      input.type === 'number' ? input.valueAsNumber : input.value.trim()
  }
  perform('save?id=' + editing, { Before: before, After: after })
}

refresh()
setInterval(() => { if (!document.hidden) refresh() }, 5000)

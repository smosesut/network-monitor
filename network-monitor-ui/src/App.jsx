import { useEffect, useMemo, useState } from 'react'
import { getDevices } from './services/devices.js'
import './App.css'

function Status({ status }) {
  return <span className={`status ${status}`}><i aria-hidden="true" />{status === 'online' ? 'Online' : 'Offline'}</span>
}

function App() {
  const [devices, setDevices] = useState([])
  const [selectedId, setSelectedId] = useState(null)
  const [page, setPage] = useState('overview')
  const [query, setQuery] = useState('')
  const [loading, setLoading] = useState(true)
  const [error, setError] = useState('')
  const [updatedAt, setUpdatedAt] = useState(null)

  async function refresh() {
    setLoading(true)
    setError('')
    try {
      const next = await getDevices()
      setDevices(next)
      setSelectedId(current => next.some(device => device.id === current) ? current : next[0]?.id ?? null)
      setUpdatedAt(new Date())
    } catch (problem) {
      setError(problem.message || 'Could not load devices.')
    } finally {
      setLoading(false)
    }
  }

  useEffect(() => {
    let cancelled = false
    getDevices().then(next => {
      if (cancelled) return
      setDevices(next)
      setSelectedId(next[0]?.id ?? null)
      setUpdatedAt(new Date())
    }).catch(problem => {
      if (!cancelled) setError(problem.message || 'Could not load devices.')
    }).finally(() => {
      if (!cancelled) setLoading(false)
    })
    return () => { cancelled = true }
  }, [])
  const filtered = useMemo(() => devices.filter(device =>
    `${device.name} ${device.ip} ${device.type}`.toLowerCase().includes(query.toLowerCase().trim())
  ), [devices, query])
  const selected = devices.find(device => device.id === selectedId)
  const onlineCount = devices.filter(device => device.status === 'online').length

  return <div className="shell">
    <aside className="sidebar">
      <div className="brand"><span className="brand-mark">◈</span><span>NET<span className="accent">SCOPE</span><small>NETWORK MONITOR</small></span></div>
      <p className="nav-label">WORKSPACE</p>
      <nav aria-label="Main navigation">
        <button className={page === 'overview' ? 'active' : ''} onClick={() => setPage('overview')}><span>▦</span> Overview</button>
        <button className={page === 'devices' ? 'active' : ''} onClick={() => setPage('devices')}><span>▣</span> Devices <em>{devices.length}</em></button>
      </nav>
      <div className="sidebar-note"><i /> UI proof of concept <small>Sample data · API ready</small></div>
    </aside>
    <main>
      <header className="topbar"><span>Network Monitor <b>/ {page === 'overview' ? 'Overview' : 'Devices'}</b></span><span className="demo-pill">DEMO DATA</span></header>
      <div className="content">
        <div className="heading"><div><p className="eyebrow">MONITORING DASHBOARD</p><h1>{page === 'overview' ? 'Network overview' : 'Devices'}</h1><p className="muted">A clear view of your connected infrastructure.</p></div><button className="refresh" onClick={refresh} disabled={loading}>↻ &nbsp;{loading ? 'Loading…' : 'Refresh data'}</button></div>
        {error && <div className="error" role="alert">{error} <button onClick={refresh}>Try again</button></div>}
        {page === 'overview' && <section className="summary" aria-label="Network summary">
          <div className="card"><span>TOTAL DEVICES</span><strong>{devices.length}</strong><small>In this workspace</small><b>▣</b></div>
          <div className="card"><span>ONLINE</span><strong>{onlineCount}</strong><small className="green">● Operational</small><b>↗</b></div>
          <div className="card"><span>OFFLINE</span><strong>{devices.length - onlineCount}</strong><small className="amber">● Needs attention</small><b>!</b></div>
        </section>}
        <div className="workspace">
          <section className="panel" aria-labelledby="devices-title">
            <div className="panel-head"><div><p className="eyebrow">INVENTORY</p><h2 id="devices-title">Devices</h2></div><span className="count">{filtered.length} shown</span></div>
            <label className="search"><span className="sr-only">Search devices</span><span aria-hidden="true">⌕</span><input value={query} onChange={event => setQuery(event.target.value)} placeholder="Search name, IP, or type" /></label>
            <div className="list-heading" aria-hidden="true"><span>DEVICE</span><span>TYPE</span><span>STATUS</span></div>
            <div className="device-list">{filtered.map(device => <button key={device.id} className={`device ${selectedId === device.id ? 'selected' : ''}`} aria-pressed={selectedId === device.id} onClick={() => setSelectedId(device.id)}><span className="device-icon">▣</span><span className="identity"><strong>{device.name}</strong><small>{device.ip}</small></span><span className="type">{device.type}</span><Status status={device.status} /><span className="arrow">›</span></button>)}{!loading && filtered.length === 0 && <p className="empty">No devices match your search.</p>}</div>
          </section>
          <section className="panel details" aria-labelledby="details-title">
            <div className="panel-head"><div><p className="eyebrow">INSPECT</p><h2 id="details-title">Device details</h2></div></div>
            {selected ? <><div className="detail-title"><span className="device-icon">▣</span><div><h3>{selected.name}</h3><p>{selected.type} · {selected.ip}</p></div></div><Status status={selected.status} /><hr /><p className="eyebrow metric-label">CURRENT METRICS</p><div className="metrics">{[['CPU USAGE', selected.cpu, '%'], ['MEMORY', selected.memory, '%'], ['TEMPERATURE', selected.temperature, '°C'], ['POE USAGE', selected.poeUsage, ' W']].map(([label, value, unit]) => <div className="metric" key={label}><span>{label}</span><strong>{value == null ? '—' : `${value}${unit}`}</strong></div>)}</div><p className="note">These are sample metrics. The API connection can replace them after the team agrees on the response format.</p></> : <p className="empty">Select a device to inspect its details.</p>}
          </section>
        </div>
        <footer>Proof of concept · {updatedAt ? `Loaded ${updatedAt.toLocaleTimeString([], { hour: 'numeric', minute: '2-digit' })}` : 'Waiting for data'} · Sample network data</footer>
      </div>
    </main>
  </div>
}

export default App

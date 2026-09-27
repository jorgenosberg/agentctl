import {useCallback, useEffect, useState} from 'react'
import {CloseTerminal, ListSandboxes, OpenAgent, OpenShell} from '../wailsjs/go/main/App'
import {sbx} from '../wailsjs/go/models'
import {TerminalView} from './TerminalView'

type Tab = {
    id: string
    url: string
    title: string
}

export default function App() {
    const [sandboxes, setSandboxes] = useState<sbx.Sandbox[]>([])
    const [tabs, setTabs] = useState<Tab[]>([])
    const [activeId, setActiveId] = useState<string | null>(null)
    const [error, setError] = useState<string | null>(null)

    const refresh = useCallback(() => {
        ListSandboxes()
            .then((list) => {
                setSandboxes(list ?? [])
                setError(null)
            })
            .catch((e) => setError(String(e)))
    }, [])

    useEffect(() => {
        refresh()
        const t = setInterval(refresh, 5000)
        return () => clearInterval(t)
    }, [refresh])

    const open = async (name: string, kind: 'agent' | 'shell') => {
        try {
            const t = await (kind === 'agent' ? OpenAgent(name) : OpenShell(name))
            setTabs((prev) => [...prev, {id: t.id, url: t.url, title: `${name} · ${kind}`}])
            setActiveId(t.id)
        } catch (e) {
            setError(String(e))
        }
    }

    const close = (id: string) => {
        CloseTerminal(id).catch(() => {})
        const rest = tabs.filter((t) => t.id !== id)
        setTabs(rest)
        if (activeId === id) setActiveId(rest.at(-1)?.id ?? null)
    }

    return (
        <div className="layout">
            <aside className="sidebar">
                <header>
                    <span>Sandboxes</span>
                    <button onClick={refresh} title="Refresh">↻</button>
                </header>
                {error && <div className="error">{error}</div>}
                <ul>
                    {sandboxes.map((s) => (
                        <li key={s.id}>
                            <div className="name">{s.name}</div>
                            <div className="meta">
                                <span className={`status ${s.status}`}>{s.status}</span>
                                <span>{s.agent}</span>
                            </div>
                            <div className="actions">
                                <button onClick={() => open(s.name, 'agent')}>Agent</button>
                                <button onClick={() => open(s.name, 'shell')}>Shell</button>
                            </div>
                        </li>
                    ))}
                </ul>
            </aside>
            <main className="main">
                <nav className="tabs">
                    {tabs.map((t) => (
                        <div
                            key={t.id}
                            className={`tab ${t.id === activeId ? 'active' : ''}`}
                            onClick={() => setActiveId(t.id)}
                        >
                            <span>{t.title}</span>
                            <button onClick={(e) => { e.stopPropagation(); close(t.id) }}>×</button>
                        </div>
                    ))}
                </nav>
                <div className="panes">
                    {tabs.length === 0 && <div className="empty">Open an agent or shell from the sidebar.</div>}
                    {tabs.map((t) => (
                        <TerminalView key={t.id} url={t.url} active={t.id === activeId}/>
                    ))}
                </div>
            </main>
        </div>
    )
}

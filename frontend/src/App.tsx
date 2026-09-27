import {useCallback, useEffect, useState} from 'react'
import {CloseTerminal, CreateWorkspace, ListSandboxes, OpenAgent, OpenShell} from '../wailsjs/go/main/App'
import {agentsbx, sbx} from '../wailsjs/go/models'
import {NewWorkspace} from './NewWorkspace'
import {TerminalView} from './TerminalView'

type Tab = {
    id: string
    url: string
    title: string
    creating?: string // sandbox being created; the tab becomes its agent tab on success
}

export default function App() {
    const [sandboxes, setSandboxes] = useState<sbx.Sandbox[]>([])
    const [tabs, setTabs] = useState<Tab[]>([])
    const [activeId, setActiveId] = useState<string | null>(null)
    const [error, setError] = useState<string | null>(null)
    const [showNew, setShowNew] = useState(false)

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

    const create = async (spec: agentsbx.Spec) => {
        setShowNew(false)
        try {
            const c = await CreateWorkspace(spec)
            setTabs((prev) => [...prev, {id: c.terminal.id, url: c.terminal.url, title: `${c.sandbox} · create`, creating: c.sandbox}])
            setActiveId(c.terminal.id)
        } catch (e) {
            setError(String(e))
        }
    }

    // On failure the create tab stays open so the agentsbx output is readable.
    const created = async (tab: Tab, code: number) => {
        if (code !== 0) return
        refresh()
        try {
            const t = await OpenAgent(tab.creating!)
            CloseTerminal(tab.id).catch(() => {})
            setTabs((prev) => prev.map((p) => p.id === tab.id ? {id: t.id, url: t.url, title: `${tab.creating} · agent`} : p))
            setActiveId((cur) => cur === tab.id ? t.id : cur)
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
                    <div className="header-actions">
                        <button onClick={() => setShowNew(true)} title="New workspace">New</button>
                        <button onClick={refresh} title="Refresh">↻</button>
                    </div>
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
                        <TerminalView key={t.id} url={t.url} active={t.id === activeId}
                                      onExit={t.creating ? (code) => created(t, code) : undefined}/>
                    ))}
                </div>
            </main>
            {showNew && <NewWorkspace onCreate={create} onCancel={() => setShowNew(false)}/>}
        </div>
    )
}

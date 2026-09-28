import {useCallback, useEffect, useMemo, useState} from 'react'
import {
    ArchiveWorkspace,
    CloseTerminal,
    CreateWorkspace,
    ListWorkspaces,
    OpenAgent,
    OpenShell,
    StopWorkspace,
    SyncSkills,
} from '../wailsjs/go/main/App'
import {agentsbx} from '../wailsjs/go/models'
import {NewWorkspace} from './NewWorkspace'
import {TerminalView} from './TerminalView'
import {Appearance} from './Appearance'
import {useTheme} from './themes'

type Kind = 'agent' | 'shell' | 'create'

type Tab = {
    id: string
    url: string
    title: string
    sandbox: string
    agent: string
    kind: Kind
}

type Workspace = agentsbx.Workspace

const repoName = (repo: string) => repo.split('/').at(-1) ?? repo
const label = (w: {workspace: string, branch: string}) => w.workspace || w.branch || 'default'

// profile -> repo -> workspaces, sorted by name at each level.
function group(list: Workspace[]) {
    const profiles = new Map<string, Map<string, Workspace[]>>()
    for (const w of [...list].sort((a, b) => a.name.localeCompare(b.name))) {
        const profile = w.profile || 'other'
        const repos = profiles.get(profile) ?? new Map<string, Workspace[]>()
        const repo = w.repo || w.name
        repos.set(repo, [...(repos.get(repo) ?? []), w])
        profiles.set(profile, repos)
    }
    return [...profiles].sort(([a], [b]) => a.localeCompare(b))
        .map(([profile, repos]) => [profile, [...repos].sort(([a], [b]) => a.localeCompare(b))] as const)
}

export default function App() {
    const [workspaces, setWorkspaces] = useState<Workspace[]>([])
    const [tabs, setTabs] = useState<Tab[]>([])
    const [activeId, setActiveId] = useState<string | null>(null)
    const [error, setError] = useState<string | null>(null)
    const [showNew, setShowNew] = useState(false)
    const [busy, setBusy] = useState<Record<string, string>>({})
    const [showAppearance, setShowAppearance] = useState(false)
    const {theme, settings, setSettings} = useTheme()

    const refresh = useCallback(() => {
        ListWorkspaces()
            .then((list) => {
                setWorkspaces(list ?? [])
                setError(null)
            })
            .catch((e) => setError(String(e)))
    }, [])

    useEffect(() => {
        refresh()
        const t = setInterval(refresh, 5000)
        return () => clearInterval(t)
    }, [refresh])

    const groups = useMemo(() => group(workspaces), [workspaces])
    const activeSandbox = tabs.find((t) => t.id === activeId)?.sandbox

    const addTab = (tab: Tab) => {
        setTabs((prev) => [...prev, tab])
        setActiveId(tab.id)
    }

    const open = async (w: Workspace, kind: 'agent' | 'shell') => {
        // One agent tab per workspace; they'd all show the same tmux session.
        const existing = kind === 'agent' && tabs.find((t) => t.sandbox === w.name && t.kind === 'agent')
        if (existing) {
            setActiveId(existing.id)
            return
        }
        try {
            const t = await (kind === 'agent' ? OpenAgent(w.name) : OpenShell(w.name))
            addTab({id: t.id, url: t.url, title: `${repoName(w.repo || w.name)}/${label(w)} · ${kind}`, sandbox: w.name, agent: w.agent, kind})
        } catch (e) {
            setError(String(e))
        }
    }

    const create = async (spec: agentsbx.Spec) => {
        setShowNew(false)
        try {
            const c = await CreateWorkspace(spec)
            addTab({
                id: c.terminal.id, url: c.terminal.url, title: `${repoName(spec.repo)}/${label(spec)} · create`,
                sandbox: c.sandbox, agent: spec.agent, kind: 'create',
            })
        } catch (e) {
            setError(String(e))
        }
    }

    // On failure the create tab stays open so the agentsbx output is readable.
    const created = async (tab: Tab, code: number) => {
        if (code !== 0) return
        refresh()
        // Before the agent starts, so it loads them. A failure shouldn't block the agent.
        await SyncSkills(tab.sandbox, tab.agent).catch((e) => setError(`Skills: ${e}`))
        try {
            const t = await OpenAgent(tab.sandbox)
            CloseTerminal(tab.id).catch(() => {})
            const title = tab.title.replace(/ · create$/, ' · agent')
            setTabs((prev) => prev.map((p) => p.id === tab.id ? {...p, id: t.id, url: t.url, title, kind: 'agent'} : p))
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

    // The backend already closed these terminals.
    const dropTabs = (sandbox: string) => {
        setTabs((prev) => {
            const rest = prev.filter((t) => t.sandbox !== sandbox)
            setActiveId((cur) => rest.some((t) => t.id === cur) ? cur : rest.at(-1)?.id ?? null)
            return rest
        })
    }

    const lifecycle = async (w: Workspace, action: 'skills' | 'stop' | 'archive') => {
        const labels = {skills: 'Copying skills…', stop: 'Stopping…', archive: 'Archiving…'}
        setBusy((b) => ({...b, [w.name]: labels[action]}))
        try {
            if (action === 'skills') {
                await SyncSkills(w.name, w.agent)
            } else if (action === 'stop') {
                await StopWorkspace(w.name)
                dropTabs(w.name)
            } else if (await ArchiveWorkspace(w.name)) {
                dropTabs(w.name)
            }
        } catch (e) {
            setError(String(e))
        } finally {
            setBusy(({[w.name]: _, ...rest}) => rest)
            refresh()
        }
    }

    return (
        <div className="layout">
            <aside className="sidebar">
                <header>
                    <div className="header-actions">
                        <button onClick={() => setShowNew(true)} title="New workspace">New</button>
                        <button onClick={refresh} title="Refresh">↻</button>
                        <button onClick={() => setShowAppearance(true)} title="Appearance">◐</button>
                    </div>
                </header>
                {error && <div className="error">{error}</div>}
                {groups.map(([profile, repos]) => (
                    <section key={profile} className="profile">
                        <h3>{profile}</h3>
                        {repos.map(([repo, list]) => (
                            <div key={repo} className="repo">
                                <div className="repo-name">{repo}</div>
                                <ul>
                                    {list.map((w) => (
                                        <li key={w.name} title={w.name} className={w.name === activeSandbox ? 'selected' : ''}>
                                            <div className="workspace">
                                                <span className={`dot ${w.status}`} title={w.status}/>
                                                <span className="label">{label(w)}</span>
                                                <span className="agent">{w.agent}</span>
                                            </div>
                                            {busy[w.name] ? (
                                                <div className="busy">{busy[w.name]}</div>
                                            ) : (
                                                <div className="actions">
                                                    <button onClick={() => open(w, 'agent')}>Agent</button>
                                                    <button onClick={() => open(w, 'shell')}>Shell</button>
                                                    {w.status === 'running' && <>
                                                        <button onClick={() => lifecycle(w, 'skills')}
                                                                title="Copy the agentcfg skills for this agent into the sandbox">Skills</button>
                                                        <button onClick={() => lifecycle(w, 'stop')}>Stop</button>
                                                    </>}
                                                    <button className="danger" onClick={() => lifecycle(w, 'archive')}>Archive</button>
                                                </div>
                                            )}
                                        </li>
                                    ))}
                                </ul>
                            </div>
                        ))}
                    </section>
                ))}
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
                        <TerminalView key={t.id} url={t.url} active={t.id === activeId} theme={theme.terminal}
                                      onExit={t.kind === 'create' ? (code) => created(t, code) : undefined}/>
                    ))}
                </div>
            </main>
            {showNew && <NewWorkspace onCreate={create} onCancel={() => setShowNew(false)}/>}
            {showAppearance &&
                <Appearance settings={settings} onChange={setSettings} onClose={() => setShowAppearance(false)}/>}
        </div>
    )
}

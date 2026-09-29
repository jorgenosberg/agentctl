import {MouseEvent, useCallback, useEffect, useMemo, useRef, useState} from 'react'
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
import {Menu, MenuItem} from './Menu'
import {useTheme} from './themes'

type Kind = 'agent' | 'shell' | 'create'

type Tab = {
    id: string
    url: string
    title: string
    sandbox: string
    kind: Kind
    main?: boolean // attached to the sandbox's persistent agent session
}

type Workspace = agentsbx.Workspace

type Group = {
    key: string
    profile: string
    repo: string
    list: Workspace[]
}

const repoName = (repo: string) => repo.split('/').at(-1) ?? repo
const label = (w: {workspace: string, branch: string}) => w.workspace || w.branch || 'default'

// Lowest free number, so titles stay unique as tabs close.
function nextTitle(base: string, taken: string[]) {
    for (let n = 1; ; n++) {
        const title = n === 1 ? base : `${base} ${n}`
        if (!taken.includes(title)) return title
    }
}

// One group per profile and repo, so the same repo under two profiles stays apart.
function group(list: Workspace[]): Group[] {
    const groups = new Map<string, Group>()
    for (const w of [...list].sort((a, b) => label(a).localeCompare(label(b)))) {
        const profile = w.profile || 'other'
        const repo = w.repo || w.name
        const key = `${profile}:${repo}`
        const g = groups.get(key) ?? {key, profile, repo, list: []}
        g.list.push(w)
        groups.set(key, g)
    }
    return [...groups.values()].sort((a, b) =>
        repoName(a.repo).localeCompare(repoName(b.repo)) || a.profile.localeCompare(b.profile))
}

export default function App() {
    const [workspaces, setWorkspaces] = useState<Workspace[]>([])
    // Create specs by sandbox, shown as "creating" rows until the workspace is listed.
    const [pending, setPending] = useState<Record<string, agentsbx.Spec>>({})
    const [tabs, setTabs] = useState<Tab[]>([])
    const [selected, setSelected] = useState<string | null>(null)
    // Last active tab per sandbox, so switching workspaces returns to where you were.
    const [active, setActive] = useState<Record<string, string>>({})
    const [collapsed, setCollapsed] = useState<Record<string, boolean>>({})
    const [error, setError] = useState<string | null>(null)
    const [newFor, setNewFor] = useState<{profile: string, repo: string} | null>(null)
    const [busy, setBusy] = useState<Record<string, string>>({})
    const [menu, setMenu] = useState<{w: Workspace, x: number, y: number} | null>(null)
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

    const groups = useMemo(() => {
        const listed = new Set(workspaces.map((w) => w.name))
        const creating = Object.entries(pending)
            .filter(([name]) => !listed.has(name))
            .map(([name, spec]) => agentsbx.Workspace.createFrom({...spec, name, status: 'creating'}))
        return group([...workspaces, ...creating])
    }, [workspaces, pending])

    const current = groups.flatMap((g) => g.list).find((w) => w.name === selected)
    const visible = tabs.filter((t) => t.sandbox === selected)
    const activeId = selected ? active[selected] : undefined

    const addTab = (tab: Tab) => {
        setTabs((prev) => [...prev, tab])
        setSelected(tab.sandbox)
        setActive((a) => ({...a, [tab.sandbox]: tab.id}))
    }

    const mainTab = (sandbox: string) => tabs.find((t) => t.sandbox === sandbox && t.main)

    const openMain = async (w: Workspace) => {
        const existing = mainTab(w.name)
        if (existing) {
            setSelected(w.name)
            setActive((a) => ({...a, [w.name]: existing.id}))
            return
        }
        await open(w, 'agent', false)
    }

    // The main agent session holds the long-running conversation; extra agents and shells end with their tab.
    const open = async (w: Workspace, kind: 'agent' | 'shell', fresh: boolean) => {
        try {
            const t = await (kind === 'agent' ? OpenAgent(w.name, fresh) : OpenShell(w.name))
            const taken = tabs.filter((p) => p.sandbox === w.name).map((p) => p.title)
            addTab({
                id: t.id, url: t.url, title: nextTitle(kind === 'agent' ? w.agent : 'shell', taken),
                sandbox: w.name, kind, main: kind === 'agent' && !fresh,
            })
        } catch (e) {
            setError(String(e))
        }
    }

    // Reopens the main agent if its tab was closed, otherwise starts another one.
    const newAgent = (w: Workspace) => mainTab(w.name) ? open(w, 'agent', true) : openMain(w)
    const newShell = (w: Workspace) => open(w, 'shell', false)

    const select = (w: Workspace) => {
        setSelected(w.name)
        if (!tabs.some((t) => t.sandbox === w.name)) openMain(w)
    }

    const create = async (spec: agentsbx.Spec) => {
        setNewFor(null)
        try {
            const c = await CreateWorkspace(spec)
            setPending((p) => ({...p, [c.sandbox]: spec}))
            addTab({id: c.terminal.id, url: c.terminal.url, title: 'create', sandbox: c.sandbox, kind: 'create'})
        } catch (e) {
            setError(String(e))
        }
    }

    // On failure the create tab stays open so the agentsbx output is readable.
    const created = async (tab: Tab, code: number) => {
        if (code !== 0) return
        refresh()
        const agent = pending[tab.sandbox]?.agent ?? ''
        // Before the agent starts, so it loads them. A failure shouldn't block the agent.
        await SyncSkills(tab.sandbox, agent).catch((e) => setError(`Skills: ${e}`))
        try {
            const t = await OpenAgent(tab.sandbox, false)
            CloseTerminal(tab.id).catch(() => {})
            setTabs((prev) => prev.map((p) => p.id === tab.id
                ? {...p, id: t.id, url: t.url, title: agent, kind: 'agent', main: true} : p))
            setActive((a) => a[tab.sandbox] === tab.id ? {...a, [tab.sandbox]: t.id} : a)
        } catch (e) {
            setError(String(e))
        } finally {
            setPending(({[tab.sandbox]: _, ...rest}) => rest)
        }
    }

    const close = (tab: Tab) => {
        CloseTerminal(tab.id).catch(() => {})
        const rest = tabs.filter((t) => t.id !== tab.id)
        setTabs(rest)
        if (tab.kind === 'create') setPending(({[tab.sandbox]: _, ...p}) => p)
        if (active[tab.sandbox] === tab.id) {
            const next = rest.filter((t) => t.sandbox === tab.sandbox).at(-1)
            setActive(({[tab.sandbox]: _, ...a}) => next ? {...a, [tab.sandbox]: next.id} : a)
        }
    }

    // The backend already closed these terminals.
    const dropTabs = (sandbox: string) => {
        setTabs((prev) => prev.filter((t) => t.sandbox !== sandbox))
        setActive(({[sandbox]: _, ...a}) => a)
    }

    const lifecycle = async (w: Workspace, action: 'skills' | 'stop' | 'archive') => {
        const labels = {skills: 'copying skills…', stop: 'stopping…', archive: 'archiving…'}
        setBusy((b) => ({...b, [w.name]: labels[action]}))
        try {
            if (action === 'skills') {
                await SyncSkills(w.name, w.agent)
            } else if (action === 'stop') {
                await StopWorkspace(w.name)
                dropTabs(w.name)
            } else if (await ArchiveWorkspace(w.name)) {
                dropTabs(w.name)
                setSelected((s) => s === w.name ? null : s)
            }
        } catch (e) {
            setError(String(e))
        } finally {
            setBusy(({[w.name]: _, ...rest}) => rest)
            refresh()
        }
    }

    const menuItems = (w: Workspace): MenuItem[] => [
        {label: 'New agent', onClick: () => newAgent(w)},
        {label: 'New shell', onClick: () => newShell(w)},
        ...(w.status === 'running' ? [
            {label: 'Copy skills', onClick: () => lifecycle(w, 'skills'),
                title: 'Copy the agentcfg skills for this agent into the sandbox'},
            {label: 'Stop', onClick: () => lifecycle(w, 'stop')},
        ] : []),
        {label: 'Archive', onClick: () => lifecycle(w, 'archive'), danger: true},
    ]

    const showMenu = (w: Workspace, e: MouseEvent) => {
        e.preventDefault()
        e.stopPropagation()
        setMenu({w, x: e.clientX, y: e.clientY})
    }

    const closeMenu = useCallback(() => setMenu(null), [])

    const openable = current && current.status !== 'creating' ? current : undefined

    // Capture phase, so xterm doesn't also see the keys. The ref keeps the listener on current state.
    const onKey = useRef<(e: KeyboardEvent) => void>(() => {})
    onKey.current = (e) => {
        if (newFor || showAppearance) return
        let handled = true
        if (e.metaKey && e.key === 't' && openable) newAgent(openable)
        else if (e.ctrlKey && e.key === '`' && openable) newShell(openable)
        else if (e.metaKey && e.key === 'w') {
            const tab = visible.find((t) => t.id === activeId)
            if (tab) close(tab)
        } else if (e.metaKey && e.key >= '1' && e.key <= '9') {
            const tab = visible[Number(e.key) - 1]
            if (tab) setActive((a) => ({...a, [tab.sandbox]: tab.id}))
        } else handled = false
        if (handled) {
            e.preventDefault()
            e.stopPropagation()
        }
    }
    useEffect(() => {
        const listener = (e: KeyboardEvent) => onKey.current(e)
        window.addEventListener('keydown', listener, true)
        return () => window.removeEventListener('keydown', listener, true)
    }, [])

    return (
        <div className="layout">
            <aside className="sidebar">
                <header>
                    <div className="header-actions">
                        <button onClick={() => setNewFor({profile: '', repo: ''})} title="New workspace">New</button>
                        <button onClick={refresh} title="Refresh">↻</button>
                        <button onClick={() => setShowAppearance(true)} title="Appearance">◐</button>
                    </div>
                </header>
                {error && <div className="error">{error}</div>}
                {groups.map((g) => (
                    <section key={g.key} className="repo">
                        <div className="repo-header" title={`${g.repo} (${g.profile})`}
                             onClick={() => setCollapsed((c) => ({...c, [g.key]: !c[g.key]}))}>
                            <span className={`chevron ${collapsed[g.key] ? '' : 'open'}`}>›</span>
                            <span className="badge">{g.profile.slice(0, 2)}</span>
                            <span className="repo-name">{repoName(g.repo)}</span>
                            <span className="count">{g.list.length}</span>
                            <button className="icon" title={`New workspace in ${g.repo}`}
                                    onClick={(e) => { e.stopPropagation(); setNewFor({profile: g.profile, repo: g.repo}) }}>+</button>
                        </div>
                        {!collapsed[g.key] && <ul>
                            {g.list.map((w) => {
                                const creating = w.status === 'creating'
                                return (
                                    <li key={w.name} title={w.name}
                                        className={w.name === selected ? 'selected' : ''}
                                        onClick={() => creating ? setSelected(w.name) : select(w)}
                                        onContextMenu={(e) => !creating && showMenu(w, e)}>
                                        <span className={`dot ${w.status}`} title={w.status}/>
                                        <span className="label">{label(w)}</span>
                                        <span className="meta">{busy[w.name] ?? (creating ? 'creating' : w.agent)}</span>
                                        {!creating && <button className="icon more" title="Actions"
                                                              onClick={(e) => showMenu(w, e)}>⋯</button>}
                                    </li>
                                )
                            })}
                        </ul>}
                    </section>
                ))}
            </aside>
            <main className="main">
                <nav className="tabs">
                    {visible.map((t) => (
                        <div
                            key={t.id}
                            className={`tab ${t.kind} ${t.id === activeId ? 'active' : ''}`}
                            onClick={() => setActive((a) => ({...a, [t.sandbox]: t.id}))}
                        >
                            <span>{t.title}</span>
                            <button onClick={(e) => { e.stopPropagation(); close(t) }}>×</button>
                        </div>
                    ))}
                    {openable && <>
                        <button className="new-tab" title="New agent (⌘T)" onClick={() => newAgent(openable)}>+</button>
                        <button className="new-tab shell" title="New shell (⌃`)" onClick={() => newShell(openable)}>&gt;_</button>
                    </>}
                </nav>
                <div className="panes">
                    {visible.length === 0 && <div className="empty">
                        {current ? 'No open tabs. Press + (⌘T) for an agent or >_ (⌃`) for a shell.'
                            : 'Pick a workspace from the sidebar.'}
                    </div>}
                    {tabs.map((t) => (
                        <TerminalView key={t.id} url={t.url} active={t.id === activeId} theme={theme.terminal}
                                      onExit={t.kind === 'create' ? (code) => created(t, code) : undefined}/>
                    ))}
                </div>
            </main>
            {menu && <Menu x={menu.x} y={menu.y} items={menuItems(menu.w)} onClose={closeMenu}/>}
            {newFor && <NewWorkspace initial={newFor} onCreate={create} onCancel={() => setNewFor(null)}/>}
            {showAppearance &&
                <Appearance settings={settings} onChange={setSettings} onClose={() => setShowAppearance(false)}/>}
        </div>
    )
}

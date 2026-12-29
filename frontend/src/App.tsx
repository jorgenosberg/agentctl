import {
    Archive,
    Bot,
    ChevronRight,
    MoreHorizontal,
    Palette,
    Plus,
    RefreshCw,
    Sparkles,
    Square,
    SquarePlus,
    SquareTerminal,
    X,
} from 'lucide-react'
import {type ReactNode, useCallback, useEffect, useMemo, useRef, useState} from 'react'
import {Badge} from '@/components/ui/badge'
import {Button} from '@/components/ui/button'
import {ContextMenu, ContextMenuContent, ContextMenuTrigger} from '@/components/ui/context-menu'
import {DropdownMenu, DropdownMenuContent, DropdownMenuTrigger} from '@/components/ui/dropdown-menu'
import {Kbd} from '@/components/ui/kbd'
import {Tooltip, TooltipContent, TooltipTrigger} from '@/components/ui/tooltip'
import {cn, errorText} from '@/lib/utils'
import {
    ArchiveWorkspace,
    CloseTerminal,
    CreateWorkspace,
    ForgetSession,
    ListWorkspaces,
    LoadLayout,
    OpenAgent,
    OpenShell,
    ReopenTab,
    SaveLayout,
    StopWorkspace,
    SyncSkills,
} from '../bindings/github.com/jorgenosberg/agentctl/app'
import * as agentsbx from '../bindings/github.com/jorgenosberg/agentctl/internal/agentsbx'
import * as state from '../bindings/github.com/jorgenosberg/agentctl/internal/state'
import type {Terminal} from '../bindings/github.com/jorgenosberg/agentctl/models'
import {Appearance} from './Appearance'
import {type MenuItem, MenuItems} from './Menu'
import {NewWorkspace} from './NewWorkspace'
import {TerminalView} from './TerminalView'
import {useTheme} from './themes'

type Kind = 'agent' | 'shell' | 'create'

type Tab = {
    key: string // stable across launches: sandbox and ptyd session
    term?: {id: string; url: string} // missing until the tab is attached
    session: string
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

// Max tabs per workspace and max workspaces per repo.
const LIMIT = 5

const tabKey = (sandbox: string, session: string) => `${sandbox}/${session}`

const repoName = (repo: string) => repo.split('/').at(-1) ?? repo
const label = (w: {workspace: string; branch: string}) => w.workspace || w.branch || 'default'

const tabIcons = {agent: Bot, shell: SquareTerminal, create: SquarePlus}

function Tip({label, keys, children}: {label: string; keys?: string; children: ReactNode}) {
    return (
        <Tooltip>
            <TooltipTrigger asChild>{children}</TooltipTrigger>
            <TooltipContent>
                {label}
                {keys && <Kbd>{keys}</Kbd>}
            </TooltipContent>
        </Tooltip>
    )
}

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
    return [...groups.values()].sort(
        (a, b) => repoName(a.repo).localeCompare(repoName(b.repo)) || a.profile.localeCompare(b.profile),
    )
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
    // Set once the saved layout is applied, so the empty initial state isn't saved over it.
    const [restored, setRestored] = useState(false)
    const [loaded, setLoaded] = useState(false)
    const reopening = useRef(new Set<string>())
    const [newFor, setNewFor] = useState<{profile: string; repo: string} | null>(null)
    const [busy, setBusy] = useState<Record<string, string>>({})
    const [showAppearance, setShowAppearance] = useState(false)
    const {theme, settings, setSettings} = useTheme()

    const refresh = useCallback(() => {
        ListWorkspaces()
            .then((list) => {
                setWorkspaces(list ?? [])
                setLoaded(true)
                setError(null)
            })
            .catch((e) => setError(errorText(e)))
    }, [])

    useEffect(() => {
        refresh()
        const t = setInterval(refresh, 5000)
        return () => clearInterval(t)
    }, [refresh])

    // Tabs of running sandboxes attach at launch, so their VMs don't auto-stop
    // and take the sessions with them. Stopped ones wait until they're opened.
    // biome-ignore lint/correctness/useExhaustiveDependencies: runs once, when the first list has loaded
    useEffect(() => {
        if (!loaded || restored) return
        LoadLayout()
            .then((l) => {
                const listed = new Map(workspaces.map((w) => [w.name, w]))
                const count: Record<string, number> = {}
                const saved: Tab[] = (l.tabs ?? [])
                    .filter((t) => {
                        if (!listed.has(t.sandbox)) return false
                        count[t.sandbox] = (count[t.sandbox] ?? 0) + 1
                        return count[t.sandbox] <= LIMIT
                    })
                    .map((t) => ({...t, key: tabKey(t.sandbox, t.session), kind: t.kind as Kind}))
                setTabs(saved)
                setActive(
                    Object.fromEntries(
                        Object.entries(l.active ?? {}).map(([sb, session]) => [sb, tabKey(sb, session ?? '')]),
                    ),
                )
                if (listed.has(l.selected)) setSelected(l.selected)
                setRestored(true)
                for (const sb of new Set(saved.map((t) => t.sandbox))) {
                    if (listed.get(sb)?.status === 'running') reopen(saved.filter((t) => t.sandbox === sb))
                }
            })
            .catch((e) => {
                setError(`Restore tabs: ${errorText(e)}`)
                setRestored(true)
            })
    }, [loaded])

    useEffect(() => {
        if (!restored) return
        const saved = tabs.filter((t) => t.kind !== 'create')
        const keys = new Set(saved.map((t) => t.key))
        SaveLayout(
            state.Layout.createFrom({
                tabs: saved.map(({sandbox, session, kind, title, main}) => ({
                    sandbox,
                    session,
                    kind,
                    title,
                    main: !!main,
                })),
                active: Object.fromEntries(
                    Object.entries(active)
                        .filter(([, k]) => keys.has(k))
                        .map(([sb, k]) => [sb, saved.find((t) => t.key === k)!.session]),
                ),
                selected: selected ?? '',
            }),
        ).catch((e) => setError(`Save tabs: ${errorText(e)}`))
    }, [restored, tabs, active, selected])

    const attachTerm = (key: string, t: Terminal) =>
        setTabs((prev) => prev.map((p) => (p.key === key ? {...p, term: {id: t.id, url: t.url}} : p)))

    // Attaches restored tabs. Sessions that ended start again, and agents resume their conversation.
    const reopen = (list: Tab[]) => {
        for (const tab of list) {
            if (tab.term || reopening.current.has(tab.key)) continue
            reopening.current.add(tab.key)
            ReopenTab(state.Tab.createFrom(tab))
                .then((t) => attachTerm(tab.key, t))
                .catch((e) => setError(errorText(e)))
                .finally(() => reopening.current.delete(tab.key))
        }
    }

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
    const activeTab = visible.find((t) => t.key === activeId)

    const addTab = (tab: Tab) => {
        setTabs((prev) => [...prev, tab])
        setSelected(tab.sandbox)
        setActive((a) => ({...a, [tab.sandbox]: tab.key}))
    }

    const mainTab = (sandbox: string) => tabs.find((t) => t.sandbox === sandbox && t.main)

    const openMain = async (w: Workspace) => {
        const existing = mainTab(w.name)
        if (existing) {
            setSelected(w.name)
            setActive((a) => ({...a, [w.name]: existing.key}))
            reopen([existing])
            return
        }
        await open(w, 'agent', false)
    }

    // The main agent session holds the long-running conversation; extra agents and shells end with their tab.
    const open = async (w: Workspace, kind: 'agent' | 'shell', fresh: boolean) => {
        const own = tabs.filter((p) => p.sandbox === w.name)
        if (own.length >= LIMIT) {
            setError(`A workspace has at most ${LIMIT} tabs.`)
            return
        }
        try {
            const t = await (kind === 'agent' ? OpenAgent(w.name, fresh) : OpenShell(w.name))
            addTab({
                key: tabKey(w.name, t.session),
                term: {id: t.id, url: t.url},
                session: t.session,
                title: nextTitle(
                    kind === 'agent' ? w.agent : 'shell',
                    own.map((p) => p.title),
                ),
                sandbox: w.name,
                kind,
                main: kind === 'agent' && !fresh,
            })
        } catch (e) {
            setError(errorText(e))
        }
    }

    // Reopens the main agent if its tab was closed, otherwise starts another one.
    const newAgent = (w: Workspace) => (mainTab(w.name) ? open(w, 'agent', true) : openMain(w))
    const newShell = (w: Workspace) => open(w, 'shell', false)

    const select = (w: Workspace) => {
        setSelected(w.name)
        const own = tabs.filter((t) => t.sandbox === w.name)
        if (own.length === 0) openMain(w)
        else reopen(own)
    }

    const create = async (spec: agentsbx.Spec) => {
        setNewFor(null)
        const inRepo = groups.find((g) => g.profile === spec.profile && g.repo === spec.repo)?.list.length ?? 0
        if (inRepo >= LIMIT) {
            setError(`A repo has at most ${LIMIT} workspaces.`)
            return
        }
        try {
            const c = await CreateWorkspace(spec)
            setPending((p) => ({...p, [c.sandbox]: spec}))
            addTab({
                key: `create/${c.sandbox}`,
                term: {id: c.terminal.id, url: c.terminal.url},
                session: '',
                title: 'create',
                sandbox: c.sandbox,
                kind: 'create',
            })
        } catch (e) {
            setError(errorText(e))
        }
    }

    // On failure the create tab stays open so the agentsbx output is readable.
    const created = async (tab: Tab, code: number) => {
        if (code !== 0) return
        refresh()
        const agent = pending[tab.sandbox]?.agent ?? ''
        // Before the agent starts, so it loads them. A failure shouldn't block the agent.
        await SyncSkills(tab.sandbox, agent).catch((e) => setError(`Skills: ${errorText(e)}`))
        try {
            const t = await OpenAgent(tab.sandbox, false)
            if (tab.term) CloseTerminal(tab.term.id).catch(() => {})
            const key = tabKey(tab.sandbox, t.session)
            setTabs((prev) =>
                prev.map((p) =>
                    p.key === tab.key
                        ? {
                              ...p,
                              key,
                              term: {id: t.id, url: t.url},
                              session: t.session,
                              title: agent,
                              kind: 'agent',
                              main: true,
                          }
                        : p,
                ),
            )
            setActive((a) => (a[tab.sandbox] === tab.key ? {...a, [tab.sandbox]: key} : a))
        } catch (e) {
            setError(errorText(e))
        } finally {
            setPending(({[tab.sandbox]: _, ...rest}) => rest)
        }
    }

    const close = (tab: Tab) => {
        // A detached tab's session ended with its VM, so only its record is left.
        if (tab.term) CloseTerminal(tab.term.id).catch(() => {})
        else if (!tab.main && tab.session) ForgetSession(tab.sandbox, tab.session).catch(() => {})
        const rest = tabs.filter((t) => t.key !== tab.key)
        setTabs(rest)
        if (tab.kind === 'create') setPending(({[tab.sandbox]: _, ...p}) => p)
        if (active[tab.sandbox] === tab.key) {
            const next = rest.filter((t) => t.sandbox === tab.sandbox).at(-1)
            setActive(({[tab.sandbox]: _, ...a}) => (next ? {...a, [tab.sandbox]: next.key} : a))
        }
    }

    // The backend already closed these terminals. The tabs stay, and reattach when the workspace is opened again.
    const detachTabs = (sandbox: string) => {
        setTabs((prev) =>
            prev
                .filter((t) => t.sandbox !== sandbox || t.kind !== 'create')
                .map((t) => (t.sandbox === sandbox ? {...t, term: undefined} : t)),
        )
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
                detachTabs(w.name)
            } else if (await ArchiveWorkspace(w.name)) {
                dropTabs(w.name)
                setSelected((s) => (s === w.name ? null : s))
            }
        } catch (e) {
            setError(errorText(e))
        } finally {
            setBusy(({[w.name]: _, ...rest}) => rest)
            refresh()
        }
    }

    const menuItems = (w: Workspace): MenuItem[] => [
        {label: 'New agent', icon: Bot, onClick: () => newAgent(w)},
        {label: 'New shell', icon: SquareTerminal, onClick: () => newShell(w)},
        ...(w.status === 'running'
            ? [
                  {
                      label: 'Copy skills',
                      icon: Sparkles,
                      onClick: () => lifecycle(w, 'skills'),
                      title: 'Copy the agentcfg skills for this agent into the sandbox',
                  },
                  {label: 'Stop', icon: Square, onClick: () => lifecycle(w, 'stop')},
              ]
            : []),
        {label: 'Archive', icon: Archive, onClick: () => lifecycle(w, 'archive'), danger: true},
    ]

    const activate = (tab: Tab) => {
        setActive((a) => ({...a, [tab.sandbox]: tab.key}))
        reopen([tab])
    }

    const openable = current && current.status !== 'creating' ? current : undefined

    // Capture phase, so xterm doesn't also see the keys. The ref keeps the listener on current state.
    const onKey = useRef<(e: KeyboardEvent) => void>(() => {})
    onKey.current = (e) => {
        if (newFor || showAppearance) return
        let handled = true
        if (e.metaKey && e.key === 't' && openable) newAgent(openable)
        else if (e.ctrlKey && e.key === '`' && openable) newShell(openable)
        else if (e.metaKey && e.key === 'w') {
            const tab = visible.find((t) => t.key === activeId)
            if (tab) close(tab)
        } else if (e.metaKey && e.key >= '1' && e.key <= '9') {
            const tab = visible[Number(e.key) - 1]
            if (tab) activate(tab)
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

    const row = (w: Workspace) => {
        const creating = w.status === 'creating'
        const isSelected = w.name === selected
        return (
            // biome-ignore lint/a11y/useKeyWithClickEvents: rows have no keyboard support yet
            <li
                key={w.name}
                title={w.name}
                className={cn(
                    'group/row flex h-7 cursor-default items-center gap-2 rounded-md pr-1 pl-7 transition-colors',
                    isSelected ? 'bg-sidebar-accent text-sidebar-accent-foreground' : 'hover:bg-sidebar-accent/50',
                )}
                onClick={() => (creating ? setSelected(w.name) : select(w))}
            >
                <span
                    title={w.status}
                    className={cn(
                        'size-1.5 shrink-0 rounded-full',
                        w.status === 'running'
                            ? 'bg-emerald-500'
                            : creating
                              ? 'animate-pulse bg-amber-500'
                              : 'bg-muted-foreground/40',
                    )}
                />
                <span className="min-w-0 flex-1 truncate">{label(w)}</span>
                <span
                    className={cn(
                        'shrink-0 text-xs text-muted-foreground',
                        !creating && 'group-hover/row:hidden',
                        isSelected && !creating && 'hidden',
                    )}
                >
                    {busy[w.name] ?? (creating ? 'creating' : w.agent)}
                </span>
                {!creating && (
                    <DropdownMenu>
                        <DropdownMenuTrigger asChild>
                            <Button
                                variant="ghost"
                                size="icon-xs"
                                title="Actions"
                                onClick={(e) => e.stopPropagation()}
                                className={cn(
                                    'hidden text-muted-foreground group-hover/row:flex aria-expanded:flex',
                                    isSelected && 'flex',
                                )}
                            >
                                <MoreHorizontal />
                            </Button>
                        </DropdownMenuTrigger>
                        <DropdownMenuContent align="start" className="min-w-44">
                            <MenuItems items={menuItems(w)} kind="dropdown" />
                        </DropdownMenuContent>
                    </DropdownMenu>
                )}
            </li>
        )
    }

    return (
        <div className="flex h-full">
            <aside className="flex w-64 shrink-0 flex-col border-r border-sidebar-border bg-sidebar text-sidebar-foreground">
                {/* Title bar is hidden; this row sits beside the traffic lights and drags the window. */}
                <header className="flex h-8 shrink-0 items-center justify-end gap-0.5 pr-2 pl-20 [--wails-draggable:drag]">
                    <Tip label="New workspace">
                        <Button variant="ghost" size="icon-sm" onClick={() => setNewFor({profile: '', repo: ''})}>
                            <Plus />
                        </Button>
                    </Tip>
                    <Tip label="Refresh">
                        <Button variant="ghost" size="icon-sm" onClick={refresh}>
                            <RefreshCw />
                        </Button>
                    </Tip>
                    <Tip label="Appearance">
                        <Button variant="ghost" size="icon-sm" onClick={() => setShowAppearance(true)}>
                            <Palette />
                        </Button>
                    </Tip>
                </header>
                <div className="min-h-0 flex-1 overflow-y-auto px-2 pb-3">
                    {error && (
                        <p className="mx-1 mb-2 rounded-md bg-destructive/10 px-2.5 py-2 text-xs break-words text-destructive select-text">
                            {error}
                        </p>
                    )}
                    {loaded && groups.length === 0 && (
                        <p className="px-2 py-1 text-xs text-muted-foreground">No workspaces yet.</p>
                    )}
                    {groups.map((g) => (
                        <section key={g.key} className="mb-1">
                            {/* biome-ignore lint/a11y/noStaticElementInteractions: rows have no keyboard support yet */}
                            {/* biome-ignore lint/a11y/useKeyWithClickEvents: rows have no keyboard support yet */}
                            <div
                                title={`${g.repo} (${g.profile})`}
                                className="group/repo flex h-7 cursor-default items-center gap-1.5 rounded-md pr-1 pl-1.5 transition-colors hover:bg-sidebar-accent/50"
                                onClick={() => setCollapsed((c) => ({...c, [g.key]: !c[g.key]}))}
                            >
                                <ChevronRight
                                    className={cn(
                                        'size-3.5 shrink-0 text-muted-foreground transition-transform',
                                        !collapsed[g.key] && 'rotate-90',
                                    )}
                                />
                                <span className="min-w-0 flex-1 truncate font-medium">{repoName(g.repo)}</span>
                                <Badge
                                    variant="outline"
                                    className="h-4 rounded-sm px-1 text-[10px] text-muted-foreground uppercase"
                                >
                                    {g.profile}
                                </Badge>
                                <span className="w-4 text-center text-xs text-muted-foreground tabular-nums group-hover/repo:hidden">
                                    {g.list.length}
                                </span>
                                <Button
                                    variant="ghost"
                                    size="icon-xs"
                                    title={`New workspace in ${g.repo}`}
                                    className="hidden text-muted-foreground group-hover/repo:flex"
                                    onClick={(e) => {
                                        e.stopPropagation()
                                        setNewFor({profile: g.profile, repo: g.repo})
                                    }}
                                >
                                    <Plus />
                                </Button>
                            </div>
                            {!collapsed[g.key] && (
                                <ul className="mt-0.5 grid gap-px">
                                    {g.list.map((w) =>
                                        w.status === 'creating' ? (
                                            row(w)
                                        ) : (
                                            <ContextMenu key={w.name}>
                                                <ContextMenuTrigger asChild>{row(w)}</ContextMenuTrigger>
                                                <ContextMenuContent className="min-w-44">
                                                    <MenuItems items={menuItems(w)} kind="context" />
                                                </ContextMenuContent>
                                            </ContextMenu>
                                        ),
                                    )}
                                </ul>
                            )}
                        </section>
                    ))}
                </div>
            </aside>
            <main className="flex min-w-0 flex-1 flex-col bg-background">
                <nav className="flex h-8 shrink-0 items-center gap-1 overflow-x-auto border-b px-2 [--wails-draggable:drag] [&::-webkit-scrollbar]:hidden">
                    {visible.map((t) => {
                        const Icon = tabIcons[t.kind]
                        const isActive = t.key === activeId
                        return (
                            // biome-ignore lint/a11y/noStaticElementInteractions: ⌘1-9 switches tabs
                            // biome-ignore lint/a11y/useKeyWithClickEvents: ⌘1-9 switches tabs
                            <div
                                key={t.key}
                                onClick={() => activate(t)}
                                className={cn(
                                    'group/tab flex h-6 shrink-0 cursor-default items-center gap-1.5 rounded-md border pr-1 pl-2.5 whitespace-nowrap transition-colors [--wails-draggable:no-drag]',
                                    isActive
                                        ? 'border-border bg-card text-foreground shadow-xs'
                                        : 'border-transparent text-muted-foreground hover:bg-muted/60 hover:text-foreground',
                                )}
                            >
                                <Icon className={cn('size-3.5', !t.term && 'opacity-50')} />
                                <span className={cn(!t.term && 'opacity-60')}>{t.title}</span>
                                <button
                                    type="button"
                                    title="Close (⌘W)"
                                    onClick={(e) => {
                                        e.stopPropagation()
                                        close(t)
                                    }}
                                    className={cn(
                                        'flex size-5 items-center justify-center rounded-sm text-muted-foreground hover:bg-muted hover:text-foreground',
                                        !isActive && 'invisible group-hover/tab:visible',
                                    )}
                                >
                                    <X className="size-3" />
                                </button>
                            </div>
                        )
                    })}
                    {openable && (
                        <div className="flex shrink-0 items-center">
                            <Tip label="New agent" keys="⌘T">
                                <Button
                                    variant="ghost"
                                    size="icon-sm"
                                    className="text-muted-foreground"
                                    onClick={() => newAgent(openable)}
                                >
                                    <Plus />
                                </Button>
                            </Tip>
                            <Tip label="New shell" keys="⌃`">
                                <Button
                                    variant="ghost"
                                    size="icon-sm"
                                    className="text-muted-foreground"
                                    onClick={() => newShell(openable)}
                                >
                                    <SquareTerminal />
                                </Button>
                            </Tip>
                        </div>
                    )}
                </nav>
                {/* isolate: xterm's layers set z-indexes; keep them below menus and dialogs. */}
                <div className="relative isolate min-h-0 flex-1">
                    {visible.length === 0 && (
                        <Empty>
                            {current ? (
                                <>
                                    No open tabs. Start an agent with <Kbd>⌘T</Kbd> or a shell with <Kbd>⌃`</Kbd>.
                                </>
                            ) : (
                                'Pick a workspace from the sidebar.'
                            )}
                        </Empty>
                    )}
                    {activeTab && !activeTab.term && (
                        <Empty>
                            {current?.status === 'running'
                                ? 'Attaching…'
                                : 'Stopped. Click the workspace or a tab to start it and resume.'}
                        </Empty>
                    )}
                    {tabs.map(
                        (t) =>
                            t.term && (
                                <TerminalView
                                    key={t.term.id}
                                    url={t.term.url}
                                    active={t.key === activeId}
                                    theme={theme.terminal}
                                    onExit={t.kind === 'create' ? (code) => created(t, code) : undefined}
                                />
                            ),
                    )}
                </div>
            </main>
            {newFor && <NewWorkspace initial={newFor} onCreate={create} onCancel={() => setNewFor(null)} />}
            {showAppearance && (
                <Appearance settings={settings} onChange={setSettings} onClose={() => setShowAppearance(false)} />
            )}
        </div>
    )
}

function Empty({children}: {children: ReactNode}) {
    return (
        <div className="absolute inset-0 flex items-center justify-center p-6 text-center text-muted-foreground">
            <p className="flex flex-wrap items-center justify-center gap-1">{children}</p>
        </div>
    )
}

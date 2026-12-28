import type {ITheme} from '@xterm/xterm'
import {useEffect, useLayoutEffect, useState} from 'react'
import {WindowSetBackgroundColour} from '../wailsjs/runtime/runtime'

export type Appearance = 'light' | 'dark'

// The shadcn tokens a theme sets; the -foreground pairs not listed here follow foreground.
type UI = {
    background: string // main area and terminals
    foreground: string
    card: string // active tab, menus, dialogs
    sidebar: string
    selected: string // selected sidebar row and menu highlight
    hover: string
    muted: string // secondary text
    primary: string
    primaryText: string
    border: string
    input: string
    destructive: string
}

type Ansi = [string, string, string, string, string, string, string, string]

export type Theme = {
    id: string
    name: string
    appearance: Appearance
    ui: UI
    terminal: ITheme
}

// ANSI order is black, red, green, yellow, blue, magenta, cyan, white.
function terminal(ui: UI, normal: Ansi, bright: Ansi, selection: string, text = ui.foreground): ITheme {
    const names = ['black', 'red', 'green', 'yellow', 'blue', 'magenta', 'cyan', 'white'] as const
    const ansi = Object.fromEntries(
        names.flatMap((n, i) => [
            [n, normal[i]],
            ['bright' + n[0].toUpperCase() + n.slice(1), bright[i]],
        ]),
    )
    return {
        background: ui.background,
        foreground: text,
        cursor: text,
        cursorAccent: ui.background,
        selectionBackground: selection,
        scrollbarSliderBackground: ui.muted + '33',
        scrollbarSliderHoverBackground: ui.muted + '66',
        scrollbarSliderActiveBackground: ui.muted + '88',
        overviewRulerBorder: ui.background,
        ...ansi,
    }
}

// Gruvbox from Zed (zed-industries/zed assets/themes/gruvbox, MIT); the others from
// draculatheme.com/spec, liviuschera/noctis (lux.json), and primer/github-vscode-theme
// with @primer/primitives 7.10.0.
const gruvboxDark: UI = {
    background: '#282828',
    foreground: '#fbf1c7',
    card: '#3a3735',
    sidebar: '#3a3735',
    selected: '#5b524c',
    hover: '#494340',
    muted: '#c5b597',
    primary: '#83a598',
    primaryText: '#282828',
    border: '#494340',
    input: '#5b534d',
    destructive: '#fb4a35',
}

const gruvboxLight: UI = {
    background: '#fbf1c7',
    foreground: '#282828',
    card: '#ecddb4',
    sidebar: '#ecddb4',
    selected: '#c8b899',
    hover: '#ddcca7',
    muted: '#5f5650',
    primary: '#0b6678',
    primaryText: '#fbf1c7',
    border: '#ddcca7',
    input: '#c8b899',
    destructive: '#9d0308',
}

const gruvboxDarkSoft: UI = {...gruvboxDark, background: '#32302f', card: '#3b3735', sidebar: '#3b3735'}

const gruvboxLightSoft: UI = {...gruvboxLight, background: '#f2e5bc', card: '#ecdcb3', sidebar: '#ecdcb3'}

// Zed gives the Soft variants the same terminal colors.
const gruvboxDarkAnsi: [Ansi, Ansi] = [
    ['#282828', '#cc241d', '#98971a', '#d79921', '#458588', '#b16286', '#689d6a', '#a89984'],
    ['#928374', '#fb4934', '#b8bb26', '#fabd2f', '#83a598', '#d3869b', '#8ec07c', '#fbf1c7'],
]

const gruvboxLightAnsi: [Ansi, Ansi] = [
    ['#fbf1c7', '#cc241d', '#98971a', '#d79921', '#458588', '#b16286', '#689d6a', '#7c6f64'],
    ['#928374', '#9d0006', '#79740e', '#b57614', '#076678', '#8f3f71', '#427b58', '#282828'],
]

const dracula: UI = {
    background: '#282a36',
    foreground: '#f8f8f2',
    card: '#21222c',
    sidebar: '#21222c',
    selected: '#44475a',
    hover: '#44475a75',
    muted: '#6272a4',
    primary: '#bd93f9',
    primaryText: '#282a36',
    border: '#191a21',
    input: '#44475a',
    destructive: '#ff5555',
}

const noctisLux: UI = {
    background: '#fef8ec',
    foreground: '#005661',
    card: '#f9f1e1',
    sidebar: '#f9f1e1',
    selected: '#d5eef1',
    hover: '#0099ad21',
    muted: '#888477',
    primary: '#009999',
    primaryText: '#f1f1f1',
    border: '#e6d7b2',
    input: '#e6d7b2',
    destructive: '#e34e1c',
}

const githubLight: UI = {
    background: '#ffffff',
    foreground: '#1f2328',
    card: '#f6f8fa',
    sidebar: '#f6f8fa',
    selected: 'rgba(175,184,193,0.2)',
    hover: 'rgba(234,238,242,0.5)',
    muted: '#656d76',
    primary: '#1f883d',
    primaryText: '#ffffff',
    border: '#d0d7de',
    input: '#d0d7de',
    destructive: '#cf222e',
}

const githubDark: UI = {
    background: '#0d1117',
    foreground: '#e6edf3',
    card: '#161b22',
    sidebar: '#010409',
    selected: 'rgba(110,118,129,0.4)',
    hover: 'rgba(110,118,129,0.1)',
    muted: '#7d8590',
    primary: '#238636',
    primaryText: '#ffffff',
    border: '#30363d',
    input: '#30363d',
    destructive: '#f85149',
}

export const themes: Theme[] = [
    {
        id: 'gruvbox-dark-soft',
        name: 'Gruvbox Dark Soft',
        appearance: 'dark',
        ui: gruvboxDarkSoft,
        terminal: terminal(gruvboxDarkSoft, ...gruvboxDarkAnsi, '#83a5983d', '#ebdbb2'),
    },
    {
        id: 'gruvbox-dark',
        name: 'Gruvbox Dark',
        appearance: 'dark',
        ui: gruvboxDark,
        terminal: terminal(gruvboxDark, ...gruvboxDarkAnsi, '#83a5983d', '#ebdbb2'),
    },
    {
        id: 'dracula',
        name: 'Dracula',
        appearance: 'dark',
        ui: dracula,
        terminal: terminal(
            dracula,
            ['#21222c', '#ff5555', '#50fa7b', '#f1fa8c', '#bd93f9', '#ff79c6', '#8be9fd', '#f8f8f2'],
            ['#6272a4', '#ff6e6e', '#69ff94', '#ffffa5', '#d6acff', '#ff92df', '#a4ffff', '#ffffff'],
            '#44475a',
        ),
    },
    {
        id: 'github-dark',
        name: 'GitHub Dark',
        appearance: 'dark',
        ui: githubDark,
        terminal: terminal(
            githubDark,
            ['#484f58', '#ff7b72', '#3fb950', '#d29922', '#58a6ff', '#bc8cff', '#39c5cf', '#b1bac4'],
            ['#6e7681', '#ffa198', '#56d364', '#e3b341', '#79c0ff', '#d2a8ff', '#56d4dd', '#ffffff'],
            'rgba(56,139,253,0.4)',
        ),
    },
    {
        id: 'gruvbox-light-soft',
        name: 'Gruvbox Light Soft',
        appearance: 'light',
        ui: gruvboxLightSoft,
        terminal: terminal(gruvboxLightSoft, ...gruvboxLightAnsi, '#0b66783d'),
    },
    {
        id: 'gruvbox-light',
        name: 'Gruvbox Light',
        appearance: 'light',
        ui: gruvboxLight,
        terminal: terminal(gruvboxLight, ...gruvboxLightAnsi, '#0b66783d'),
    },
    {
        id: 'noctis-lux',
        name: 'Noctis Lux',
        appearance: 'light',
        ui: noctisLux,
        terminal: terminal(
            noctisLux,
            ['#003b42', '#e34e1c', '#00b368', '#f49725', '#0094f0', '#ff5792', '#00bdd6', '#8ca6a6'],
            ['#004d57', '#ff4000', '#00d17a', '#ff8c00', '#0fa3ff', '#ff6b9f', '#00cbe6', '#bbc3c4'],
            '#ade2eb77',
        ),
    },
    {
        id: 'github-light',
        name: 'GitHub Light',
        appearance: 'light',
        ui: githubLight,
        terminal: terminal(
            githubLight,
            ['#24292f', '#cf222e', '#116329', '#4d2d00', '#0969da', '#8250df', '#1b7c83', '#6e7781'],
            ['#57606a', '#a40e26', '#1a7f37', '#633c01', '#218bff', '#a475f9', '#3192aa', '#8c959f'],
            'rgba(84,174,255,0.4)',
        ),
    },
]

export type Mode = 'system' | Appearance

export type ThemeSettings = {
    mode: Mode
    light: string
    dark: string
}

const defaults: ThemeSettings = {mode: 'system', light: 'gruvbox-light-soft', dark: 'gruvbox-dark-soft'}
const storageKey = 'agentctl.theme'
const query = window.matchMedia('(prefers-color-scheme: dark)')

function load(): ThemeSettings {
    try {
        return {...defaults, ...JSON.parse(localStorage.getItem(storageKey) ?? '{}')}
    } catch {
        return defaults
    }
}

const byId = (id: string, appearance: Appearance) =>
    themes.find((t) => t.id === id && t.appearance === appearance) ?? themes.find((t) => t.id === defaults[appearance])!

// Overrides the fallback tokens in index.css.
function apply(theme: Theme) {
    const {ui} = theme
    const vars: Record<string, string> = {
        background: ui.background,
        foreground: ui.foreground,
        card: ui.card,
        'card-foreground': ui.foreground,
        popover: ui.card,
        'popover-foreground': ui.foreground,
        primary: ui.primary,
        'primary-foreground': ui.primaryText,
        secondary: ui.card,
        'secondary-foreground': ui.foreground,
        muted: ui.hover,
        'muted-foreground': ui.muted,
        accent: ui.selected,
        'accent-foreground': ui.foreground,
        destructive: ui.destructive,
        border: ui.border,
        input: ui.input,
        ring: ui.primary,
        sidebar: ui.sidebar,
        'sidebar-foreground': ui.foreground,
        'sidebar-primary': ui.primary,
        'sidebar-primary-foreground': ui.primaryText,
        'sidebar-accent': ui.selected,
        'sidebar-accent-foreground': ui.foreground,
        'sidebar-border': ui.border,
        'sidebar-ring': ui.primary,
    }
    const root = document.documentElement
    for (const [key, value] of Object.entries(vars)) root.style.setProperty('--' + key, value)
    root.classList.toggle('dark', theme.appearance === 'dark')
    root.style.setProperty('color-scheme', theme.appearance)
    // Shown behind the webview while the window resizes.
    const [r, g, b] = [1, 3, 5].map((i) => parseInt(ui.background.slice(i, i + 2), 16))
    WindowSetBackgroundColour(r, g, b, 255)
}

const resolve = (settings: ThemeSettings, systemDark: boolean) => {
    const appearance: Appearance = settings.mode === 'system' ? (systemDark ? 'dark' : 'light') : settings.mode
    return byId(settings[appearance], appearance)
}

// Before React renders, so the first paint already has the saved theme.
apply(resolve(load(), query.matches))

export function useTheme() {
    const [settings, setSettings] = useState(load)
    const [systemDark, setSystemDark] = useState(query.matches)

    useEffect(() => {
        const onChange = (e: MediaQueryListEvent) => setSystemDark(e.matches)
        query.addEventListener('change', onChange)
        return () => query.removeEventListener('change', onChange)
    }, [])

    const theme = resolve(settings, systemDark)

    useLayoutEffect(() => apply(theme), [theme])
    useEffect(() => {
        try {
            localStorage.setItem(storageKey, JSON.stringify(settings))
        } catch {
            // Not persisted; the choice still applies for this session.
        }
    }, [settings])

    return {theme, settings, setSettings}
}

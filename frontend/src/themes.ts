import {useEffect, useLayoutEffect, useState} from 'react'
import type {ITheme} from '@xterm/xterm'
import {WindowSetBackgroundColour} from '../wailsjs/runtime/runtime'

export type Appearance = 'light' | 'dark'

type UI = {
    bg: string       // main area and terminals
    panel: string    // sidebar
    bar: string      // tab bar
    border: string
    text: string
    muted: string
    accent: string   // focus and links
    mark: string     // active tab indicator
    hover: string
    active: string
    primary: string
    primaryText: string
    ok: string
    err: string
}

export type Theme = {
    id: string
    name: string
    appearance: Appearance
    ui: UI
    terminal: ITheme
}

type Ansi = [string, string, string, string, string, string, string, string]

// Scrollbar colors come from the muted text color; ANSI order is black, red, green, yellow, blue, magenta, cyan, white.
function terminal(ui: UI, normal: Ansi, bright: Ansi, selection: string): ITheme {
    const names = ['black', 'red', 'green', 'yellow', 'blue', 'magenta', 'cyan', 'white'] as const
    const ansi = Object.fromEntries(names.flatMap((n, i) => [
        [n, normal[i]],
        ['bright' + n[0].toUpperCase() + n.slice(1), bright[i]],
    ]))
    return {
        background: ui.bg,
        foreground: ui.text,
        cursor: ui.text,
        cursorAccent: ui.bg,
        selectionBackground: selection,
        scrollbarSliderBackground: ui.muted + '33',
        scrollbarSliderHoverBackground: ui.muted + '66',
        scrollbarSliderActiveBackground: ui.muted + '88',
        overviewRulerBorder: ui.bg,
        ...ansi,
    }
}

// Palettes from draculatheme.com/spec, liviuschera/noctis (lux.json), and
// primer/github-vscode-theme with @primer/primitives 7.10.0.
const dracula: UI = {
    bg: '#282a36', panel: '#21222c', bar: '#191a21', border: '#191a21',
    text: '#f8f8f2', muted: '#6272a4', accent: '#bd93f9', mark: '#ff79c6',
    hover: '#44475a75', active: '#44475a', primary: '#bd93f9', primaryText: '#282a36',
    ok: '#50fa7b', err: '#ff5555',
}

const noctisLux: UI = {
    bg: '#fef8ec', panel: '#f9f1e1', bar: '#f0e9d6', border: '#e6d7b2',
    text: '#005661', muted: '#888477', accent: '#0099ad', mark: '#00c6e0',
    hover: '#0099ad21', active: '#d5eef1', primary: '#009999', primaryText: '#f1f1f1',
    ok: '#00b368', err: '#e34e1c',
}

const githubLight: UI = {
    bg: '#ffffff', panel: '#f6f8fa', bar: '#f6f8fa', border: '#d0d7de',
    text: '#1f2328', muted: '#656d76', accent: '#0969da', mark: '#fd8c73',
    hover: 'rgba(234,238,242,0.5)', active: 'rgba(175,184,193,0.2)', primary: '#1f883d', primaryText: '#ffffff',
    ok: '#1a7f37', err: '#cf222e',
}

const githubDark: UI = {
    bg: '#0d1117', panel: '#010409', bar: '#010409', border: '#30363d',
    text: '#e6edf3', muted: '#7d8590', accent: '#2f81f7', mark: '#f78166',
    hover: 'rgba(110,118,129,0.1)', active: 'rgba(110,118,129,0.4)', primary: '#238636', primaryText: '#ffffff',
    ok: '#3fb950', err: '#f85149',
}

export const themes: Theme[] = [
    {
        id: 'dracula', name: 'Dracula', appearance: 'dark', ui: dracula,
        terminal: terminal(dracula,
            ['#21222c', '#ff5555', '#50fa7b', '#f1fa8c', '#bd93f9', '#ff79c6', '#8be9fd', '#f8f8f2'],
            ['#6272a4', '#ff6e6e', '#69ff94', '#ffffa5', '#d6acff', '#ff92df', '#a4ffff', '#ffffff'],
            '#44475a'),
    },
    {
        id: 'github-dark', name: 'GitHub Dark', appearance: 'dark', ui: githubDark,
        terminal: terminal(githubDark,
            ['#484f58', '#ff7b72', '#3fb950', '#d29922', '#58a6ff', '#bc8cff', '#39c5cf', '#b1bac4'],
            ['#6e7681', '#ffa198', '#56d364', '#e3b341', '#79c0ff', '#d2a8ff', '#56d4dd', '#ffffff'],
            'rgba(56,139,253,0.4)'),
    },
    {
        id: 'noctis-lux', name: 'Noctis Lux', appearance: 'light', ui: noctisLux,
        terminal: terminal(noctisLux,
            ['#003b42', '#e34e1c', '#00b368', '#f49725', '#0094f0', '#ff5792', '#00bdd6', '#8ca6a6'],
            ['#004d57', '#ff4000', '#00d17a', '#ff8c00', '#0fa3ff', '#ff6b9f', '#00cbe6', '#bbc3c4'],
            '#ade2eb77'),
    },
    {
        id: 'github-light', name: 'GitHub Light', appearance: 'light', ui: githubLight,
        terminal: terminal(githubLight,
            ['#24292f', '#cf222e', '#116329', '#4d2d00', '#0969da', '#8250df', '#1b7c83', '#6e7781'],
            ['#57606a', '#a40e26', '#1a7f37', '#633c01', '#218bff', '#a475f9', '#3192aa', '#8c959f'],
            'rgba(84,174,255,0.4)'),
    },
]

export type Mode = 'system' | Appearance

export type ThemeSettings = {
    mode: Mode
    light: string
    dark: string
}

const defaults: ThemeSettings = {mode: 'system', light: 'noctis-lux', dark: 'dracula'}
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
    themes.find((t) => t.id === id && t.appearance === appearance) ??
    themes.find((t) => t.id === defaults[appearance])!

const cssVar = (key: string) => '--' + key.replace(/[A-Z]/g, (c) => '-' + c.toLowerCase())

function apply(theme: Theme) {
    const root = document.documentElement.style
    for (const [key, value] of Object.entries(theme.ui)) root.setProperty(cssVar(key), value)
    root.setProperty('color-scheme', theme.appearance)
    // Shown behind the webview while the window resizes.
    const [r, g, b] = [1, 3, 5].map((i) => parseInt(theme.ui.bg.slice(i, i + 2), 16))
    WindowSetBackgroundColour(r, g, b, 255)
}

export function useTheme() {
    const [settings, setSettings] = useState(load)
    const [systemDark, setSystemDark] = useState(query.matches)

    useEffect(() => {
        const onChange = (e: MediaQueryListEvent) => setSystemDark(e.matches)
        query.addEventListener('change', onChange)
        return () => query.removeEventListener('change', onChange)
    }, [])

    const appearance: Appearance = settings.mode === 'system' ? (systemDark ? 'dark' : 'light') : settings.mode
    const theme = byId(settings[appearance], appearance)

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

import {ClipboardAddon, type ClipboardSelectionType} from '@xterm/addon-clipboard'
import {FitAddon} from '@xterm/addon-fit'
import {WebLinksAddon} from '@xterm/addon-web-links'
import {WebglAddon} from '@xterm/addon-webgl'
import {type ITheme, Terminal} from '@xterm/xterm'
import {useEffect, useRef} from 'react'
import {BrowserOpenURL, ClipboardSetText} from '../wailsjs/runtime/runtime'
import '@xterm/xterm/css/xterm.css'

// ⌘-click, since a plain click goes to TUIs with mouse mode on. xterm's default uses window.open, which Wails ignores.
// Only http(s): links come from programs in the sandbox, and other schemes can launch local apps.
const openLink = (e: MouseEvent, uri: string) => {
    if (!e.metaKey) return
    try {
        const {protocol} = new URL(uri)
        if (protocol === 'http:' || protocol === 'https:') BrowserOpenURL(uri)
    } catch {
        // not a URL
    }
}

type Props = {
    url: string
    active: boolean
    theme: ITheme
    onExit?: (code: number) => void
}

export function TerminalView({url, active, theme, onExit}: Props) {
    const ref = useRef<HTMLDivElement>(null)
    const fitRef = useRef<FitAddon | null>(null)
    const termRef = useRef<Terminal | null>(null)
    const onExitRef = useRef(onExit)
    onExitRef.current = onExit

    // biome-ignore lint/correctness/useExhaustiveDependencies: a theme change must not reconnect; the effect below applies it
    useEffect(() => {
        const el = ref.current!
        const term = new Terminal({
            fontFamily: '"JetBrainsMono Nerd Font", "JetBrains Mono", Menlo, monospace',
            fontSize: 12,
            cursorBlink: true,
            // Agent TUIs turn mouse mode on; Option-drag still selects text.
            macOptionClickForcesSelection: true,
            // OSC 8 hyperlinks; plain-text URLs go through WebLinksAddon.
            linkHandler: {activate: openLink},
            theme,
        })
        termRef.current = term
        const fit = new FitAddon()
        fitRef.current = fit
        term.loadAddon(fit)
        term.open(el)
        // WebGL draws block and box characters itself (customGlyphs), so they tile without gaps.
        const webgl = new WebglAddon()
        webgl.onContextLoss(() => webgl.dispose())
        term.loadAddon(webgl)
        term.loadAddon(new WebLinksAddon(openLink))
        // OSC 52 from programs in the sandbox copies. Wails writes the clipboard from Go, since the web API needs a user gesture.
        // Reads are refused so the sandbox can't see the host clipboard.
        term.loadAddon(
            new ClipboardAddon(undefined, {
                readText: () => '',
                writeText: (selection: ClipboardSelectionType, text: string) => {
                    // An empty selection ("52;;...") means the default, which xterm reports as ''.
                    const s = String(selection)
                    if (s === '' || s.includes('c') || s.includes('s')) ClipboardSetText(text).catch(() => {})
                },
            }),
        )

        let ws: WebSocket | null = null
        const enc = new TextEncoder()
        const send = (data: string | Uint8Array<ArrayBuffer>) => {
            if (ws?.readyState === WebSocket.OPEN) ws.send(data)
        }
        const sendSize = () => send(JSON.stringify({type: 'resize', cols: term.cols, rows: term.rows}))

        // Deferred so StrictMode's mount/unmount/mount doesn't open two sockets that race on the server.
        const connectTimer = setTimeout(() => {
            ws = new WebSocket(url)
            ws.binaryType = 'arraybuffer'
            ws.onopen = () => {
                fit.fit()
                sendSize()
            }
            ws.onmessage = (e) => {
                if (typeof e.data === 'string') {
                    const msg = JSON.parse(e.data)
                    if (msg.type === 'exit') onExitRef.current?.(msg.code)
                    return
                }
                term.write(new Uint8Array(e.data as ArrayBuffer))
            }
            ws.onclose = (e) => term.write(`\r\n\x1b[2m[${e.reason || 'disconnected'} (code ${e.code})]\x1b[0m\r\n`)
        }, 0)

        const subs = [
            term.onData((d) => send(enc.encode(d))),
            // Some mouse reports arrive as binary strings, one byte per char.
            term.onBinary((d) => send(Uint8Array.from(d, (c) => c.charCodeAt(0)))),
            term.onResize(sendSize),
        ]
        const ro = new ResizeObserver(([entry]) => {
            // Hidden tabs report zero size; fitting then would shrink the PTY.
            if (entry.contentRect.width > 0) fit.fit()
        })
        ro.observe(el)

        return () => {
            clearTimeout(connectTimer)
            ro.disconnect()
            for (const s of subs) s.dispose()
            ws?.close()
            term.dispose()
            fitRef.current = null
            termRef.current = null
        }
    }, [url])

    useEffect(() => {
        if (termRef.current) termRef.current.options.theme = theme
    }, [theme])

    useEffect(() => {
        if (active) fitRef.current?.fit()
    }, [active])

    return <div className="terminal-pane" ref={ref} style={{display: active ? 'block' : 'none'}} />
}

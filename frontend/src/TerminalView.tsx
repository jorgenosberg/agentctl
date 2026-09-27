import {useEffect, useRef} from 'react'
import {Terminal} from '@xterm/xterm'
import {FitAddon} from '@xterm/addon-fit'
import '@xterm/xterm/css/xterm.css'

type Props = {
    url: string
    active: boolean
}

export function TerminalView({url, active}: Props) {
    const ref = useRef<HTMLDivElement>(null)
    const fitRef = useRef<FitAddon | null>(null)

    useEffect(() => {
        const el = ref.current!
        const term = new Terminal({
            fontFamily: 'Menlo, Monaco, monospace',
            fontSize: 13,
            cursorBlink: true,
            theme: {background: '#18181b'},
        })
        const fit = new FitAddon()
        fitRef.current = fit
        term.loadAddon(fit)
        term.open(el)

        const ws = new WebSocket(url)
        ws.binaryType = 'arraybuffer'
        const enc = new TextEncoder()
        const send = (data: string | Uint8Array) => {
            if (ws.readyState === WebSocket.OPEN) ws.send(data)
        }
        const sendSize = () => send(JSON.stringify({type: 'resize', cols: term.cols, rows: term.rows}))

        ws.onopen = () => {
            fit.fit()
            sendSize()
        }
        ws.onmessage = (e) => term.write(new Uint8Array(e.data as ArrayBuffer))
        ws.onclose = (e) => term.write(`\r\n\x1b[2m[${e.reason || 'disconnected'}]\x1b[0m\r\n`)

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
            ro.disconnect()
            subs.forEach((s) => s.dispose())
            ws.close()
            term.dispose()
            fitRef.current = null
        }
    }, [url])

    useEffect(() => {
        if (active) fitRef.current?.fit()
    }, [active])

    return <div className="terminal" ref={ref} style={{display: active ? 'block' : 'none'}}/>
}

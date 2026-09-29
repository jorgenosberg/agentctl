import {useEffect, useRef} from 'react'

export type MenuItem = {
    label: string
    onClick: () => void
    danger?: boolean
    title?: string
}

type Props = {
    x: number
    y: number
    items: MenuItem[]
    onClose: () => void
}

export function Menu({x, y, items, onClose}: Props) {
    const ref = useRef<HTMLDivElement>(null)

    useEffect(() => {
        const down = (e: MouseEvent) => {
            if (!ref.current?.contains(e.target as Node)) onClose()
        }
        const key = (e: KeyboardEvent) => {
            if (e.key === 'Escape') onClose()
        }
        window.addEventListener('mousedown', down)
        window.addEventListener('keydown', key)
        window.addEventListener('blur', onClose)
        return () => {
            window.removeEventListener('mousedown', down)
            window.removeEventListener('keydown', key)
            window.removeEventListener('blur', onClose)
        }
    }, [onClose])

    // Keep it on screen when opened near the bottom or right edge.
    const style = {
        left: Math.min(x, window.innerWidth - 180),
        top: Math.min(y, window.innerHeight - items.length * 28 - 12),
    }

    return (
        <div ref={ref} className="menu" style={style} role="menu">
            {items.map((item) => (
                <button key={item.label} role="menuitem" title={item.title}
                        className={item.danger ? 'danger' : ''}
                        onClick={() => { onClose(); item.onClick() }}>
                    {item.label}
                </button>
            ))}
        </div>
    )
}

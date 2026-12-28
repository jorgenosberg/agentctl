import React from 'react'
import {createRoot} from 'react-dom/client'
import './index.css'
import './style.css'
import {TooltipProvider} from '@/components/ui/tooltip'
import {WindowToggleMaximise} from '../wailsjs/runtime/runtime'
import App from './App'

// The hidden title bar means macOS never sees the double-click, and Wails' drag regions only handle drags.
window.addEventListener('dblclick', (e) => {
    const target = e.target as Element
    if (getComputedStyle(target).getPropertyValue('--wails-draggable').trim() === 'drag') WindowToggleMaximise()
})

const container = document.getElementById('root')

const root = createRoot(container!)

root.render(
    <React.StrictMode>
        <TooltipProvider delayDuration={400}>
            <App />
        </TooltipProvider>
    </React.StrictMode>,
)

import React from 'react'
import {createRoot} from 'react-dom/client'
import './index.css'
import './style.css'
import {TooltipProvider} from '@/components/ui/tooltip'
import App from './App'

const container = document.getElementById('root')

const root = createRoot(container!)

root.render(
    <React.StrictMode>
        <TooltipProvider delayDuration={400}>
            <App />
        </TooltipProvider>
    </React.StrictMode>,
)

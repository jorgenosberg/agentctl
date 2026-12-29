import tailwindcss from '@tailwindcss/vite'
import react from '@vitejs/plugin-react'
import path from 'path'
import {defineConfig} from 'vite'

const wailsPort = Number(process.env.WAILS_VITE_PORT)

export default defineConfig({
    plugins: [react(), tailwindcss()],
    // `wails3 dev` picks the port and loads the page from it.
    server: wailsPort ? {port: wailsPort, strictPort: true} : {},
    resolve: {
        alias: {'@': path.resolve(__dirname, './src')},
    },
})

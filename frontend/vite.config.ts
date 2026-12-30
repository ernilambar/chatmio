import { readFileSync } from 'node:fs'
import { defineConfig } from 'vite'
import { svelte } from '@sveltejs/vite-plugin-svelte'
import tailwindcss from '@tailwindcss/vite'
import wails from '@wailsio/runtime/plugins/vite'

// build/config.yml is the single source of the app name; Vite exposes it as
// import.meta.env.VITE_APP_NAME and %VITE_APP_NAME% in index.html.
const wailsConfig = readFileSync(new URL('../build/config.yml', import.meta.url), 'utf8')
const productName = wailsConfig.match(/^\s*productName:\s*"?([^"\n]+)"?\s*$/m)?.[1]?.trim()
if (!productName) {
  throw new Error('build/config.yml must define info.productName')
}
process.env.VITE_APP_NAME = productName

export default defineConfig({
  server: {
    port: Number(process.env.WAILS_VITE_PORT) || 9245,
    strictPort: true
  },
  plugins: [tailwindcss(), svelte(), wails('./bindings')]
})

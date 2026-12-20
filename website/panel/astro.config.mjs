import { defineConfig } from 'astro/config'

export default defineConfig({
  outDir: '../../internal/cli/panel',
  build: { inlineStylesheets: 'never' },
  vite: { build: { assetsInlineLimit: 0 } },
})

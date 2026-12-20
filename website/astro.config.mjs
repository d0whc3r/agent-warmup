import { defineConfig } from 'astro/config'
import starlight from '@astrojs/starlight'

export default defineConfig({
  site: 'https://d0whc3r.github.io',
  base: '/agent-warmup',
  trailingSlash: 'always',
  integrations: [
    starlight({
      title: 'agent-warmup',
      logo: { src: './public/mark.svg' },
      favicon: '/icon.svg',
      customCss: ['./src/styles.css'],
      social: [{ icon: 'github', label: 'GitHub', href: 'https://github.com/d0whc3r/agent-warmup' }],
      sidebar: [
        { label: 'Get started', items: ['install', 'terminal', 'web', 'providers'] },
        { label: 'Run and configure', items: ['scheduling', 'configuration', 'commands', 'troubleshooting'] },
        { label: 'Contribute', items: ['architecture', 'development'] },
      ],
    }),
  ],
})

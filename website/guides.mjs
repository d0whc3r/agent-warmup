import { cp, mkdir, readFile, readdir, writeFile, unlink } from 'node:fs/promises'

// GitHub needs the H1 and local contents list. Starlight generates both.
const output = 'src/content/docs'
await mkdir(output, { recursive: true })
await cp('../docs/screens', `${output}/screens`, { recursive: true })
const guides = (await readdir('../docs')).filter(name => name.endsWith('.md'))
for (const name of await readdir(output)) {
  if (name.endsWith('.md') && !guides.includes(name)) await unlink(`${output}/${name}`)
}
for (const name of guides) {
  const source = await readFile(`../docs/${name}`, 'utf8')
  const [, title] = source.match(/^# (.+)/)
  const guide = source
    .replace(/^# .+/, `---\ntitle: ${JSON.stringify(title)}\n---`)
    .replace(/^## Contents\n[\s\S]*?(?=^## )/m, '')
    .replace(/\]\(([\w-]+)\.md(?=[#)])/g, '](../$1/')
  await writeFile(`${output}/${name}`, guide)
}

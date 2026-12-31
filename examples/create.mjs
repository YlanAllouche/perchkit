// Copy just the starter sources. Never copy local .env files, dist or node_modules.
import { mkdir, readFile, writeFile } from 'node:fs/promises'
import { dirname, join } from 'node:path'

const templates = {
  invite: ['perchkit.json', 'api/index.mjs', 'public/index.html', 'public/invite.css', 'public/invite.js'],
  blog: ['perchkit.json', 'api/index.mjs', 'public/index.html', 'public/journal.css', 'public/journal.js', 'public/markdown.js'],
  birthday: ['perchkit.json', 'api/index.mjs', 'public/index.html', 'public/party.css', 'public/party.js'],
  react: ['perchkit.json', 'index.html', 'api/index.ts', 'src/main.tsx', 'src/style.css', 'package.json',
    'package-lock.json', 'tsconfig.json', '.gitignore'],
}

const [template, destination, ...extra] = process.argv.slice(2)
if (!Object.hasOwn(templates, template) || !destination || extra.length) {
  console.error('Usage: node examples/create.mjs <invite|blog|birthday|react> <new-directory>')
  process.exit(1)
}

try {
  await mkdir(destination)
} catch (error) {
  if (error.code !== 'EEXIST') throw error
  console.error('Choose a new directory. Nothing was overwritten.')
  process.exit(1)
}

async function write(path, text) {
  const file = join(destination, path)
  await mkdir(dirname(file), { recursive: true })
  await writeFile(file, text, { flag: 'wx' })
}
for (const file of templates[template]) {
  const text = await readFile(new URL('./' + template + '/' + file, import.meta.url), 'utf8')
  await write(file, text.replaceAll('../../../sdk/', '../sdk/'))
}
const helpers = template === 'react' ? ['client.mjs', 'client.d.mts'] : ['server.mjs']
for (const file of helpers) {
  await write('sdk/' + file, await readFile(new URL('../sdk/' + file, import.meta.url)))
}
console.log('Created', destination)

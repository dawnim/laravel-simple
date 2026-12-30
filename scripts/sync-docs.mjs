// Read the documentation bundled with the exact module used by the application.
import { execFileSync } from 'node:child_process'
import { cpSync, existsSync, readFileSync, readdirSync, writeFileSync } from 'node:fs'
import { join } from 'node:path'
import { fileURLToPath } from 'node:url'

process.chdir(fileURLToPath(new URL('..', import.meta.url)))
const { Dir, Version } = JSON.parse(
  execFileSync('go', ['mod', 'download', '-json', 'go.laravel.com'], { encoding: 'utf8' })
)
const check = process.argv.includes('--check')
const source = join(Dir, 'docs')
const en = 'docs/en/laravel-go'
const zh = 'docs/laravel-go'
const changes = []
const guides = readFileSync(join(source, 'documentation.md'), 'utf8')
const missing = []
for (const file of readdirSync(source, { recursive: true })) {
  if (file === 'documentation.md' || file === 'images') continue
  const to = join(en, file)
  const from = join(source, file)
  if (!existsSync(to) || !readFileSync(from).equals(readFileSync(to))) {
    changes.push(file)
    if (!check) cpSync(from, to)
  }
  const translation = join(zh, file)
  if (!existsSync(translation)) {
    missing.push(file)
  } else if (file.endsWith('.md')) {
    const text = readFileSync(translation, 'utf8')
    const original = readFileSync(from, 'utf8')
    for (const [, anchor] of original.matchAll(/<a name="([^"]+)"/g)) {
      if (!text.includes('<a name="' + anchor + '"')) missing.push(file + '#' + anchor)
    }
    if (original.match(/^```[^\n]*\n[\s\S]*?^```/gm)?.some((block) => !text.includes(block))) {
      missing.push(file + ' → code examples')
    }
  }
}
for (const folder of [en, zh]) {
  const index = join(folder, 'index.md')
  const text = readFileSync(index, 'utf8')
  for (const [, target] of guides.matchAll(/\]\(([\w-]+\.md)\)/g)) {
    if (!text.includes('(' + target + ')')) missing.push(index + ' → ' + target)
  }
  const updated = text.replace(/v\d+\.\d+\.\d+/g, Version)
  if (updated !== text) {
    changes.push(index)
    if (!check) writeFileSync(index, updated)
  }
}
console.log(Version, changes.length, 'changed')
for (const file of changes) console.log(file)
for (const file of missing) console.error('Missing translation or navigation:', file)
if (missing.length || (check && changes.length)) process.exitCode = 1

// 发布前从构建清单生成 rsync 文件列表，发布成功后只清理构建目录中的旧资源。
import { existsSync, lstatSync, readFileSync, readdirSync, realpathSync, renameSync, unlinkSync, writeFileSync } from 'node:fs'
import { dirname, join } from 'node:path'

const [kind, source, history] = process.argv.slice(2)
if (!['build', 'docs'].includes(kind)) throw new Error('未知的构建类型')
const dest = 'public/' + kind
const read = file => JSON.parse(readFileSync(file, 'utf8'))
const manifest = read(join(source, 'manifest.json'))
const files = new Set()
if (kind === 'build') {
  const required = new Set(['admin/src/main.ts', 'resources/js/main.ts', 'resources/js/style.css'])
  for (const { file, css = [], assets = [], imports = [], dynamicImports = [] } of Object.values(manifest)) {
    for (const key of [...imports, ...dynamicImports]) required.add(key)
    for (const path of [file, ...css, ...assets]) files.add(path)
  }
  for (const key of required) {
    if (!manifest[key]?.file) throw new Error('前端入口或依赖缺失：' + key)
  }
} else {
  if (manifest.base !== '/') throw new Error('独立文档站要求 DOCS_BASE=/')
  for (const path of Object.keys(manifest.files)) files.add(path)
  for (const path of ['index.html', 'en/index.html', 'hashmap.json', 'create/index.html', 'install.md', 'en/install.md']) {
    if (!files.has(path)) throw new Error('文档入口缺失：' + path)
  }
  if (!readFileSync(join(source, 'create/index.html'), 'utf8').includes('name="go-import" content="docs.tealisle.com/create git https://github.com/dawnim/laravel-go-server create"')) {
    throw new Error('文档缺少创建命令的 go-import 标记')
  }
}
const root = realpathSync(source)
const dirs = new Set(['public', dest, dest + '/assets', dest + '/assets/chunks'])
for (const path of files) {
  if (!/^[^/.][^/]*(\/[^/.][^/]*)*$/.test(path) || /[\r\n]/.test(path) || path === 'manifest.json' || (kind === 'build' && !path.startsWith('assets/'))) {
    throw new Error('构建路径无效：' + path)
  }
  const file = join(root, path)
  const stat = lstatSync(file)
  if (!stat.isFile() || realpathSync(file) !== file || (kind === 'docs' ? stat.size !== manifest.files[path] : !stat.size)) {
    throw new Error('构建文件不完整：' + path)
  }
  for (let dir = dirname(join(dest, path)); !dirs.has(dir); dir = dirname(dir)) dirs.add(dir)
}
for (const dir of dirs) {
  if (lstatSync(dir, { throwIfNoEntry: false })?.isSymbolicLink()) throw new Error('发布目录不能是符号链接：' + dir)
}

const current = [...files].filter(path => path.startsWith('assets/')).sort()
if (!current.length) throw new Error('缺少静态资源')
if (!history) {
  if (existsSync(dest) && root === realpathSync(dest)) throw new Error('请从独立目录上传构建产物')
  process.stdout.write([...files].join('\n') + '\n')
} else {
  // 重发同一版本不挤掉上一版。宽限期从第一次发现失去引用开始，与文件时间无关。
  const state = existsSync(history) ? read(history) : { current: [], previous: [], unused: {} }
  const previous = new Set(current.join('\n') === state.current.join('\n') ? state.previous : state.current)
  const candidates = new Set([...state.current, ...Object.keys(state.unused)])
  // 首次发布只接管与本次构建同名、哈希不同的旧资源。后续只认发布清单。
  if (!state.current.length) {
    const stem = path => path.replace(/(?:[-.][\w-]{8})+(?=(?:\.lean)?\.\w+$)/, '')
    const known = new Set(current.map(stem))
    for (const dir of ['assets', 'assets/chunks']) {
      if (!existsSync(join(dest, dir))) continue
      for (const name of readdirSync(join(dest, dir))) {
        const path = join(dir, name)
        if (path !== stem(path) && known.has(stem(path))) candidates.add(path)
      }
    }
  }
  const unused = {}
  const now = Date.now()
  let removed = 0
  for (const path of candidates) {
    if (files.has(path) || !/^assets\/(?:chunks\/)?[^/]+$/.test(path)) continue
    if (!lstatSync(join(dest, path), { throwIfNoEntry: false })?.isFile()) continue
    const since = state.unused[path] ?? now
    if (previous.has(path) || now - since < 48 * 3600_000) unused[path] = since
    else {
      unlinkSync(join(dest, path))
      removed++
    }
  }
  writeFileSync(history + '.tmp', JSON.stringify({ current, previous: [...previous], unused }))
  renameSync(history + '.tmp', history)
  console.log(dest + ' 已清理 ' + removed + ' 个旧资源')
}

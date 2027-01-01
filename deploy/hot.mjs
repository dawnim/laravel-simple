import { createHash, verify } from 'node:crypto'
import {
  chmodSync,
  existsSync,
  lstatSync,
  mkdirSync,
  mkdtempSync,
  readFileSync,
  readdirSync,
  renameSync,
  rmSync,
  unlinkSync,
  writeFileSync
} from 'node:fs'
import { join } from 'node:path'

const [source, action] = process.argv.slice(2)
const dest = 'public/updates'
const entry = join(dest, 'manifest.json')
const { site, version, native, sha256, notes, signature } = JSON.parse(
  readFileSync(join(source, 'manifest.json'))
)
const compare = (a, b) => a.localeCompare(b, 'en', { numeric: true })
const semver = /^(0|[1-9]\d*)\.(0|[1-9]\d*)\.(0|[1-9]\d*)$/
if (!semver.test(version) || !semver.test(native) || compare(version, native) <= 0) {
  throw new Error('热更新版本必须高于原生版本')
}
const gradle = readFileSync('mobile/android/app/build.gradle', 'utf8')
if (native !== gradle.match(/versionName\s+"([^"]+)"/)?.[1])
  throw new Error('热更新与当前原生版本不兼容')
const key = readFileSync('mobile/keys/public.pem')
const message = Buffer.from(JSON.stringify([site, native, version, sha256, notes]))
if (!verify('sha256', message, key, Buffer.from(signature, 'base64')))
  throw new Error('热更新签名无效')
const file = version + '.zip'
const zip = readFileSync(join(source, file))
if (createHash('sha256').update(zip).digest('hex') !== sha256)
  throw new Error('热更新资源包校验失败')

if (['public', dest].some((dir) => lstatSync(dir, { throwIfNoEntry: false })?.isSymbolicLink())) {
  throw new Error('热更新发布目录不能是符号链接')
}
if (existsSync(entry)) {
  const current = JSON.parse(readFileSync(entry))
  if (
    compare(version, current.version) < 0 ||
    (version === current.version && sha256 !== current.sha256)
  ) {
    throw new Error('请使用新的热更新版本号')
  }
}
if (action === '--check') process.exit()

// 只发布刚才验签的内容。临时文件同盘，先换包，再换清单。
if (mkdirSync(dest, { recursive: true })) chmodSync(dest, 0o755)
const temp = mkdtempSync(join(dest, '.hot-'))
try {
  const manifest = JSON.stringify({ site, version, native, sha256, notes, signature, size: zip.length })
  for (const [name, data] of [
    [file, zip],
    ['manifest.json', manifest]
  ]) {
    const path = join(temp, name)
    writeFileSync(path, data)
    chmodSync(path, 0o644)
    renameSync(path, join(dest, name))
  }
} finally {
  rmSync(temp, { recursive: true, force: true })
}
const older = readdirSync(dest).filter(
  (name) => /^\d+\.\d+\.\d+\.zip$/.test(name) && compare(name, file) < 0
)
for (const name of older.sort(compare).slice(0, -2)) unlinkSync(join(dest, name))
console.log('已发布 App 热更新 v' + version)

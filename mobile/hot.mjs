import { createHash, createPublicKey, generateKeyPairSync, sign } from 'node:crypto'
import { existsSync, mkdirSync, readFileSync, writeFileSync } from 'node:fs'
import { zipSync } from 'fflate'
import { build, loadEnv } from 'vite'

const secret = 'keys/private.pem'
const pub = 'keys/public.pem'
if (process.argv[2] === 'keys') {
  if (existsSync(secret) || existsSync(pub)) throw new Error('热更新密钥已存在，请勿覆盖')
  const { privateKey, publicKey } = generateKeyPairSync('rsa', { modulusLength: 2048 })
  mkdirSync('keys', { recursive: true, mode: 0o700 })
  writeFileSync(secret, privateKey.export({ type: 'pkcs8', format: 'pem' }), {
    flag: 'wx',
    mode: 0o600
  })
  writeFileSync(pub, publicKey.export({ type: 'spki', format: 'pem' }), { flag: 'wx' })
  console.log('已生成 mobile/keys/，请妥善保存私钥')
  process.exit()
}

const { HOT_VERSION: version, HOT_NOTES: notes = '' } = process.env
const native = readFileSync('android/app/build.gradle', 'utf8').match(/versionName "([^"]+)"/)[1]
const ios = readFileSync('ios/App/App.xcodeproj/project.pbxproj', 'utf8')
const versions = new Set(Array.from(ios.matchAll(/MARKETING_VERSION = (.+?);/g), (m) => m[1]))
if (versions.size !== 1 || !versions.has(native)) throw new Error('请先统一 iOS 和 Android 版本')
if (
  !/^(0|[1-9]\d*)\.(0|[1-9]\d*)\.(0|[1-9]\d*)$/.test(version) ||
  version.localeCompare(native, 'en', { numeric: true }) <= 0
)
  throw new Error('请指定高于 App ' + native + ' 的 HOT_VERSION，例如 1.0.8')

const key = readFileSync(secret)
if (!createPublicKey(key).equals(createPublicKey(readFileSync(pub))))
  throw new Error('热更新密钥不匹配')
const { output } = await build({ build: { write: false } })
const site = new URL(loadEnv('production', process.cwd()).VITE_SITE_URL).origin
const files = {}
for (const file of output.sort((a, b) => a.fileName.localeCompare(b.fileName, 'en'))) {
  const data = file.type === 'chunk' ? file.code : file.source
  files[file.fileName] = typeof data === 'string' ? Buffer.from(data) : data
}
// 固定时间，重复构建同一份资源时校验值不变。
const zip = zipSync(files, { mtime: new Date(2000, 0, 1) })
const sha256 = createHash('sha256').update(zip).digest('hex')
const message = Buffer.from(JSON.stringify([site, native, version, sha256, notes]))
const signature = sign('sha256', message, key).toString('base64')
const out = 'build/hot'
mkdirSync(out, { recursive: true })
writeFileSync(out + '/' + version + '.zip', zip)
writeFileSync(
  out + '/manifest.json',
  JSON.stringify({ site, native, version, sha256, notes, signature })
)
console.log('已生成 mobile/build/hot/' + version + '.zip')

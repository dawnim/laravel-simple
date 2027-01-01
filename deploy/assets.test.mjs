import assert from 'node:assert/strict'
import { spawnSync } from 'node:child_process'
import { createHash, generateKeyPairSync, sign } from 'node:crypto'
import { existsSync, mkdirSync, mkdtempSync, readFileSync, rmSync, symlinkSync, writeFileSync } from 'node:fs'
import { tmpdir } from 'node:os'
import { join } from 'node:path'
import test from 'node:test'
import { fileURLToPath } from 'node:url'

const script = fileURLToPath(new URL('./assets.mjs', import.meta.url))

test('热更新只发布签名匹配的兼容版本，保留最近三份资源', t => {
  const hot = fileURLToPath(new URL('./hot.mjs', import.meta.url))
  const cwd = mkdtempSync(join(tmpdir(), 'tealisle-hot-'))
  t.after(() => rmSync(cwd, { recursive: true, force: true }))
  const source = join(cwd, 'prebuilt')
  const dest = join(cwd, 'public/updates')
  const entry = join(dest, 'manifest.json')
  const { publicKey, privateKey } = generateKeyPairSync('rsa', { modulusLength: 2048 })
  for (const dir of ['mobile/keys', 'mobile/android/app', 'prebuilt']) mkdirSync(join(cwd, dir), { recursive: true })
  writeFileSync(join(cwd, 'mobile/keys/public.pem'), publicKey.export({ type: 'spki', format: 'pem' }))
  writeFileSync(join(cwd, 'mobile/android/app/build.gradle'), 'versionName "1.0.7"')
  const site = 'https://tealisle.com'
  const publish = (version, { native = '1.0.7', body = version, damaged, edited, check } = {}) => {
    const sha256 = createHash('sha256').update(body).digest('hex')
    const data = Buffer.from(JSON.stringify([site, native, version, sha256, '更新']))
    const signature = sign('sha256', data, privateKey).toString('base64')
    writeFileSync(join(source, version + '.zip'), damaged ? 'bad' : body)
    writeFileSync(join(source, 'manifest.json'), JSON.stringify({
      site, version, native, sha256, notes: edited ? '篡改' : '更新', signature
    }))
    return spawnSync(process.execPath, [hot, source, ...(check ? ['--check'] : [])], { cwd, encoding: 'utf8' })
  }
  assert.equal(publish('1.0.8', { check: true }).status, 0)
  assert.ok(!existsSync(entry))
  for (const version of ['1.0.8', '1.0.9', '1.0.10', '1.0.11', '1.0.11']) {
    const result = publish(version)
    assert.equal(result.status, 0, result.stderr)
  }
  assert.ok(!existsSync(join(dest, '1.0.8.zip')))
  for (const version of ['1.0.9', '1.0.10', '1.0.11']) {
    assert.equal(readFileSync(join(dest, version + '.zip'), 'utf8'), version)
  }
  assert.notEqual(publish('1.0.10').status, 0)
  assert.notEqual(publish('1.0.11', { body: '内容变化' }).status, 0)
  for (const options of [{ native: '1.0.6' }, { damaged: true }, { edited: true }]) {
    assert.notEqual(publish('1.0.12', options).status, 0)
  }
  assert.equal(JSON.parse(readFileSync(entry)).version, '1.0.11')
  assert.equal(JSON.parse(readFileSync(entry)).size, Buffer.byteLength('1.0.11'))
  assert.equal(readFileSync(join(dest, '1.0.11.zip'), 'utf8'), '1.0.11')
  assert.ok(!existsSync(join(dest, '1.0.12.zip')))
})

test('发布前拒绝空入口和缺少静态或动态依赖的构建包', t => {
  const cwd = mkdtempSync(join(tmpdir(), 'tealisle-prebuilt-'))
  t.after(() => rmSync(cwd, { recursive: true, force: true }))
  mkdirSync(join(cwd, 'assets'))
  const file = 'assets/main-11111111.js'
  const check = entry => {
    writeFileSync(join(cwd, 'manifest.json'), JSON.stringify({
      'admin/src/main.ts': { file }, 'resources/js/main.ts': entry, 'resources/js/style.css': { file }
    }))
    return spawnSync(process.execPath, [script, 'build', cwd], { cwd, encoding: 'utf8' })
  }
  writeFileSync(join(cwd, file), '')
  assert.notEqual(check({ file }).status, 0)
  writeFileSync(join(cwd, file), 'main')
  for (const key of ['imports', 'dynamicImports']) {
    assert.notEqual(check({ file, [key]: ['missing'] }).status, 0)
  }
  const valid = check({ file })
  assert.equal(valid.status, 0, valid.stderr)
  assert.equal(valid.stdout, file + '\n')
})

test('仅清理超过宽限期、当前和上一版都未引用的构建资源', t => {
  const cwd = mkdtempSync(join(tmpdir(), 'tealisle-deploy-'))
  t.after(() => rmSync(cwd, { recursive: true, force: true }))
  const build = join(cwd, 'public/build')
  const assets = join(build, 'assets')
  const history = join(cwd, 'build.json')
  mkdirSync(assets, { recursive: true })
  for (const name of ['main-00000000.js', 'manual-20260101.js']) {
    writeFileSync(join(assets, name), name)
  }
  const publish = hash => {
    const entry = { file: 'assets/main-' + hash + '.js' }
    writeFileSync(join(build, 'manifest.json'), JSON.stringify({
      'admin/src/main.ts': entry, 'resources/js/main.ts': entry, 'resources/js/style.css': entry
    }))
    return spawnSync(process.execPath, [script, 'build', build, history], { cwd, encoding: 'utf8' })
  }

  for (const hash of ['11111111', '22222222']) {
    writeFileSync(join(assets, 'main-' + hash + '.js'), hash)
    const result = publish(hash)
    assert.equal(result.status, 0, result.stderr)
  }
  const state = JSON.parse(readFileSync(history))
  assert.deepEqual(state.previous, ['assets/main-11111111.js'])
  assert.ok(existsSync(join(assets, 'main-00000000.js')))
  for (const name in state.unused) state.unused[name] = 0
  writeFileSync(history, JSON.stringify(state))
  assert.equal(publish('22222222').status, 0)
  assert.ok(!existsSync(join(assets, 'main-00000000.js')))
  assert.ok(existsSync(join(assets, 'main-11111111.js')))
  writeFileSync(join(assets, 'main-33333333.js'), 'new')
  assert.equal(publish('33333333').status, 0)
  assert.ok(!existsSync(join(assets, 'main-11111111.js')))
  for (const name of ['main-22222222.js', 'main-33333333.js', 'manual-20260101.js']) {
    assert.ok(existsSync(join(assets, name)))
  }

  const saved = readFileSync(history, 'utf8')
  assert.notEqual(publish('missing0').status, 0)
  symlinkSync(cwd, join(assets, 'chunks'), 'dir')
  assert.notEqual(publish('33333333').status, 0)
  assert.equal(readFileSync(history, 'utf8'), saved)
})

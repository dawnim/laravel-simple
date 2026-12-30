import { execFileSync, spawnSync } from 'node:child_process'
import { existsSync } from 'node:fs'
import { loadEnv } from 'vite'

const target = process.argv[2]

function run(command, ...args) {
  const { status, error } = spawnSync(command, args, { stdio: 'inherit' })
  if (error) throw error
  if (status !== 0) process.exit(status ?? 1)
}

if (target === 'apk' || target === 'aab') {
  // Homebrew 的 JDK 默认不在 macOS 的 Java 搜索路径里。
  if (!process.env.JAVA_HOME && process.env.HOMEBREW_PREFIX) {
    const jdk = `${process.env.HOMEBREW_PREFIX}/opt/openjdk@21/libexec/openjdk.jdk/Contents/Home`
    if (existsSync(`${jdk}/bin/java`)) process.env.JAVA_HOME = jdk
  }

  process.chdir('android')
  const task = target === 'apk' ? ':app:assembleApk' : ':app:bundleRelease'
  if (process.platform === 'win32') run('cmd.exe', '/c', 'gradlew.bat', task)
  else run('./gradlew', task)
} else {
  const { IOS_TEAM_ID, IOS_EXPORT_METHOD = 'debugging' } = loadEnv('production', process.cwd(), 'IOS_')
  const archive = 'build/TealIsle.xcarchive'
  run(
    'xcodebuild',
    '-project', 'ios/App/App.xcodeproj', '-scheme', 'App',
    '-configuration', 'Release', '-destination', 'generic/platform=iOS',
    '-archivePath', archive, 'archive',
    ...(IOS_TEAM_ID ? [`DEVELOPMENT_TEAM=${IOS_TEAM_ID}`] : [])
  )

  if (target === 'ipa') {
    const options = 'build/ExportOptions.plist'
    execFileSync('plutil', ['-convert', 'xml1', '-o', options, '-'], {
      input: JSON.stringify({ method: IOS_EXPORT_METHOD, destination: 'export' })
    })
    run('xcodebuild', '-exportArchive', '-archivePath', archive, '-exportOptionsPlist', options, '-exportPath', 'build/ipa')
  }
}

import { execFileSync } from 'node:child_process'
import { readFileSync, writeFileSync } from 'node:fs'
import path from 'node:path'

// Apply this fork's Linux installer channel before building upstream komari-web.
const root = path.resolve(process.argv[2] || 'komari-web')
const target = path.join(root, 'src/pages/admin/servers/installCommand.ts')
const original = '  let scriptUrl = `https://raw.githubusercontent.com/komari-monitor/komari-agent/refs/heads/main/${scriptFile}`;'
const replacement = [
  '  let scriptUrl = selectedPlatform === "linux"',
  '    ? "https://github.com/AL-XJH/komari-agent/releases/latest/download/install.sh"',
  '    : `https://raw.githubusercontent.com/komari-monitor/komari-agent/refs/heads/main/${scriptFile}`;',
].join('\n')
const source = readFileSync(target, 'utf8').replaceAll('\r\n', '\n')
if (source.split(original).length !== 2)
  throw new Error('Upstream installer source changed. Review the channel adjustment before rebuilding.')
const commit = execFileSync('git', ['-c', 'safe.directory=' + root.split(path.sep).join('/'), '-c', 'core.excludesFile=', '-C', root, 'rev-parse', 'HEAD'], { encoding: 'utf8' }).trim()
writeFileSync(target, source.replace(original, replacement))
writeFileSync(path.join(root, '.komari-custom-build.json'), JSON.stringify({
  repository: 'https://github.com/komari-monitor/komari-web',
  commit,
  customization: 'scripts/customize-frontend.mjs',
  linux_agent_installer: 'https://github.com/AL-XJH/komari-agent/releases/latest/download/install.sh',
}, null, 2) + '\n')
console.log(`Customized Linux Agent installer in komari-web ${commit}`)

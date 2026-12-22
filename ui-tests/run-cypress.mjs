import { execFileSync, spawn } from 'node:child_process'
import { mkdtemp, rm } from 'node:fs/promises'
import net from 'node:net'
import os from 'node:os'
import path from 'node:path'
import { fileURLToPath } from 'node:url'

const root = path.resolve(path.dirname(fileURLToPath(import.meta.url)), '..')
const tempDir = await mkdtemp(path.join(os.tmpdir(), 'slide-cypress-'))
const binary = path.join(tempDir, 'game-server')

function freePort() {
  return new Promise((resolve, reject) => {
    const socket = net.createServer()
    socket.once('error', reject)
    socket.listen(0, '127.0.0.1', () => {
      const address = socket.address()
      socket.close(error => error ? reject(error) : resolve(address.port))
    })
  })
}

async function waitForServer(url, process) {
  const deadline = Date.now() + 10000
  while (Date.now() < deadline) {
    if (process.exitCode !== null) throw new Error(`Game server exited with status ${process.exitCode}`)
    try {
      const response = await fetch(`${url}/api/world`)
      if (response.ok) return
    } catch {}
    await new Promise(resolve => setTimeout(resolve, 50))
  }
  throw new Error('Timed out waiting for the game server')
}

function runCypress(baseURL, spec) {
  const executable = path.join(root, 'web', 'node_modules', '.bin', 'cypress')
  const browser = process.env.CHROME_BIN || 'chrome'
  return new Promise((resolve, reject) => {
    const cypressProcess = spawn(executable, ['run', '--browser', browser, '--spec', `ui-tests/${spec}`], {
      cwd: root,
      env: { ...process.env, CYPRESS_BASE_URL: baseURL },
      stdio: 'inherit',
    })
    cypressProcess.once('error', reject)
    cypressProcess.once('exit', (code, signal) => {
      if (code === 0) resolve()
      else reject(new Error(`Cypress exited with ${signal || `status ${code}`}`))
    })
  })
}

let gameProcess
try {
  execFileSync('go', ['build', '-o', binary, './cmd/game-server'], { cwd: root, stdio: 'inherit' })
  const port = await freePort()
  const baseURL = `http://127.0.0.1:${port}`
  gameProcess = spawn(binary, [], {
    cwd: root,
    env: { ...process.env, GAME_ADDR: `127.0.0.1:${port}` },
    stdio: 'ignore',
  })
  await waitForServer(baseURL, gameProcess)
  for (const spec of ['driving.cy.js', 'dyno-editor.cy.js', 'gear-changing.cy.js']) {
    await runCypress(baseURL, spec)
  }
} finally {
  gameProcess?.kill('SIGTERM')
  if (gameProcess && gameProcess.exitCode === null) await new Promise(resolve => gameProcess.once('exit', resolve))
  await rm(tempDir, { recursive: true, force: true, maxRetries: 5, retryDelay: 100 })
}

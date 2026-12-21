import assert from 'node:assert/strict';
import { execFileSync, spawn, spawnSync } from 'node:child_process';
import { mkdtemp, readFile, rm } from 'node:fs/promises';
import net from 'node:net';
import os from 'node:os';
import path from 'node:path';
import { after, before, test } from 'node:test';

const root = path.resolve(import.meta.dirname, '..');
let tempDir;
let gameProcess;
let chromeProcess;
let browserSocket;
let baseURL;
let sequence = 0;
const pending = new Map();

function findProgram(names) {
  for (const name of names) {
    const result = spawnSync('which', [name], { encoding: 'utf8' });
    if (result.status === 0) return result.stdout.trim();
  }
  return '';
}

async function freePort() {
  const socket = net.createServer();
  await new Promise((resolve, reject) => socket.once('error', reject).listen(0, '127.0.0.1', resolve));
  const { port } = socket.address();
  await new Promise((resolve, reject) => socket.close(error => error ? reject(error) : resolve()));
  return port;
}

async function waitFor(condition, label, timeout = 10000) {
  const end = Date.now() + timeout;
  while (Date.now() < end) {
    const result = await condition();
    if (result) return result;
    await new Promise(resolve => setTimeout(resolve, 50));
  }
  throw new Error(`Timed out waiting for ${label}`);
}

function cdp(method, params = {}) {
  const id = ++sequence;
  return new Promise((resolve, reject) => {
    const timeout = setTimeout(() => {
      pending.delete(id);
      reject(new Error(`Chrome DevTools command timed out: ${method}`));
    }, 10000);
    pending.set(id, { resolve, reject, timeout, method });
    browserSocket.send(JSON.stringify({ id, method, params }));
  });
}

async function evaluate(expression) {
  const response = await cdp('Runtime.evaluate', { expression, returnByValue: true, awaitPromise: true });
  if (response.exceptionDetails) throw new Error(response.exceptionDetails.text);
  return response.result.value;
}

before(async () => {
  tempDir = await mkdtemp(path.join(os.tmpdir(), 'slide-ui-tests-'));
  const binary = path.join(tempDir, 'game-server');
  execFileSync('go', ['build', '-o', binary, './cmd/game-server'], { cwd: root, stdio: 'inherit' });
  const port = await freePort();
  baseURL = `http://127.0.0.1:${port}`;
  gameProcess = spawn(binary, [], { env: { ...process.env, GAME_ADDR: `127.0.0.1:${port}` }, stdio: 'ignore' });
  await waitFor(async () => {
    try {
      const response = await fetch(`${baseURL}/api/world`);
      return response.ok;
    } catch {
      return false;
    }
  }, 'game server to start');

  const chromePath = process.env.CHROME_BIN || findProgram(['google-chrome', 'chromium', 'chromium-browser', 'chrome']);
  assert.ok(chromePath, 'Chrome or Chromium is required; set CHROME_BIN to its executable');
  const profileDir = path.join(tempDir, 'chrome-profile');
  chromeProcess = spawn(chromePath, [
    '--headless=new', '--no-sandbox', '--disable-gpu', '--remote-debugging-port=0',
    `--user-data-dir=${profileDir}`, 'about:blank',
  ], { stdio: 'ignore' });
  const activePortPath = path.join(profileDir, 'DevToolsActivePort');
  const activePort = await waitFor(async () => {
    try {
      return (await readFile(activePortPath, 'utf8')).split('\n')[0];
    } catch {
      return '';
    }
  }, 'Chrome DevTools endpoint');
  const targetResponse = await fetch(`http://127.0.0.1:${activePort}/json/new?about:blank`, { method: 'PUT' });
  assert.equal(targetResponse.status, 200);
  const target = await targetResponse.json();
  browserSocket = new WebSocket(target.webSocketDebuggerUrl);
  await new Promise((resolve, reject) => {
    browserSocket.addEventListener('open', resolve, { once: true });
    browserSocket.addEventListener('error', reject, { once: true });
  });
  browserSocket.addEventListener('message', event => {
    const message = JSON.parse(event.data);
    if (!message.id) return;
    const command = pending.get(message.id);
    if (!command) return;
    pending.delete(message.id);
    clearTimeout(command.timeout);
    if (message.error) command.reject(new Error(`${command.method}: ${message.error.message}`));
    else command.resolve(message.result);
  });
  await cdp('Page.enable');
  await cdp('Runtime.enable');
  await cdp('Page.navigate', { url: baseURL });
  await waitFor(async () => evaluate("Boolean(document.querySelector('#gear'))"), 'game page to load');
});

after(async () => {
  browserSocket?.close();
  for (const command of pending.values()) {
    clearTimeout(command.timeout);
    command.reject(new Error('UI test ended'));
  }
  gameProcess?.kill('SIGTERM');
  chromeProcess?.kill('SIGTERM');
  if (tempDir) {
    await new Promise(resolve => setTimeout(resolve, 250));
    await rm(tempDir, { recursive: true, force: true, maxRetries: 5, retryDelay: 100 });
  }
});

test('driving UI, telemetry, and dyno editor work in a browser', async () => {
  await evaluate("document.querySelector('details').open=true");
  await waitFor(async () => (await evaluate("document.querySelectorAll('#dyno-points tr').length")) === 9, 'dyno map to render');
  assert.equal(await evaluate("document.querySelectorAll('#dyno-points tr').length"), 9);
  assert.equal(await evaluate("document.querySelectorAll('#dyno-sliders input[type=range]').length"), 8);
  assert.equal(await evaluate("[...document.querySelectorAll('#dyno-points tr')][5].children[1].querySelector('input').value"), '340');

  await evaluate("document.dispatchEvent(new KeyboardEvent('keydown',{key:'e',bubbles:true}))");
  await waitFor(async () => (await fetch(`${baseURL}/api/world`).then(response => response.json())).gear === 2, 'upshift to second gear');
  await waitFor(async () => (await evaluate("document.querySelector('#gear').textContent")) === '2', 'gear display to update');
  assert.equal(await evaluate("document.querySelector('#gear').textContent"), '2');

  await evaluate("const slider=document.querySelector('#dyno-sliders input[data-rpm=\\\"5000\\\"]');Object.getOwnPropertyDescriptor(HTMLInputElement.prototype,'value').set.call(slider,'500');slider.dispatchEvent(new Event('input',{bubbles:true}));slider.dispatchEvent(new Event('change',{bubbles:true}))");
  assert.equal(await evaluate("[...document.querySelectorAll('#dyno-points tr')].find(row=>row.children[0].querySelector('input').value==='5000').children[1].querySelector('input').value"), '500');
  assert.match(await evaluate("document.querySelector('#dyno-chart').textContent"), /351 hp/);
  assert.equal(await evaluate("document.querySelector('#dyno-status').textContent"), 'Unsaved changes');
  await evaluate("document.querySelector('#dyno-save').click()");
  await waitFor(async () => {
    const world = await fetch(`${baseURL}/api/world`).then(response => response.json());
    return world.dynoMap.some(point => point.rpm === 5000 && point.torque === 500);
  }, 'dyno map save');
  assert.equal(await evaluate("document.querySelector('#dyno-status').textContent"), 'Dyno map saved');

  await evaluate("document.dispatchEvent(new KeyboardEvent('keydown',{key:'w',bubbles:true}))");
  await new Promise(resolve => setTimeout(resolve, 300));
  await evaluate("document.dispatchEvent(new KeyboardEvent('keyup',{key:'w',bubbles:true}))");
  const world = await fetch(`${baseURL}/api/world`).then(response => response.json());
  assert.ok(world.car.speed > 0, `expected forward speed, got ${world.car.speed}`);
  assert.equal(world.car.vehicleMassKg, 1170);
  assert.match(await evaluate("document.querySelector('#torque-calculation').textContent"), /4\.083/);
  assert.match(await evaluate("document.querySelector('#net-force-calculation').textContent"), /N − .* N = .* N/);
});

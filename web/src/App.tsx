import { useCallback, useRef, useState, useSyncExternalStore } from 'react'

type Car = {
  x: number
  y: number
  heading: number
  speed: number
  rpm: number
  engineTorque: number
  gearRatio: number
  finalDrive: number
  throttle: number
  drivetrainEfficiency: number
  torqueEnabled: boolean
  rearWheelTorque: number
  rearWheelForce: number
  tireRadiusM: number
  vehicleMassKg: number
  rollingResistanceN: number
  netDriveForceN: number
  gearboxOutputRPM: number
  differentialOutputRPM: number
  tireCircumferenceM: number
  engineRunning: boolean
  limiterActive: boolean
}

type DynoPoint = { rpm: number; torque: number }
type World = { width: number; height: number; car: Car; gear: number; tick: number; dynoMap: DynoPoint[] }
type Control = { throttle: number; steering: number; brake: boolean }

const emptyCar: Car = {
  x: 0, y: 0, heading: 0, speed: 0, rpm: 0, engineTorque: 0,
  gearRatio: 0, finalDrive: 4.083, throttle: 0, drivetrainEfficiency: 0.85,
  torqueEnabled: false, rearWheelTorque: 0, rearWheelForce: 0, tireRadiusM: 0,
  vehicleMassKg: 1170, rollingResistanceN: 0, netDriveForceN: 0,
  gearboxOutputRPM: 0, differentialOutputRPM: 0, tireCircumferenceM: 0,
  engineRunning: true, limiterActive: false,
}

const panel = 'min-w-24 rounded-lg border border-slate-700 bg-slate-900 px-2 py-1.5 sm:min-w-28 sm:px-4 sm:py-2'
const panelLabel = 'block text-xs tracking-widest text-slate-400'
const meter = 'mx-auto mt-1 block h-3 w-28 accent-emerald-300'
const button = 'cursor-pointer rounded border border-slate-600 bg-slate-800 px-2.5 py-1.5 text-slate-100'
const input = 'w-24 rounded border border-slate-700 bg-slate-950 p-1 text-slate-100'

function gearName(gear: number) {
  return gear === -1 ? 'R' : gear === 0 ? 'N' : String(gear)
}

function torqueAt(points: DynoPoint[], rpm: number) {
  if (points.length === 0) return 0
  if (rpm <= points[0].rpm) return points[0].torque
  for (let i = 1; i < points.length; i += 1) {
    if (rpm <= points[i].rpm) {
      const lower = points[i - 1]
      const upper = points[i]
      const fraction = (rpm - lower.rpm) / (upper.rpm - lower.rpm)
      return lower.torque + fraction * (upper.torque - lower.torque)
    }
  }
  return points[points.length - 1].torque
}

function GameScene({ world }: { world: World }) {
  const { car } = world
  return (
    <div id="board" className="w-full overflow-hidden rounded-xl border border-slate-700">
      <svg className="block h-auto w-full" viewBox={`0 0 ${world.width} ${world.height}`} role="img" aria-label="Top-down car driving area">
        <rect width={world.width} height={world.height} fill="#31563f" />
        {Array.from({ length: 12 }, (_, index) => (
          <path key={index} d={`M ${40 + index * 80} 0 V ${world.height}`} stroke="white" strokeOpacity=".035" strokeWidth="2" />
        ))}
        <g transform={`translate(${car.x} ${car.y}) rotate(${car.heading * 180 / Math.PI})`}>
          <path d="M -12 -26 Q -16 -23 -16 -14 L -16 17 Q -16 26 -10 28 L 10 28 Q 16 26 16 17 L 16 -14 Q 16 -23 10 -26 Z" transform="translate(3 4)" fill="#17212b" />
          <path d="M -12 -26 Q -16 -23 -16 -14 L -16 17 Q -16 26 -10 28 L 10 28 Q 16 26 16 17 L 16 -14 Q 16 -23 10 -26 Z" fill="#e85f4a" stroke="#ffd5c9" strokeWidth="2" />
          <path d="M -11 -13 L -9 -21 L 9 -21 L 11 -13 L 10 -5 L -10 -5 Z" fill="#90d3e8" stroke="#20333d" strokeWidth="2" />
          <path d="M -10 12 L 10 12 L 8 20 L -8 20 Z" fill="#b5dbe3" />
        </g>
      </svg>
    </div>
  )
}

function DynoChart({ points }: { points: DynoPoint[] }) {
  const left = 70
  const right = 735
  const top = 25
  const bottom = 205
  const maxTorque = Math.max(100, Math.ceil(Math.max(...points.map(point => point.torque), 0) / 100) * 100)
  const maxHP = Math.max(100, Math.ceil(Math.max(...points.map(point => point.rpm * point.torque / 7127.14), 0) / 100) * 100)
  const x = (rpm: number) => left + rpm / 8000 * (right - left)
  const yTorque = (torque: number) => bottom - torque / maxTorque * (bottom - top)
  const yHP = (hp: number) => bottom - hp / maxHP * (bottom - top)
  const path = (value: (point: DynoPoint) => number, scale: (value: number) => number) => points.map((point, index) => `${index === 0 ? 'M' : 'L'} ${x(point.rpm)} ${scale(value(point))}`).join(' ')
  return (
    <svg id="dyno-chart" className="mx-auto my-2 max-w-3xl rounded-lg bg-slate-900" viewBox="0 0 800 330" role="img" aria-label="Engine torque versus RPM with torque values aligned below RPM values">
      {[0, 1, 2, 3, 4].map(index => {
        const torque = maxTorque * index / 4
        const y = yTorque(torque)
        return <g key={index}><line x1={left} y1={y} x2={right} y2={y} stroke="#38515f" /><text x={left - 8} y={y + 4} textAnchor="end" fill="#9fb3bd" fontSize="10">{Math.round(torque)}</text></g>
      })}
      {[0, 1, 2].map(index => {
        const hp = maxHP * index / 2
        return <text key={index} x={right + 8} y={yHP(hp) + 4} fill="#ffad66" fontSize="10">{Math.round(hp)}</text>
      })}
      <line x1={left} y1={bottom} x2={right} y2={bottom} stroke="#9fb3bd" />
      <line x1={left} y1={top} x2={left} y2={bottom} stroke="#9fb3bd" />
      <line x1={right} y1={top} x2={right} y2={bottom} stroke="#9fb3bd" />
      <text x="18" y="125" transform="rotate(-90 18 125)" fill="#7ee0b5" fontSize="11">Torque (Nm)</text>
      <text x="790" y="125" transform="rotate(-90 790 125)" fill="#ffad66" fontSize="11">Horsepower (hp)</text>
      <path d={path(point => point.torque, yTorque)} fill="none" stroke="#7ee0b5" strokeWidth="3" />
      <path d={path(point => point.rpm * point.torque / 7127.14, yHP)} fill="none" stroke="#ffad66" strokeWidth="3" />
      {points.map(point => {
        const hp = Math.round(point.rpm * point.torque / 7127.14)
        return <g key={point.rpm}>
          <circle cx={x(point.rpm)} cy={yTorque(point.torque)} r="4" fill="#7ee0b5" />
          <circle cx={x(point.rpm)} cy={yHP(hp)} r="3" fill="#ffad66" />
          <text x={x(point.rpm)} y={bottom + 18} textAnchor="middle" fill="#c4d6de" fontSize="10">{point.rpm}</text>
          <text x={x(point.rpm)} y={bottom + 36} textAnchor="middle" fill="#7ee0b5" fontSize="10">{point.torque} Nm</text>
          <text x={x(point.rpm)} y={bottom + 54} textAnchor="middle" fill="#ffad66" fontSize="10">{hp} hp</text>
        </g>
      })}
    </svg>
  )
}

type WorldSnapshot = { world: World | null; offline: boolean }

const worldListeners = new Set<() => void>()
let worldSnapshot: WorldSnapshot = { world: null, offline: false }
let worldTimer: number | undefined
let worldPolling = true

async function refreshWorld() {
  try {
    const response = await fetch('/api/world')
    if (!response.ok) return
    worldSnapshot = { world: await response.json(), offline: false }
  } catch {
    if (worldSnapshot.offline) return
    worldSnapshot = { ...worldSnapshot, offline: true }
  }
  worldListeners.forEach(listener => listener())
}

function stopWorldTimer() {
  if (worldTimer !== undefined) window.clearInterval(worldTimer)
  worldTimer = undefined
}

function setWorldPolling(enabled: boolean) {
  worldPolling = enabled
  stopWorldTimer()
  if (enabled && worldListeners.size > 0) {
    void refreshWorld()
    worldTimer = window.setInterval(() => void refreshWorld(), 33)
  }
}

function subscribeWorld(listener: () => void) {
  worldListeners.add(listener)
  if (worldListeners.size === 1) setWorldPolling(worldPolling)
  return () => {
    worldListeners.delete(listener)
    if (worldListeners.size === 0) stopWorldTimer()
  }
}

function getWorldSnapshot() {
  return worldSnapshot
}

const drivingKeys = new Set(['w', 'a', 's', 'd', 'arrowup', 'arrowdown', 'arrowleft', 'arrowright', ' '])

function App() {
  const [menuOpen, setMenuOpen] = useState(false)
  const { world, offline } = useSyncExternalStore(subscribeWorld, getWorldSnapshot)
  const [draftPoints, setDraftPoints] = useState<DynoPoint[] | null>(null)
  const [dynoStatus, setDynoStatus] = useState('')
  const held = useRef(new Set<string>())
  const controlQueue = useRef(Promise.resolve())
  const car = world?.car ?? emptyCar
  const points = draftPoints ?? world?.dynoMap ?? []
  const status = dynoStatus || (offline ? 'Waiting for game server' : '')

  const pauseSimulation = async () => {
    const response = await fetch('/api/pause', { method: 'POST' })
    if (response.ok) {
      setWorldPolling(false)
      setMenuOpen(false)
    }
  }

  const resetSimulation = async () => {
    held.current.clear()
    await controlQueue.current
    const response = await fetch('/api/reset', { method: 'POST' })
    if (response.ok) {
      await refreshWorld()
      setWorldPolling(true)
      setDraftPoints(null)
      setDynoStatus('')
      setMenuOpen(false)
    }
  }

  const listenToKeyboard = useCallback((node: HTMLElement | null) => {
    if (!node) return
    const sendControl = () => {
      const keys = held.current
      const control: Control = {
        throttle: Number(keys.has('w') || keys.has('arrowup')),
        steering: Number(keys.has('d') || keys.has('arrowright')) - Number(keys.has('a') || keys.has('arrowleft')),
        brake: keys.has('s') || keys.has('arrowdown') || keys.has(' '),
      }
      controlQueue.current = controlQueue.current.then(() => fetch('/api/control', {
        method: 'POST',
        headers: { 'Content-Type': 'application/json' },
        body: JSON.stringify(control),
      })).then(() => undefined).catch(() => undefined)
    }
    const onKeyDown = (event: KeyboardEvent) => {
      const key = event.key.toLowerCase()
      if (key === 'escape') {
        setMenuOpen(false)
        return
      }
      if (key === 'q' || key === 'e') {
        event.preventDefault()
        if (!event.repeat) void fetch(`/api/shift?direction=${key === 'q' ? 'down' : 'up'}`, { method: 'POST' })
        return
      }
      if (drivingKeys.has(key)) {
        event.preventDefault()
        if (!held.current.has(key)) {
          held.current.add(key)
          sendControl()
        }
      }
    }
    const onKeyUp = (event: KeyboardEvent) => {
      if (held.current.delete(event.key.toLowerCase())) sendControl()
    }
    const onBlur = () => {
      held.current.clear()
      sendControl()
    }
    document.addEventListener('keydown', onKeyDown)
    document.addEventListener('keyup', onKeyUp)
    window.addEventListener('blur', onBlur)
    return () => {
      document.removeEventListener('keydown', onKeyDown)
      document.removeEventListener('keyup', onKeyUp)
      window.removeEventListener('blur', onBlur)
    }
  }, [])

  const updatePoint = (index: number, key: keyof DynoPoint, value: number) => {
    const next = points.map((point, pointIndex) => pointIndex === index ? { ...point, [key]: value } : point)
    setDraftPoints(next)
    setDynoStatus('Unsaved changes')
  }

  const updateSlider = (rpm: number, torque: number) => {
    const next = [...points.filter(point => point.rpm !== rpm), { rpm, torque }].sort((a, b) => a.rpm - b.rpm)
    setDraftPoints(next)
    setDynoStatus('Unsaved changes')
  }

  const addPoint = () => {
    const last = points.at(-1)
    if (points.length >= 32 || (last && last.rpm >= 8000)) {
      setDynoStatus(points.length >= 32 ? 'Maximum 32 points' : 'No higher RPM available')
      return
    }
    setDraftPoints([...points, { rpm: (last?.rpm ?? 0) + 1000, torque: last?.torque ?? 200 }])
    setDynoStatus('Unsaved changes')
  }

  const saveMap = async () => {
    const response = await fetch('/api/dyno', {
      method: 'POST',
      headers: { 'Content-Type': 'application/json' },
      body: JSON.stringify({ points }),
    })
    if (response.ok) {
      await refreshWorld()
      setDraftPoints(null)
    }
    setDynoStatus(response.ok ? 'Dyno map saved' : await response.text())
  }

  const speed = Math.round(Math.abs(car.speed) * 0.36)
  const torqueDirection = world?.gear === -1 ? '−' : ''
  const torqueGate = car.torqueEnabled ? 1 : 0
  const sliderMax = Math.max(1000, Math.ceil(Math.max(...points.map(point => point.torque), 0) / 500) * 500 + 500)

  return <main ref={listenToKeyboard} className="mx-auto w-11/12 max-w-6xl pt-4 pb-8 text-center">
    <header className="flex justify-center">
      <button type="button" className="fixed top-4 left-4 z-10 cursor-pointer rounded-md border border-slate-700 bg-slate-900 px-3 py-1.5 text-slate-300" onClick={() => setMenuOpen(true)}>Menu</button>
      <h1 className="my-5 text-2xl font-semibold">First drive</h1>
      <span aria-hidden="true" />
    </header>
    {menuOpen && <div className="fixed inset-0 z-20 grid place-items-center bg-black/65 p-4" onMouseDown={event => {
      if (event.target === event.currentTarget) setMenuOpen(false)
    }}>
      <section className="relative min-h-48 w-full max-w-sm rounded-xl border border-slate-600 bg-slate-900 p-5 text-left shadow-2xl" role="dialog" aria-modal="true" aria-label="Menu">
        <button type="button" className="absolute top-2.5 right-2.5 cursor-pointer rounded border border-slate-600 bg-slate-800 px-2 py-0.5 text-xl text-slate-100" aria-label="Close menu" onClick={() => setMenuOpen(false)}>×</button>
        <h2 className="text-xl font-bold">Menu</h2>
        <button type="button" className="mt-6 mr-2 cursor-pointer rounded border border-slate-600 bg-slate-800 px-3 py-2 text-slate-100" onClick={() => void pauseSimulation()}>Pause simulation</button>
        <button type="button" className="mt-6 mr-2 cursor-pointer rounded border border-slate-600 bg-slate-800 px-3 py-2 text-slate-100" onClick={() => void resetSimulation()}>Reset simulation</button>
      </section>
    </div>}
    {world && <GameScene world={world} />}
    <section className="mx-auto my-3 flex flex-wrap items-center justify-center gap-2 sm:gap-4">
      <div className={panel}><span className={panelLabel}>GEAR</span><span id="gear" className="block text-3xl font-bold text-emerald-300">{gearName(world?.gear ?? 1)}</span></div>
      <div className={panel}><label className={panelLabel} htmlFor="rpm-meter">ENGINE RPM <output id="rpm-value">{Math.round(car.rpm)}</output></label><meter id="rpm-meter" className={meter} min={0} max={8000} low={1800} high={7000} optimum={4000} value={car.rpm} /></div>
      <div className={panel}><label className={panelLabel} htmlFor="speed-meter">SPEED <output id="speed-value">{speed} km/h</output></label><meter id="speed-meter" className={meter} min={0} max={330} value={speed} /></div>
      <p id="status" className="text-sm text-slate-400">{car.limiterActive ? 'REV LIMITER' : `Tick ${world?.tick ?? 0}`}</p>
    </section>
    <p className="my-4 leading-relaxed text-slate-400 sm:leading-normal">W / ↑ accelerate · S / ↓ or Space brake · A / ← and D / → steer · Q / E shift</p>
    <details className="mx-auto my-3 space-y-4 text-sm text-slate-400">
      <summary className="cursor-pointer text-slate-300">Developer menu</summary>
      <p>Engine torque: <strong><output id="engine-torque-value">{car.engineTorque.toFixed(1)} Nm</output></strong></p>
      <p>Current gear ratio: <strong><output id="gear-ratio-value">{car.gearRatio.toFixed(3)}</output></strong></p>
      <p>Final drive: <strong><output id="final-drive-value">{car.finalDrive.toFixed(3)}</output></strong></p>
      <p>Rear wheel torque calculation: <strong><output id="torque-calculation">{torqueDirection}{car.engineTorque.toFixed(1)} Nm × {Math.round(car.throttle * 100)}% × {car.gearRatio.toFixed(3)} × {car.finalDrive.toFixed(3)} × {car.drivetrainEfficiency.toFixed(2)} × {torqueGate} = {car.rearWheelTorque.toFixed(1)} Nm</output></strong></p>
      <p>Rear tire radius: <strong><output id="tire-radius">{car.tireRadiusM.toFixed(3)} m</output></strong></p>
      <p>Rear tire force: <strong><output id="wheel-force-calculation">{car.rearWheelTorque.toFixed(1)} Nm ÷ {car.tireRadiusM.toFixed(3)} m = {car.rearWheelForce.toFixed(1)} N</output></strong></p>
      <p>Vehicle mass: <strong><output id="vehicle-mass">{car.vehicleMassKg.toFixed(0)} kg</output></strong></p>
      <p>Rolling resistance (Crr 0.01): <strong><output id="rolling-force-calculation">0.01 × {car.vehicleMassKg.toFixed(0)} kg × 9.81 m/s² = {car.rollingResistanceN.toFixed(1)} N</output></strong></p>
      <p>Net drive force: <strong><output id="net-force-calculation">{car.rearWheelForce.toFixed(1)} N − {car.rollingResistanceN.toFixed(1)} N = {car.netDriveForceN.toFixed(1)} N</output></strong></p>
      <p>Gearbox output speed: <strong><output id="gearbox-speed">{Math.round(car.gearboxOutputRPM)} RPM</output></strong></p>
      <p>Differential output speed: <strong><output id="diff-speed">{Math.round(car.differentialOutputRPM)} RPM</output></strong></p>
      <p>Tire circumference (205/60R15): <strong><output id="tire-circumference">{car.tireCircumferenceM.toFixed(3)} m</output></strong></p>
      <h3 className="text-lg font-bold">Dyno sheet editor</h3>
      <p>Set engine torque at each 1,000 RPM interval.</p>
      <div id="dyno-sliders" className="mx-auto grid max-w-4xl grid-cols-4 gap-2 sm:grid-cols-8">{Array.from({ length: 8 }, (_, index) => {
        const rpm = (index + 1) * 1000
        const torque = Math.round(torqueAt(points, rpm))
        return <label key={rpm} className="flex flex-col items-center gap-1.5 rounded-lg border border-slate-700 bg-slate-900 p-2"><span>{rpm} RPM</span><input aria-label={`Torque slider ${rpm} RPM`} className="h-32 w-5 accent-emerald-300 [direction:rtl] [writing-mode:vertical-lr]" type="range" min="0" max={sliderMax} step="1" data-rpm={rpm} value={torque} onChange={event => updateSlider(rpm, Number(event.target.value))} /><output>{torque} Nm</output></label>
      })}</div>
      <p>Torque and horsepower curves. RPM, torque, and HP values are aligned below each point.</p>
      <DynoChart points={points} />
      <table className="mx-auto my-2"><thead><tr><th className="px-1.5 py-1 font-bold">RPM</th><th className="px-1.5 py-1 font-bold">Torque (Nm)</th><th className="px-1.5 py-1 font-bold"></th></tr></thead><tbody id="dyno-points">{points.map((point, index) => <tr key={`${index}-${point.rpm}`}>
        <td className="px-1.5 py-1"><input aria-label={`RPM point ${index + 1}`} className={input} type="number" min="0" max="8000" step="100" value={point.rpm} onChange={event => updatePoint(index, 'rpm', Number(event.target.value))} /></td>
        <td className="px-1.5 py-1"><input aria-label={`Torque point ${index + 1}`} className={input} type="number" min="0" step="1" value={point.torque} onChange={event => updatePoint(index, 'torque', Number(event.target.value))} /></td>
        <td className="px-1.5 py-1"><button type="button" className={button} onClick={() => { setDraftPoints(points.filter((_, pointIndex) => pointIndex !== index)); setDynoStatus('Unsaved changes') }}>Remove</button></td>
      </tr>)}</tbody></table>
      <button id="dyno-add" type="button" className={button} onClick={addPoint}>Add point</button>{' '}<button id="dyno-save" type="button" className={button} onClick={() => void saveMap()}>Save map</button>
      <p id="dyno-status">{status}</p>
      <p id="engine-state">{car.engineRunning ? 'Engine running' : 'Engine stalled · shift down or select neutral'}</p>
    </details>
  </main>
}

export default App

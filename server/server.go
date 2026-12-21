package server

import (
	"encoding/json"
	"io"
	"net/http"

	"gittea.dev/lorenz-xyz/slide/shared"
)

type Handler struct {
	engine *shared.Engine
}

func NewHandler(engine *shared.Engine) http.Handler {
	s := &Handler{engine: engine}
	mux := http.NewServeMux()
	mux.HandleFunc("GET /", s.index)
	mux.HandleFunc("GET /api/world", s.world)
	mux.HandleFunc("POST /api/control", s.control)
	mux.HandleFunc("POST /api/shift", s.shift)
	mux.HandleFunc("POST /api/dyno", s.dyno)
	return mux
}

func (s *Handler) index(w http.ResponseWriter, _ *http.Request) {
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.Write([]byte(page))
}

func (s *Handler) world(w http.ResponseWriter, _ *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(s.engine.Snapshot())
}

func (s *Handler) control(w http.ResponseWriter, r *http.Request) {
	var control shared.Control
	decoder := json.NewDecoder(r.Body)
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(&control); err != nil {
		http.Error(w, "invalid control input", http.StatusBadRequest)
		return
	}
	if err := decoder.Decode(new(any)); err != io.EOF {
		http.Error(w, "request must contain one JSON object", http.StatusBadRequest)
		return
	}
	if err := s.engine.SetControl(control); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (s *Handler) shift(w http.ResponseWriter, r *http.Request) {
	direction := 0
	switch r.URL.Query().Get("direction") {
	case "down":
		direction = -1
	case "up":
		direction = 1
	default:
		http.Error(w, "direction must be up or down", http.StatusBadRequest)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]int{"gear": s.engine.Shift(direction)})
}

func (s *Handler) dyno(w http.ResponseWriter, r *http.Request) {
	var input struct {
		Points []shared.DynoPoint `json:"points"`
	}
	decoder := json.NewDecoder(r.Body)
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(&input); err != nil {
		http.Error(w, "invalid dyno map", http.StatusBadRequest)
		return
	}
	if err := decoder.Decode(new(any)); err != io.EOF {
		http.Error(w, "request must contain one JSON object", http.StatusBadRequest)
		return
	}
	if err := s.engine.SetDynoMap(input.Points); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

const page = `<!doctype html>
<html lang="en"><head><meta charset="utf-8"><meta name="viewport" content="width=device-width,initial-scale=1">
<title>Game</title><style>
:root{color-scheme:dark;font:16px system-ui,sans-serif;background:#101820;color:#eaf3f6}body{margin:0;min-height:100vh;display:grid;place-items:center}main{width:min(94vw,1100px);text-align:center}h1{font-size:1.4rem;font-weight:600}#board{width:100%;border:1px solid #304452;border-radius:12px;overflow:hidden}.dashboard{display:flex;align-items:center;justify-content:center;flex-wrap:wrap;gap:1rem;margin:.8rem auto}.gear-box,.meter-box{min-width:7rem;padding:.5rem 1rem;background:#1d2a34;border:1px solid #38515f;border-radius:10px}.gear-label,.meter-label{display:block;color:#9fb3bd;font-size:.7rem;letter-spacing:.12em}.gear-value{display:block;font-size:1.8rem;font-weight:700;color:#7ee0b5}.meter-value{font-size:1rem;font-weight:700}meter{display:block;width:7rem;height:.7rem;margin:.3rem auto 0;accent-color:#7ee0b5}#status{color:#9fb3bd;font-size:.9rem}details{margin:.8rem auto;color:#9fb3bd;font-size:.9rem}summary{cursor:pointer;color:#c4d6de}details table{margin:.5rem auto;border-collapse:collapse}details th,details td{padding:.2rem .35rem}details input{width:6rem;padding:.3rem;background:#101820;color:#eaf3f6;border:1px solid #38515f;border-radius:4px}details button{padding:.35rem .6rem;background:#263b49;color:#eaf3f6;border:1px solid #456271;border-radius:5px;cursor:pointer}#dyno-sliders{display:grid;grid-template-columns:repeat(auto-fit,minmax(60px,1fr));gap:.5rem;max-width:850px;margin:auto;text-align:center}#dyno-sliders label{display:flex;flex-direction:column;align-items:center;gap:.35rem;padding:.5rem;background:#1d2a34;border:1px solid #38515f;border-radius:8px}#dyno-sliders input[type=range]{writing-mode:vertical-lr;direction:rtl;width:1.25rem;height:130px;accent-color:#7ee0b5}#dyno-chart{max-width:800px;margin:.5rem auto;background:#14212a;border-radius:8px}svg{display:block;width:100%;height:auto}
</style></head><body><main><h1>First drive</h1><div id="board"></div><div class="dashboard"><div class="gear-box"><span class="gear-label">GEAR</span><span id="gear" class="gear-value">1</span></div><div class="meter-box"><label class="meter-label" for="rpm-meter">ENGINE RPM <output id="rpm-value">1100</output></label><meter id="rpm-meter" min="0" max="8000" low="1800" high="7000" optimum="4000" value="1100"></meter></div><div class="meter-box"><label class="meter-label" for="speed-meter">SPEED <output id="speed-value">0 km/h</output></label><meter id="speed-meter" min="0" max="330" value="0"></meter></div><p id="status">Q/E shift</p></div><p class="hint">W / ↑ accelerate · S / ↓ or Space brake · A / ← and D / → steer · Q / E shift</p><details><summary>Developer menu</summary><p>Engine torque: <strong><output id="engine-torque-value">0 Nm</output></strong></p><p>Current gear ratio: <strong><output id="gear-ratio-value">0.000</output></strong></p><p>Final drive: <strong><output id="final-drive-value">4.083</output></strong></p><p>Rear wheel torque calculation: <strong><output id="torque-calculation">0 Nm × 0% × 0.000 × 4.083 × 0.85 × 0 = 0 Nm</output></strong></p><p>Rear tire radius: <strong><output id="tire-radius">0.000 m</output></strong></p><p>Rear tire force: <strong><output id="wheel-force-calculation">0 Nm ÷ 0.000 m = 0 N</output></strong></p><p>Vehicle mass: <strong><output id="vehicle-mass">1170 kg</output></strong></p><p>Rolling resistance (Crr 0.01): <strong><output id="rolling-force-calculation">0.01 × 1170 kg × 9.81 m/s² = 0 N</output></strong></p><p>Net drive force: <strong><output id="net-force-calculation">0 N − 0 N = 0 N</output></strong></p><p>Gearbox output speed: <strong><output id="gearbox-speed">0 RPM</output></strong></p><p>Differential output speed: <strong><output id="diff-speed">0 RPM</output></strong></p><p>Tire circumference (205/60R15): <strong><output id="tire-circumference">0.000 m</output></strong></p><h3>Dyno sheet editor</h3><p>Set engine torque at each 1,000 RPM interval.</p><div id="dyno-sliders"></div><p>Torque and horsepower curves. RPM, torque, and HP values are aligned below each point.</p><svg id="dyno-chart" viewBox="0 0 800 330" role="img" aria-label="Engine torque versus RPM with torque values aligned below RPM values"></svg><table><thead><tr><th>RPM</th><th>Torque (Nm)</th><th></th></tr></thead><tbody id="dyno-points"></tbody></table><button id="dyno-add" type="button">Add point</button> <button id="dyno-save" type="button">Save map</button><p id="dyno-status"></p><p id="engine-state">Engine running</p></details></main>
<script>
const ns='http://www.w3.org/2000/svg',held=new Set(),board=document.querySelector('#board');
let controlQueue=Promise.resolve();function control(){const forward=held.has('w')||held.has('arrowup'),braking=held.has('s')||held.has('arrowdown')||held.has(' '),input={throttle:Number(forward),steering:Number(held.has('d')||held.has('arrowright'))-Number(held.has('a')||held.has('arrowleft')),brake:braking};controlQueue=controlQueue.then(()=>fetch('/api/control',{method:'POST',headers:{'Content-Type':'application/json'},body:JSON.stringify(input)}))}
function gearName(gear){return gear===-1?'R':gear===0?'N':String(gear)}
function shift(direction){fetch('/api/shift?direction='+direction,{method:'POST'})}
function drawDynoChart(points){const chart=document.querySelector('#dyno-chart'),valid=points.length>0&&points.every(p=>Number.isFinite(p.rpm)&&Number.isFinite(p.torque)&&p.rpm>=0&&p.rpm<=8000&&p.torque>=0);if(!valid){chart.replaceChildren();return}const left=70,right=735,top=25,bottom=205,maxTorque=Math.max(100,Math.ceil(Math.max(...points.map(p=>p.torque))/100)*100),maxHP=Math.max(100,Math.ceil(Math.max(...points.map(p=>p.rpm*p.torque/7127.14))/100)*100),x=rpm=>left+rpm/8000*(right-left),yTorque=torque=>bottom-torque/maxTorque*(bottom-top),yHP=hp=>bottom-hp/maxHP*(bottom-top);let content='';for(let i=0;i<=4;i++){const torque=maxTorque*i/4,py=yTorque(torque);content+='<line x1="'+left+'" y1="'+py+'" x2="'+right+'" y2="'+py+'" stroke="#38515f"/><text x="'+(left-8)+'" y="'+(py+4)+'" text-anchor="end" fill="#9fb3bd" font-size="10">'+Math.round(torque)+'</text>'}for(let hp=0;hp<=maxHP;hp+=maxHP/2){const py=yHP(hp);content+='<text x="'+(right+8)+'" y="'+(py+4)+'" fill="#ffad66" font-size="10">'+Math.round(hp)+'</text>'}content+='<line x1="'+left+'" y1="'+bottom+'" x2="'+right+'" y2="'+bottom+'" stroke="#9fb3bd"/><line x1="'+left+'" y1="'+top+'" x2="'+left+'" y2="'+bottom+'" stroke="#9fb3bd"/><line x1="'+right+'" y1="'+top+'" x2="'+right+'" y2="'+bottom+'" stroke="#9fb3bd"/><text x="18" y="125" transform="rotate(-90 18 125)" fill="#7ee0b5" font-size="11">Torque (Nm)</text><text x="790" y="125" transform="rotate(-90 790 125)" fill="#ffad66" font-size="11">Horsepower (hp)</text>';const torquePath=points.map((p,i)=>(i?'L':'M')+' '+x(p.rpm)+' '+yTorque(p.torque)).join(' '),hpPath=points.map((p,i)=>(i?'L':'M')+' '+x(p.rpm)+' '+yHP(p.rpm*p.torque/7127.14)).join(' ');content+='<path d="'+torquePath+'" fill="none" stroke="#7ee0b5" stroke-width="3"/><path d="'+hpPath+'" fill="none" stroke="#ffad66" stroke-width="3"/>';for(const p of points){const px=x(p.rpm),py=yTorque(p.torque),hp=Math.round(p.rpm*p.torque/7127.14);content+='<circle cx="'+px+'" cy="'+py+'" r="4" fill="#7ee0b5"/><circle cx="'+px+'" cy="'+yHP(hp)+'" r="3" fill="#ffad66"/><text x="'+px+'" y="'+(bottom+18)+'" text-anchor="middle" fill="#c4d6de" font-size="10">'+p.rpm+'</text><text x="'+px+'" y="'+(bottom+36)+'" text-anchor="middle" fill="#7ee0b5" font-size="10">'+p.torque+' Nm</text><text x="'+px+'" y="'+(bottom+54)+'" text-anchor="middle" fill="#ffad66" font-size="10">'+hp+' hp</text>'}chart.innerHTML=content}
function readDynoPoints(){return [...document.querySelectorAll('#dyno-points tr')].map(row=>({rpm:Number(row.children[0].querySelector('input').value),torque:Number(row.children[1].querySelector('input').value)}))}function torqueForRPM(points,rpm){const sorted=[...points].filter(p=>Number.isFinite(p.rpm)&&Number.isFinite(p.torque)).sort((a,b)=>a.rpm-b.rpm);if(!sorted.length)return 0;if(rpm<=sorted[0].rpm)return sorted[0].torque;for(let i=1;i<sorted.length;i++){if(rpm<=sorted[i].rpm){const a=sorted[i-1],b=sorted[i],fraction=(rpm-a.rpm)/(b.rpm-a.rpm);return a.torque+fraction*(b.torque-a.torque)}}return sorted[sorted.length-1].torque}function syncDynoSliders(points){const maxTorque=Math.max(0,...points.map(p=>Number.isFinite(p.torque)?p.torque:0)),sliderMax=Math.max(1000,Math.ceil(maxTorque/500)*500+500);document.querySelectorAll('#dyno-sliders input').forEach(input=>{const rpm=Number(input.dataset.rpm),torque=Math.round(torqueForRPM(points,rpm));input.max=sliderMax;input.value=torque;input.nextElementSibling.textContent=torque+' Nm'})}function renderDynoSliders(points){const container=document.querySelector('#dyno-sliders');if(!container.children.length){for(let rpm=1000;rpm<=8000;rpm+=1000){const label=document.createElement('label');label.innerHTML='<span>'+rpm+' RPM</span><input type="range" min="0" max="1000" step="1" data-rpm="'+rpm+'"><output>0 Nm</output>';container.append(label)}}syncDynoSliders(points)}
let renderedDynoMap='',dynoDirty=false;function renderDynoMap(points,force=false){if(dynoDirty&&!force)return;const signature=JSON.stringify(points);if(signature===renderedDynoMap)return;renderedDynoMap=signature;document.querySelector('#dyno-points').innerHTML=points.map((p,i)=>'<tr><td><input aria-label="RPM point '+(i+1)+'" type="number" min="0" max="8000" step="100" value="'+p.rpm+'"></td><td><input aria-label="Torque point '+(i+1)+'" type="number" min="0" step="1" value="'+p.torque+'"></td><td><button type="button" data-remove="'+i+'">Remove</button></td></tr>').join('');renderDynoSliders(points);drawDynoChart(points)}
document.querySelector('#dyno-points').addEventListener('input',()=>{const points=readDynoPoints();drawDynoChart(points);syncDynoSliders(points)});document.querySelector('#dyno-sliders').addEventListener('input',e=>{if(e.target.type!=='range')return;const rpm=Number(e.target.dataset.rpm),points=readDynoPoints().filter(p=>p.rpm!==rpm);points.push({rpm,torque:Number(e.target.value)});points.sort((a,b)=>a.rpm-b.rpm);dynoDirty=true;document.querySelector('#dyno-status').textContent='Unsaved changes';renderedDynoMap='';renderDynoMap(points,true)});function updateTelemetry(w){renderDynoMap(w.dynoMap||[]);const speed=Math.round(Math.abs(w.car.speed)*.36);document.querySelector('#gear').textContent=gearName(w.gear);document.querySelector('#rpm-value').textContent=Math.round(w.car.rpm);document.querySelector('#rpm-meter').value=w.car.rpm;document.querySelector('#speed-value').textContent=speed+' km/h';document.querySelector('#speed-meter').value=speed;document.querySelector('#engine-torque-value').textContent=w.car.engineTorque.toFixed(1)+' Nm';document.querySelector('#gear-ratio-value').textContent=w.car.gearRatio.toFixed(3);document.querySelector('#final-drive-value').textContent=w.car.finalDrive.toFixed(3);const torqueDirection=w.gear<0?'−':'',torqueGate=w.car.torqueEnabled?1:0;document.querySelector('#torque-calculation').textContent=torqueDirection+w.car.engineTorque.toFixed(1)+' Nm × '+Math.round(w.car.throttle*100)+'% × '+w.car.gearRatio.toFixed(3)+' × '+w.car.finalDrive.toFixed(3)+' × '+w.car.drivetrainEfficiency.toFixed(2)+' × '+torqueGate+' = '+w.car.rearWheelTorque.toFixed(1)+' Nm';document.querySelector('#gearbox-speed').textContent=Math.round(w.car.gearboxOutputRPM)+' RPM';document.querySelector('#diff-speed').textContent=Math.round(w.car.differentialOutputRPM)+' RPM';document.querySelector('#tire-circumference').textContent=w.car.tireCircumferenceM.toFixed(3)+' m';document.querySelector('#tire-radius').textContent=w.car.tireRadiusM.toFixed(3)+' m';document.querySelector('#wheel-force-calculation').textContent=w.car.rearWheelTorque.toFixed(1)+' Nm ÷ '+w.car.tireRadiusM.toFixed(3)+' m = '+w.car.rearWheelForce.toFixed(1)+' N';document.querySelector('#vehicle-mass').textContent=w.car.vehicleMassKg.toFixed(0)+' kg';document.querySelector('#rolling-force-calculation').textContent='0.01 × '+w.car.vehicleMassKg.toFixed(0)+' kg × 9.81 m/s² = '+w.car.rollingResistanceN.toFixed(1)+' N';document.querySelector('#net-force-calculation').textContent=w.car.rearWheelForce.toFixed(1)+' N − '+w.car.rollingResistanceN.toFixed(1)+' N = '+w.car.netDriveForceN.toFixed(1)+' N';document.querySelector('#engine-state').textContent=w.car.engineRunning?'Engine running':'Engine stalled · shift down or select neutral';document.querySelector('#status').textContent=w.car.limiterActive?'REV LIMITER':'Tick '+w.tick}
function draw(w){const svg=document.createElementNS(ns,'svg');svg.setAttribute('viewBox','0 0 '+w.width+' '+w.height);svg.setAttribute('role','img');svg.setAttribute('aria-label','Top-down car driving area');const bg=document.createElementNS(ns,'rect');bg.setAttribute('width',w.width);bg.setAttribute('height',w.height);bg.setAttribute('fill','#31563f');svg.append(bg);for(let x=40;x<w.width;x+=80){const line=document.createElementNS(ns,'path');line.setAttribute('d','M '+x+' 0 V '+w.height);line.setAttribute('stroke','#ffffff');line.setAttribute('stroke-opacity','.035');line.setAttribute('stroke-width','2');svg.append(line)}const car=document.createElementNS(ns,'g');car.setAttribute('transform','translate('+w.car.x+' '+w.car.y+') rotate('+(w.car.heading*180/Math.PI)+')');const shadow=document.createElementNS(ns,'path');shadow.setAttribute('d','M -12 -26 Q -16 -23 -16 -14 L -16 17 Q -16 26 -10 28 L 10 28 Q 16 26 16 17 L 16 -14 Q 16 -23 10 -26 Z');shadow.setAttribute('transform','translate(3 4)');shadow.setAttribute('fill','#17212b');car.append(shadow);const body=document.createElementNS(ns,'path');body.setAttribute('d','M -12 -26 Q -16 -23 -16 -14 L -16 17 Q -16 26 -10 28 L 10 28 Q 16 26 16 17 L 16 -14 Q 16 -23 10 -26 Z');body.setAttribute('fill','#e85f4a');body.setAttribute('stroke','#ffd5c9');body.setAttribute('stroke-width','2');car.append(body);const glass=document.createElementNS(ns,'path');glass.setAttribute('d','M -11 -13 L -9 -21 L 9 -21 L 11 -13 L 10 -5 L -10 -5 Z');glass.setAttribute('fill','#90d3e8');glass.setAttribute('stroke','#20333d');glass.setAttribute('stroke-width','2');car.append(glass);const rear=document.createElementNS(ns,'path');rear.setAttribute('d','M -10 12 L 10 12 L 8 20 L -8 20 Z');rear.setAttribute('fill','#b5dbe3');car.append(rear);svg.append(car);board.replaceChildren(svg);updateTelemetry(w);document.querySelector('#status').textContent='Tick '+w.tick}
document.querySelector('#dyno-points').addEventListener('input',()=>{dynoDirty=true;document.querySelector('#dyno-status').textContent='Unsaved changes'});document.querySelector('#dyno-add').addEventListener('click',()=>{const rows=[...document.querySelectorAll('#dyno-points tr')],last=rows.at(-1),rpm=last?Number(last.children[0].querySelector('input').value):0,torque=last?Number(last.children[1].querySelector('input').value):200;if(rows.length>=32){document.querySelector('#dyno-status').textContent='Maximum 32 points';return}const nextRPM=Math.min(8000,rpm+1000);if(nextRPM<=rpm){document.querySelector('#dyno-status').textContent='No higher RPM available';return}const points=rows.map(row=>({rpm:Number(row.children[0].querySelector('input').value),torque:Number(row.children[1].querySelector('input').value)}));points.push({rpm:nextRPM,torque});dynoDirty=true;renderedDynoMap='';renderDynoMap(points,true)});document.querySelector('#dyno-points').addEventListener('click',e=>{const i=e.target.dataset.remove;if(i===undefined)return;const points=[...document.querySelectorAll('#dyno-points tr')].map(row=>({rpm:Number(row.children[0].querySelector('input').value),torque:Number(row.children[1].querySelector('input').value)}));points.splice(Number(i),1);dynoDirty=true;renderedDynoMap='';renderDynoMap(points,true)});document.querySelector('#dyno-save').addEventListener('click',async()=>{const points=[...document.querySelectorAll('#dyno-points tr')].map(row=>({rpm:Number(row.children[0].querySelector('input').value),torque:Number(row.children[1].querySelector('input').value)}));const r=await fetch('/api/dyno',{method:'POST',headers:{'Content-Type':'application/json'},body:JSON.stringify({points})});document.querySelector('#dyno-status').textContent=r.ok?'Dyno map saved':await r.text();if(r.ok){dynoDirty=false;renderedDynoMap=JSON.stringify(points)}});async function refresh(){const r=await fetch('/api/world');if(r.ok)draw(await r.json())}
const keys=new Set(['w','a','s','d','arrowup','arrowdown','arrowleft','arrowright',' ']);document.addEventListener('keydown',e=>{const k=e.key.toLowerCase();if(k==='q'||k==='e'){e.preventDefault();if(!e.repeat)shift(k==='q'?'down':'up');return}if(keys.has(k)){e.preventDefault();if(!held.has(k)){held.add(k);control()}}});document.addEventListener('keyup',e=>{const k=e.key.toLowerCase();if(held.delete(k))control()});window.addEventListener('blur',()=>{held.clear();control()});refresh();setInterval(refresh,33);
</script></body></html>`

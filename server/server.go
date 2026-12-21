package server

import (
	"encoding/json"
	"errors"
	"net/http"
	"strconv"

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
	mux.HandleFunc("POST /api/move", s.move)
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

func (s *Handler) move(w http.ResponseWriter, r *http.Request) {
	dx, errX := strconv.Atoi(r.URL.Query().Get("dx"))
	dy, errY := strconv.Atoi(r.URL.Query().Get("dy"))
	if errX != nil || errY != nil {
		http.Error(w, "dx and dy must be integers", http.StatusBadRequest)
		return
	}
	world, err := s.engine.Move(dx, dy)
	if err != nil {
		status := http.StatusBadRequest
		if errors.Is(err, shared.ErrOutOfBounds) {
			status = http.StatusConflict
		}
		http.Error(w, err.Error(), status)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(world)
}

const page = `<!doctype html>
<html lang="en"><head><meta charset="utf-8"><meta name="viewport" content="width=device-width,initial-scale=1">
<title>Game</title><style>
:root{color-scheme:dark;font:16px system-ui,sans-serif;background:#101820;color:#eaf3f6}body{margin:0;min-height:100vh;display:grid;place-items:center}main{width:min(92vw,900px);text-align:center}h1{font-size:1.4rem;font-weight:600}#board{width:100%;border:1px solid #304452;border-radius:12px;overflow:hidden}svg{display:block;width:100%;height:auto}.hint{color:#9fb3bd;font-size:.9rem}
</style></head><body><main><h1>Game foundation</h1><div id="board"></div><p id="status" class="hint">Use arrow keys or WASD to move.</p></main>
<script>
async function refresh(){const r=await fetch('/api/world');const w=await r.json();const ns='http://www.w3.org/2000/svg',svg=document.createElementNS(ns,'svg');svg.setAttribute('viewBox','0 0 '+(w.width*48)+' '+(w.height*48));svg.setAttribute('role','img');svg.setAttribute('aria-label','Game board');const bg=document.createElementNS(ns,'rect');bg.setAttribute('width','100%');bg.setAttribute('height','100%');bg.setAttribute('fill','#17212b');svg.append(bg);for(let y=0;y<w.height;y++)for(let x=0;x<w.width;x++){const tile=document.createElementNS(ns,'rect');tile.setAttribute('x',x*48+2);tile.setAttribute('y',y*48+2);tile.setAttribute('width','44');tile.setAttribute('height','44');tile.setAttribute('rx','5');tile.setAttribute('fill','#22313d');tile.setAttribute('stroke','#304452');svg.append(tile)}const player=document.createElementNS(ns,'circle');player.setAttribute('cx',w.player.x*48+24);player.setAttribute('cy',w.player.y*48+24);player.setAttribute('r','15');player.setAttribute('fill','#7ee0b5');player.setAttribute('stroke','#d1ffeb');player.setAttribute('stroke-width','3');svg.append(player);const board=document.querySelector('#board');board.replaceChildren(svg);document.querySelector('#status').textContent='Tick '+w.tick+' · Position '+w.player.x+', '+w.player.y+' · Arrow keys / WASD';}
async function move(dx,dy){await fetch('/api/move?dx='+dx+'&dy='+dy,{method:'POST'});refresh()}
document.addEventListener('keydown',e=>{const k=e.key.toLowerCase(),m={arrowup:[0,-1],w:[0,-1],arrowdown:[0,1],s:[0,1],arrowleft:[-1,0],a:[-1,0],arrowright:[1,0],d:[1,0]}[k];if(m){e.preventDefault();move(...m)}});refresh();
</script></body></html>`

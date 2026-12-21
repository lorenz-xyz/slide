package server

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"gittea.dev/lorenz-xyz/slide/shared"
)

func TestWorldEndpointReturnsSimulationState(t *testing.T) {
	handler := NewHandler(shared.New())
	recorder := httptest.NewRecorder()
	handler.ServeHTTP(recorder, httptest.NewRequest(http.MethodGet, "/api/world", nil))
	if recorder.Code != http.StatusOK {
		t.Fatalf("GET /api/world status = %d, want 200", recorder.Code)
	}
	var world shared.World
	if err := json.NewDecoder(recorder.Body).Decode(&world); err != nil {
		t.Fatalf("decode world: %v", err)
	}
	if world.Gear != 1 || len(world.DynoMap) != 9 || world.Car.VehicleMassKG != 1170 {
		t.Fatalf("unexpected initial world: gear=%d points=%d mass=%v", world.Gear, len(world.DynoMap), world.Car.VehicleMassKG)
	}
}

func TestControlEndpointValidation(t *testing.T) {
	handler := NewHandler(shared.New())
	for _, test := range []struct {
		name string
		body string
		want int
	}{{"valid", `{"throttle":1,"steering":-0.5,"brake":false}`, http.StatusNoContent}, {"out of range", `{"throttle":2}`, http.StatusBadRequest}, {"unknown field", `{"throttle":0,"unknown":true}`, http.StatusBadRequest}, {"trailing JSON", `{"throttle":0} {}`, http.StatusBadRequest}} {
		t.Run(test.name, func(t *testing.T) {
			recorder := httptest.NewRecorder()
			request := httptest.NewRequest(http.MethodPost, "/api/control", strings.NewReader(test.body))
			handler.ServeHTTP(recorder, request)
			if recorder.Code != test.want {
				t.Fatalf("POST /api/control status = %d, want %d", recorder.Code, test.want)
			}
		})
	}
}

func TestShiftEndpoint(t *testing.T) {
	engine := shared.New()
	handler := NewHandler(engine)
	recorder := httptest.NewRecorder()
	handler.ServeHTTP(recorder, httptest.NewRequest(http.MethodPost, "/api/shift?direction=up", nil))
	if recorder.Code != http.StatusOK || engine.Snapshot().Gear != 2 {
		t.Fatalf("shift up response=%d gear=%d", recorder.Code, engine.Snapshot().Gear)
	}
	recorder = httptest.NewRecorder()
	handler.ServeHTTP(recorder, httptest.NewRequest(http.MethodPost, "/api/shift?direction=sideways", nil))
	if recorder.Code != http.StatusBadRequest {
		t.Fatalf("invalid shift status = %d, want 400", recorder.Code)
	}
}

func TestDynoEndpointUpdatesMapAndRejectsInvalidMap(t *testing.T) {
	engine := shared.New()
	handler := NewHandler(engine)
	request := httptest.NewRequest(http.MethodPost, "/api/dyno", strings.NewReader(`{"points":[{"rpm":0,"torque":10},{"rpm":8000,"torque":2500}]}`))
	recorder := httptest.NewRecorder()
	handler.ServeHTTP(recorder, request)
	if recorder.Code != http.StatusNoContent {
		t.Fatalf("valid dyno status = %d, want 204: %s", recorder.Code, recorder.Body.String())
	}
	if got := engine.Snapshot().DynoMap[1].Torque; got != 2500 {
		t.Fatalf("saved torque = %v, want 2500", got)
	}
	recorder = httptest.NewRecorder()
	request = httptest.NewRequest(http.MethodPost, "/api/dyno", strings.NewReader(`{"points":[{"rpm":100,"torque":1},{"rpm":100,"torque":2}]}`))
	handler.ServeHTTP(recorder, request)
	if recorder.Code != http.StatusBadRequest {
		t.Fatalf("invalid dyno status = %d, want 400", recorder.Code)
	}
}

func TestIndexServesBuiltFrontend(t *testing.T) {
	handler := NewHandler(shared.New())
	recorder := httptest.NewRecorder()
	handler.ServeHTTP(recorder, httptest.NewRequest(http.MethodGet, "/", nil))
	if recorder.Code != http.StatusOK {
		t.Fatalf("GET / status = %d, want 200: %s", recorder.Code, recorder.Body.String())
	}
	if !strings.Contains(recorder.Body.String(), `<div id="root"></div>`) {
		t.Fatal("frontend entry point does not contain the React root")
	}
}

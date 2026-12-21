package shared

import (
	"errors"
	"math"
	"testing"
)

func TestTireCircumference20560R15(t *testing.T) {
	got := tireCircumferenceMeters()
	want := 1.9697785938008003
	if math.Abs(got-want) > 1e-12 {
		t.Fatalf("tire circumference = %.12f, want %.12f", got, want)
	}
}

func TestTorqueAtRPMInterpolatesAndClamps(t *testing.T) {
	points := []DynoPoint{{RPM: 1000, Torque: 100}, {RPM: 3000, Torque: 200}}
	for _, test := range []struct {
		name string
		rpm  float64
		want float64
	}{{"below first", 0, 100}, {"between points", 2000, 150}, {"above last", 4000, 200}} {
		t.Run(test.name, func(t *testing.T) {
			if got := torqueAtRPM(points, test.rpm); got != test.want {
				t.Fatalf("torqueAtRPM(%v) = %v, want %v", test.rpm, got, test.want)
			}
		})
	}
}

func TestSetDynoMapValidationAndSnapshotCopy(t *testing.T) {
	engine := New()
	points := []DynoPoint{{RPM: 0, Torque: 100}, {RPM: 8000, Torque: 5000}}
	if err := engine.SetDynoMap(points); err != nil {
		t.Fatalf("SetDynoMap(valid) error = %v", err)
	}
	points[0].Torque = 900
	snapshot := engine.Snapshot()
	if snapshot.DynoMap[0].Torque != 100 {
		t.Fatalf("map retained caller mutation: got %v Nm", snapshot.DynoMap[0].Torque)
	}
	snapshot.DynoMap[0].Torque = 800
	if got := engine.Snapshot().DynoMap[0].Torque; got != 100 {
		t.Fatalf("snapshot retained caller mutation: got %v Nm", got)
	}
	invalid := [][]DynoPoint{
		{{RPM: 100, Torque: 1}},
		{{RPM: 100, Torque: 1}, {RPM: 100, Torque: 2}},
		{{RPM: 200, Torque: 1}, {RPM: 100, Torque: 2}},
		{{RPM: -1, Torque: 1}, {RPM: 100, Torque: 2}},
		{{RPM: 0, Torque: -1}, {RPM: 100, Torque: 2}},
		{{RPM: 0, Torque: math.Inf(1)}, {RPM: 100, Torque: 2}},
		{{RPM: 0, Torque: 1}, {RPM: 8001, Torque: 2}},
	}
	for _, points := range invalid {
		if err := engine.SetDynoMap(points); !errors.Is(err, ErrInvalidDynoMap) {
			t.Errorf("SetDynoMap(%v) error = %v, want ErrInvalidDynoMap", points, err)
		}
	}
}

func TestSetControlRejectsInvalidValues(t *testing.T) {
	engine := New()
	invalid := []Control{
		{Throttle: -0.1}, {Throttle: 1.1}, {Throttle: math.NaN()},
		{Steering: -1.1}, {Steering: 1.1}, {Steering: math.Inf(1)},
	}
	for _, control := range invalid {
		if err := engine.SetControl(control); !errors.Is(err, ErrInvalidControl) {
			t.Errorf("SetControl(%+v) error = %v, want ErrInvalidControl", control, err)
		}
	}
	if err := engine.SetControl(Control{Throttle: 1, Steering: -1}); err != nil {
		t.Fatalf("SetControl(valid) error = %v", err)
	}
}

func TestStepUsesDynoTorqueAndRollingResistance(t *testing.T) {
	engine := New()
	if err := engine.SetDynoMap([]DynoPoint{{RPM: 0, Torque: 100}, {RPM: 8000, Torque: 100}}); err != nil {
		t.Fatal(err)
	}
	if err := engine.SetControl(Control{Throttle: 1}); err != nil {
		t.Fatal(err)
	}
	engine.Step(1.0 / 60)
	car := engine.Snapshot().Car
	wantWheelTorque := 100 * 3.321 * 4.083 * 0.85
	if math.Abs(car.RearWheelTorque-wantWheelTorque) > 1e-9 {
		t.Fatalf("rear wheel torque = %v, want %v", car.RearWheelTorque, wantWheelTorque)
	}
	if car.EngineTorque != 100 {
		t.Fatalf("engine torque = %v, want 100", car.EngineTorque)
	}
	wantWheelForce := wantWheelTorque / tireRadiusMeters()
	if math.Abs(car.RearWheelForce-wantWheelForce) > 1e-9 {
		t.Fatalf("rear wheel force = %v, want %v", car.RearWheelForce, wantWheelForce)
	}
	wantRollingResistance := 0.01 * 1170 * 9.81
	if math.Abs(car.RollingResistanceN-wantRollingResistance) > 1e-9 {
		t.Fatalf("rolling resistance = %v, want %v", car.RollingResistanceN, wantRollingResistance)
	}
	if math.Abs(car.NetDriveForceN-(wantWheelForce-wantRollingResistance)) > 1e-9 {
		t.Fatalf("net drive force = %v, want %v", car.NetDriveForceN, wantWheelForce-wantRollingResistance)
	}
	if car.VehicleMassKG != 1170 {
		t.Fatalf("vehicle mass = %v, want 1170", car.VehicleMassKG)
	}
}

func TestShiftClampsAtReverseAndFifth(t *testing.T) {
	engine := New()
	for i := 0; i < 10; i++ {
		engine.Shift(1)
	}
	if got := engine.Snapshot().Gear; got != 5 {
		t.Fatalf("gear after upshifts = %d, want 5", got)
	}
	for i := 0; i < 10; i++ {
		engine.Shift(-1)
	}
	if got := engine.Snapshot().Gear; got != -1 {
		t.Fatalf("gear after downshifts = %d, want -1", got)
	}
}

func TestStepIgnoresInvalidDelta(t *testing.T) {
	engine := New()
	for _, dt := range []float64{0, -1, 0.26, math.NaN(), math.Inf(1)} {
		engine.Step(dt)
	}
	if got := engine.Snapshot().Tick; got != 0 {
		t.Fatalf("tick after invalid deltas = %d, want 0", got)
	}
}

package shared

import (
	"errors"
	"math"
	"sync"
)

const (
	Width  = 960.0
	Height = 600.0
)

var ErrInvalidControl = errors.New("throttle must be between 0 and 1 and steering between -1 and 1")
var ErrInvalidDynoMap = errors.New("dyno map needs 2 to 32 points with increasing RPM from 0 to 8000 and finite non-negative torque")

type Car struct {
	X                     float64 `json:"x"`
	Y                     float64 `json:"y"`
	Heading               float64 `json:"heading"`
	Speed                 float64 `json:"speed"`
	RPM                   float64 `json:"rpm"`
	EngineTorque          float64 `json:"engineTorque"`
	GearRatio             float64 `json:"gearRatio"`
	FinalDrive            float64 `json:"finalDrive"`
	Throttle              float64 `json:"throttle"`
	DrivetrainEfficiency  float64 `json:"drivetrainEfficiency"`
	Brake                 bool    `json:"brake"`
	TorqueEnabled         bool    `json:"torqueEnabled"`
	RearWheelTorque       float64 `json:"rearWheelTorque"`
	RearWheelForce        float64 `json:"rearWheelForce"`
	TireRadiusM           float64 `json:"tireRadiusM"`
	VehicleMassKG         float64 `json:"vehicleMassKg"`
	RollingResistanceN    float64 `json:"rollingResistanceN"`
	NetDriveForceN        float64 `json:"netDriveForceN"`
	GearboxOutputRPM      float64 `json:"gearboxOutputRPM"`
	DifferentialOutputRPM float64 `json:"differentialOutputRPM"`
	TireCircumferenceM    float64 `json:"tireCircumferenceM"`
	EngineRunning         bool    `json:"engineRunning"`
	LimiterActive         bool    `json:"limiterActive"`
}

type World struct {
	Width   float64     `json:"width"`
	Height  float64     `json:"height"`
	Car     Car         `json:"car"`
	Gear    int         `json:"gear"`
	Tick    uint64      `json:"tick"`
	DynoMap []DynoPoint `json:"dynoMap"`
}

type DynoPoint struct {
	RPM    float64 `json:"rpm"`
	Torque float64 `json:"torque"`
}

type Control struct {
	Throttle float64 `json:"throttle"`
	Steering float64 `json:"steering"`
	Brake    bool    `json:"brake"`
}

type Engine struct {
	mu      sync.RWMutex
	world   World
	control Control
	gear    int
	limiter bool
	paused  bool
}

func New() *Engine {
	dynoMap := []DynoPoint{
		{RPM: 0, Torque: 100}, {RPM: 1000, Torque: 100},
		{RPM: 2000, Torque: 125}, {RPM: 3000, Torque: 160},
		{RPM: 4000, Torque: 250}, {RPM: 5000, Torque: 340},
		{RPM: 6000, Torque: 340}, {RPM: 7000, Torque: 284},
		{RPM: 8000, Torque: 172},
	}
	return &Engine{world: World{
		Width: Width, Height: Height,
		Car: Car{
			X: Width / 2, Y: Height / 2, RPM: 1100,
			EngineTorque: torqueAtRPM(dynoMap, 1100), GearRatio: gearRatio(1),
			FinalDrive: 4.083, DrivetrainEfficiency: 0.85,
			TireCircumferenceM: tireCircumferenceMeters(), TireRadiusM: tireRadiusMeters(), VehicleMassKG: 1170, EngineRunning: true,
		},
		Gear: 1, DynoMap: dynoMap,
	}, gear: 1}
}

func (e *Engine) Snapshot() World {
	e.mu.RLock()
	defer e.mu.RUnlock()
	world := e.world
	world.DynoMap = append([]DynoPoint(nil), e.world.DynoMap...)
	return world
}

func (e *Engine) SetPaused(paused bool) {
	e.mu.Lock()
	e.paused = paused
	e.mu.Unlock()
}

func (e *Engine) Reset() {
	initial := New()
	e.mu.Lock()
	e.world = initial.world
	e.control = initial.control
	e.gear = initial.gear
	e.limiter = initial.limiter
	e.paused = initial.paused
	e.mu.Unlock()
}

func (e *Engine) SetDynoMap(points []DynoPoint) error {
	if len(points) < 2 || len(points) > 32 {
		return ErrInvalidDynoMap
	}
	for i, point := range points {
		if math.IsNaN(point.RPM) || math.IsInf(point.RPM, 0) || point.RPM < 0 || point.RPM > 8000 ||
			math.IsNaN(point.Torque) || math.IsInf(point.Torque, 0) || point.Torque < 0 ||
			(i > 0 && point.RPM <= points[i-1].RPM) {
			return ErrInvalidDynoMap
		}
	}
	e.mu.Lock()
	e.world.DynoMap = append([]DynoPoint(nil), points...)
	e.mu.Unlock()
	return nil
}

func (e *Engine) SetControl(control Control) error {
	if math.IsNaN(control.Throttle) || math.IsNaN(control.Steering) ||
		math.IsInf(control.Throttle, 0) || math.IsInf(control.Steering, 0) ||
		control.Throttle < 0 || control.Throttle > 1 ||
		control.Steering < -1 || control.Steering > 1 {
		return ErrInvalidControl
	}
	e.mu.Lock()
	e.control = control
	e.mu.Unlock()
	return nil
}

func (e *Engine) Shift(direction int) int {
	if direction != -1 && direction != 1 {
		return e.Snapshot().Gear
	}
	e.mu.Lock()
	defer e.mu.Unlock()
	e.gear += direction
	if e.gear < -1 {
		e.gear = -1
	}
	if e.gear > 5 {
		e.gear = 5
	}
	e.world.Gear = e.gear
	return e.gear
}

func (e *Engine) Step(dt float64) {
	if dt <= 0 || dt > 0.25 || math.IsNaN(dt) || math.IsInf(dt, 0) {
		return
	}

	e.mu.Lock()
	defer e.mu.Unlock()
	if e.paused {
		return
	}

	const (
		brakePower    = 520.0
		wheelbase     = 56.0
		maxSteerAngle = 0.55
		carRadius     = 24.0
		idleRPM       = 1100.0
		stallRPM      = 1000.0
		redlineRPM    = 8000.0
		limiterDrop   = 3200.0
		finalDrive    = 4.083
		drivetrainEff = 0.85
		vehicleMass   = 1170.0
		rollingCoeff  = 0.01
		gravity       = 9.81
	)

	car := &e.world.Car
	car.TireRadiusM = tireRadiusMeters()
	car.VehicleMassKG = vehicleMass
	car.GearRatio = gearRatio(e.gear)
	car.FinalDrive = finalDrive
	car.Throttle = e.control.Throttle
	car.DrivetrainEfficiency = drivetrainEff
	car.Brake = e.control.Brake
	wheelRadius := tireRadiusMeters()
	gearRatio := gearRatio(e.gear)
	speedMPS := math.Abs(car.Speed) * 0.1
	wheelRPM := speedMPS / wheelRadius * 60 / (2 * math.Pi)
	car.DifferentialOutputRPM = wheelRPM
	car.GearboxOutputRPM = wheelRPM * finalDrive
	if gearRatio > 0 {
		wheelRPM *= gearRatio * finalDrive
	}
	if !car.EngineRunning && (e.gear <= 2 || e.gear == 0) && e.control.Throttle > 0 {
		car.EngineRunning = true
		car.RPM = idleRPM
	}
	lugging := e.gear >= 3 && e.control.Throttle > 0 && speedMPS < minimumLaunchSpeed(e.gear)
	if car.EngineRunning {
		var targetRPM float64
		if e.gear == 0 {
			targetRPM = idleRPM + e.control.Throttle*4800
		} else if lugging {
			targetRPM = wheelRPM + e.control.Throttle*400
		} else {
			targetRPM = math.Max(idleRPM, wheelRPM) + e.control.Throttle*1000
		}
		limiterDemand := targetRPM >= redlineRPM && e.control.Throttle > 0 && e.gear != 0
		if e.limiter {
			car.RPM = math.Max(0, car.RPM-limiterDrop*dt)
			if car.RPM <= redlineRPM-400 {
				e.limiter = false
			}
		} else {
			targetRPM = math.Min(redlineRPM, targetRPM)
			car.RPM += (targetRPM - car.RPM) * math.Min(1, dt*6)
			if limiterDemand && car.RPM >= redlineRPM-100 {
				car.RPM = redlineRPM
				e.limiter = true
			}
		}
		if lugging && car.RPM <= stallRPM {
			car.EngineRunning = false
		}
	} else {
		car.RPM = math.Max(0, car.RPM-6000*dt)
		e.limiter = false
	}
	car.LimiterActive = e.limiter
	car.EngineTorque = torqueAtRPM(e.world.DynoMap, car.RPM)
	car.RearWheelTorque = 0
	car.TorqueEnabled = car.EngineRunning && !e.limiter && e.gear != 0 && e.control.Throttle > 0 && !e.control.Brake
	if car.TorqueEnabled {
		direction := 1.0
		if e.gear < 0 {
			direction = -1
		}
		car.RearWheelTorque = direction * car.EngineTorque * car.Throttle * car.GearRatio * car.FinalDrive * car.DrivetrainEfficiency
	}
	car.RearWheelForce = car.RearWheelTorque / car.TireRadiusM
	rollingDirection := math.Copysign(1, car.Speed)
	if car.Speed == 0 {
		if car.RearWheelForce == 0 {
			rollingDirection = 0
		} else {
			rollingDirection = math.Copysign(1, car.RearWheelForce)
		}
	}
	car.RollingResistanceN = rollingDirection * rollingCoeff * vehicleMass * gravity
	car.NetDriveForceN = car.RearWheelForce - car.RollingResistanceN
	if car.Speed == 0 && math.Abs(car.RearWheelForce) <= rollingCoeff*vehicleMass*gravity {
		car.RollingResistanceN = car.RearWheelForce
		car.NetDriveForceN = 0
	}
	if e.control.Brake {
		car.Speed = approachZero(car.Speed, brakePower*dt)
	} else {
		nextSpeed := car.Speed + car.NetDriveForceN/vehicleMass*10*dt
		if car.RearWheelForce == 0 && car.Speed != 0 && math.Signbit(nextSpeed) != math.Signbit(car.Speed) {
			nextSpeed = 0
		}
		car.Speed = nextSpeed
	}
	if e.gear > 0 {
		car.Speed = math.Max(-100, math.Min(gearSpeed(e.gear), car.Speed))
	} else if e.gear < 0 {
		car.Speed = math.Max(-gearSpeed(e.gear), math.Min(gearSpeed(5), car.Speed))
	} else {
		car.Speed = math.Max(-100, math.Min(gearSpeed(5), car.Speed))
	}

	steerAngle := e.control.Steering * maxSteerAngle
	car.Heading += car.Speed / wheelbase * math.Tan(steerAngle) * dt
	car.X += math.Sin(car.Heading) * car.Speed * dt
	car.Y -= math.Cos(car.Heading) * car.Speed * dt

	car.X = math.Max(carRadius, math.Min(e.world.Width-carRadius, car.X))
	car.Y = math.Max(carRadius, math.Min(e.world.Height-carRadius, car.Y))
	if car.X == carRadius || car.X == e.world.Width-carRadius ||
		car.Y == carRadius || car.Y == e.world.Height-carRadius {
		car.Speed = 0
	}
	e.world.Tick++
}

func gearRatio(gear int) float64 {
	switch gear {
	case -1:
		return 3.382
	case 1:
		return 3.321
	case 2:
		return 1.902
	case 3:
		return 1.308
	case 4:
		return 1.000
	case 5:
		return 0.759
	default:
		return 0
	}
}

func gearSpeed(gear int) float64 {
	ratio := gearRatio(gear)
	if ratio <= 0 {
		return 0
	}
	return 8000 * tireCircumferenceMeters() / (60 * ratio * 4.083) * 10
}

func tireCircumferenceMeters() float64 {
	const (
		tireWidthMM = 205.0
		aspectRatio = 0.60
		rimDiameter = 15.0
		mmPerInch   = 25.4
	)
	diameterMM := rimDiameter*mmPerInch + 2*tireWidthMM*aspectRatio
	return math.Pi * diameterMM / 1000
}

func tireRadiusMeters() float64 {
	return tireCircumferenceMeters() / (2 * math.Pi)
}

func torqueAtRPM(points []DynoPoint, rpm float64) float64 {
	if rpm <= points[0].RPM {
		return points[0].Torque
	}
	for i := 1; i < len(points); i++ {
		if rpm <= points[i].RPM {
			span := points[i].RPM - points[i-1].RPM
			fraction := (rpm - points[i-1].RPM) / span
			return points[i-1].Torque + fraction*(points[i].Torque-points[i-1].Torque)
		}
	}
	return points[len(points)-1].Torque
}

func minimumLaunchSpeed(gear int) float64 {
	speeds := [...]float64{0, 0, 0, 2, 4, 6}
	if gear < 0 || gear >= len(speeds) {
		return 0
	}
	return speeds[gear]
}

func approachZero(value, amount float64) float64 {
	if value > amount {
		return value - amount
	}
	if value < -amount {
		return value + amount
	}
	return 0
}

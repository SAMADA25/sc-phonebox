package main

import (
	"context"
	"math"
	"os"
	"time"

	pb "sc-phonebox/telemetry"
)

func ptr[T any](v T) *T { return &v }

// demoFrame makes a telemetry frame: everything after it is the same path as the real game.
func demoFrame(scene string, t float64) *pb.TelemetryStreamResponse {
	wave := func(lo, hi, period float64) float32 {
		return float32(lo + (hi-lo)*(0.5+0.5*math.Sin(2*math.Pi*t/period)))
	}
	on, off := &pb.Availability{Enabled: true, Active: true}, &pb.Availability{Enabled: true}
	loc := func(names ...string) *pb.ActorLocation {
		l := &pb.ActorLocation{}
		for _, n := range names {
			l.Hierarchy = append(l.Hierarchy, &pb.LocationName{Id: n, DisplayName: n})
		}
		return l
	}
	actor := &pb.ActorState{Locomotion: pb.ActorLocomotionState_ACTOR_LOCOMOTION_STATE_SEATED, CrewRole: pb.ActorCrewRole_ACTOR_CREW_ROLE_PILOT,
		OperatorMode: ptr(pb.ActorOperatorMode_ACTOR_OPERATOR_MODE_FLIGHT), UecBalance: 1284500, Location: loc("Stanton", "Crusader", "Orison")}
	g := func(c, m float32) *pb.Gauge { return &pb.Gauge{Current: c, Max: m} }
	f := &pb.TelemetryStreamResponse{Game: &pb.GameFrame{State: pb.GameState_GAME_STATE_IN_GAME}, Actor: &pb.ActorFrame{State: actor,
		Vitals: &pb.ActorVitals{Health: g(92, 100), Oxygen: g(98, 100), Hunger: g(61, 100), Thirst: g(28, 100), BodyTemperature: g(37, 45), HeartRate: wave(74, 88, 9)}}}
	if scene == "foot" {
		actor.Locomotion, actor.CrewRole, actor.OperatorMode = pb.ActorLocomotionState_ACTOR_LOCOMOTION_STATE_ON_FOOT, 0, nil
		actor.Location.ArmisticeZone, actor.CrimeStat = true, 2
		actor.TrackedContract = &pb.ActorContract{Details: &pb.ContractDetails{Title: "Delivery", CurrentObjective: &pb.ContractObjective{Text: "Drop the crate at Orison"}, ObjectivesCompleted: 1, ObjectivesTotal: 3}}
		return f
	}
	nominal := pb.VehicleAnnunciator_ANNUNCIATOR_STATE_NOMINAL
	ann := &pb.VehicleAnnunciator{Pwr: nominal, Wpn: nominal, Thr: nominal, Shld: nominal, Cool: pb.VehicleAnnunciator_ANNUNCIATOR_STATE_MINOR_ON,
		Qdrv: nominal, Radr: nominal, Prox: nominal, Hit: nominal, Misl: nominal}
	dep, ret := pb.VehicleComponentDeploymentState_VEHICLE_COMPONENT_DEPLOYMENT_STATE_DEPLOYING, pb.VehicleComponentDeploymentState_VEHICLE_COMPONENT_DEPLOYMENT_STATE_RETRACTED
	v := &pb.VehicleState{Name: "Demo ship", LightsEnabled: true, Health: ptr(float32(.96)), Annunciators: ann,
		Doors:      &pb.VehicleDoorState{OpenState: pb.VehicleDoorState_DOOR_OPEN_STATE_CLOSED, LockState: pb.VehicleDoorState_DOOR_LOCK_STATE_LOCKED},
		Power:      &pb.VehiclePowerState{Powerplants: true, Engines: true, Weapons: false, ShieldGenerators: true},
		Shields:    &pb.VehicleShields{Level: wave(.3, 1, 11)},
		MasterMode: &pb.VehicleMasterModeState{Mode: pb.VehicleMasterMode_VEHICLE_MASTER_MODE_SCM, Spooled: true},
		Flight: &pb.VehicleFlight{State: &pb.VehicleFlightState{Gear: &dep, Vtol: &ret},
			Settings: &pb.VehicleFlightSettings{IfcsCoupled: on, IfcsGSafe: on, IfcsEsp: off, IfcsSpeedLimiter: off, IfcsGravityCompensation: on, IfcsProximityAssist: on, IfcsStability: on, IfcsWindCompensation: off},
			Instruments: &pb.VehicleFlightInstruments{Speed: wave(40, 215, 13), HydrogenFuel: .82, QuantumFuel: ptr(float32(.31)), GMeter: g(wave(.8, 3.4, 5), 6),
				Boost: &pb.VehicleThrusterBoost{Reserves: wave(.1, 1, 8)}, Altitude: ptr(wave(900, 2400, 17)), Heading: wave(80, 130, 23)}},
		QuantumTravel: &pb.VehicleQuantumTravel{State: pb.QuantumTravelState_QUANTUM_TRAVEL_STATE_IDLE, SpoolRatio: wave(0, 1, 6)}}
	f.Vehicle = &pb.VehicleFrame{State: v}
	f.Weapons = &pb.WeaponsFrame{Settings: &pb.WeaponsSettings{}}
	switch scene {
	case "quantum":
		left := math.Mod(200-t, 200)
		v.MasterMode.Mode, v.Flight.State.Gear = pb.VehicleMasterMode_VEHICLE_MASTER_MODE_NAVIGATION, &ret
		v.Flight.Instruments.Speed, v.Flight.Instruments.Altitude = 1.9e8, nil
		actor.OperatorMode = ptr(pb.ActorOperatorMode_ACTOR_OPERATOR_MODE_QUANTUM_NAVIGATION)
		v.QuantumTravel = &pb.VehicleQuantumTravel{State: pb.QuantumTravelState_QUANTUM_TRAVEL_STATE_TRAVELING, SpoolRatio: 1, CalibrationRatio: 1,
			Destination: &pb.LocationName{DisplayName: "microTech"}, EtaSeconds: ptr(float32(left)), RemainingDistanceM: ptr(left * 1.9e8)}
	case "mining":
		actor.OperatorMode = ptr(pb.ActorOperatorMode_ACTOR_OPERATOR_MODE_MINING)
		actor.Location = loc("Stanton", "Hurston", "Aberdeen")
	}
	return f
}

// demo cycles through the situations (or stays on the given one: flight, quantum, mining, foot).
func demo(ctx context.Context) error {
	c, err := loadConfig()
	if err != nil {
		return err
	}
	defer func() { _ = c.push("sc", Snapshot{Why: "Demo ended"}, 60) }()
	scenes, send, start := []string{"flight", "quantum", "mining", "foot"}, publisher(c), time.Now()
	if len(os.Args) > 2 {
		scenes = os.Args[2:]
	}
	var tr tracker
	for tick := time.NewTicker(pushEvery); ; {
		now := time.Now()
		t := now.Sub(start).Seconds()
		s := tr.snapshot(demoFrame(scenes[int(t/8)%len(scenes)], t), now)
		s.Demo = true
		send(s)
		select {
		case <-ctx.Done():
			return nil
		case <-tick.C:
		}
	}
}

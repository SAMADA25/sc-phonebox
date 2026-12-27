package main

import (
	"math"
	"strings"
	"time"

	pb "sc-phonebox/telemetry"
)

// Snapshot is what the phone page receives (pushed value "sc").
// A nil pointer means the ship does not have that system.
type Snapshot struct {
	Connected bool      `json:"c"`
	Demo      bool      `json:"demo,omitempty"`
	Why       string    `json:"why,omitempty"`
	InGame    bool      `json:"ingame"`
	Dead      bool      `json:"dead,omitempty"`
	Role      string    `json:"role,omitempty"`
	Op        string    `json:"op,omitempty"`
	Move      string    `json:"move,omitempty"`
	Place     string    `json:"place,omitempty"`
	Armistice bool      `json:"arm,omitempty"`
	Crime     uint32    `json:"crime"`
	UEC       int64     `json:"uec"`
	Contract  *Contract `json:"contract,omitempty"`
	Vitals    *Vitals   `json:"vit,omitempty"`
	Ship      *Ship     `json:"ship,omitempty"`
	Gimbals   *bool     `json:"gimbals,omitempty"`
}

type Contract struct {
	Title string `json:"title"`
	Goal  string `json:"goal,omitempty"`
	Done  uint32 `json:"done"`
	Total uint32 `json:"total"`
	Ends  int64  `json:"ends,omitempty"`
}

type Vitals struct {
	Health float64 `json:"hp"`
	Oxygen float64 `json:"o2"`
	Hunger float64 `json:"food"`
	Thirst float64 `json:"drink"`
	Temp   float64 `json:"temp"`
	Heart  float64 `json:"bpm"`
}

type Quantum struct {
	State string  `json:"st"`
	Spool float64 `json:"spool"`
	Cal   float64 `json:"cal"`
	Dest  string  `json:"dest,omitempty"`
	ETA   float64 `json:"eta,omitempty"`
	Dist  float64 `json:"dist,omitempty"`
}

type Ship struct {
	Name    string           `json:"name"`
	Lights  bool             `json:"lights"`
	Doors   *bool            `json:"doors,omitempty"`  // open
	Locked  *bool            `json:"locked,omitempty"` // locked
	Hull    *float64         `json:"hull,omitempty"`
	Shield  *float64         `json:"shield,omitempty"`
	Mode    string           `json:"mode,omitempty"`
	Spooled bool             `json:"spooled"`
	Landed  bool             `json:"landed"`
	Gear    string           `json:"gear,omitempty"`
	VTOL    string           `json:"vtol,omitempty"`
	Wings   string           `json:"wings,omitempty"`
	Speed   float64          `json:"speed"`
	Alt     *float64         `json:"alt,omitempty"`
	Radar   float64          `json:"ralt"`
	VS      float64          `json:"vs"`
	Heading float64          `json:"hdg"`
	H2      float64          `json:"h2"`
	QT      *float64         `json:"qt,omitempty"`
	G       *float64         `json:"g,omitempty"`
	Boost   *float64         `json:"boost,omitempty"`
	Boosted bool             `json:"boosting,omitempty"`
	Set     map[string]bool  `json:"set,omitempty"`
	Power   map[string]bool  `json:"pw,omitempty"`
	Lamps   map[string]int32 `json:"ann,omitempty"`
	Quantum *Quantum         `json:"q,omitempty"`
}

func round(v float64, step float64) float64 {
	if math.IsNaN(v) || math.IsInf(v, 0) {
		return 0
	}
	return math.Round(v/step) * step
}

func r2(v float32) float64 { return math.Round(round(float64(v), 0.01)*100) / 100 }

func ratio(g *pb.Gauge) float64 {
	if g == nil || g.Max <= 0 {
		return 0
	}
	return r2(g.Current / g.Max)
}

// enumTail : VEHICLE_MASTER_MODE_SCM -> scm ; empty for UNSPECIFIED.
func enumTail(name, prefix string) string {
	s := strings.ToLower(strings.TrimPrefix(name, prefix))
	if s == "unspecified" {
		return ""
	}
	return s
}

func deploy(s *pb.VehicleComponentDeploymentState) string {
	if s == nil {
		return ""
	}
	return enumTail(s.String(), "VEHICLE_COMPONENT_DEPLOYMENT_STATE_")
}

// tracker keeps what only arrives as an event (the character's death).
type tracker struct{ deadUntil time.Time }

func (t *tracker) events(f *pb.EventsFrame, now time.Time) {
	for _, e := range f.GetEvents() {
		switch e.Type {
		case pb.GameEvent_GAME_EVENT_TYPE_ACTOR_DEAD:
			t.deadUntil = now.Add(30 * time.Second)
		case pb.GameEvent_GAME_EVENT_TYPE_ACTOR_RESPAWN, pb.GameEvent_GAME_EVENT_TYPE_ACTOR_SPAWN:
			t.deadUntil = time.Time{}
		}
	}
}

func (t *tracker) snapshot(f *pb.TelemetryStreamResponse, now time.Time) Snapshot {
	s := Snapshot{Connected: true, Dead: now.Before(t.deadUntil),
		InGame: f.GetGame().GetState() == pb.GameState_GAME_STATE_IN_GAME}
	if !s.InGame {
		return s
	}
	if a := f.GetActor().GetState(); a != nil {
		s.Role = enumTail(a.CrewRole.String(), "ACTOR_CREW_ROLE_")
		s.Move = enumTail(a.Locomotion.String(), "ACTOR_LOCOMOTION_STATE_")
		if a.OperatorMode != nil {
			s.Op = enumTail(a.OperatorMode.String(), "ACTOR_OPERATOR_MODE_")
		}
		s.Crime, s.UEC = a.CrimeStat, a.UecBalance
		if l := a.Location; l != nil {
			s.Armistice = l.ArmisticeZone
			if n := len(l.Hierarchy); n > 0 {
				s.Place = place(l.Hierarchy)
			}
		}
		if d := a.GetTrackedContract().GetDetails(); d != nil {
			s.Contract = &Contract{Title: d.Title, Goal: d.GetCurrentObjective().GetText(), Done: d.ObjectivesCompleted, Total: d.ObjectivesTotal, Ends: d.GetEndsAtUnixMs()}
		}
	}
	if v := f.GetActor().GetVitals(); v != nil {
		s.Vitals = &Vitals{Health: ratio(v.Health), Oxygen: ratio(v.Oxygen), Hunger: ratio(v.Hunger), Thirst: ratio(v.Thirst),
			Temp: round(float64(v.GetBodyTemperature().GetCurrent()), 1), Heart: round(float64(v.HeartRate), 1)}
	}
	if w := f.GetWeapons().GetSettings(); w != nil {
		s.Gimbals = &w.GimbalsLocked
	}
	if v := f.GetVehicle().GetState(); v != nil && (v.Name != "" || v.ClassName != "") {
		s.Ship = ship(v)
	}
	return s
}

// place returns the last two levels, most precise first.
func place(h []*pb.LocationName) string {
	last := h[len(h)-1].DisplayName
	if len(h) > 1 && h[len(h)-2].DisplayName != last {
		return last + " · " + h[len(h)-2].DisplayName
	}
	return last
}

func ship(v *pb.VehicleState) *Ship {
	s := &Ship{Name: v.Name, Lights: v.LightsEnabled}
	if s.Name == "" {
		s.Name = v.ClassName
	}
	if d := v.Doors; d != nil {
		if d.OpenState != pb.VehicleDoorState_DOOR_OPEN_STATE_UNSPECIFIED {
			o := d.OpenState == pb.VehicleDoorState_DOOR_OPEN_STATE_OPENED
			s.Doors = &o
		}
		if d.LockState != pb.VehicleDoorState_DOOR_LOCK_STATE_UNSPECIFIED {
			l := d.LockState == pb.VehicleDoorState_DOOR_LOCK_STATE_LOCKED
			s.Locked = &l
		}
	}
	opt := func(p *float32) *float64 {
		if p == nil {
			return nil
		}
		x := r2(*p)
		return &x
	}
	s.Hull = opt(v.Health)
	if v.Shields != nil {
		s.Shield = opt(&v.Shields.Level)
	}
	if m := v.MasterMode; m != nil {
		s.Mode, s.Spooled = enumTail(m.Mode.String(), "VEHICLE_MASTER_MODE_"), m.Spooled
	}
	if p := v.Power; p != nil {
		s.Power = map[string]bool{"main": p.Powerplants, "engines": p.Engines, "weapons": p.Weapons, "shields": p.ShieldGenerators}
	}
	if a := v.Annunciators; a != nil {
		s.Lamps = map[string]int32{"PWR": int32(a.Pwr), "WPN": int32(a.Wpn), "THR": int32(a.Thr), "SHLD": int32(a.Shld), "COOL": int32(a.Cool),
			"QDRV": int32(a.Qdrv), "RADR": int32(a.Radr), "PROX": int32(a.Prox), "HIT": int32(a.Hit), "MISL": int32(a.Misl)}
	}
	if q := v.QuantumTravel; q != nil {
		s.Quantum = &Quantum{State: enumTail(q.State.String(), "QUANTUM_TRAVEL_STATE_"), Spool: r2(q.SpoolRatio), Cal: r2(q.CalibrationRatio),
			Dest: q.GetDestination().GetDisplayName(), ETA: round(float64(q.GetEtaSeconds()), 1), Dist: round(q.GetRemainingDistanceM(), 1000)}
	}
	f := v.Flight
	if f == nil {
		return s
	}
	if st := f.State; st != nil {
		s.Landed, s.Gear, s.VTOL, s.Wings = st.IsLanded, deploy(st.Gear), deploy(st.Vtol), deploy(st.Transformation)
	}
	if i := f.Instruments; i != nil {
		s.Speed, s.Radar, s.VS = round(float64(i.Speed), 1), round(float64(i.RadarAltitude), 1), round(float64(i.VerticalSpeedIndicator), 1)
		s.Heading, s.H2, s.QT = round(float64(i.Heading), 1), r2(i.HydrogenFuel), opt(i.QuantumFuel)
		if i.Altitude != nil {
			a := round(float64(*i.Altitude), 1)
			s.Alt = &a
		}
		if i.GMeter != nil {
			g := math.Round(float64(i.GMeter.Current)*10) / 10
			s.G = &g
		}
		if i.Boost != nil {
			s.Boost, s.Boosted = opt(&i.Boost.Reserves), i.Boost.Engaged
		}
	}
	if x := f.Settings; x != nil {
		s.Set = map[string]bool{}
		for k, a := range map[string]*pb.Availability{"coupled": x.IfcsCoupled, "esp": x.IfcsEsp, "grav": x.IfcsGravityCompensation,
			"gsafe": x.IfcsGSafe, "limiter": x.IfcsSpeedLimiter, "prox": x.IfcsProximityAssist, "stab": x.IfcsStability,
			"core": x.IfcsCore, "wind": x.IfcsWindCompensation, "cmd": x.IfcsCommandBehaviour} {
			if a.GetEnabled() {
				s.Set[k] = a.Active
			}
		}
		s.Set["night"] = x.FlightLightAmplification
	}
	return s
}

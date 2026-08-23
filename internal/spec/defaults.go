package spec

// Default inflow and air density used when the case document leaves the
// operating point unspecified.
const (
	DefaultInflowMPS  = 10.0
	DefaultAirDensity = 1.225
)

// ApplyDefaults fills in operating-point values that were left at zero:
// the free-stream velocity and the air density. Geometry fields such as
// the blade count, the radius or the tip speed ratio have no defaults
// and are left untouched so that validation keeps rejecting them.
func (s *RotorSpec) ApplyDefaults() {
	if s.InflowMPS <= 0 {
		s.InflowMPS = DefaultInflowMPS
	}
	if s.AirDensity <= 0 {
		s.AirDensity = DefaultAirDensity
	}
}

package spec

const (
	DefaultInflowMPS  = 10.0
	DefaultAirDensity = 1.225
)

func (s *RotorSpec) ApplyDefaults() {
	if s.InflowMPS <= 0 {
		s.InflowMPS = DefaultInflowMPS
	}
	if s.AirDensity <= 0 {
		s.AirDensity = DefaultAirDensity
	}
}

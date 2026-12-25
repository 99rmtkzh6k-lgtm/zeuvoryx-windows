// Package zeuscore implements the local assistant policy independently of the scanner.
package zeuscore

const GiB uint64 = 1 << 30

type Resources struct {
 Known bool
 Total, Available uint64
 ScanActive bool
}

type Policy struct {
 Profile string
 Model string
 Voice bool
 SpeechOnDemand bool
}

// Select returns eligibility, not evidence that a model or voice is installed.
// Windows can report less usable RAM than the nominal installed capacity.
// Unknown or inconsistent measurements and active scans prohibit model loading.
func Select(r Resources) Policy {
 p := Policy{Profile:"eco", Voice:true, SpeechOnDemand:true}
 if !r.Known || r.Total == 0 || r.Available > r.Total || r.ScanActive {
  return p
 }
 if r.Total >= 15*GiB && r.Available >= 6*GiB {
  p.Profile = "complete"
  p.Model = "Qwen2.5-1.5B-Instruct-Q4_K_M"
  p.SpeechOnDemand = false
 } else if r.Total >= 7*GiB && r.Available >= 3*GiB {
  p.Profile = "balanced"
  p.Model = "Qwen2.5-0.5B-Instruct-Q4_K_M"
 }
 return p
}

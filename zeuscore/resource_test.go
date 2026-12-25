package zeuscore

import "testing"

func TestResourcePolicy(t *testing.T) {
 cases := []struct {
  name string
  resources Resources
  profile, model string
  demand bool
 }{
  {"unknown", Resources{}, "eco", "", true},
  {"inconsistent", Resources{true, 8*GiB, 9*GiB, false}, "eco", "", true},
  {"basic", Resources{true, 4*GiB, 3*GiB, false}, "eco", "", true},
  {"balanced", Resources{true, 8*GiB, 3*GiB, false}, "balanced", "Qwen2.5-0.5B-Instruct-Q4_K_M", true},
  {"balanced pressure", Resources{true, 8*GiB, 3*GiB-1, false}, "eco", "", true},
  {"complete", Resources{true, 16*GiB, 6*GiB, false}, "complete", "Qwen2.5-1.5B-Instruct-Q4_K_M", false},
  {"complete pressure", Resources{true, 16*GiB, 6*GiB-1, false}, "balanced", "Qwen2.5-0.5B-Instruct-Q4_K_M", true},
  {"scanner priority", Resources{true, 32*GiB, 24*GiB, true}, "eco", "", true},
 }
 for _, c := range cases {
  t.Run(c.name, func(t *testing.T) {
   p := Select(c.resources)
   if p.Profile != c.profile || p.Model != c.model || !p.Voice || p.SpeechOnDemand != c.demand {
    t.Fatalf("unexpected policy: %+v", p)
   }
  })
 }
}

package zeuscore

import (
 "context"
 "errors"
 "sync"
 "time"
)

var ErrUnavailable = errors.New("local inference unavailable")
var ErrBusy = errors.New("local inference busy")

// Infer must honor cancellation and return only after its resources are released.
type Infer func(context.Context, string, string) (string, error)

type Controller struct {
 mu sync.Mutex
 resources Resources
 cancel context.CancelFunc
 busy bool
}

func (c *Controller) Update(r Resources) {
 c.mu.Lock()
 defer c.mu.Unlock()
 old := Select(c.resources)
 c.resources = r
 next := Select(r)
 if c.cancel != nil && (next.Model == "" || next.Model != old.Model) {
  c.cancel()
 }
}

func (c *Controller) Ask(ctx context.Context, question string, infer Infer) (string, error) {
 if infer == nil || len(question) == 0 || len(question) > 8192 {
  return "", ErrUnavailable
 }
 c.mu.Lock()
 p := Select(c.resources)
 if p.Model == "" {
  c.mu.Unlock()
  return "", ErrUnavailable
 }
 if c.busy {
  c.mu.Unlock()
  return "", ErrBusy
 }
 run, cancel := context.WithTimeout(ctx, 30*time.Second)
 c.cancel, c.busy = cancel, true
 c.mu.Unlock()
 defer func() {
  cancel()
  c.mu.Lock()
  c.cancel, c.busy = nil, false
  c.mu.Unlock()
 }()
 if err := run.Err(); err != nil { return "", err }
 answer, err := infer(run, p.Model, question)
 if run.Err() != nil { return "", run.Err() }
 if err != nil { return "", err }
 if len(answer) == 0 || len(answer) > 32768 { return "", ErrUnavailable }
 return answer, nil
}

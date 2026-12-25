package main

// desktopExitReason describes an observed lifecycle outcome. A message-loop
// return alone is not evidence of a voluntary close or a browser failure.
type desktopExitReason uint8

const (
	desktopExitUnknown desktopExitReason = iota
	desktopExitVoluntary
	desktopExitRecoverable
	desktopExitFatal
)

// recoverUI permits recreation only after an explicitly classified failure.
// Unknown outcomes retain the existing shutdown policy.
func (r desktopExitReason) recoverUI() bool {
	return r == desktopExitRecoverable
}

func (r desktopExitReason) stopApplication() bool {
	return !r.recoverUI()
}

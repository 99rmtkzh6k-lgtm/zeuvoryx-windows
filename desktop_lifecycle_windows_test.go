package main

import "testing"

func TestDesktopExitPolicy(t *testing.T) {
	for _, tc := range []struct {
		reason desktopExitReason
		recover bool
	}{
		{desktopExitUnknown, false},
		{desktopExitVoluntary, false},
		{desktopExitRecoverable, true},
		{desktopExitFatal, false},
		{desktopExitReason(255), false},
	} {
		if tc.reason.recoverUI() != tc.recover || tc.reason.stopApplication() == tc.recover {
			t.Fatalf("unexpected lifecycle policy for reason %d", tc.reason)
		}
	}
}

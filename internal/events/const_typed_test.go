package events

import "testing"

func TestCmdTyped_IsADistinctBit(t *testing.T) {
	for _, f := range []EventFlag{CmdSkipScripts, CmdSecretly, CmdIsRequeue, CmdBlockInput, CmdUnBlockInput, CmdFollowStep} {
		if f&CmdTyped != 0 {
			t.Fatalf("CmdTyped overlaps flag %b", f)
		}
	}
	var f EventFlag
	if f.Has(CmdTyped) {
		t.Fatal("zero flags must not read as typed")
	}
	f = CmdTyped
	if !f.Has(CmdTyped) {
		t.Fatal("CmdTyped not detected")
	}
}

func TestCmdButtonStay_IsADistinctBit(t *testing.T) {
	for _, f := range []EventFlag{CmdSkipScripts, CmdSecretly, CmdIsRequeue, CmdBlockInput, CmdUnBlockInput, CmdFollowStep, CmdTyped, CmdButton} {
		if f&CmdButtonStay != 0 {
			t.Fatalf("CmdButtonStay overlaps flag %b", f)
		}
	}
	if CmdButton.Has(CmdButtonStay) {
		t.Fatal("a button press must not read as a stay press")
	}
}

func TestCmdButton_IsADistinctBit(t *testing.T) {
	for _, f := range []EventFlag{CmdSkipScripts, CmdSecretly, CmdIsRequeue, CmdBlockInput, CmdUnBlockInput, CmdFollowStep, CmdTyped} {
		if f&CmdButton != 0 {
			t.Fatalf("CmdButton overlaps flag %b", f)
		}
	}
	if CmdTyped.Has(CmdButton) {
		t.Fatal("a typed line must not read as a button press")
	}
}

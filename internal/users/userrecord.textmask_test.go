package users

import (
	"strings"
	"testing"

	"github.com/GoMudEngine/GoMud/internal/connections"
)

// captureTextMask replaces the TEXTMASK send seams for one test.
func captureTextMask(t *testing.T, websocket bool) *[]string {
	t.Helper()
	var sent []string
	oldWS, oldSend := textMaskIsWebsocket, textMaskSend
	textMaskIsWebsocket = func(connections.ConnectionId) bool { return websocket }
	textMaskSend = func(b []byte, _ ...connections.ConnectionId) { sent = append(sent, string(b)) }
	t.Cleanup(func() { textMaskIsWebsocket, textMaskSend = oldWS, oldSend })
	return &sent
}

func TestInputMasked(t *testing.T) {
	u := NewTestUser(701, "maskuser", "Mask", 7001)
	if u.InputMasked() {
		t.Fatal("no prompt: not masked")
	}
	p, _ := u.StartPrompt("password", "")
	p.Ask("plain?", []string{})
	if u.InputMasked() {
		t.Fatal("plain question: not masked")
	}
	p.Ask("secret?", []string{}).MaskInput()
	u.SyncTextMask()
	if !u.InputMasked() {
		t.Fatal("masked question: masked")
	}
	r := &rec{}
	u.sessionMu.Lock()
	u.activeMenu = &openMenu{m: testMenu(), s: r.session()}
	u.sessionMu.Unlock()
	u.SyncTextMask()
	if u.InputMasked() {
		t.Fatal("a menu open over the prompt: not masked")
	}
}

// InputMasked is called from the connection goroutine, so it returns only
// the stored flag and never reads the prompt (#868 review).
func TestInputMasked_ReadsStoredFlagNotPrompt(t *testing.T) {
	captureTextMask(t, false)
	u := NewTestUser(705, "maskuser5", "Mask5", 7006)
	p, _ := u.StartPrompt("password", "")
	q := p.Ask("secret?", []string{}).MaskInput()
	u.SyncTextMask()
	if !u.InputMasked() {
		t.Fatal("stored true after sync")
	}
	q.Flags = 0 // mutated without a sync
	if !u.InputMasked() {
		t.Fatal("InputMasked must not look at the prompt")
	}
	u.SyncTextMask()
	if u.InputMasked() {
		t.Fatal("the next sync must clear it")
	}
}

func TestStartPromptReplacingMaskedPromptClearsIt(t *testing.T) {
	sent := captureTextMask(t, true)
	u := NewTestUser(706, "maskuser6", "Mask6", 7007)
	p, _ := u.StartPrompt("password", "")
	p.Ask("secret?", []string{}).MaskInput()
	u.SyncTextMask()
	u.StartPrompt("other", "")
	if u.InputMasked() || len(*sent) != 2 || (*sent)[1] != "TEXTMASK:false" {
		t.Fatalf("replacing the prompt must unmask: masked=%v sent=%v", u.InputMasked(), *sent)
	}
}

func TestSyncTextMask_SendsOnlyOnChange(t *testing.T) {
	sent := captureTextMask(t, true)
	u := NewTestUser(702, "maskuser2", "Mask2", 7002)

	u.SyncTextMask()
	if len(*sent) != 0 {
		t.Fatalf("unmasked start must send nothing, sent %v", *sent)
	}
	p, _ := u.StartPrompt("password", "")
	p.Ask("secret?", []string{}).MaskInput()
	u.SyncTextMask()
	u.SyncTextMask()
	if len(*sent) != 1 || (*sent)[0] != "TEXTMASK:true" {
		t.Fatalf("want one TEXTMASK:true, sent %v", *sent)
	}
	u.ClearPrompt() // syncs
	if len(*sent) != 2 || (*sent)[1] != "TEXTMASK:false" {
		t.Fatalf("want TEXTMASK:false after ClearPrompt, sent %v", *sent)
	}
	u.SyncTextMask()
	if len(*sent) != 2 {
		t.Fatalf("no change, no send: %v", *sent)
	}
}

func TestSyncTextMask_NotWebsocketSendsNothing(t *testing.T) {
	sent := captureTextMask(t, false)
	u := NewTestUser(703, "maskuser3", "Mask3", 7003)
	p, _ := u.StartPrompt("password", "")
	p.Ask("secret?", []string{}).MaskInput()
	u.SyncTextMask()
	if len(*sent) != 0 {
		t.Fatalf("telnet connection must get no TEXTMASK, sent %v", *sent)
	}
}

// maskedDrop opens a masked password question for a web client, then lets a
// fight drop it, which sets the next typed line aside (plan 3c K31). It
// returns what was sent after the question's own TEXTMASK:true.
func maskedDrop(t *testing.T, websocket bool) (*UserRecord, *[]string) {
	t.Helper()
	sent := captureTextMask(t, websocket)
	u := menuUser()
	maskedPassword(t, u)
	*sent = nil
	startCombat(t, u)
	u.CheckMenuInterrupts()
	if !u.secretLinePending() {
		t.Fatal("premise: the fight's drop set the next line aside")
	}
	return u, sent
}

// O9: a drop under a masked question tells the web client a set-aside began
// (SETASIDE:true, once), and the box stays a password field (no TEXTMASK).
func TestSyncTextMask_MaskedDropSendsSetAsideOnce(t *testing.T) {
	u, sent := maskedDrop(t, true)
	u.SyncTextMask()
	if len(*sent) != 1 || (*sent)[0] != "SETASIDE:true" {
		t.Fatalf("want one SETASIDE:true and no TEXTMASK, sent %v", *sent)
	}
}

// O9: the line set aside ends the set-aside; the next sync unmasks the box
// and tells the client the set-aside is over.
func TestSyncTextMask_DiscardSendsSetAsideFalse(t *testing.T) {
	u, sent := maskedDrop(t, true)
	u.DiscardSecretLine()
	u.SyncTextMask()
	want := []string{"SETASIDE:true", "TEXTMASK:false", "SETASIDE:false"}
	if len(*sent) != len(want) {
		t.Fatalf("want %v, sent %v", want, *sent)
	}
	for i := range want {
		if (*sent)[i] != want[i] {
			t.Fatalf("want %v, sent %v", want, *sent)
		}
	}
}

// O9: the web client reports its box empty (Char.Input.Cleared), so a
// pending set-aside ends at once and the box unmasks.
func TestEndSecretLineAside_EndsAPendingSetAside(t *testing.T) {
	u, sent := maskedDrop(t, true)
	u.EndSecretLineAside()
	if u.InputMasked() {
		t.Fatal("ending the set-aside left the input masked")
	}
	if u.secretLinePending() {
		t.Fatal("the set-aside is still pending")
	}
	// Exactly these frames, in this order: the box unmasks before the
	// client is told the set-aside is over, so Enter stays held until then.
	want := []string{"SETASIDE:true", "TEXTMASK:false", "SETASIDE:false"}
	if strings.Join(*sent, ",") != strings.Join(want, ",") {
		t.Fatalf("want %v, sent %v", want, *sent)
	}
	u.EndSecretLineAside() // a late second report
	if len(*sent) != len(want) {
		t.Fatalf("a second end sent more: %v", *sent)
	}
}

// O9: with no set-aside pending, EndSecretLineAside changes nothing, even
// with a masked question open (the box must stay a password field).
func TestEndSecretLineAside_NonePendingSendsNothing(t *testing.T) {
	sent := captureTextMask(t, true)
	u := menuUser()
	maskedPassword(t, u)
	*sent = nil
	u.EndSecretLineAside()
	if len(*sent) != 0 {
		t.Fatalf("no set-aside pending: want nothing sent, sent %v", *sent)
	}
	if !u.InputMasked() {
		t.Fatal("the open password question was unmasked")
	}
}

// O9: telnet gets no SETASIDE; its echo is already masked by the server.
func TestSyncTextMask_TelnetGetsNoSetAside(t *testing.T) {
	u, sent := maskedDrop(t, false)
	u.DiscardSecretLine()
	u.SyncTextMask()
	if len(*sent) != 0 {
		t.Fatalf("telnet connection must get no SETASIDE, sent %v", *sent)
	}
}

// O9: a new connection starts with nothing set aside, so it is sent nothing:
// what the old connection was told does not carry over.
func TestSyncTextMask_NewConnectionResetsSetAside(t *testing.T) {
	u, sent := maskedDrop(t, true)
	*sent = nil
	u.connectionId = 7010 // reconnect: the client starts unmasked
	u.SyncTextMask()
	if len(*sent) != 0 {
		t.Fatalf("a new connection must be sent nothing, sent %v", *sent)
	}
	if u.secretLinePending() {
		t.Fatal("the set-aside outlived the connection")
	}
}

func TestSyncTextMask_NewConnectionResets(t *testing.T) {
	sent := captureTextMask(t, true)
	u := NewTestUser(704, "maskuser4", "Mask4", 7004)
	p, _ := u.StartPrompt("password", "")
	p.Ask("secret?", []string{}).MaskInput()
	u.SyncTextMask()
	if len(*sent) != 1 {
		t.Fatalf("first sync: %v", *sent)
	}
	u.connectionId = 7005 // reconnect: the client starts unmasked
	u.SyncTextMask()
	if len(*sent) != 2 || (*sent)[1] != "TEXTMASK:true" {
		t.Fatalf("a new connection must be told again, sent %v", *sent)
	}
}

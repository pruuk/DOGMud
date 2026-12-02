package users

import (
	"github.com/GoMudEngine/GoMud/internal/connections"
	"github.com/GoMudEngine/GoMud/internal/messaging"
)

// SecretLineAsideLine is what the player reads when a line typed under a
// masked question a fight dropped is set aside unsent (plan 3c K31).
const SecretLineAsideLine = `You set that aside; nothing was sent.`

// DiscardSecretLine takes the one-shot flag a dropped masked question set
// (clearPromptForRuleLocked, plan 3c K31) and reports whether the line in
// hand must be dropped unsent, saying SecretLineAsideLine when it does. Only
// a line typed by hand may take it: the caller never asks for a button
// press, which leaves the flag and the mask alone, because the half-typed
// secret is still in the player's command box. World goroutine; the caller
// must not hold sessionMu.
func (u *UserRecord) DiscardSecretLine() bool {
	u.sessionMu.Lock()
	was := u.secretLineAside
	u.secretLineAside = false
	u.sessionMu.Unlock()
	if !was {
		return false
	}
	u.SendText(messaging.CategorySystem, SecretLineAsideLine)
	return true
}

// secretLinePending reports whether a line is waiting to be set aside
// (K31), without taking the flag.
func (u *UserRecord) secretLinePending() bool {
	u.sessionMu.Lock()
	defer u.sessionMu.Unlock()
	return u.secretLineAside
}

// endSecretLineAside drops the flag without a line, then lets the input
// unmask (K31). World goroutine; the caller must not hold sessionMu.
func (u *UserRecord) endSecretLineAside() {
	u.sessionMu.Lock()
	u.secretLineAside = false
	u.sessionMu.Unlock()
	u.SyncTextMask()
}

// inputMaskedLocked reads the prompt itself, so it may run only on the world
// goroutine (the one that writes the prompt) with sessionMu held.
func (u *UserRecord) inputMaskedLocked() bool {
	if u.activeMenu != nil || u.activePrompt == nil {
		return false
	}
	return u.activePrompt.GetNextQuestion().Masked()
}

// InputMasked reports whether the player's next line answers a secret
// question, such as a password (#868): the echo shows * and the line stays
// out of input history. It is also true while a line typed under a dropped
// masked question waits to be set aside (plan 3c K31).
//
// It is called from the connection goroutine, which must never read prompt
// internals (the world goroutine writes them without a lock). So it returns
// only the flag SyncTextMask last stored under sessionMu.
func (u *UserRecord) InputMasked() bool {
	u.sessionMu.Lock()
	defer u.sessionMu.Unlock()
	return u.inputMasked
}

// Seams for tests: whether a connection is a web client, and how bytes reach it.
var (
	textMaskIsWebsocket = connections.IsWebsocket
	textMaskSend        = connections.SendTo
)

// sendTextMask tells a web client to switch its command box to a password
// field or back. Synchronous, as login does it, so the field has switched
// before the player starts typing.
func sendTextMask(connId connections.ConnectionId, masked bool) {
	if !textMaskIsWebsocket(connId) {
		return // telnet: the server's echo is already masked
	}
	cmd := "TEXTMASK:false"
	if masked {
		cmd = "TEXTMASK:true"
	}
	textMaskSend([]byte(cmd), connId)
}

// SyncTextMask recomputes whether the next line is a secret answer from the
// prompt, stores it for InputMasked (every connection type), and sends a web
// client TEXTMASK when the state changed since the last send on this
// connection (#868). World goroutine only. Called after each line is handled,
// whenever a prompt is cleared or replaced, and at login and reconnect. The
// caller must not hold sessionMu.
func (u *UserRecord) SyncTextMask() {
	connId := u.ConnectionId()
	u.sessionMu.Lock()
	if u.textMaskConn != connId { // a new connection starts unmasked
		u.textMaskConn, u.textMaskSent = connId, false
		u.secretLineAside = false // and with nothing set aside (K31)
	}
	// A line set aside after a masked question dropped stays masked until
	// it arrives (K31): the web field stays a password field, telnet's echo
	// stays *, and the line stays out of input history.
	masked := u.inputMaskedLocked() || u.secretLineAside
	u.inputMasked = masked
	changed := masked != u.textMaskSent
	u.textMaskSent = masked
	u.sessionMu.Unlock()
	if changed {
		sendTextMask(connId, masked)
	}
}

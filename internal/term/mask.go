package term

// MaskEcho returns what to draw for data while the player's answer is a
// secret (#868): one * per printable character (a multi-byte letter shows
// one), other bytes unchanged, as the login handler does. The echo of each
// keystroke (inputhandlers) and the typed text a prompt redraw puts back
// after the prompt (users.CommandPromptBody, plan 3c K31) both draw it.
func MaskEcho(data []byte) []byte {
	out := make([]byte, 0, len(data))
	for _, b := range data {
		switch {
		case b >= 0x80 && b < 0xC0: // UTF-8 continuation byte
		case b >= 32 && b != 127:
			out = append(out, '*')
		default:
			out = append(out, b)
		}
	}
	return out
}

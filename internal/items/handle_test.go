package items

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

// The one handle grammar: "@<uuid>" and "@pile:<key>", trimmed; anything
// else is no handle.
func TestParseHandle(t *testing.T) {
	h, ok := ParseHandle("@abc123")
	assert.True(t, ok)
	assert.Equal(t, Handle{UUID: "abc123"}, h)
	h, ok = ParseHandle("  @ abc123  ")
	assert.True(t, ok, "trims around the sigil")
	assert.Equal(t, Handle{UUID: "abc123"}, h)
	h, ok = ParseHandle(PileRef("502.2.0"))
	assert.True(t, ok)
	assert.Equal(t, Handle{Pile: true, PileKey: "502.2.0"}, h)
	_, ok = ParseHandle("dagger")
	assert.False(t, ok)
	_, ok = ParseHandle("!502:abc")
	assert.False(t, ok, "a ShorthandId ref is no handle")
	assert.True(t, IsHandle("@x"))
	assert.False(t, IsHandle("x@"))
}

// Matches: a UUID handle is that item; a pile ref a copy of its pile under
// the holder's spoiled test, and nothing for a holder with none.
func TestHandleMatches(t *testing.T) {
	a, b := Item{ItemId: 502, UUID: New(502).UUID}, Item{ItemId: 502, UUID: New(502).UUID}
	byA, _ := ParseHandle(ItemHandleSigil + a.UUID.String())
	assert.True(t, byA.Matches(a, nil))
	assert.False(t, byA.Matches(b, nil))
	assert.False(t, byA.Matches(Item{UUID: a.UUID}, nil), "no real item")

	pile, _ := ParseHandle(PileRef(StackKey(a, false)))
	fresh := func(Item) bool { return false }
	assert.True(t, pile.Matches(a, fresh))
	assert.True(t, pile.Matches(b, fresh), "any copy of the pile")
	assert.False(t, pile.Matches(a, func(Item) bool { return true }), "the spoiled split is the holder's")
	assert.False(t, pile.Matches(a, nil), "a holder with no spoiled test reads no pile")

	got, found, isHandle := FindHandleIn(ItemHandleSigil+b.UUID.String(), []Item{a, b}, nil)
	assert.True(t, found && isHandle)
	assert.Equal(t, b.UUID, got.UUID)
	_, found, isHandle = FindHandleIn(PileRef(StackKey(a, false)), []Item{a, b}, nil)
	assert.True(t, isHandle)
	assert.False(t, found, "storage reads no pile ref")
	_, _, isHandle = FindHandleIn("widget", []Item{a, b}, nil)
	assert.False(t, isHandle)
}

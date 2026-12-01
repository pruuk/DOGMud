package buttons

import (
	"slices"
	"strconv"
	"strings"

	"github.com/GoMudEngine/GoMud/internal/menu"
	"github.com/GoMudEngine/GoMud/internal/pager"
	"github.com/GoMudEngine/GoMud/internal/users"
)

// The choice states (touch arc spec 3 sections 5, 6 and 8; plan 3f decisions
// C1 to C3, C5, C10, C13, C14; owner rulings 1 and 4): a prompt question, a
// long reply's page stop and a game menu (a talk). Their buttons are the
// top's, never a level's: each is one answer, at its place in the list
// (cell 1 onwards; a back-slot choice takes cell 0; pinned choices come
// after the rest), and its id is bound to the one object the player is
// answering (users.(*UserRecord).AnswerOwner), so a late press never
// answers a later question. A press's line is what typing would send: a
// choice's number, a hidden choice's id, "" for the next page and "q" to
// stop or to skip to the topics, so menu.Resolve, prompt.Answer and the
// pager answer it as they answer typing.

// noteTypeYourAnswer is the note over the greyed deck while a question wants
// typing (D28, C13).
const noteTypeYourAnswer = `Type your answer`

// markerSigns is the sign each menu marker puts before a choice's number
// (ruling 1, C27).
var markerSigns = map[string]string{
	menu.MarkerQuest:   `!`,
	menu.MarkerHandIn:  `?`,
	menu.MarkerInfo:    `*`,
	menu.MarkerChecked: `x`,
}

// markerArias is what a screen reader hears for each marker, after the
// choice's words (C29, D30).
var markerArias = map[string]string{
	menu.MarkerQuest:   `a quest offered`,
	menu.MarkerHandIn:  `a quest to hand in`,
	menu.MarkerInfo:    `worth asking`,
	menu.MarkerChecked: `selected`,
}

// pageArias is what a screen reader hears for the page stop's choices, by
// their ids in users.ChoiceView (C14, ruling 4, C71). The card's skip,
// labelled Choose (C99), keeps the id and aria "choices".
var pageArias = map[string]string{
	`next`:    `Next page`,
	`stop`:    `Stop reading`,
	`topics`:  `Skip to the topics`,
	`choices`: `Skip to the choices`,
}

// choiceBuilt is one owner's choice top: the state and the reported cell
// width it was built for (a word is fitted to the cell, C25), its buttons in
// cell order with each one's line and id, and its note. It is immutable once
// stored in a menuIssue, as an openLevel is (see lookup): a rebuild stores a
// new one.
type choiceBuilt struct {
	state     string
	cellChars int
	buttons   []Button
	lines     []string
	ids       []string
	note      string
}

// add appends b, which answers line.
func (c *choiceBuilt) add(b Button, line string) {
	c.buttons = append(c.buttons, b)
	c.lines = append(c.lines, line)
}

// isChoiceState reports whether state draws its top from choiceTop.
func isChoiceState(state string) bool {
	return state == StatePrompt || state == StatePages || state == StateDialogue
}

// choiceTop is the top in a choice state: the answers to what the player is
// answering now. When what the next line answers belongs to another state
// (a prompt with nothing asked and pages waiting behind it, C35), it is an
// empty top, read without building any choice, so such a round costs no
// more than an idle one. While the object answered is the same, the state
// and the cell width unchanged, it is the top built before, read under mu
// and nothing else (guard 9). An owner the view does not match, or a view
// of another state (each is read under its own lock), gives an empty top,
// and the next build tries again.
func choiceTop(ctx *Context) Top {
	top := Top{State: ctx.State, Top: []Button{}}
	if choiceStateOf(ctx.User.AnswerKind()) != ctx.State {
		return top
	}
	uid := ctx.User.UserId
	owner := ctx.User.AnswerOwner()
	if owner == nil {
		return top
	}
	if c, ok := heldChoice(uid, owner, ctx.State, ctx.Deck.CellChars); ok {
		top.Top, top.Note = c.buttons, c.note
		return top
	}
	v := ctx.User.ChoiceView()
	if v.Kind == users.ChoiceNone || v.Owner != owner || choiceStateOf(v.Kind) != ctx.State {
		return top
	}
	c := buildChoice(v, ctx.State, ctx.Deck.CellChars)
	c.ids = choiceIds(uid, owner, c.lines)
	for i := range c.buttons {
		c.buttons[i].Id = c.ids[i]
	}
	keepChoice(uid, owner, c)
	top.Top, top.Note = c.buttons, c.note
	return top
}

// choiceStateOf is the deck state an answer of kind belongs to, "" for
// none.
func choiceStateOf(kind users.ChoiceKind) string {
	switch kind {
	case users.ChoicePromptMenu, users.ChoicePromptText:
		return StatePrompt
	case users.ChoicePages:
		return StatePages
	case users.ChoiceDialogue:
		return StateDialogue
	}
	return ``
}

// buildChoice lays v out for a deck reporting cellChars characters a cell
// line, without ids; each button's line is its choice's Line, exactly what
// typing would send (C7). A question that wants typing has no buttons and
// the note (C13); a page stop has Next and then Topics, Choose or Stop in
// cells 1 and 2 and the page as its note (C14, ruling 4, C99); a menu has its back-slot
// choice at cell 0, its other choices from cell 1 in their order, then its
// pinned ones (C2, C3). A menu with a back-slot choice is a card, and a
// card shows every choice as its words (ruling 1).
func buildChoice(v users.ChoiceView, state string, cellChars int) *choiceBuilt {
	c := &choiceBuilt{state: state, cellChars: cellChars, buttons: []Button{}}
	switch v.Kind {
	case users.ChoicePromptText:
		c.note = noteTypeYourAnswer
		return c
	case users.ChoicePages:
		// The words the stop line starts with, so telnet's prompt and the
		// deck's note say the page alike; both forms of the stop line start
		// "Page N of M:".
		c.note, _, _ = strings.Cut(pager.StopLine(v.Page, v.Of, ``), `:`)
		for i, ch := range v.Choices {
			c.add(Button{Cell: i + 1, Label: ShortLabel(ch.Label, cellChars), Aria: pageArias[ch.Id],
				Kind: KindCommand, Home: HomeFixed}, ch.Line)
		}
		return c
	}
	backAt := slices.IndexFunc(v.Choices, func(ch users.Choice) bool { return ch.Back })
	card := backAt >= 0
	if backAt >= 0 {
		b := choiceButton(v.Choices[backAt], 0, true, cellChars)
		b.Kind = KindBack
		c.add(b, v.Choices[backAt].Line)
	}
	cell := 1
	for _, pinned := range []bool{false, true} {
		for i, ch := range v.Choices {
			if i == backAt || isPinned(ch) != pinned {
				continue
			}
			c.add(choiceButton(ch, cell, card || pinned, cellChars), ch.Line)
			cell++
		}
	}
	return c
}

// isPinned reports whether ch keeps one cell while the list pages: a menu's
// Leave entry, or a hidden entry such as a card's farewell (C2, D29).
func isPinned(ch users.Choice) bool { return ch.Leave || ch.Hidden }

// choiceText is the words a choice shows on the deck and says to a screen
// reader: its deck word when it has one (a card's Topics and Leave, D29),
// else its label.
func choiceText(ch users.Choice) string {
	if ch.DeckLabel != `` {
		return ch.DeckLabel
	}
	return ch.Label
}

// choiceButton is ch's button at cell (owner ruling 1): its words, fitted to
// the cell by ShortLabel, when word is true (a card's choice, a pinned
// Leave, C41) or it has no number; else its marker's sign and its number.
// Its aria is always the deck's words, numbered when it has a number, with
// its marker said (C29, D30). A dim choice is drawn dim and still presses
// (C5).
func choiceButton(ch users.Choice, cell int, word bool, cellChars int) Button {
	text := choiceText(ch)
	label, aria := markerSigns[ch.Marker]+strconv.Itoa(ch.Number), text
	if ch.Number > 0 {
		aria = strconv.Itoa(ch.Number) + `. ` + text
	}
	if word || ch.Number == 0 {
		label = ShortLabel(text, cellChars)
	}
	if said := markerArias[ch.Marker]; said != `` {
		aria += `, ` + said
	}
	return Button{Cell: cell, Label: label, Aria: aria, Kind: KindCommand, Home: HomeFixed, Dim: ch.Dim, Pin: isPinned(ch)}
}

// heldChoice is the choice top held for owner when it was built for state
// at cellChars.
func heldChoice(userId int, owner any, state string, cellChars int) (*choiceBuilt, bool) {
	mu.Lock()
	defer mu.Unlock()
	h := heldBy[userId]
	if h == nil || h.menu == nil || h.menu.owner != owner {
		return nil, false
	}
	c := h.menu.choice
	if c == nil || c.state != state || c.cellChars != cellChars {
		return nil, false
	}
	return c, true
}

// choiceIds is the ids of lines (each choice's Line) for owner: the ones
// held for the same owner and the same lines (a new cell width re-fits the
// words and keeps them, decisions C10, C26), else new ones from
// IssueMenu(userId, owner, lines), which makes every id held before stale.
func choiceIds(userId int, owner any, lines []string) []string {
	mu.Lock()
	if h := heldBy[userId]; h != nil && h.menu != nil && h.menu.owner == owner &&
		h.menu.choice != nil && slices.Equal(h.menu.choice.lines, lines) {
		ids := slices.Clone(h.menu.choice.ids)
		mu.Unlock()
		return ids
	}
	mu.Unlock()
	return IssueMenu(userId, owner, lines)
}

// keepChoice stores c with the ids held for owner, unless another owner's
// ids replaced them since.
func keepChoice(userId int, owner any, c *choiceBuilt) {
	mu.Lock()
	defer mu.Unlock()
	if h := heldBy[userId]; h != nil && h.menu != nil && h.menu.owner == owner {
		h.menu.choice = c
	}
}

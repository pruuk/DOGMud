package users

import (
	"strconv"

	"github.com/GoMudEngine/GoMud/internal/menu"
	"github.com/GoMudEngine/GoMud/internal/pager"
	"github.com/GoMudEngine/GoMud/internal/prompt"
)

// What the player's next typed line would answer, for the touch deck's
// choice states (touch arc spec 3 sections 5, 6 and 8; plan 3f decisions C1
// and C6): a prompt question, a page stop, or the open game menu. Every
// choice a press can send is bound to one owner object, and
// world.processInput refuses a press whose owner is no longer AnswerOwner,
// so a late tap never answers a later question or pages a later reply.

// ChoiceKind says what the player's next typed line would answer.
type ChoiceKind int

const (
	// ChoiceNone: nothing waits for an answer.
	ChoiceNone ChoiceKind = iota
	// ChoicePromptMenu: a prompt question with a menu (AskMenu, AskConfirm).
	ChoicePromptMenu
	// ChoicePromptText: a free-text prompt question (Ask).
	ChoicePromptText
	// ChoicePages: a long reply's pages wait at a stop line.
	ChoicePages
	// ChoiceDialogue: a game menu is open (the talk list or a card).
	ChoiceDialogue
)

// PageStop is one stop line the pager shows: Page is the page just shown
// (from 1) of Of. SkipTo is what the pager's q skips to while the page a
// talk's list starts on is still ahead: pager.SkipTopics for a topic list,
// pager.SkipChoices for a card, "" when nothing lies ahead (q drops the
// rest); the deck offers Topics, Choose or Stop to match (owner ruling 4,
// decisions C71, C99; the pager's skipToLocked as the page was shown). A new
// PageStop is made for every page shown, so a touch press bound to one stop
// never pages a later page or a later reply (section 8; decision C6).
type PageStop struct {
	Page   int
	Of     int
	SkipTo string
}

// Choice is one answer the deck can offer. Line is exactly what typing
// would send for it (plan 3f decision C7): a visible entry's number, a
// hidden entry's Id, "" for the next page, the pager's stop word for Stop,
// Topics and Choose. The existing routers (menu.Resolve,
// prompt.Question.Answer, RoutePagerInput) then decide a press as they
// decide typing.
type Choice struct {
	Number    int    // the number the text shows; 0 for a hidden entry or a page choice
	Line      string // what typing would send
	Id        string // the entry's Id; "" for a menu's Leave entry
	Label     string // the entry's words in the text
	DeckLabel string // the deck's word when it differs from Label (menu.Entry.DeckLabel)
	Marker    string // one of the menu.Marker constants, or ""
	Dim       bool   // drawn dim (heard info); still answers
	Back      bool   // drawn in the deck's back slot (a card's Topics)
	Leave     bool   // the menu's Leave entry, numbered last (menu.Menu.Leave)
	Hidden    bool   // not in the text (a card's farewell: the deck's Leave)
}

// ChoiceView is what the player's next typed line would answer, for the
// deck to draw: the kind, the owner a press is bound to (AnswerOwner), the
// choices in the deck's order, and for pages which page of how many. It is
// a copy: changing it changes nothing.
type ChoiceView struct {
	Kind ChoiceKind
	// Owner is AnswerOwner: the question's *menu.Menu, the free-text
	// *prompt.Question, the *PageStop, or the open game menu. nil when Kind
	// is ChoiceNone.
	Owner any
	// Choices are a menu's numbered entries in number order (its Leave
	// entry last), then its hidden entries; a page stop's Next, then Topics
	// or Choose while a talk's list or card lies ahead (PageStop.SkipTo),
	// else Stop; none for a free-text question.
	Choices []Choice
	Page    int // the page just shown (from 1), for ChoicePages
	Of      int // the pages in the reply, for ChoicePages
}

// answerSource reads what the next typed line would answer, in
// world.processInput's routing order: a prompt question first (while one is
// open the pager consumes nothing, RoutePagerInput), then a page stop, then
// the open game menu. The question is GetNextQuestion's, the one
// RoutePromptInput answers (E21: the last question whenever any is
// pending), so a press answers exactly what typing the same line would.
func (u *UserRecord) answerSource() (kind ChoiceKind, q *prompt.Question, stop *PageStop, om *openMenu) {
	u.sessionMu.Lock()
	p, open, waiting := u.activePrompt, u.activeMenu, u.pager.stop
	u.sessionMu.Unlock()
	if p != nil {
		if next := p.GetNextQuestion(); next != nil {
			if next.Menu != nil {
				return ChoicePromptMenu, next, nil, nil
			}
			return ChoicePromptText, next, nil, nil
		}
	}
	if waiting != nil {
		return ChoicePages, nil, waiting, nil
	}
	if open != nil {
		return ChoiceDialogue, nil, nil, open
	}
	return ChoiceNone, nil, nil, nil
}

// AnswerOwner is the object a touch choice press must be bound to now (plan
// 3f decision C6): the current question's menu for a menu question (P29:
// AskMenu makes a new one on every handler run), the question itself for
// free text, the page stop showing, or the open game menu (a new object on
// every OpenMenu, so a re-shown talk list is a new owner). nil when nothing
// waits for an answer. Compare owners by identity (==).
func (u *UserRecord) AnswerOwner() any {
	kind, q, stop, om := u.answerSource()
	switch kind {
	case ChoicePromptMenu:
		return q.Menu
	case ChoicePromptText:
		return q
	case ChoicePages:
		return stop
	case ChoiceDialogue:
		return om
	}
	return nil
}

// AnswerKind is the kind of answer the next typed line would give, without
// building the choices: cheap enough for the per-round deck build.
func (u *UserRecord) AnswerKind() ChoiceKind {
	kind, _, _, _ := u.answerSource()
	return kind
}

// PageStopView is the page stop now waiting for the player, or nil: none
// waits, or a prompt question is open, which takes the typed line instead
// (RoutePagerInput). Its SkipTo says whether the deck offers Topics,
// Choose or Stop.
func (u *UserRecord) PageStopView() *PageStop {
	if u.questionOpen() {
		return nil
	}
	u.sessionMu.Lock()
	defer u.sessionMu.Unlock()
	return u.pager.stop
}

// ChoiceView is what the player's next typed line would answer, with its
// owner and choices (see ChoiceView the type).
func (u *UserRecord) ChoiceView() ChoiceView {
	kind, q, stop, om := u.answerSource()
	switch kind {
	case ChoicePromptMenu:
		return ChoiceView{Kind: kind, Owner: q.Menu, Choices: menuChoices(*q.Menu)}
	case ChoicePromptText:
		return ChoiceView{Kind: kind, Owner: q}
	case ChoicePages:
		return ChoiceView{Kind: kind, Owner: stop, Choices: pageChoices(stop.SkipTo), Page: stop.Page, Of: stop.Of}
	case ChoiceDialogue:
		return ChoiceView{Kind: kind, Owner: om, Choices: menuChoices(om.m)}
	}
	return ChoiceView{}
}

// menuChoices is m's choices: its numbered entries in number order (the
// Leave entry last, menu.Menu.Numbered), each answered by its number, then
// its hidden entries, each answered by its Id.
func menuChoices(m menu.Menu) []Choice {
	numbered := m.Numbered()
	hidden := m.HiddenEntries()
	out := make([]Choice, 0, len(numbered)+len(hidden))
	for i, e := range numbered {
		n := i + 1
		out = append(out, Choice{
			Number: n, Line: strconv.Itoa(n), Id: e.Id, Label: e.Label, DeckLabel: e.DeckLabel,
			Marker: e.Marker, Dim: e.Dim, Back: e.Back, Leave: m.Leave != `` && n == len(numbered),
		})
	}
	for _, e := range hidden {
		out = append(out, Choice{
			Line: e.Id, Id: e.Id, Label: e.Label, DeckLabel: e.DeckLabel,
			Marker: e.Marker, Dim: e.Dim, Back: e.Back, Hidden: true,
		})
	}
	return out
}

// pageChoices is a page stop's two choices, RoutePagerInput's two consumed
// lines (plan 3f decisions C14, C71): Next (Enter shows the next page),
// then the pager's stop word, which is Topics while a topic list lies ahead
// and Choose while a card does (it skips there, owner ruling 4; the word is
// C99's, as "Choices" split across a 6-letter cell), and Stop otherwise (it
// drops the rest). Choose keeps the id `choices`, which its aria is keyed
// by (buttons.pageArias).
func pageChoices(skipTo string) []Choice {
	second := Choice{Id: `stop`, Line: pagerStopWord, Label: `Stop`}
	switch skipTo {
	case pager.SkipTopics:
		second = Choice{Id: `topics`, Line: pagerStopWord, Label: `Topics`}
	case pager.SkipChoices:
		second = Choice{Id: `choices`, Line: pagerStopWord, Label: `Choose`}
	}
	return []Choice{{Id: `next`, Line: ``, Label: `Next`}, second}
}

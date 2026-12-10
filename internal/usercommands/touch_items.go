package usercommands

import (
	"strings"

	"github.com/GoMudEngine/GoMud/internal/buttons"
	"github.com/GoMudEngine/GoMud/internal/items"
)

// itemFace is the deck face of a stack: what the inventory panel's icon
// reads (Char.Inventory's name, type, subtype), its count and its marks
// (spec 3b section 1.1a). The one place a deck item face is built.
func itemFace(viewerId int, st items.Stack) *buttons.ItemFace {
	spec := st.Item.GetSpec()
	return &buttons.ItemFace{Name: st.Item.NameFor(viewerId), Type: string(spec.Type),
		Subtype: string(spec.Subtype), Count: st.Count, Mark: strings.Join(st.Marks(), ", ")}
}

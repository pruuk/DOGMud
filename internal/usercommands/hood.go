package usercommands

import (
	"fmt"
	"slices"

	"github.com/GoMudEngine/GoMud/internal/characters"
	"github.com/GoMudEngine/GoMud/internal/conditions"
	"github.com/GoMudEngine/GoMud/internal/events"
	"github.com/GoMudEngine/GoMud/internal/lightnotice"
	"github.com/GoMudEngine/GoMud/internal/messaging"
	"github.com/GoMudEngine/GoMud/internal/questengine"
	"github.com/GoMudEngine/GoMud/internal/rooms"
	"github.com/GoMudEngine/GoMud/internal/users"
)

// lanternHood returns the adjustable light records of the item in c's light
// slot (the hooded lantern's, lighting plan 5a), or the refusal that says
// why there are none: an empty slot and a worn light with no hood are told
// apart. It sends nothing, so the touch deck reads it too.
func lanternHood(c *characters.Character) (recs []*conditions.Condition, refusal string) {
	lightItem := &c.Equipment.Light
	if lightItem.ItemId < 1 {
		return nil, `You have no lantern with a hood.`
	}
	for _, id := range lightItem.GetSpec().WornConditionIds {
		spec := conditions.GetConditionSpec(id)
		if spec == nil || !spec.IsLightSource() || !slices.Contains(spec.Flags, conditions.Adjustable) {
			continue
		}
		recs = append(recs, c.Conditions.GetConditions(id)...)
	}
	if len(recs) == 0 {
		return nil, fmt.Sprintf(`Your <ansi fg="item">%s</ansi> has no hood.`, lightItem.DisplayName())
	}
	return recs, ``
}

// hoodedLight is lanternHood for a command: it sends the refusal itself and
// reports ok false when there is no hood.
func hoodedLight(user *users.UserRecord) (recs []*conditions.Condition, ok bool) {
	recs, refusal := lanternHood(user.Character)
	if refusal != `` {
		user.SendText(messaging.CategoryRefusal, refusal)
		return nil, false
	}
	return recs, true
}

// Hood closes the hood of the lantern in the light slot: it stays lit and
// held, and sheds no light until unhooded or re-equipped.
func Hood(rest string, user *users.UserRecord, room *rooms.Room, flags events.EventFlag) (bool, error) {
	recs, ok := hoodedLight(user)
	if !ok {
		return true, nil
	}
	if recs[0].Hooded {
		user.SendText(messaging.CategoryRefusal, `Your lantern is already hooded.`)
		return true, nil
	}
	// Judged against the room just before the hood goes down (owner rule,
	// 2026-10-05; #220): the hood is the end of a light, and judged by the
	// room after it, the line would be silenced for everyone who was seeing
	// by the lantern, while a watcher who could not see even by it learns
	// nothing.
	var beforeHood rooms.VisualSnapshot
	if room != nil {
		beforeHood = room.VisualSnapshot()
	}
	for _, rec := range recs {
		rec.Hooded = true
	}
	user.SendText(messaging.CategorySystem, `You lower the hood over your lantern, and its light narrows to nothing.`)
	if room != nil {
		room.SendTextVisualToSnapshot(beforeHood, messaging.CategoryMobEmote,
			fmt.Sprintf(`<ansi fg="username">%s</ansi> lowers the hood of their lantern, and its glow goes dark.`, user.Character.Name),
			[]string{user.Character.Name}, user.UserId)
	}
	// The band notice rides this command's own output. Left to the next
	// command's pre-check, "darkness closes in" arrives after whatever the
	// player types next and reads backwards.
	lightnotice.Check(user, lightnotice.TriggerCommand)
	// #375 phase 7 (quest 98): a closed hood is a quest step. Sent after the
	// hood line and the band notice, so the step's line reads last.
	if room != nil {
		questengine.NotifyCommand(user, room.RoomId, "hood",
			questengine.TargetItem(user.Character.Equipment.Light.ItemId))
	}
	return true, nil
}

// Unhood opens the hood at full strength. The next room the bearer enters
// trims it back to their eyes.
func Unhood(rest string, user *users.UserRecord, room *rooms.Room, flags events.EventFlag) (bool, error) {
	recs, ok := hoodedLight(user)
	if !ok {
		return true, nil
	}
	if !recs[0].Hooded {
		user.SendText(messaging.CategoryRefusal, `Your lantern's hood is already open.`)
		return true, nil
	}
	var beforeUnhood rooms.VisualSnapshot
	if room != nil {
		beforeUnhood = room.VisualSnapshot()
	}
	for _, rec := range recs {
		rec.ResetLight()
	}
	user.SendText(messaging.CategorySystem, `You throw back the hood of your lantern, and light floods out around you.`)
	if room != nil {
		// Judged by the room after the light is back (owner ruling,
		// 2026-10-06), but worded by what each watcher experienced: one who
		// could see a moment ago watches the hood go back; one who could not
		// sees the bearer appear out of the gloom. A watcher who still sees
		// nothing gets neither line, and shapes read "a figure" in both.
		skipThrowsBack := []int{user.UserId}
		skipReveal := []int{user.UserId}
		for _, uid := range room.GetPlayers() {
			if decision, ok := beforeUnhood[uid]; ok && decision != messaging.SightNone {
				skipReveal = append(skipReveal, uid)
			} else {
				skipThrowsBack = append(skipThrowsBack, uid)
			}
		}
		room.SendTextVisual(messaging.CategoryMobEmote,
			fmt.Sprintf(`<ansi fg="username">%s</ansi> throws back the hood of their lantern, and light floods out.`, user.Character.Name),
			skipThrowsBack...)
		room.SendTextVisualHidingNames(messaging.CategoryMobEmote,
			fmt.Sprintf(`A light flares to life, revealing <ansi fg="username">%s</ansi> standing there, holding a lantern.`, user.Character.Name),
			[]string{user.Character.Name}, skipReveal...)
	}
	lightnotice.Check(user, lightnotice.TriggerCommand)
	return true, nil
}

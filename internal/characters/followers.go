package characters

// FollowersAreOff is the player's Followers setting (follow spec 1.3 step 4,
// section 2): true while `set followers off` holds everyone who walks with
// them. The one reader of FollowersOff (the fork guard pins it); every
// consumer asks this. The zero value is on, so old saves need no migration.
func (c *Character) FollowersAreOff() bool {
	return c != nil && c.FollowersOff
}

package core

// The UI's calls into the settings module. Each change publishes a new
// settings.Snapshot once it is saved. A change that cannot be saved is not
// applied: the snapshot keeps the old value and the UI may call again.
// shortcut: the save error is not shown to the user, since api/codes.md has no code for it; add a Toast once one exists.

// SetSkin chooses a skin by id; an id not in the catalogue is ignored.
func (c *Core) SetSkin(id string) { c.post(func() { _ = c.settings.SetSkin(id) }) }

// SetMoveSound turns the move sound on or off.
func (c *Core) SetMoveSound(on bool) { c.post(func() { _ = c.settings.SetMoveSound(on) }) }

// SetPieceVoice turns the voice that calls each move on or off.
func (c *Core) SetPieceVoice(on bool) { c.post(func() { _ = c.settings.SetPieceVoice(on) }) }

// SetVibrate turns a phone's vibration at the board's hints on or off.
func (c *Core) SetVibrate(on bool) { c.post(func() { _ = c.settings.SetVibrate(on) }) }

// SetCoordinates shows or hides the board coordinates.
func (c *Core) SetCoordinates(on bool) { c.post(func() { _ = c.settings.SetCoordinates(on) }) }

// useAccount loads the settings and the records of the account now signed in.
// Call it on the queue.
func (c *Core) useAccount(id string) {
	c.settings.Load(id)
	c.records.Load(id, c.account.Me().Guest)
}

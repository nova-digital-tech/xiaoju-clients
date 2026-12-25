package core

import "github.com/nova-digital-tech/xiaoju-clients/core/protocol"

// The UI's calls into the settings module. Each change publishes a new
// settings.Snapshot once it is saved. A change that cannot be saved is not
// applied: the snapshot keeps the old value, a Toast says so and the UI may
// call again.

// SetSkin chooses a skin by id; an id not in the catalogue is ignored.
func (c *Core) SetSkin(id string) { c.post(func() { c.kept(c.settings.SetSkin(id)) }) }

// SetMoveSound turns the move sound on or off.
func (c *Core) SetMoveSound(on bool) { c.post(func() { c.kept(c.settings.SetMoveSound(on)) }) }

// SetPieceVoice turns the voice that calls each move on or off.
func (c *Core) SetPieceVoice(on bool) { c.post(func() { c.kept(c.settings.SetPieceVoice(on)) }) }

// SetVibrate turns a phone's vibration at the board's hints on or off.
func (c *Core) SetVibrate(on bool) { c.post(func() { c.kept(c.settings.SetVibrate(on)) }) }

// SetCoordinates shows or hides the board coordinates.
func (c *Core) SetCoordinates(on bool) { c.post(func() { c.kept(c.settings.SetCoordinates(on)) }) }

// kept reports a change that could not be saved.
func (c *Core) kept(err error) {
	if err != nil {
		c.notify(Toast{protocol.CodeStorageFailed})
	}
}

// useAccount loads the settings and the records of the account now signed in,
// "" for the user without one. Call it on the queue.
func (c *Core) useAccount(id string) {
	c.settings.Load(id)
	c.records.Load(id)
}

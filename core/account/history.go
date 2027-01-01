package account

import (
	"encoding/json"
	"errors"
	"slices"

	"github.com/nova-digital-tech/xiaoju-clients/core/protocol"
	"github.com/nova-digital-tech/xiaoju-clients/platform"
)

// KeyHistory is where the phone numbers that logged in on this device are
// kept, in plain storage: one ordered list, the last to log in first.
const KeyHistory = "login_history"

// HistoryMax is how many numbers are kept; one more drops the oldest.
const HistoryMax = 5

// Phone is a phone number: the country's code with its plus sign, and the
// national number in digits.
type Phone struct {
	Code   string `json:"code"`
	Number string `json:"number"`
}

// Full is the number as the server takes it. It is not to be logged or shown.
func (p Phone) Full() string { return p.Code + p.Number }

// Remembered is a number that logged in on this device, with the nickname
// and the avatar its account had then (product doc §4.1.1). It holds no code
// and no token, and never leaves the device.
type Remembered struct {
	Phone
	Name   string `json:"name"`
	Avatar string `json:"avatar"`
}

// visit is an SMS log-in under way.
type visit struct {
	phone    Phone
	remember bool
	// removed: the user removed the number from the history meanwhile, which
	// the reply must not undo.
	removed bool
}

// loadHistory reads the history. Nothing stored is an empty history; a read
// that failed is tried again before anything is written, so it is never
// written over; what cannot be understood counts as none, and the next save
// replaces it.
func (a *Account) loadHistory() {
	data, err := a.cfg.Storage.Load(KeyHistory)
	a.history, a.unread, a.spoiled = nil, false, false
	switch {
	case errors.Is(err, platform.ErrNotFound):
	case err != nil:
		a.unread = true
	default:
		var list []Remembered
		if json.Unmarshal(data, &list) != nil {
			a.spoiled = true
			return
		}
		for _, r := range list {
			if r.Code != "" && r.Number != "" && !has(a.history, r.Phone) && len(a.history) < HistoryMax {
				a.history = append(a.history, r)
			}
		}
	}
}

func has(list []Remembered, p Phone) bool {
	return slices.ContainsFunc(list, func(r Remembered) bool { return r.Phone == p })
}

func without(list []Remembered, p Phone) []Remembered {
	return slices.DeleteFunc(slices.Clone(list), func(r Remembered) bool { return r.Phone == p })
}

// ReadHistory reads the history again after a read that failed; the log-in
// page asks as it opens.
func (a *Account) ReadHistory() {
	if a.unread {
		a.loadHistory()
		a.publish()
	}
}

// changeHistory saves the history as change makes it. When it cannot be read
// or saved it stays as it was and the user is told with the code failed.
func (a *Account) changeHistory(failed string, change func([]Remembered) []Remembered) {
	if a.unread {
		a.loadHistory()
	}
	if a.unread {
		a.publish()
		a.toastCode(failed)
		return
	}
	list := change(slices.Clone(a.history))
	if slices.Equal(list, a.history) && !a.spoiled {
		return
	}
	var err error
	if len(list) == 0 {
		err = a.cfg.Storage.Delete(KeyHistory)
	} else {
		var data []byte
		if data, err = json.Marshal(list); err == nil {
			err = a.cfg.Storage.Save(KeyHistory, data)
		}
	}
	if err != nil {
		a.toastCode(failed)
		return
	}
	a.history, a.spoiled = list, false
	a.publish()
}

// visited follows an SMS log-in that succeeded: its number goes first in the
// history, or leaves it when the user did not want it remembered.
func (a *Account) visited(v *visit) {
	a.via = &v.phone
	switch {
	case v.removed:
	case v.remember:
		a.changeHistory(protocol.CodeHistoryUnsaved, func(list []Remembered) []Remembered {
			list = append([]Remembered{{v.phone, a.me.Name, a.Avatar()}}, without(list, v.phone)...)
			return list[:min(len(list), HistoryMax)]
		})
	case has(a.history, v.phone) || a.unread:
		a.changeHistory(protocol.CodeHistoryKept, func(list []Remembered) []Remembered { return without(list, v.phone) })
	}
}

// renamed gives the number logged in with the account's nickname and avatar
// as they are now: those of a new account follow its first profile. A number
// no longer in the history is not put back.
func (a *Account) renamed() {
	if a.via == nil || !has(a.history, *a.via) {
		return
	}
	a.changeHistory(protocol.CodeHistoryUnsaved, func(list []Remembered) []Remembered {
		for i := range list {
			if list[i].Phone == *a.via {
				list[i].Name, list[i].Avatar = a.me.Name, a.Avatar()
			}
		}
		return list
	})
}

// ForgetPhone removes one number from the history, and ForgetPhones all of
// them. The accounts, their records and what the device keeps stay. A log-in
// under way does not put back what was removed.
func (a *Account) ForgetPhone(p Phone) {
	if a.visit != nil && a.visit.phone == p {
		a.visit.removed = true
	}
	a.changeHistory(protocol.CodeHistoryKept, func(list []Remembered) []Remembered { return without(list, p) })
}

func (a *Account) ForgetPhones() {
	if a.visit != nil {
		a.visit.removed = true
	}
	a.changeHistory(protocol.CodeHistoryUncleared, func([]Remembered) []Remembered { return nil })
}

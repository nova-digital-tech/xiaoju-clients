package core

import (
	"testing"
	"time"

	"github.com/nova-digital-tech/xiaoju-clients/core/local"
	"github.com/nova-digital-tech/xiaoju-clients/platform"
	"github.com/nova-digital-tech/xiaoju-core/rules"
)

// sleepyStorage takes a while over each draft, as a disk that syncs does.
type sleepyStorage struct {
	platform.Storage
	d time.Duration
}

func (s sleepyStorage) Save(key string, data []byte) error {
	if key == "study/u_1" {
		time.Sleep(s.d)
	}
	return s.Storage.Save(key, data)
}

// BenchmarkStudyPlace is a piece placed until the study with it is published,
// on storage that saves at once and on storage that takes 5 ms over a draft.
// The draft is handed over after every piece (the app put aside does that),
// which is the most the storage can cost the board.
func BenchmarkStudyPlace(b *testing.B) {
	for name, d := range map[string]time.Duration{"fast": 0, "slow-5ms": 5 * time.Millisecond} {
		b.Run(name, func(b *testing.B) {
			e := newAccountEnv()
			c, _ := e.start(b)
			c.post(func() { c.p.Storage = sleepyStorage{e.storage, d} })
			smsLogin(e, c, "u_1")
			c.OpenStudy()
			c.Sync()
			pawn, at := rules.Piece{Kind: rules.Pawn, Color: rules.Red}, rules.NewSquare(0, 6)
			shown := make(chan bool, 1)
			show := func() {
				for _, sn := range c.snaps {
					if v, ok := sn.clone().(local.StudySnapshot); ok {
						shown <- v.Editor.Squares[at] == pawn
					}
				}
			}
			b.ResetTimer()
			for i := range b.N {
				if i%2 == 0 {
					c.StudyPlace(pawn, at)
				} else {
					c.StudyRemove(at)
				}
				c.SetForeground(false)
				c.post(show)
				if <-shown != (i%2 == 0) {
					b.Fatal("not shown")
				}
			}
			b.StopTimer()
			c.Sync()
		})
	}
}

package dashboard

import (
	"sync"

	"github.com/marianogappa/screpdb/internal/engine"
	"github.com/marianogappa/screpdb/internal/iofacade"
	"github.com/marianogappa/screpdb/internal/library"
)

// actionsMemo keeps the commands of the last game asked for: a game being watched asks every few seconds.
type actionsMemo struct {
	mu       sync.Mutex
	checksum [32]byte
	actions  engine.Actions
}

// get is nil when the replay file can not be read, so its game plays on without APM.
func (m *actionsMemo) get(rec *library.Replay) engine.Actions {
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.actions != nil && m.checksum == rec.Checksum {
		return m.actions
	}
	b, err := iofacade.ReadFile(rec.Path())
	if err != nil {
		return nil
	}
	actions, err := engine.ActionsOf(b)
	if err != nil {
		return nil
	}
	m.checksum, m.actions = rec.Checksum, actions
	return actions
}

func (m *actionsMemo) clear() {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.actions = nil
}

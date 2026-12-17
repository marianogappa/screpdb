package db

import (
	"context"

	"github.com/marianogappa/screpdb/internal/library"
)

// ReplayPlayerPlacement identifies a player inside the replay file's own command stream and where they started.
type ReplayPlayerPlacement struct {
	ReplayPlayerID byte
	HasStart       bool
	StartX         int
	StartY         int
}

func (s *LibStore) GetReplayPlayerPlacement(_ context.Context, replayID, playerID int64) (*ReplayPlayerPlacement, error) {
	r, err := s.replay(replayID)
	if err != nil {
		return nil, err
	}
	ordinal, ok := ordinalForPlayerID(r, playerID)
	if !ok {
		return nil, ErrNotFound
	}
	p := &r.Players[ordinal]
	return &ReplayPlayerPlacement{
		ReplayPlayerID: p.ReplayPlayerID,
		HasStart:       p.Flags.Has(library.PlayerHasStartLocation),
		StartX:         int(p.StartX),
		StartY:         int(p.StartY),
	}, nil
}

// PlayerBuildOrderPayload is one game in which a player opened with a given build order.
type PlayerBuildOrderPayload struct {
	ReplayID int64
	Payload  string
}

// gameKind separates games whose timings cannot be compared: the map sets the income, and allies and extra
// opponents change what an opening has to survive.
type gameKind struct {
	mapKind  library.MapKind
	oneVsOne bool
}

func gameKindOf(r *library.Replay) gameKind {
	return gameKind{mapKind: r.MapKind, oneVsOne: library.Strings.Name(r.TeamFormat) == "1v1"}
}

// ListPlayerBuildOrderPayloads lists the player's games that opened with the build order, among those of
// the same kind as replayID.
func (s *LibStore) ListPlayerBuildOrderPayloads(_ context.Context, playerKey, featureKey string, replayID int64) ([]PlayerBuildOrderPayload, error) {
	feature, ok := library.Features.Lookup(featureKey)
	if !ok {
		return nil, nil
	}
	current, ok := s.view().ByID(replayID)
	if !ok {
		return nil, nil
	}
	kind := gameKindOf(current)
	var out []PlayerBuildOrderPayload
	for _, ref := range s.playerGames(playerKey) {
		if gameKindOf(ref.Replay) != kind {
			continue
		}
		for i := range ref.Replay.Markers {
			m := &ref.Replay.Markers[i]
			if m.Feature == feature && m.Player == ref.Ordinal {
				out = append(out, PlayerBuildOrderPayload{ReplayID: ref.Replay.ID, Payload: string(m.Payload)})
				break
			}
		}
	}
	return out, nil
}

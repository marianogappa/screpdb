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

func (s *LibStore) ListPlayerBuildOrderPayloads(_ context.Context, playerKey, featureKey string) ([]PlayerBuildOrderPayload, error) {
	feature, ok := library.Features.Lookup(featureKey)
	if !ok {
		return nil, nil
	}
	var out []PlayerBuildOrderPayload
	for _, ref := range s.playerGames(playerKey) {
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

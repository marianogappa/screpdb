package markers

import (
	"encoding/json"
	"strings"
)

// ExpertActual is the per-milestone payload entry. Position-aligned with
// Marker.Expert, so the reader walks both lists in lockstep — the static
// Key / TargetSecond / Tolerance live in code, only the resolved second
// (and "found" bit) need to round-trip through DB.
type ExpertActual struct {
	// Second is the replay second the milestone actually fired. Omitted from
	// JSON when Found is false to keep the payload small.
	Second int  `json:"second,omitempty"`
	Found  bool `json:"found"`
}

// ExpertPayload is the wrapper persisted to replay_events.payload for any
// build-order marker. Wrapper keeps the door open for additional BO-specific
// fields without breaking decode.
type ExpertPayload struct {
	ExpertActuals []ExpertActual `json:"expert_actuals"`
	// Modifiers are orthogonal tags that augment the build order (e.g.
	// "all-in", "proxy"). Omitted when none hold so existing payloads are
	// byte-identical.
	Modifiers []string `json:"modifiers,omitempty"`
	// Label is the build order's full name when what followed is part of it.
	Label string `json:"label,omitempty"`
}

// EncodeExpertActuals collapses a list of ExpertResolution (one per
// Marker.Expert event, in declaration order) into the persisted JSON.
func EncodeExpertActuals(resolutions []ExpertResolution) (json.RawMessage, error) {
	return EncodeBuildOrderPayload(resolutions, nil)
}

// EncodeBuildOrderPayload serializes the expert milestone actuals plus any
// modifier tags that held for this build order. A BO with no Expert events but
// with modifiers still round-trips (expert_actuals is an empty list).
func EncodeBuildOrderPayload(resolutions []ExpertResolution, modifiers []string) (json.RawMessage, error) {
	actuals := make([]ExpertActual, len(resolutions))
	for i, r := range resolutions {
		actuals[i].Found = r.Found
		if r.Found {
			actuals[i].Second = r.ActualSecond
		}
	}
	return json.Marshal(ExpertPayload{ExpertActuals: actuals, Modifiers: modifiers})
}

// DecodeModifiers parses the modifier tags from a payload row. Returns nil when
// absent or unparseable.
func DecodeModifiers(payload []byte) []string {
	if len(payload) == 0 {
		return nil
	}
	var wrapper ExpertPayload
	if err := json.Unmarshal(payload, &wrapper); err != nil {
		return nil
	}
	return wrapper.Modifiers
}

// DecodePayloadLabel extracts the resolved display label ({"label":"..."}) that
// dynamic markers (N Hatch <tech>) persist in place of a
// static name — the number is part of the build order's identity and must reach
// every surface. Returns ("", false) when absent, so callers fall back to the
// marker's static placeholder Name.
func DecodePayloadLabel(payload []byte) (string, bool) {
	if len(payload) == 0 {
		return "", false
	}
	var wrapper struct {
		Label string `json:"label"`
	}
	if err := json.Unmarshal(payload, &wrapper); err != nil {
		return "", false
	}
	label := strings.TrimSpace(wrapper.Label)
	if label == "" {
		return "", false
	}
	return label, true
}

// DecodeExpertActuals parses a payload row. Returns nil when the payload
// has no expert_actuals key or fails to parse — caller decides what to do
// (with no fallback path, the caller treats nil as "all milestones missing"
// and renders accordingly).
func DecodeExpertActuals(payload []byte) []ExpertActual {
	if len(payload) == 0 {
		return nil
	}
	var wrapper ExpertPayload
	if err := json.Unmarshal(payload, &wrapper); err != nil {
		return nil
	}
	return wrapper.ExpertActuals
}

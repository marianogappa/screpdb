package library

func (r *Replay) resolveMarkers() {
	if r.fastMarkers == nil {
		r.fastMarkers = r.Markers
	}
	if r.EngineData != nil && r.EngineData.Markers != nil {
		r.Markers = r.EngineData.Markers
		return
	}
	r.Markers, r.fastMarkers = r.fastMarkers, nil
}

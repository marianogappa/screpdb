//go:build js

package dashboard

import "net/http"

// The browser demo has no replay files to read placements from.
func (d *Dashboard) handlerBuildOrderMapData(w http.ResponseWriter, r *http.Request) {
	http.NotFound(w, r)
}

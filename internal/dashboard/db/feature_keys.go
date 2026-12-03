package db

// uiFeatureKeyToMarkerFeatureKey bridges the frontend filter keys (short aliases
// like "nukes" / "recalls") to the canonical marker FeatureKeys. Callers pass
// either form; this map normalises to the registry's FeatureKey.
var uiFeatureKeyToMarkerFeatureKey = map[string]string{
	"nukes":   "threw_nukes",
	"recalls": "made_recalls",
}

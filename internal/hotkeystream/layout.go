package hotkeystream

const (
	layoutBucketMinutes = 3
	layoutBuckets       = 5
)

var layoutCategories = []string{CategoryHall, CategoryProd, CategoryTech, CategoryComsat, CategoryUnits}

// LayoutVector flattens a signature into what each key held in each early game phase, as shares of all
// presses. Late minutes fold into the last phase.
func LayoutVector(sig *Signature) []float64 {
	v := make([]float64, 10*layoutBuckets*len(layoutCategories))
	if sig == nil {
		return v
	}
	for _, key := range sig.Keys {
		if key.Key < 0 || key.Key > 9 {
			continue
		}
		for _, run := range key.Runs {
			cat := -1
			base, _ := splitCategory(run.Category)
			for i, c := range layoutCategories {
				if c == base {
					cat = i
				}
			}
			minutes := run.EndMin - run.StartMin + 1
			if cat < 0 || minutes <= 0 {
				continue
			}
			perMinute := float64(run.Presses) / float64(minutes)
			for m := run.StartMin; m <= run.EndMin; m++ {
				bucket := min(m/layoutBucketMinutes, layoutBuckets-1)
				v[(key.Key*layoutBuckets+bucket)*len(layoutCategories)+cat] += perMinute
			}
		}
	}
	return v
}

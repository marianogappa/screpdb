package db

import ()

type UnitSliceCommandRow struct {
	PlayerID int64
	Second   int64
	UnitType string
	// Count is how many larvae one Zerg morph order took; a larva makes a pair of Zerglings or Scourge.
	Count int64
}

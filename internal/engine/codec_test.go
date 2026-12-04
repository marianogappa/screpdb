package engine

import (
	"reflect"
	"testing"
)

func sampleDigest() *Digest {
	return &Digest{
		EngineVersion: EngineVersion,
		EndFrame:      20000,
		LastFrame:     19998,
		Players:       []Player{{Slot: 0, PlayerID: 0, Race: 1}, {Slot: 3, PlayerID: 2, Race: 0}},
		Initial:       []InitialUnit{{Unit: 1, Type: 106, Owner: 0, X: 100, Y: 200}, {Unit: 2, Type: 7, Owner: 0, X: 110, Y: 210}},
		Productions: []Production{
			{Owner: 0, Type: 7, From: 228, Unit: 2049, Producer: 1, X: 1200, Y: 300, Start: 10, Complete: 310, Cancel: NoFrame, Cmd: 4},
			{Owner: 3, Type: 131, From: 41, Unit: 3, Producer: 3, X: 64, Y: 4000, Start: 900, Complete: NoFrame, Cancel: 1000, Cmd: NoCmd},
		},
		Research:     []Research{{Owner: 3, Upgrade: true, ID: 10, Level: 2, Producer: 77, Start: 5000, Complete: 9000, Cancel: NoFrame}},
		Deaths:       []Death{{Frame: 7000, Unit: 2049, Type: 7, Owner: 0, X: 1300, Y: 310, Reason: 1, KillerType: 37, KillerOwner: 3, Killer: 70000}},
		OwnerChanges: []OwnerChange{{Frame: 8000, Unit: 4097, Type: 0, From: 0, To: 3, Reason: 1}},
		Outcomes:     []Outcome{{Frame: 19990, Owner: 0, Kind: OutcomeLeft}, {Frame: 19998, Owner: 3, Kind: OutcomeWon}},
		Economy: []EconomySample{
			{Frame: 24, Owner: 0, Minerals: 50, SupplyUsed: 8, SupplyMax: 20, Workers: 4},
			{Frame: 24, Owner: 3, Minerals: 50, SupplyUsed: 8, SupplyMax: 18, Workers: 4, Larva: 3},
			{Frame: 48, Owner: 0, Minerals: 10, GatheredMinerals: 40, SupplyUsed: 10, SupplyMax: 20, Workers: 5},
			{Frame: 48, Owner: 3, Minerals: 2, Gas: 0, GatheredMinerals: 40, SupplyUsed: 10, SupplyMax: 18, Workers: 4, Larva: 2},
		},
		Army:      []ArmySnapshot{{Frame: 0}, {Frame: 240, Units: []ArmyUnit{{Owner: 3, Type: 37, X: 10, Y: 200, ID: 70000, Order: 3, Energy: 200, Commanded: 150}}}},
		SpellHits: []SpellHit{{Frame: 9000, Owner: 0, Order: 186, X: 1500, Y: 700, Units: []SpellTarget{{ID: 70000, Type: 43, X: 1490, Y: 690}, {ID: 70001, Type: 43, X: 1520, Y: 720}}}},
		Drift:     Drift{EngineError: "boom", ErrorFrame: 19998, MissingSelects: 3, FirstMissing: 400, DesyncFrame: NoFrame, UnlinkedCommands: 1, LinkedCommands: 900},
	}
}

func TestEncodeDecodeRoundTrip(t *testing.T) {
	want := sampleDigest()
	b, err := Encode(want)
	if err != nil {
		t.Fatal(err)
	}
	got, err := Decode(b)
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("round trip differs:\n got %+v\nwant %+v", got, want)
	}
}

func TestEncodeIsDeterministic(t *testing.T) {
	a, _ := Encode(sampleDigest())
	b, _ := Encode(sampleDigest())
	if !reflect.DeepEqual(a, b) {
		t.Fatal("two encodings of one digest differ")
	}
}

func TestDecodeRejectsCorruptInput(t *testing.T) {
	good, err := Encode(sampleDigest())
	if err != nil {
		t.Fatal(err)
	}
	cases := map[string][]byte{
		"empty":     nil,
		"bad magic": append([]byte("XXXX"), good[4:]...),
		"truncated": good[:len(good)/2],
	}
	for name, b := range cases {
		if _, err := Decode(b); err == nil {
			t.Errorf("%s: Decode succeeded", name)
		}
	}
	for i := len(codecMagic); i < len(good); i++ {
		b := append([]byte(nil), good...)
		b[i] ^= 0xff
		_, _ = Decode(b)
	}
}

func TestOlderDigestsStayReadableWithoutUnitOrders(t *testing.T) {
	old := sampleDigest()
	old.EngineVersion = OldestReadableEngineVersion
	b, err := Encode(old)
	if err != nil {
		t.Fatal(err)
	}
	got, err := Decode(b)
	if err != nil {
		t.Fatal(err)
	}
	want := sampleDigest()
	want.EngineVersion = OldestReadableEngineVersion
	u := &want.Army[1].Units[0]
	u.ID, u.Order, u.Energy, u.Commanded = 0, 0, 0, 0
	want.Deaths[0].Killer = 0
	want.SpellHits = nil
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("older digest differs:\n got %+v\nwant %+v", got, want)
	}
	if got.UnitOrdersKnown() || got.UnitIDsKnown() || !Readable(got.EngineVersion) || Readable(OldestReadableEngineVersion-1) {
		t.Fatal("an older digest is readable but has no unit orders")
	}
}

func TestHotkeyCompositionIsOnlyEncodedFromVersion14(t *testing.T) {
	assign := HotkeyAssign{Frame: 100, Owner: 1, Group: 3, MainType: 65, Count: 12, Units: []UnitCount{{Type: 65, Count: 8}, {Type: 66, Count: 4}}}
	for version, want := range map[int32]HotkeyAssign{
		13: {Frame: 100, Owner: 1, Group: 3, MainType: 65, Count: 12},
		14: assign,
	} {
		b, err := Encode(&Digest{EngineVersion: version, Hotkeys: []HotkeyAssign{assign}})
		if err != nil {
			t.Fatal(err)
		}
		got, err := Decode(b)
		if err != nil {
			t.Fatal(err)
		}
		if !reflect.DeepEqual(got.Hotkeys, []HotkeyAssign{want}) {
			t.Errorf("version %d: got %+v, want %+v", version, got.Hotkeys, want)
		}
	}
}

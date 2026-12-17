package markers

// curatedFeatureKeys mirrors the tier-1 ("human verified by watching the
// replay") premises in internal/patterns/GOLDEN_TIERS.md. A FeatureKey absent
// here has only auto-generated tier-2 coverage and the dashboard flags it
// "beta". Keep in sync with GOLDEN_TIERS.md; uncurated is the safe default.
var curatedFeatureKeys = map[string]bool{
	// Build-order openers — GOLDEN_TIERS.md "Build-order classification".
	// Zerg batch.
	"bo_11_hatch": true,
	"bo_12_hatch": true,
	// N Hatch <tech> composition markers (issue #245) — dynamic base count at the
	// economy→army transition, layered on top of the supply opener. Fixtures:
	// nhatch_hydra = bo_3hatch_hydra_pvz_pingcojerry(3) / _2jd(3) / bo_4hatch_hydra_pvz_syc(4);
	// nhatch_muta  = bo_2hmuta_tvz_*(2) / bo_z_3hatchmuta_chillibeans / _llIIll(3);
	// nhatch_lurker = bo_3hlurker_tvz_lyx2008 / _puuuuma(3) / _honjr(4).
	"nhatch_hydra":  true,
	"nhatch_muta":   true,
	"nhatch_lurker": true,
	// Round 8 (Zerg pool/hatch openers, issues #222/#223/#224) — fixtures
	// bo_z_*pool_*/bo_z_*hatch_* watched & confirmed.
	"bo_9_pool":            true,
	"bo_9_pool_speed":      true,
	"bo_9_pool_then_hatch": true,
	"bo_9_overpool":        true,
	"bo_12_pool":           true,
	"bo_4_pool":            true,
	"bo_5_pool":            true,
	"bo_11_pool":           true,
	"bo_9_hatch":           true,
	"bo_13_hatch":          true, // fixture bo_z_13hatch_llllII (clean, unambiguous)

	// Round 3 (Protoss/Terran).
	"bo_cc_first":              true,
	"bo_p_1gate_reaver":        true,
	"bo_p_1gate_expand_reaver": true,
	// Round 4 (Protoss).
	"bo_1_gate_core": true,
	"bo_2_gate":      true,
	"bo_nexus_first": true,
	"bo_gate_expand": true,
	// Split by a deterministic ordering over the watched opener (see
	// GOLDEN_TIERS.md), so the round-4/5 fixtures carry over.
	"bo_gate_core_expand":   true,
	"bo_gate_core_gate":     true,
	"bo_1_gate_robo":        true,
	"bo_1_gate_citadel":     true,
	"bo_forge_nexus_cannon": true,
	"bo_forge_cannon_nexus": true,
	// Supply rungs: the watched opener with the supply counter read off the engine.
	"bo_9_9_gate":       true,
	"bo_10_12_gate":     true,
	"bo_11_nexus":       true,
	"bo_12_nexus":       true,
	"bo_13_nexus":       true,
	"bo_11_nexus_forge": true,
	"bo_12_nexus_forge": true,
	"bo_13_nexus_forge": true,
	"bo_17_nexus":       true,
	"bo_18_nexus":       true,
	"bo_19_nexus":       true,
	"bo_20_nexus":       true,
	"bo_21_nexus":       true,
	"bo_22_nexus":       true,
	"bo_23_nexus":       true,
	"bo_13_cc":          true,
	"bo_14_cc":          true,
	"bo_15_cc_fact":     true,
	"bo_16_cc_fact":     true,
	"bo_17_cc_fact":     true,
	"bo_18_cc_fact":     true,
	"bo_19_cc_fact":     true,
	"bo_20_cc_fact":     true,
	"bo_15_cc_academy":  true,
	"bo_16_cc_academy":  true,
	"bo_17_cc_academy":  true,
	"bo_18_cc_academy":  true,
	"bo_19_cc_academy":  true,
	"bo_20_cc_academy":  true,
	"bo_15_cc_rax":      true,
	"bo_16_cc_rax":      true,
	"bo_17_cc_rax":      true,
	"bo_18_cc_rax":      true,
	"bo_19_cc_rax":      true,
	"bo_20_cc_rax":      true,
	// Round 5 (Protoss cannon-contain) — only the two permutations with fixtures.
	"bo_p_gate_forge_cannon": true,
	"bo_p_forge_cannon_gate": true,
	// Round 6 (Terran air/specialist).
	"bo_bbs":                true,
	"bo_t_2starport_wraith": true,

	// Round 9 (Terran, issues #226/#227) — 27 ladder replays watched & confirmed.
	"bo_t_2starport_valk":   true,
	"bo_t_3starport_wraith": true,
	"bo_bunker_rush":        true,
	"bo_t_111":              true,

	// Terran sequence openers + composition markers (2026-12): a deterministic
	// split of the watched round 3/6/9/10/13 Terran premises (see GOLDEN_TIERS.md),
	// so those fixtures carry over. bo_t_1fact, bo_t_rax_cc and
	// bo_t_fact_expand_6plus have no watched fixture and stay beta.
	"bo_t_fact_expand_1":  true,
	"bo_t_fact_expand_2":  true,
	"bo_t_fact_expand_3":  true,
	"bo_t_fact_expand_4":  true,
	"bo_t_fact_expand_5":  true,
	"bo_t_2fact":          true,
	"bo_t_rax_cc_fact":    true,
	"bo_t_rax_cc_academy": true,
	"bo_t_rax_cc_rax":     true,
	"bo_t_2rax":           true,
	"t_comp_mech":         true,
	"t_comp_tankless":     true,
	"t_comp_goliath":      true,
	"t_comp_bio":          true,

	// Round 10 (remove-betas pass) — watched & confirmed ladder replays.
	"bo_1_gate_no_expa":   true, // bo_1gatenoexpa_pvz_566 / _pvt_broodwarisbest
	"bo_7_pool":           true, // bo_7pool_zvt_3050sdsd / _zvp_herwater
	"bo_8_pool":           true, // bo_8pool_zvt_coffeegene / _zvt_loveaddio
	"bo_t_3starport_valk": true, // bo_3starport_valk_tvz_as2qs
	// Round 10 batch 2.
	"carriers":                true, // bo_carriers_pvt_vncgsncs
	"battlecruisers":          true, // bo_bcs_tvz_1246768854333 / _lIIIlIllIlIll
	"bo_forge_cannon_no_expa": true, // bo_forgecannon_noexpa_pvz_lyx2008 / _liiliil
	"bo_p_forge_gate_cannon":  true, // bo_forgegatecannon_pvz_lllilliii
	"threw_nukes":             true, // bo_nukes_tvp_iliilii / _tvz_vvwv
	"sair_speedlot":           true, // bo_sairspeedlot_pvz_tomsonnet / _tufbeombu
	"wraith_cloak_timing":     true, // bo_wraithcloak_tvz_1235sdfdfhg / _llllilllilll
	// Round 10 batch 4 — composition/behavior markers watched & confirmed.
	"wraiths":      true, // bo_wraiths_tvz_1235sdfdfhg / _iilliii
	"muta_hitnrun": true, // bo_mutaharass_zvt_iliil (+ the F26080FE wraiths game)

	// Round 11 (remove remaining betas) — watched & confirmed by the user.
	// Fixtures: pvz_dblstargate_corsair_speedlot (P1 = Double Stargate + First
	// Corsair 6:21 + Speedlot completes 8:24), pvz_corsair_no_speedlot_gameend
	// (P1 = First Corsair 5:14, Speedlot must NOT fire — research unfinished at
	// game end), tvz_muta_turret_timing (Muta/Turret), bo_10hatch_money_dmarov
	// (P5 = 10 Hatch), bo_9pool9hatch_money_vortex (P4 = 9 Pool 9 Hatch),
	// money_ten_plus_scouts_denver94 (P1 = 10+ Scouts).
	"bo_10_hatch":     true,
	"bo_9_pool_hatch": true,
	"double_stargate": true,
	"first_corsair":   true,
	"speedlot_timing": true,
	"mutalisk_timing": true,
	"turret_timing":   true,
	"ten_plus_scouts": true,

	// Round 13 (issue #269) — watched & confirmed. Fixtures bo_10pool_zvz_mentalgap
	// (mentalgap, watched as "10 Pool"; its Extractor goes down at 10 and the Pool
	// at 9, so exact-supply naming makes it 10 Gas 9 Pool) and bo_tankless_expand_tvt_bisu (Bisu_chongchong =
	// Tankless Mech, expand-first). The round also fixed the gas/extractor-trick
	// undercount (DetectorVersion 60): the same-player 3hatch_hydra_2jd /
	// _pingcojerry fixtures now read 10 Hatch (was 4/6).
	"bo_10_gas_9_pool": true,

	// Round 13b/13c — corpus rescan (all corpora) for the still-beta Terran
	// fac-count buckets + 6 Pool, watched & confirmed. Regular-map fixtures:
	// bo_mech_expa_3fac_python_sabbath, bo_mech_expa_4fac_fs_sabbath,
	// bo_tankless_expa_3fac_cb_sabbath, bo_6pool_zvt_chobo85 (1v1). The N-fact
	// mech/goliath buckets otherwise fire only on Big Game Hunters (their natural
	// habitat); money-map fixtures: bo_goliath_expa_2fac_bgh_reflectingod,
	// bo_mech_expa_5fac_bgh_zenkiller, bo_goliath_noexpa_bgh_emoplugged.
	"bo_6_pool": true,

	// Round 7 — fixtures crazy_zerg_guardians_tvz_lyx2008, maelstrom_pvz_bysnow,
	// first_observer_pvt_0sawon, first_mine_pvt_f1ssasad.
	"crazy_zerg":     true,
	"guardians":      true,
	"made_maelstrom": true,
	"first_observer": true,
	"first_mine":     true,

	// Signature / event markers with a tier-1 fixture premise.
	"manner_pylon":    true, // GOLDEN_TIERS.md "Manner pylon"
	"first_reaver":    true, // guarded in the manner_pylon fixture
	"cliff_drop":      true, // GOLDEN_TIERS.md "Cliff-drop detection"
	"made_drops":      true, // GOLDEN_TIERS.md "Drops"
	"made_recalls":    true, // GOLDEN_TIERS.md "Recall target inference"
	"offensive_nydus": true, // GOLDEN_TIERS.md "Offensive-nydus detection"
}

// Uncurated detections are surfaced as "beta" in the dashboard.
func IsCurated(featureKey string) bool {
	return curatedFeatureKeys[featureKey]
}

// betaExemptFeatureKeys never carry the "beta" tag despite having no tier-1
// golden: they are exact, deterministic measurements rather than fallible
// detections, so there is nothing for a human to verify against a replay.
var betaExemptFeatureKeys = map[string]bool{
	"never_used_hotkeys": true,
	// Deterministic facts / phase boundaries, so nothing to verify (round 10).
	"became_terran":         true,
	"became_zerg":           true,
	"late_game_starts":      true,
	"mid_game_starts":       true,
	"viewport_multitasking": true,
	"never_researched":      true,
	"never_upgraded":        true,
	// A catch-all, not a detection: no premise to verify.
	"opener_unresolved": true,
}

// Exempt because the marker is a deterministic measurement or a catch-all
// residual, rather than a fallible detection with a premise to verify.
func IsBetaExempt(featureKey string) bool {
	return betaExemptFeatureKeys[featureKey]
}

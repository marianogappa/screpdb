# screpdb specification

> **Generated file — do not edit by hand.** Run `go generate ./...` to rebuild it,
> then commit. CI fails if it's stale or if any value isn't test-backed.

## Why this exists

screpdb makes a lot of derived claims — "this is a **9 Pool**", "your Spawning
Pool was 6s late", "a Zealot takes 25.2s". They all rest on **golden values**
baked into the code.

This document lets you audit them:

- Every value is read straight from the constants the app runs on (the doc is generated *from* them).
- Every value is checked by a test (`go test ./...`).

So the doc can't drift from the code, and the code can't be silently wrong.

Each section is a short intro plus a fixed-column table — readable by humans,
parseable by machines. Keys are sorted, so diffs stay small.

## Contents

- [Unit & building names](#unit--building-names)
- [Order → unit attribution](#order--unit-attribution)
- [Build times](#build-times)
- [Tech research](#tech-research)
- [Upgrades](#upgrades)
- [Worker & flying units](#worker--flying-units)
- [Unit geometry](#unit-geometry)
- [Building geometry](#building-geometry)
- [Higher-level action types](#higherlevel-action-types)
- [Replay enums](#replay-enums)
- [Build orders & expert timings](#build-orders--expert-timings)
- [Build-order rule deadlines](#buildorder-rule-deadlines)
- [Absence-marker game-length thresholds](#absencemarker-gamelength-thresholds)
- [Detection scalars & versioning](#detection-scalars--versioning)
- [Early-game unit economics](#earlygame-unit-economics)
- [Worker gather rates](#worker-gather-rates)
- [Tech tree: producers](#tech-tree-producers)
- [Tech tree: prerequisites](#tech-tree-prerequisites)
- [Featuring strip order](#featuring-strip-order)
- [Game-event featuring chips](#gameevent-featuring-chips)
- [Who won: what the evidence can answer](#who-won-what-the-evidence-can-answer)
- [Who won: the decision procedure](#who-won-the-decision-procedure)
- [Who won: the elimination signature](#who-won-the-elimination-signature)

## Unit & building names

The canonical names screpdb uses for every unit and building, grouped by race. Every name shown in the UI is one of these strings.

| Race | Category | Names |
| --- | --- | --- |
| Terran | Units | Battlecruiser, Dropship, Firebat, Ghost, Goliath, Marine, Medic, SCV, Science Vessel, Siege Tank (Tank Mode), Siege Tank Turret (Tank Mode), Valkyrie, Vulture, Wraith |
| Terran | Buildings | Academy, Armory, Barracks, Bunker, ComSat, Command Center, Control Tower, Covert Ops, Engineering Bay, Factory, Machine Shop, Missile Turret, Nuclear Silo, Physics Lab, Refinery, Science Facility, Starport, Supply Depot |
| Zerg | Units | Defiler, Devourer, Drone, Guardian, Hydralisk, Infested Terran, Lurker, Mutalisk, Overlord, Queen, Scourge, Ultralisk, Zergling |
| Zerg | Buildings | Creep Colony, Defiler Mound, Evolution Chamber, Extractor, Greater Spire, Hatchery, Hive, Hydralisk Den, Infested CC, Lair, Nydus Canal, Queens Nest, Spawning Pool, Spire, Spore Colony, Sunken Colony, Ultralisk Cavern |
| Protoss | Units | Arbiter, Archon, Carrier, Corsair, Dark Archon, Dark Templar, Dragoon, High Templar, Observer, Probe, Reaver, Scout, Shuttle, Zealot |
| Protoss | Buildings | Arbiter Tribunal, Assimilator, Citadel of Adun, Cybernetics Core, Fleet Beacon, Forge, Gateway, Nexus, Observatory, Photon Cannon, Pylon, Robotics Facility, Robotics Support Bay, Shield Battery, Stargate, Templar Archives |

## Order → unit attribution

Orders/actions that belong to exactly one unit type (e.g. `CastPsionicStorm` can only be a High Templar). screpdb uses this to attribute a command to the unit that issued it. Generic orders (Move, Attack, Hold) belong to many units and are omitted. `OrderName` and `ActionType` are separate namespaces.

| Key | Namespace | Issued by | Race |
| --- | --- | --- | --- |
| ArchonWarp | OrderName | High Templar | Protoss |
| Carrier | OrderName | Carrier | Protoss |
| CarrierAttack | OrderName | Carrier | Protoss |
| CarrierFight | OrderName | Carrier | Protoss |
| CarrierHoldPosition | OrderName | Carrier | Protoss |
| CarrierIgnore2 | OrderName | Carrier | Protoss |
| CarrierMoveToAttack | OrderName | Carrier | Protoss |
| CarrierStop | ActionType | Carrier | Protoss |
| CarrierStop | OrderName | Carrier | Protoss |
| CastConsume | OrderName | Defiler | Zerg |
| CastDarkSwarm | OrderName | Defiler | Zerg |
| CastDefensiveMatrix | OrderName | Science Vessel | Terran |
| CastDisruptionWeb | OrderName | Corsair | Protoss |
| CastEMPShockwave | OrderName | Science Vessel | Terran |
| CastEnsnare | OrderName | Queen | Zerg |
| CastFeedback | OrderName | Dark Archon | Protoss |
| CastHallucination | OrderName | High Templar | Protoss |
| CastInfestation | OrderName | Queen | Zerg |
| CastIrradiate | OrderName | Science Vessel | Terran |
| CastLockdown | OrderName | Ghost | Terran |
| CastMaelstrom | OrderName | Dark Archon | Protoss |
| CastMindControl | OrderName | Dark Archon | Protoss |
| CastNuclearStrike | OrderName | Ghost | Terran |
| CastOpticalFlare | OrderName | Medic | Terran |
| CastParasite | OrderName | Queen | Zerg |
| CastPlague | OrderName | Defiler | Zerg |
| CastPsionicStorm | OrderName | High Templar | Protoss |
| CastRecall | OrderName | Arbiter | Protoss |
| CastRestoration | OrderName | Medic | Terran |
| CastSpawnBroodlings | OrderName | Queen | Zerg |
| CastStasisField | OrderName | Science Vessel | Terran |
| CloakNearbyUnits | OrderName | Arbiter | Protoss |
| CreateProtossBuilding | OrderName | Probe | Protoss |
| DarkArchonMeld | OrderName | Dark Archon | Protoss |
| DroneBuild | OrderName | Drone | Zerg |
| DroneLand | OrderName | Drone | Zerg |
| DroneLiftOff | OrderName | Drone | Zerg |
| DroneStartBuild | OrderName | Drone | Zerg |
| FireYamatoGun | OrderName | Battlecruiser | Terran |
| GuardianAspect | OrderName | Mutalisk | Zerg |
| Hallucination2 | OrderName | High Templar | Protoss |
| HealMove | OrderName | Medic | Terran |
| InfestingCommandCenter | OrderName | Queen | Zerg |
| InitializeArbiter | OrderName | Arbiter | Protoss |
| InterceptorAttack | OrderName | Carrier | Protoss |
| InterceptorReturn | OrderName | Carrier | Protoss |
| Medic | OrderName | Medic | Terran |
| MedicHeal | OrderName | Medic | Terran |
| MedicHealToIdle | OrderName | Medic | Terran |
| MedicHoldPosition | OrderName | Medic | Terran |
| MoveToFireYamatoGun | OrderName | Battlecruiser | Terran |
| MoveToInfest | OrderName | Queen | Zerg |
| MoveToRepair | OrderName | SCV | Terran |
| NukeLaunch | OrderName | Ghost | Terran |
| NukePaint | OrderName | Ghost | Terran |
| NukeTrack | OrderName | Ghost | Terran |
| NukeTrain | OrderName | Ghost | Terran |
| NukeUnit | OrderName | Ghost | Terran |
| NukeWait | OrderName | Ghost | Terran |
| PlaceMine | OrderName | Vulture | Terran |
| PlaceProtossBuilding | OrderName | Probe | Protoss |
| QueenHoldPosition | OrderName | Queen | Zerg |
| Reaver | OrderName | Reaver | Protoss |
| ReaverAttack | OrderName | Reaver | Protoss |
| ReaverFight | OrderName | Reaver | Protoss |
| ReaverHoldPosition | OrderName | Reaver | Protoss |
| ReaverMoveToAttack | OrderName | Reaver | Protoss |
| ReaverStop | ActionType | Reaver | Protoss |
| ReaverStop | OrderName | Reaver | Protoss |
| Repair | OrderName | SCV | Terran |
| ScarabAttack | OrderName | Reaver | Protoss |
| Siege | ActionType | Siege Tank (Tank Mode) | Terran |
| Sieging | OrderName | Siege Tank (Tank Mode) | Terran |
| Unsiege | ActionType | Terran Siege Tank (Siege Mode) | Terran |
| Unsieging | OrderName | Terran Siege Tank (Siege Mode) | Terran |
| VultureMine | OrderName | Vulture | Terran |

## Build times

Build time in seconds at "Fastest" speed (every competitive replay uses it). Single source of truth for all timing logic — detection, expert timings, and the economy table all read these values. Zerglings are timed per pair (one egg makes two).

| Unit / Building | Build time (s) |
| --- | --- |
| Academy | 50 |
| Assimilator | 25 |
| Barracks | 50 |
| Bunker | 19 |
| Command Center | 75 |
| Creep Colony | 12 |
| Cybernetics Core | 38 |
| Drone | 12.6 |
| Engineering Bay | 38 |
| Evolution Chamber | 25 |
| Extractor | 25 |
| Factory | 50 |
| Forge | 25 |
| Gateway | 38 |
| Hatchery | 75 |
| Machine Shop | 25 |
| Marine | 15 |
| Missile Turret | 18.9 |
| Mutalisk | 25 |
| Nexus | 75 |
| Overlord | 25 |
| Photon Cannon | 31.5 |
| Probe | 12.6 |
| Pylon | 19 |
| Refinery | 25 |
| SCV | 12.6 |
| Spawning Pool | 50 |
| Spire | 75 |
| Starport | 44 |
| Sunken Colony | 12 |
| Supply Depot | 25 |
| Zealot | 25.2 |
| Zergling | 18 |

## Tech research

One-shot researches that unlock an ability or morph (Stim Packs, Lurker Aspect, Psionic Storm, …): where each is researched, its cost, and its duration at "Fastest" speed. screpdb uses the duration to time when the ability becomes available.

| Tech | Race | Researched at | Minerals | Gas | Duration (s) |
| --- | --- | --- | --- | --- | --- |
| Burrowing | Zerg | Hatchery | 100 | 100 | 80 |
| Cloaking Field | Terran | Control Tower | 150 | 150 | 63 |
| Consume | Zerg | Defiler Mound | 100 | 100 | 63 |
| Disruption Web | Protoss | Fleet Beacon | 200 | 200 | 50 |
| EMP Shockwave | Terran | Science Facility | 200 | 200 | 75.6 |
| Ensnare | Zerg | Queens Nest | 100 | 100 | 50 |
| Hallucination | Protoss | Templar Archives | 150 | 150 | 50.4 |
| Irradiate | Terran | Science Facility | 200 | 200 | 50.4 |
| Lockdown | Terran | Covert Ops | 200 | 200 | 63 |
| Lurker Aspect | Zerg | Hydralisk Den | 200 | 200 | 75.6 |
| Maelstrom | Protoss | Templar Archives | 100 | 100 | 63 |
| Mind Control | Protoss | Templar Archives | 200 | 200 | 75.6 |
| Optical Flare | Terran | Academy | 100 | 100 | 75.6 |
| Personnel Cloaking | Terran | Covert Ops | 100 | 100 | 50 |
| Plague | Zerg | Defiler Mound | 200 | 200 | 63 |
| Psionic Storm | Protoss | Templar Archives | 200 | 200 | 75.6 |
| Recall | Protoss | Arbiter Tribunal | 150 | 150 | 76 |
| Restoration | Terran | Academy | 100 | 100 | 50.4 |
| Spawn Broodlings | Zerg | Queens Nest | 100 | 100 | 50 |
| Spider Mines | Terran | Machine Shop | 100 | 100 | 50.4 |
| Stasis Field | Protoss | Arbiter Tribunal | 150 | 150 | 63 |
| Stim Packs | Terran | Academy | 100 | 100 | 50.4 |
| Tank Siege Mode | Terran | Machine Shop | 150 | 150 | 50.4 |
| Yamato Gun | Terran | Physics Lab | 100 | 100 | 75.6 |

## Upgrades

Passive upgrades: where each is researched, its max level (1 one-shot, 3 tiered) and each level's cost. Level cells read `minerals / gas / seconds`; unused levels show an em dash. Used to time when an upgrade completes.

| Upgrade | Race | Researched at | Max level | L1 (m/g/s) | L2 (m/g/s) | L3 (m/g/s) |
| --- | --- | --- | --- | --- | --- | --- |
| Adrenal Glands (Zergling Attack) | Zerg | Spawning Pool | 1 | 200 / 200 / 63 | — | — |
| Anabolic Synthesis (Ultralisk Speed) | Zerg | Ultralisk Cavern | 1 | 200 / 200 / 83.79 | — | — |
| Antennae (Overlord Sight) | Zerg | Lair | 1 | 150 / 150 / 83.79 | — | — |
| Apial Sensors (Scout Sight) | Protoss | Fleet Beacon | 1 | 100 / 100 / 105 | — | — |
| Apollo Reactor (Wraith Energy) | Terran | Control Tower | 1 | 200 / 200 / 105 | — | — |
| Argus Jewel (Corsair Energy) | Protoss | Fleet Beacon | 1 | 100 / 100 / 105 | — | — |
| Argus Talisman (Dark Archon Energy) | Protoss | Templar Archives | 1 | 150 / 150 / 105 | — | — |
| Caduceus Reactor (Medic Energy) | Terran | Academy | 1 | 150 / 150 / 105 | — | — |
| Carrier Capacity | Protoss | Fleet Beacon | 1 | 100 / 100 / 63 | — | — |
| Charon Boosters (Goliath Range) | Terran | Machine Shop | 1 | 100 / 100 / 84 | — | — |
| Chitinous Plating (Ultralisk Armor) | Zerg | Ultralisk Cavern | 1 | 150 / 150 / 83.79 | — | — |
| Colossus Reactor (Battle Cruiser Energy) | Terran | Physics Lab | 1 | 150 / 150 / 105 | — | — |
| Defiler Energy | Zerg | Defiler Mound | 1 | 150 / 150 / 104.58 | — | — |
| Gamete Meiosis (Queen Energy) | Zerg | Queens Nest | 1 | 150 / 150 / 104.58 | — | — |
| Gravitic Booster (Observer Speed) | Protoss | Observatory | 1 | 150 / 150 / 84 | — | — |
| Gravitic Drive (Shuttle Speed) | Protoss | Robotics Support Bay | 1 | 200 / 200 / 105 | — | — |
| Gravitic Thrusters (Scout Speed) | Protoss | Fleet Beacon | 1 | 200 / 200 / 105 | — | — |
| Grooved Spines (Hydralisk Range) | Zerg | Hydralisk Den | 1 | 150 / 150 / 63 | — | — |
| Ion Thrusters (Vulture Speed) | Terran | Machine Shop | 1 | 100 / 100 / 63 | — | — |
| Khaydarin Amulet (Templar Energy) | Protoss | Templar Archives | 1 | 150 / 150 / 105 | — | — |
| Khaydarin Core (Arbiter Energy) | Protoss | Arbiter Tribunal | 1 | 150 / 150 / 105 | — | — |
| Leg Enhancement (Zealot Speed) | Protoss | Citadel of Adun | 1 | 150 / 150 / 84 | — | — |
| Metabolic Boost (Zergling Speed) | Zerg | Spawning Pool | 1 | 100 / 100 / 63 | — | — |
| Moebius Reactor (Ghost Energy) | Terran | Covert Ops | 1 | 150 / 150 / 105 | — | — |
| Muscular Augments (Hydralisk Speed) | Zerg | Hydralisk Den | 1 | 150 / 150 / 63 | — | — |
| Ocular Implants (Ghost Sight) | Terran | Covert Ops | 1 | 100 / 100 / 105 | — | — |
| Pneumatized Carapace (Overlord Speed) | Zerg | Lair | 1 | 150 / 150 / 83.79 | — | — |
| Protoss Air Armor | Protoss | Cybernetics Core | 3 | 150 / 150 / 167.58 | 225 / 225 / 180.18 | 300 / 300 / 192.78 |
| Protoss Air Weapons | Protoss | Cybernetics Core | 3 | 100 / 100 / 167.58 | 175 / 175 / 180.18 | 250 / 250 / 192.78 |
| Protoss Ground Armor | Protoss | Forge | 3 | 100 / 100 / 167.58 | 175 / 175 / 180.18 | 250 / 250 / 192.78 |
| Protoss Ground Weapons | Protoss | Forge | 3 | 100 / 100 / 167.58 | 150 / 150 / 180.18 | 200 / 200 / 192.78 |
| Protoss Plasma Shields | Protoss | Forge | 3 | 200 / 200 / 167.58 | 300 / 300 / 180.18 | 400 / 400 / 192.78 |
| Reaver Capacity | Protoss | Robotics Support Bay | 1 | 200 / 200 / 105 | — | — |
| Scarab Damage | Protoss | Robotics Support Bay | 1 | 200 / 200 / 105 | — | — |
| Sensor Array (Observer Sight) | Protoss | Observatory | 1 | 150 / 150 / 84 | — | — |
| Singularity Charge (Dragoon Range) | Protoss | Cybernetics Core | 1 | 150 / 150 / 105 | — | — |
| Terran Infantry Armor | Terran | Engineering Bay | 3 | 100 / 100 / 167.58 | 175 / 175 / 180.18 | 250 / 250 / 192.78 |
| Terran Infantry Weapons | Terran | Engineering Bay | 3 | 100 / 100 / 167.58 | 175 / 175 / 180.18 | 250 / 250 / 192.78 |
| Terran Ship Plating | Terran | Armory | 3 | 150 / 150 / 167.58 | 225 / 225 / 180.18 | 300 / 300 / 192.78 |
| Terran Ship Weapons | Terran | Armory | 3 | 100 / 100 / 167.58 | 150 / 150 / 180.18 | 200 / 200 / 192.78 |
| Terran Vehicle Plating | Terran | Armory | 3 | 100 / 100 / 167.58 | 175 / 175 / 180.18 | 250 / 250 / 192.78 |
| Terran Vehicle Weapons | Terran | Armory | 3 | 100 / 100 / 167.58 | 175 / 175 / 180.18 | 250 / 250 / 192.78 |
| Titan Reactor (Science Vessel Energy) | Terran | Science Facility | 1 | 150 / 150 / 105 | — | — |
| U-238 Shells (Marine Range) | Terran | Academy | 1 | 150 / 150 / 63 | — | — |
| Ventral Sacs (Overlord Transport) | Zerg | Lair | 1 | 200 / 200 / 100.8 | — | — |
| Zerg Carapace | Zerg | Evolution Chamber | 3 | 150 / 150 / 167.58 | 225 / 225 / 180.18 | 300 / 300 / 192.78 |
| Zerg Flyer Attacks | Zerg | Spire | 3 | 100 / 100 / 167.58 | 175 / 175 / 180.18 | 250 / 250 / 192.78 |
| Zerg Flyer Carapace | Zerg | Spire | 3 | 150 / 150 / 167.58 | 225 / 225 / 180.18 | 300 / 300 / 192.78 |
| Zerg Melee Attacks | Zerg | Evolution Chamber | 3 | 100 / 100 / 167.58 | 150 / 150 / 180.18 | 200 / 200 / 192.78 |
| Zerg Missile Attacks | Zerg | Evolution Chamber | 3 | 100 / 100 / 167.58 | 150 / 150 / 180.18 | 200 / 200 / 192.78 |

## Worker & flying units

Two unit sets the detectors special-case, both excluded from drop-composition estimates: workers, and flying units (can't be carried in a transport).

| Category | Units |
| --- | --- |
| Workers | Drone, Probe, SCV |
| Flying (non-transportable) | Arbiter, Battlecruiser, Carrier, Corsair, Devourer, Dropship, Guardian, Mutalisk, Mutalisk Cocoon, Observer, Overlord, Queen, Science Vessel, Scourge, Scout, Shuttle, Valkyrie, Wraith |

## Unit geometry

Pixel dimensions screpdb uses to draw unit overlays on the map.

| Unit | Width (px) | Height (px) |
| --- | --- | --- |
| Arbiter | 44 | 44 |
| Archon | 32 | 32 |
| Battlecruiser | 75 | 59 |
| Carrier | 64 | 64 |
| Corsair | 36 | 32 |
| Dark Archon | 32 | 32 |
| Dark Templar | 24 | 26 |
| Defiler | 27 | 25 |
| Devourer | 44 | 44 |
| Dragoon | 32 | 32 |
| Drone | 23 | 23 |
| Dropship | 49 | 37 |
| Firebat | 23 | 22 |
| Ghost | 15 | 22 |
| Goliath | 32 | 32 |
| Guardian | 44 | 44 |
| High Templar | 24 | 24 |
| Hydralisk | 21 | 23 |
| Infested Terran | 17 | 20 |
| Lurker | 32 | 32 |
| Marine | 17 | 20 |
| Medic | 17 | 20 |
| Mutalisk | 44 | 44 |
| Observer | 32 | 32 |
| Overlord | 50 | 50 |
| Probe | 23 | 23 |
| Queen | 48 | 48 |
| Reaver | 32 | 32 |
| SCV | 23 | 23 |
| Science Vessel | 65 | 50 |
| Scourge | 24 | 24 |
| Scout | 36 | 32 |
| Shuttle | 40 | 32 |
| Siege Tank (Tank Mode) | 32 | 32 |
| Siege Tank Turret (Tank Mode) | 32 | 32 |
| Ultralisk | 38 | 32 |
| Valkyrie | 49 | 37 |
| Vulture | 32 | 32 |
| Wraith | 38 | 30 |
| Zealot | 23 | 19 |
| Zergling | 16 | 16 |

## Building geometry

Pixel dimensions for building overlays. `Box` is the placement footprint, `Real` is the visible sprite, and the gaps are the insets from box to sprite on each side.

| Building | Box W | Box H | Real W | Real H | Gap T | Gap L | Gap R | Gap B |
| --- | --- | --- | --- | --- | --- | --- | --- | --- |
| Academy | 96 | 64 | 85 | 57 | 0 | 8 | 3 | 7 |
| Arbiter Tribunal | 96 | 64 | 89 | 57 | 4 | 4 | 3 | 3 |
| Armory | 96 | 64 | 96 | 55 | 0 | 0 | 0 | 9 |
| Assimilator | 128 | 64 | 97 | 57 | 0 | 16 | 15 | 7 |
| Barracks | 128 | 96 | 105 | 73 | 8 | 16 | 7 | 15 |
| Bunker | 64 | 64 | 33 | 49 | 0 | 16 | 15 | 15 |
| Citadel of Adun | 96 | 64 | 65 | 49 | 8 | 24 | 7 | 7 |
| ComSat | 64 | 64 | 69 | 42 | 16 | -5 | 0 | 6 |
| Command Center | 128 | 96 | 117 | 83 | 7 | 6 | 5 | 6 |
| Control Tower | 64 | 64 | 76 | 47 | 8 | -15 | 3 | 9 |
| Covert Ops | 64 | 64 | 76 | 47 | 8 | -15 | 3 | 9 |
| Creep Colony | 64 | 64 | 48 | 48 | 8 | 8 | 8 | 8 |
| Cybernetics Core | 96 | 64 | 81 | 49 | 8 | 8 | 7 | 7 |
| Defiler Mound | 128 | 64 | 97 | 37 | 0 | 16 | 15 | 27 |
| Engineering Bay | 128 | 96 | 97 | 61 | 16 | 16 | 15 | 19 |
| Evolution Chamber | 96 | 64 | 77 | 53 | 0 | 4 | 15 | 11 |
| Extractor | 128 | 64 | 128 | 64 | 0 | 0 | 0 | 0 |
| Factory | 128 | 96 | 113 | 81 | 8 | 8 | 7 | 7 |
| Fleet Beacon | 96 | 64 | 88 | 57 | 0 | 8 | 0 | 7 |
| Forge | 96 | 64 | 73 | 45 | 8 | 12 | 11 | 11 |
| Gateway | 128 | 96 | 97 | 73 | 16 | 16 | 15 | 7 |
| Greater Spire | 64 | 64 | 57 | 57 | 0 | 4 | 3 | 7 |
| Hatchery | 128 | 96 | 99 | 65 | 16 | 15 | 14 | 15 |
| Hive | 128 | 96 | 99 | 65 | 16 | 15 | 14 | 15 |
| Hydralisk Den | 96 | 64 | 81 | 57 | 0 | 8 | 7 | 7 |
| Infested CC | 128 | 96 | 117 | 83 | 7 | 6 | 5 | 6 |
| Lair | 128 | 96 | 99 | 65 | 16 | 15 | 14 | 15 |
| Machine Shop | 64 | 64 | 71 | 49 | 8 | -7 | 0 | 7 |
| Missile Turret | 64 | 64 | 33 | 49 | 0 | 16 | 15 | 15 |
| Nexus | 128 | 96 | 113 | 79 | 9 | 8 | 7 | 8 |
| Nuclear Silo | 64 | 64 | 69 | 42 | 16 | -5 | 0 | 6 |
| Nydus Canal | 64 | 64 | 64 | 64 | 0 | 0 | 0 | 0 |
| Observatory | 96 | 64 | 89 | 45 | 16 | 4 | 3 | 3 |
| Photon Cannon | 64 | 64 | 41 | 33 | 16 | 12 | 11 | 15 |
| Physics Lab | 64 | 64 | 76 | 47 | 8 | -15 | 3 | 9 |
| Pylon | 64 | 64 | 33 | 33 | 20 | 16 | 15 | 11 |
| Queens Nest | 96 | 64 | 71 | 57 | 4 | 10 | 15 | 3 |
| Refinery | 128 | 64 | 113 | 64 | 0 | 8 | 7 | 0 |
| Robotics Facility | 96 | 64 | 77 | 37 | 16 | 12 | 7 | 11 |
| Robotics Support Bay | 96 | 64 | 65 | 53 | 0 | 16 | 15 | 11 |
| Science Facility | 128 | 96 | 97 | 77 | 10 | 16 | 15 | 9 |
| Shield Battery | 96 | 64 | 65 | 33 | 16 | 16 | 15 | 15 |
| Spawning Pool | 96 | 64 | 77 | 47 | 4 | 12 | 7 | 13 |
| Spire | 64 | 64 | 57 | 57 | 0 | 4 | 3 | 7 |
| Spore Colony | 64 | 64 | 48 | 48 | 8 | 8 | 8 | 8 |
| Stargate | 128 | 96 | 97 | 73 | 8 | 16 | 15 | 15 |
| Starport | 128 | 96 | 97 | 79 | 8 | 16 | 15 | 9 |
| Sunken Colony | 64 | 64 | 48 | 48 | 8 | 8 | 8 | 8 |
| Supply Depot | 96 | 64 | 77 | 49 | 10 | 10 | 9 | 5 |
| Templar Archives | 96 | 64 | 65 | 49 | 8 | 16 | 15 | 7 |
| Ultralisk Cavern | 96 | 64 | 73 | 64 | 0 | 8 | 15 | 0 |

## Higher-level action types

screpdb collapses many raw commands into a few higher-level action types (train, build, morph). These are the exact string values it stores and matches on.

| Action type | Value |
| --- | --- |
| Train | Train |
| Build | Build |
| Unit Morph | Unit Morph |

## Replay enums

Fixed value sets screpdb reads from a parsed replay. Races are screpdb's; speeds and colors come from the screp parser (`github.com/icza/screp/rep/repcore`); matchups are derived from race initials.

| Enum | Values | Notes |
| --- | --- | --- |
| Races | Terran, Protoss, Zerg | Random resolves to the actual race at game start. |
| Game speeds | Slowest, Slower, Slow, Normal, Fast, Faster, Fastest | Competitive replays are always played on Fastest. |
| Player colors | Red, Blue, Teal, Purple, Orange, Brown, White, Yellow, Green, Pale Yellow, Tan, Aqua, Pale Green, Blueish Grey, Pale Yellow2, Cyan, Pink, Olive, Lime, Navy, Dark Aqua, Magenta, Grey, Black | The player's slot color as parsed from the replay. |
| 1v1 matchups | PvP, PvT, PvZ, TvT, TvZ, ZvZ | Race initials sorted alphabetically; team/FFA games use the same scheme (e.g. PPvZZ). |
| Start location (clock) | 1–12 | The o'clock position of the player's start location on the map. |

## Build orders & expert timings

The openings screpdb recognizes and each milestone's "progamer ideal" timing. The Build Orders tab marks a milestone on-time if it lands within the tolerance window around its target. Targets are seconds from game start ("Fastest" speed); tolerance is the accepted early/late deviation. In 1v1 games the engine has processed, the tab moves these ranges to fit what else the player bought, and says why a milestone came late.

| Build order | Race | Milestone | Target (s) | Tolerance (s) |
| --- | --- | --- | --- | --- |
| 1 Fact | Terran | Supply Depot | 54 | −2 / +3 |
| 1 Fact | Terran | Barracks | 84 | −3 / +4 |
| 1 Fact | Terran | Refinery | 97 | −2 / +4 |
| 1 Fact | Terran | 1st Factory | 148 | −3 / +4 |
| 1 Fact Expand | Terran | Supply Depot | 54 | −2 / +3 |
| 1 Fact Expand | Terran | Barracks | 84 | −3 / +4 |
| 1 Fact Expand | Terran | Refinery | 97 | −2 / +4 |
| 1 Fact Expand | Terran | 1st Factory | 148 | −3 / +4 |
| 1 Fact Expand | Terran | Command Center | 211 | −14 / +62 |
| 1 Gate (no expa) | Protoss | Pylon | 48 | ±6 |
| 1 Gate (no expa) | Protoss | Gateway | 88 | ±15 |
| 1 Gate Citadel | Protoss | Pylon | 46 | ±2 |
| 1 Gate Citadel | Protoss | Gateway | 73 | ±2 |
| 1 Gate Citadel | Protoss | Assimilator | 93 | −5 / +27 |
| 1 Gate Citadel | Protoss | Cybernetics Core | 116 | −2 / +29 |
| 1 Gate Citadel | Protoss | Citadel of Adun | 179 | −19 / +66 |
| 1 Gate Core | Protoss | Pylon | 46 | ±2 |
| 1 Gate Core | Protoss | Gateway | 73 | ±2 |
| 1 Gate Core | Protoss | Assimilator | 93 | −5 / +27 |
| 1 Gate Core | Protoss | Cybernetics Core | 116 | −2 / +29 |
| 1 Gate Expand Reaver | Protoss | Nexus | 194 | −27 / +55 |
| 1 Gate Expand Reaver | Protoss | Robotics Facility | 244 | −28 / +38 |
| 1 Gate Expand Reaver | Protoss | First Reaver | 345 | −34 / +32 |
| 1 Gate Reaver | Protoss | Robotics Facility | 199 | −16 / +30 |
| 1 Gate Reaver | Protoss | First Reaver | 299 | −19 / +26 |
| 1 Gate Robo | Protoss | Pylon | 46 | ±2 |
| 1 Gate Robo | Protoss | Gateway | 73 | ±2 |
| 1 Gate Robo | Protoss | Assimilator | 93 | −5 / +27 |
| 1 Gate Robo | Protoss | Cybernetics Core | 116 | −2 / +29 |
| 1 Gate Robo | Protoss | Robotics Facility | 221 | −8 / +16 |
| 1 Gate Stargate | Protoss | Pylon | 46 | ±2 |
| 1 Gate Stargate | Protoss | Gateway | 73 | ±2 |
| 1 Gate Stargate | Protoss | Assimilator | 93 | −5 / +27 |
| 1 Gate Stargate | Protoss | Cybernetics Core | 116 | −2 / +29 |
| 1 Gate Stargate | Protoss | Stargate | 204 | −37 / +81 |
| 1 Rax FE | Terran | Supply Depot | 55 | −6 / +7 |
| 1 Rax FE | Terran | Barracks | 84 | −7 / +2 |
| 1 Rax FE | Terran | Command Center | 166 | −19 / +41 |
| 1 Rax FE Academy | Terran | Supply Depot | 55 | −6 / +7 |
| 1 Rax FE Academy | Terran | Barracks | 84 | −7 / +2 |
| 1 Rax FE Academy | Terran | Command Center | 166 | −19 / +41 |
| 1 Rax FE Academy | Terran | Academy | 230 | −23 / +183 |
| 1 Rax FE Fact | Terran | Supply Depot | 54 | −2 / +3 |
| 1 Rax FE Fact | Terran | Barracks | 85 | −2 / +10 |
| 1 Rax FE Fact | Terran | Refinery | 164 | −6 / +9 |
| 1 Rax FE Fact | Terran | Command Center | 166 | −19 / +41 |
| 1 Rax FE Fact | Terran | 1st Factory | 216 | −7 / +27 |
| 1 Rax FE Rax | Terran | Supply Depot | 55 | −6 / +7 |
| 1 Rax FE Rax | Terran | Barracks | 84 | −7 / +2 |
| 1 Rax FE Rax | Terran | Command Center | 166 | −19 / +41 |
| 1 Rax FE Rax | Terran | 2nd Barracks | 200 | −30 / +60 |
| 1-1-1 | Terran | Supply Depot | 54 | −2 / +22 |
| 1-1-1 | Terran | Barracks | 85 | −25 / +3 |
| 1-1-1 | Terran | Refinery | 98 | −3 / +62 |
| 1-1-1 | Terran | Factory | 148 | −3 / +58 |
| 1-1-1 | Terran | Starport | 230 | −28 / +89 |
| 10 Gas 9 Pool | Zerg | Extractor | 72 | ±3 |
| 10 Gas 9 Pool | Zerg | Spawning Pool | 86 | ±3 |
| 10 Hatch | Zerg | Hatchery | 80 | ±5 |
| 10 Hatch | Zerg | Spawning Pool | 110 | −3 / +10 |
| 10 Pool | Zerg | Spawning Pool | 84 | ±2 |
| 10 Pool | Zerg | First Zerglings | 136 | −2 / +3 |
| 10/12 Gate | Protoss | Pylon | 47 | −12 / +3 |
| 10/12 Gate | Protoss | 1st Gateway | 73 | −7 / +3 |
| 10/12 Gate | Protoss | 2nd Gateway | 90 | −15 / +12 |
| 10/12 Gate | Protoss | First Zealot | 116 | −3 / +12 |
| 11 Hatch | Zerg | Hatchery | 94 | ±5 |
| 11 Hatch | Zerg | Spawning Pool | 116 | −3 / +10 |
| 11 Nexus | Protoss | Pylon | 47 | ±2 |
| 11 Nexus | Protoss | Nexus | 102 | ±2 |
| 11 Nexus | Protoss | Gateway | 116 | −2 / +12 |
| 11 Nexus Forge | Protoss | Pylon | 47 | ±2 |
| 11 Nexus Forge | Protoss | Nexus | 103 | −2 / +3 |
| 11 Nexus Forge | Protoss | Forge | 116 | −2 / +4 |
| 11 Pool | Zerg | Spawning Pool | 98 | ±5 |
| 11 Pool | Zerg | First Zerglings | 148 | ±4 |
| 12 Hatch | Zerg | Hatchery | 98 | ±5 |
| 12 Hatch | Zerg | Spawning Pool | 116 | −3 / +10 |
| 12 Nexus | Protoss | Pylon | 47 | ±2 |
| 12 Nexus | Protoss | Nexus | 105 | −2 / +6 |
| 12 Nexus | Protoss | Gateway | 125 | −6 / +4 |
| 12 Nexus Forge | Protoss | Pylon | 47 | ±2 |
| 12 Nexus Forge | Protoss | Nexus | 105 | −2 / +6 |
| 12 Nexus Forge | Protoss | Forge | 118 | −4 / +9 |
| 12 Pool | Zerg | Spawning Pool | 104 | ±5 |
| 12 Pool | Zerg | First Zerglings | 154 | ±4 |
| 13 CC | Terran | Supply Depot | 54 | ±2 |
| 13 CC | Terran | Command Center | 115 | −2 / +5 |
| 13 CC | Terran | Barracks | 135 | −5 / +3 |
| 13 Hatch | Zerg | Hatchery | 104 | ±5 |
| 13 Hatch | Zerg | Spawning Pool | 122 | −3 / +10 |
| 13 Nexus | Protoss | Pylon | 47 | ±2 |
| 13 Nexus | Protoss | Nexus | 116 | ±7 |
| 13 Nexus | Protoss | Gateway | 133 | −6 / +8 |
| 13 Nexus Forge | Protoss | Pylon | 47 | ±2 |
| 13 Nexus Forge | Protoss | Nexus | 118 | −4 / +3 |
| 13 Nexus Forge | Protoss | Forge | 137 | −4 / +12 |
| 13 Pool | Zerg | Spawning Pool | 110 | ±5 |
| 13 Pool | Zerg | First Zerglings | 160 | ±4 |
| 14 CC | Terran | Supply Depot | 55 | ±2 |
| 14 CC | Terran | Command Center | 122 | −3 / +4 |
| 14 CC | Terran | Barracks | 137 | ±4 |
| 14 Hatch | Zerg | Hatchery | 110 | ±6 |
| 14 Hatch | Zerg | Spawning Pool | 140 | −6 / +12 |
| 15 CC | Terran | Supply Depot | 55 | −6 / +7 |
| 15 CC | Terran | Barracks | 84 | −7 / +2 |
| 15 CC | Terran | Command Center | 166 | −19 / +41 |
| 15 CC Academy | Terran | Supply Depot | 55 | −6 / +7 |
| 15 CC Academy | Terran | Barracks | 84 | −7 / +2 |
| 15 CC Academy | Terran | Command Center | 166 | −19 / +41 |
| 15 CC Academy | Terran | Academy | 230 | −23 / +183 |
| 15 CC Fact | Terran | Supply Depot | 54 | −2 / +3 |
| 15 CC Fact | Terran | Barracks | 85 | −2 / +10 |
| 15 CC Fact | Terran | Refinery | 164 | −6 / +9 |
| 15 CC Fact | Terran | Command Center | 166 | −19 / +41 |
| 15 CC Fact | Terran | 1st Factory | 216 | −7 / +27 |
| 15 CC Rax | Terran | Supply Depot | 55 | −6 / +7 |
| 15 CC Rax | Terran | Barracks | 84 | −7 / +2 |
| 15 CC Rax | Terran | Command Center | 166 | −19 / +41 |
| 15 CC Rax | Terran | 2nd Barracks | 200 | −30 / +60 |
| 16 CC | Terran | Supply Depot | 55 | −6 / +7 |
| 16 CC | Terran | Barracks | 84 | −7 / +2 |
| 16 CC | Terran | Command Center | 166 | −19 / +41 |
| 16 CC Academy | Terran | Supply Depot | 55 | −6 / +7 |
| 16 CC Academy | Terran | Barracks | 84 | −7 / +2 |
| 16 CC Academy | Terran | Command Center | 166 | −19 / +41 |
| 16 CC Academy | Terran | Academy | 230 | −23 / +183 |
| 16 CC Fact | Terran | Supply Depot | 54 | −2 / +3 |
| 16 CC Fact | Terran | Barracks | 85 | −2 / +10 |
| 16 CC Fact | Terran | Refinery | 164 | −6 / +9 |
| 16 CC Fact | Terran | Command Center | 166 | −19 / +41 |
| 16 CC Fact | Terran | 1st Factory | 216 | −7 / +27 |
| 16 CC Rax | Terran | Supply Depot | 55 | −6 / +7 |
| 16 CC Rax | Terran | Barracks | 84 | −7 / +2 |
| 16 CC Rax | Terran | Command Center | 166 | −19 / +41 |
| 16 CC Rax | Terran | 2nd Barracks | 200 | −30 / +60 |
| 17 CC | Terran | Supply Depot | 55 | −6 / +7 |
| 17 CC | Terran | Barracks | 84 | −7 / +2 |
| 17 CC | Terran | Command Center | 166 | −19 / +41 |
| 17 CC Academy | Terran | Supply Depot | 55 | −6 / +7 |
| 17 CC Academy | Terran | Barracks | 84 | −7 / +2 |
| 17 CC Academy | Terran | Command Center | 166 | −19 / +41 |
| 17 CC Academy | Terran | Academy | 230 | −23 / +183 |
| 17 CC Fact | Terran | Supply Depot | 54 | −2 / +3 |
| 17 CC Fact | Terran | Barracks | 85 | −2 / +10 |
| 17 CC Fact | Terran | Refinery | 164 | −6 / +9 |
| 17 CC Fact | Terran | Command Center | 166 | −19 / +41 |
| 17 CC Fact | Terran | 1st Factory | 216 | −7 / +27 |
| 17 CC Rax | Terran | Supply Depot | 55 | −6 / +7 |
| 17 CC Rax | Terran | Barracks | 84 | −7 / +2 |
| 17 CC Rax | Terran | Command Center | 166 | −19 / +41 |
| 17 CC Rax | Terran | 2nd Barracks | 200 | −30 / +60 |
| 17 Nexus | Protoss | Pylon | 46 | ±2 |
| 17 Nexus | Protoss | Gateway | 73 | ±2 |
| 17 Nexus | Protoss | Assimilator | 93 | −5 / +27 |
| 17 Nexus | Protoss | Cybernetics Core | 116 | −2 / +29 |
| 17 Nexus | Protoss | Nexus | 213 | −31 / +45 |
| 18 CC | Terran | Supply Depot | 55 | −6 / +7 |
| 18 CC | Terran | Barracks | 84 | −7 / +2 |
| 18 CC | Terran | Command Center | 166 | −19 / +41 |
| 18 CC Academy | Terran | Supply Depot | 55 | −6 / +7 |
| 18 CC Academy | Terran | Barracks | 84 | −7 / +2 |
| 18 CC Academy | Terran | Command Center | 166 | −19 / +41 |
| 18 CC Academy | Terran | Academy | 230 | −23 / +183 |
| 18 CC Fact | Terran | Supply Depot | 54 | −2 / +3 |
| 18 CC Fact | Terran | Barracks | 85 | −2 / +10 |
| 18 CC Fact | Terran | Refinery | 164 | −6 / +9 |
| 18 CC Fact | Terran | Command Center | 166 | −19 / +41 |
| 18 CC Fact | Terran | 1st Factory | 216 | −7 / +27 |
| 18 CC Rax | Terran | Supply Depot | 55 | −6 / +7 |
| 18 CC Rax | Terran | Barracks | 84 | −7 / +2 |
| 18 CC Rax | Terran | Command Center | 166 | −19 / +41 |
| 18 CC Rax | Terran | 2nd Barracks | 200 | −30 / +60 |
| 18 Nexus | Protoss | Pylon | 46 | ±2 |
| 18 Nexus | Protoss | Gateway | 73 | ±2 |
| 18 Nexus | Protoss | Assimilator | 93 | −5 / +27 |
| 18 Nexus | Protoss | Cybernetics Core | 116 | −2 / +29 |
| 18 Nexus | Protoss | Nexus | 213 | −31 / +45 |
| 19 CC | Terran | Supply Depot | 55 | −6 / +7 |
| 19 CC | Terran | Barracks | 84 | −7 / +2 |
| 19 CC | Terran | Command Center | 166 | −19 / +41 |
| 19 CC Academy | Terran | Supply Depot | 55 | −6 / +7 |
| 19 CC Academy | Terran | Barracks | 84 | −7 / +2 |
| 19 CC Academy | Terran | Command Center | 166 | −19 / +41 |
| 19 CC Academy | Terran | Academy | 230 | −23 / +183 |
| 19 CC Fact | Terran | Supply Depot | 54 | −2 / +3 |
| 19 CC Fact | Terran | Barracks | 85 | −2 / +10 |
| 19 CC Fact | Terran | Refinery | 164 | −6 / +9 |
| 19 CC Fact | Terran | Command Center | 166 | −19 / +41 |
| 19 CC Fact | Terran | 1st Factory | 216 | −7 / +27 |
| 19 CC Rax | Terran | Supply Depot | 55 | −6 / +7 |
| 19 CC Rax | Terran | Barracks | 84 | −7 / +2 |
| 19 CC Rax | Terran | Command Center | 166 | −19 / +41 |
| 19 CC Rax | Terran | 2nd Barracks | 200 | −30 / +60 |
| 19 Nexus | Protoss | Pylon | 46 | ±2 |
| 19 Nexus | Protoss | Gateway | 73 | ±2 |
| 19 Nexus | Protoss | Assimilator | 93 | −5 / +27 |
| 19 Nexus | Protoss | Cybernetics Core | 116 | −2 / +29 |
| 19 Nexus | Protoss | Nexus | 213 | −31 / +45 |
| 2 Fact | Terran | Supply Depot | 54 | −2 / +3 |
| 2 Fact | Terran | Barracks | 84 | −3 / +4 |
| 2 Fact | Terran | Refinery | 97 | −2 / +4 |
| 2 Fact | Terran | 1st Factory | 148 | −3 / +4 |
| 2 Fact | Terran | 2nd Factory | 200 | −30 / +60 |
| 2 Fact Expand | Terran | Supply Depot | 54 | −2 / +3 |
| 2 Fact Expand | Terran | Barracks | 84 | −3 / +4 |
| 2 Fact Expand | Terran | Refinery | 97 | −2 / +4 |
| 2 Fact Expand | Terran | 1st Factory | 148 | −3 / +4 |
| 2 Fact Expand | Terran | Command Center | 321 | −52 / +99 |
| 2 Gate | Protoss | Pylon | 47 | −12 / +3 |
| 2 Gate | Protoss | 1st Gateway | 73 | −7 / +3 |
| 2 Gate | Protoss | 2nd Gateway | 90 | −15 / +12 |
| 2 Gate | Protoss | First Zealot | 116 | −3 / +12 |
| 2 Port Valkyrie | Terran | 1st Starport | 205 | −40 / +90 |
| 2 Port Valkyrie | Terran | 2nd Starport | 212 | −40 / +90 |
| 2 Port Valkyrie | Terran | First Valkyrie | 300 | −60 / +120 |
| 2 Port Wraith | Terran | 1st Starport | 201 | −12 / +126 |
| 2 Port Wraith | Terran | 2nd Starport | 210 | −20 / +117 |
| 2 Port Wraith | Terran | First Wraith | 248 | −12 / +131 |
| 2 Rax | Terran | Supply Depot | 55 | −8 / +50 |
| 2 Rax | Terran | Barracks | 77 | −23 / +12 |
| 2 Rax | Terran | 2nd Barracks | 110 | −30 / +60 |
| 20 CC | Terran | Supply Depot | 55 | −6 / +7 |
| 20 CC | Terran | Barracks | 84 | −7 / +2 |
| 20 CC | Terran | Command Center | 166 | −19 / +41 |
| 20 CC Academy | Terran | Supply Depot | 55 | −6 / +7 |
| 20 CC Academy | Terran | Barracks | 84 | −7 / +2 |
| 20 CC Academy | Terran | Command Center | 166 | −19 / +41 |
| 20 CC Academy | Terran | Academy | 230 | −23 / +183 |
| 20 CC Fact | Terran | Supply Depot | 54 | −2 / +3 |
| 20 CC Fact | Terran | Barracks | 85 | −2 / +10 |
| 20 CC Fact | Terran | Refinery | 164 | −6 / +9 |
| 20 CC Fact | Terran | Command Center | 166 | −19 / +41 |
| 20 CC Fact | Terran | 1st Factory | 216 | −7 / +27 |
| 20 CC Rax | Terran | Supply Depot | 55 | −6 / +7 |
| 20 CC Rax | Terran | Barracks | 84 | −7 / +2 |
| 20 CC Rax | Terran | Command Center | 166 | −19 / +41 |
| 20 CC Rax | Terran | 2nd Barracks | 200 | −30 / +60 |
| 20 Nexus | Protoss | Pylon | 46 | ±2 |
| 20 Nexus | Protoss | Gateway | 73 | ±2 |
| 20 Nexus | Protoss | Assimilator | 93 | −5 / +27 |
| 20 Nexus | Protoss | Cybernetics Core | 116 | −2 / +29 |
| 20 Nexus | Protoss | Nexus | 213 | −31 / +45 |
| 21 Nexus | Protoss | Pylon | 46 | ±2 |
| 21 Nexus | Protoss | Gateway | 73 | ±2 |
| 21 Nexus | Protoss | Assimilator | 93 | −5 / +27 |
| 21 Nexus | Protoss | Cybernetics Core | 116 | −2 / +29 |
| 21 Nexus | Protoss | Nexus | 213 | −31 / +45 |
| 22 Nexus | Protoss | Pylon | 46 | ±2 |
| 22 Nexus | Protoss | Gateway | 73 | ±2 |
| 22 Nexus | Protoss | Assimilator | 93 | −5 / +27 |
| 22 Nexus | Protoss | Cybernetics Core | 116 | −2 / +29 |
| 22 Nexus | Protoss | Nexus | 213 | −31 / +45 |
| 23 Nexus | Protoss | Pylon | 46 | ±2 |
| 23 Nexus | Protoss | Gateway | 73 | ±2 |
| 23 Nexus | Protoss | Assimilator | 93 | −5 / +27 |
| 23 Nexus | Protoss | Cybernetics Core | 116 | −2 / +29 |
| 23 Nexus | Protoss | Nexus | 213 | −31 / +45 |
| 3 Fact Expand | Terran | Supply Depot | 54 | −2 / +3 |
| 3 Fact Expand | Terran | Barracks | 84 | −3 / +4 |
| 3 Fact Expand | Terran | Refinery | 97 | −2 / +4 |
| 3 Fact Expand | Terran | 1st Factory | 148 | −3 / +4 |
| 3 Fact Expand | Terran | Command Center | 321 | −52 / +99 |
| 3 Hatch before Pool | Zerg | Hatchery | 99 | ±7 |
| 3 Hatch before Pool | Zerg | Third Hatchery | 136 | −11 / +8 |
| 3 Hatch before Pool | Zerg | Spawning Pool | 155 | −8 / +15 |
| 3 Port Valkyrie | Terran | 1st Starport | 205 | −40 / +90 |
| 3 Port Valkyrie | Terran | 2nd Starport | 212 | −40 / +90 |
| 3 Port Valkyrie | Terran | 3rd Starport | 225 | −40 / +90 |
| 3 Port Valkyrie | Terran | First Valkyrie | 300 | −60 / +120 |
| 3 Port Wraith | Terran | 1st Starport | 205 | −40 / +90 |
| 3 Port Wraith | Terran | 2nd Starport | 212 | −40 / +90 |
| 3 Port Wraith | Terran | 3rd Starport | 225 | −40 / +90 |
| 3 Port Wraith | Terran | First Wraith | 253 | −40 / +90 |
| 4 Fact Expand | Terran | Supply Depot | 54 | −2 / +3 |
| 4 Fact Expand | Terran | Barracks | 84 | −3 / +4 |
| 4 Fact Expand | Terran | Refinery | 97 | −2 / +4 |
| 4 Fact Expand | Terran | 1st Factory | 148 | −3 / +4 |
| 4 Fact Expand | Terran | Command Center | 321 | −52 / +99 |
| 4 Hatch before Pool | Zerg | Hatchery | 95 | ±7 |
| 4 Hatch before Pool | Zerg | Third Hatchery | 140 | −11 / +8 |
| 4 Hatch before Pool | Zerg | Fourth Hatchery | 164 | −11 / +8 |
| 4 Hatch before Pool | Zerg | Spawning Pool | 189 | −8 / +15 |
| 4 Pool | Zerg | Spawning Pool | 33 | ±4 |
| 4 Pool | Zerg | First Zerglings | 83 | ±3 |
| 5 Fact Expand | Terran | Supply Depot | 54 | −2 / +3 |
| 5 Fact Expand | Terran | Barracks | 84 | −3 / +4 |
| 5 Fact Expand | Terran | Refinery | 97 | −2 / +4 |
| 5 Fact Expand | Terran | 1st Factory | 148 | −3 / +4 |
| 5 Fact Expand | Terran | Command Center | 321 | −52 / +99 |
| 5 Pool | Zerg | Spawning Pool | 45 | ±5 |
| 5 Pool | Zerg | First Zerglings | 95 | ±4 |
| 6 Pool | Zerg | Spawning Pool | 52 | ±5 |
| 6 Pool | Zerg | First Zerglings | 102 | ±4 |
| 6+ Fact Expand | Terran | Supply Depot | 54 | −2 / +3 |
| 6+ Fact Expand | Terran | Barracks | 84 | −3 / +4 |
| 6+ Fact Expand | Terran | Refinery | 97 | −2 / +4 |
| 6+ Fact Expand | Terran | 1st Factory | 148 | −3 / +4 |
| 6+ Fact Expand | Terran | Command Center | 321 | −52 / +99 |
| 7 Pool | Zerg | Spawning Pool | 60 | ±5 |
| 7 Pool | Zerg | First Zerglings | 110 | ±4 |
| 8 Pool | Zerg | Spawning Pool | 67 | ±5 |
| 8 Pool | Zerg | First Zerglings | 117 | ±4 |
| 9 Gas 10 Pool | Zerg | Extractor | 67 | ±3 |
| 9 Gas 10 Pool | Zerg | Spawning Pool | 90 | ±3 |
| 9 Gas 11 Pool | Zerg | Extractor | 67 | ±3 |
| 9 Gas 11 Pool | Zerg | Spawning Pool | 100 | ±3 |
| 9 Gas 8 Pool | Zerg | Extractor | 63 | ±3 |
| 9 Gas 8 Pool | Zerg | Spawning Pool | 75 | ±3 |
| 9 Gas 9 Pool | Zerg | Extractor | 65 | ±3 |
| 9 Gas 9 Pool | Zerg | Spawning Pool | 85 | ±3 |
| 9 Hatch | Zerg | Hatchery | 73 | ±4 |
| 9 Hatch | Zerg | Spawning Pool | 103 | −6 / +10 |
| 9 Pool | Zerg | Spawning Pool | 62 | ±2 |
| 9 Pool | Zerg | First Zerglings | 114 | ±2 |
| 9 Pool 9 Hatch | Zerg | Spawning Pool | 73 | ±4 |
| 9 Pool 9 Hatch | Zerg | Hatchery | 118 | ±5 |
| 9 Pool 9 Hatch | Zerg | First Zerglings | 123 | ±3 |
| 9 Pool into Hatch | Zerg | Spawning Pool | 62 | ±2 |
| 9 Pool into Hatch | Zerg | First Zerglings | 114 | ±2 |
| 9 Pool into Hatch | Zerg | Hatchery | 132 | −3 / +10 |
| 9 Pool into Speed | Zerg | Spawning Pool | 62 | ±2 |
| 9 Pool into Speed | Zerg | Extractor | 74 | −2 / +4 |
| 9 Pool into Speed | Zerg | First Zerglings | 114 | ±2 |
| 9 Pool into Speed | Zerg | Zergling Speed | 127 | −4 / +29 |
| 9/9 Gate | Protoss | Pylon | 47 | −12 / +3 |
| 9/9 Gate | Protoss | 1st Gateway | 73 | −7 / +3 |
| 9/9 Gate | Protoss | 2nd Gateway | 90 | −15 / +12 |
| 9/9 Gate | Protoss | First Zealot | 116 | −3 / +12 |
| BBS | Terran | 1st Barracks | 60 | ±8 |
| BBS | Terran | 2nd Barracks | 80 | ±8 |
| BBS | Terran | Supply Depot | 100 | ±10 |
| Bunker Rush | Terran | Barracks | 57 | −15 / +27 |
| Bunker Rush | Terran | Bunker | 164 | −26 / +23 |
| CC First | Terran | Supply Depot | 54 | ±2 |
| CC First | Terran | Command Center | 115 | −2 / +5 |
| CC First | Terran | Barracks | 135 | −5 / +3 |
| Cannon Rush Expand | Protoss | Pylon | 47 | ±2 |
| Cannon Rush Expand | Protoss | Forge | 93 | −7 / +5 |
| Cannon Rush Expand | Protoss | Photon Cannon | 146 | ±11 |
| Cannon Rush Expand | Protoss | Nexus | 209 | −26 / +24 |
| FFE (Cannon first) | Protoss | Pylon | 47 | ±2 |
| FFE (Cannon first) | Protoss | Forge | 91 | −7 / +10 |
| FFE (Cannon first) | Protoss | Photon Cannon | 129 | −7 / +8 |
| FFE (Cannon first) | Protoss | Nexus | 158 | −13 / +14 |
| FFE (Nexus first) | Protoss | Pylon | 47 | ±2 |
| FFE (Nexus first) | Protoss | Forge | 91 | −7 / +10 |
| FFE (Nexus first) | Protoss | Nexus | 131 | −8 / +6 |
| FFE (Nexus first) | Protoss | Photon Cannon | 144 | −5 / +38 |
| Forge Cannon (no expa) | Protoss | Forge | 90 | ±20 |
| Forge Cannon (no expa) | Protoss | Photon Cannon | 130 | ±30 |
| Forge Cannon Gate before expa | Protoss | Forge | 96 | −30 / +60 |
| Forge Cannon Gate before expa | Protoss | Photon Cannon | 126 | −30 / +60 |
| Forge Cannon Gate before expa | Protoss | Gateway | 144 | −30 / +80 |
| Forge Gate Cannon before expa | Protoss | Forge | 96 | −30 / +60 |
| Forge Gate Cannon before expa | Protoss | Gateway | 130 | −30 / +70 |
| Forge Gate Cannon before expa | Protoss | Photon Cannon | 160 | −30 / +80 |
| Gate Core Expand | Protoss | Pylon | 46 | ±2 |
| Gate Core Expand | Protoss | Gateway | 73 | ±2 |
| Gate Core Expand | Protoss | Assimilator | 93 | −5 / +27 |
| Gate Core Expand | Protoss | Cybernetics Core | 116 | −2 / +29 |
| Gate Core Expand | Protoss | Nexus | 213 | −31 / +45 |
| Gate Core Gate | Protoss | Pylon | 46 | ±2 |
| Gate Core Gate | Protoss | Gateway | 73 | ±2 |
| Gate Core Gate | Protoss | Assimilator | 93 | −5 / +27 |
| Gate Core Gate | Protoss | Cybernetics Core | 116 | −2 / +29 |
| Gate Core Gate | Protoss | 2nd Gateway | 189 | −47 / +46 |
| Gate Expand | Protoss | Pylon | 47 | ±2 |
| Gate Expand | Protoss | Gateway | 72 | ±4 |
| Gate Expand | Protoss | Nexus | 164 | −43 / +12 |
| Gate Forge Cannon before expa | Protoss | Gateway | 73 | −2 / +3 |
| Gate Forge Cannon before expa | Protoss | Forge | 137 | −21 / +117 |
| Gate Forge Cannon before expa | Protoss | Photon Cannon | 171 | −19 / +117 |
| Nexus First | Protoss | Pylon | 47 | ±2 |
| Nexus First | Protoss | Nexus | 105 | −2 / +6 |
| Nexus First | Protoss | Gateway | 125 | −6 / +4 |
| Nexus Forge | Protoss | Pylon | 47 | ±2 |
| Nexus Forge | Protoss | Nexus | 105 | −2 / +6 |
| Nexus Forge | Protoss | Forge | 118 | −4 / +9 |
| Overpool | Zerg | Spawning Pool | 73 | ±2 |
| Overpool | Zerg | First Zerglings | 126 | ±2 |

## Build-order rule deadlines

Each opener's detector commits its decision once the replay passes this second — the last moment the rule could still flip. "End of replay" means it's decided only when the game ends.

| Build order | Race | Rule deadline (s) |
| --- | --- | --- |
| 1 Fact | Terran | 600 |
| 1 Fact Expand | Terran | 600 |
| 1 Gate (no expa) | Protoss | 320 |
| 1 Gate Citadel | Protoss | 330 |
| 1 Gate Core | Protoss | 330 |
| 1 Gate Expand Reaver | Protoss | 600 |
| 1 Gate Reaver | Protoss | 600 |
| 1 Gate Robo | Protoss | 330 |
| 1 Gate Stargate | Protoss | 330 |
| 1 Rax FE | Terran | 600 |
| 1 Rax FE Academy | Terran | 600 |
| 1 Rax FE Fact | Terran | 600 |
| 1 Rax FE Rax | Terran | 600 |
| 1-1-1 | Terran | 600 |
| 10 Gas 9 Pool | Zerg | 180 |
| 10 Hatch | Zerg | 240 |
| 10 Pool | Zerg | 180 |
| 10/12 Gate | Protoss | 180 |
| 11 Hatch | Zerg | 240 |
| 11 Nexus | Protoss | 200 |
| 11 Nexus Forge | Protoss | 200 |
| 11 Pool | Zerg | 180 |
| 12 Hatch | Zerg | 240 |
| 12 Nexus | Protoss | 200 |
| 12 Nexus Forge | Protoss | 200 |
| 12 Pool | Zerg | 180 |
| 13 CC | Terran | 200 |
| 13 Hatch | Zerg | 240 |
| 13 Nexus | Protoss | 200 |
| 13 Nexus Forge | Protoss | 200 |
| 13 Pool | Zerg | 180 |
| 14 CC | Terran | 200 |
| 14 Hatch | Zerg | 240 |
| 15 CC | Terran | 600 |
| 15 CC Academy | Terran | 600 |
| 15 CC Fact | Terran | 600 |
| 15 CC Rax | Terran | 600 |
| 16 CC | Terran | 600 |
| 16 CC Academy | Terran | 600 |
| 16 CC Fact | Terran | 600 |
| 16 CC Rax | Terran | 600 |
| 17 CC | Terran | 600 |
| 17 CC Academy | Terran | 600 |
| 17 CC Fact | Terran | 600 |
| 17 CC Rax | Terran | 600 |
| 17 Nexus | Protoss | 330 |
| 18 CC | Terran | 600 |
| 18 CC Academy | Terran | 600 |
| 18 CC Fact | Terran | 600 |
| 18 CC Rax | Terran | 600 |
| 18 Nexus | Protoss | 330 |
| 19 CC | Terran | 600 |
| 19 CC Academy | Terran | 600 |
| 19 CC Fact | Terran | 600 |
| 19 CC Rax | Terran | 600 |
| 19 Nexus | Protoss | 330 |
| 2 Fact | Terran | 600 |
| 2 Fact Expand | Terran | 600 |
| 2 Gate | Protoss | 180 |
| 2 Port Valkyrie | Terran | 600 |
| 2 Port Wraith | Terran | 600 |
| 2 Rax | Terran | 600 |
| 20 CC | Terran | 600 |
| 20 CC Academy | Terran | 600 |
| 20 CC Fact | Terran | 600 |
| 20 CC Rax | Terran | 600 |
| 20 Nexus | Protoss | 330 |
| 21 Nexus | Protoss | 330 |
| 22 Nexus | Protoss | 330 |
| 23 Nexus | Protoss | 330 |
| 3 Fact Expand | Terran | 600 |
| 3 Hatch before Pool | Zerg | 240 |
| 3 Port Valkyrie | Terran | 600 |
| 3 Port Wraith | Terran | 600 |
| 4 Fact Expand | Terran | 600 |
| 4 Hatch before Pool | Zerg | 240 |
| 4 Pool | Zerg | 60 |
| 5 Fact Expand | Terran | 600 |
| 5 Pool | Zerg | 180 |
| 6 Pool | Zerg | 180 |
| 6+ Fact Expand | Terran | 600 |
| 7 Pool | Zerg | 180 |
| 8 Pool | Zerg | 180 |
| 9 Gas 10 Pool | Zerg | 180 |
| 9 Gas 11 Pool | Zerg | 180 |
| 9 Gas 8 Pool | Zerg | 180 |
| 9 Gas 9 Pool | Zerg | 180 |
| 9 Hatch | Zerg | 240 |
| 9 Pool | Zerg | 180 |
| 9 Pool 9 Hatch | Zerg | 180 |
| 9 Pool into Hatch | Zerg | 180 |
| 9 Pool into Speed | Zerg | 180 |
| 9/9 Gate | Protoss | 180 |
| BBS | Terran | 120 |
| Bunker Rush | Terran | end of replay |
| CC First | Terran | 200 |
| Cannon Rush Expand | Protoss | end of replay |
| Early Hatch | Zerg | 180 |
| FFE (Cannon first) | Protoss | 260 |
| FFE (Nexus first) | Protoss | 260 |
| Forge Cannon (no expa) | Protoss | 320 |
| Forge Cannon Gate before expa | Protoss | 320 |
| Forge Gate Cannon before expa | Protoss | 320 |
| Gate Core Expand | Protoss | 330 |
| Gate Core Gate | Protoss | 330 |
| Gate Expand | Protoss | 220 |
| Gate Forge Cannon before expa | Protoss | 320 |
| Nexus First | Protoss | 200 |
| Nexus Forge | Protoss | 200 |
| Overpool | Zerg | 180 |

## Absence-marker game-length thresholds

"Never X" markers (e.g. *Never upgraded*) only fire on games long enough for the absence to mean something. The minimum length is matchup-specific — the 5th-percentile first-occurrence time across a large progamer 1v1 corpus. Outer race is the player's, inner is the opponent's.

| Marker | Own race | Opp race | Min game length (s) |
| --- | --- | --- | --- |
| Never researched | Protoss | Protoss | 164 |
| Never researched | Protoss | Terran | 166 |
| Never researched | Protoss | Zerg | 309 |
| Never researched | Terran | Protoss | 229 |
| Never researched | Terran | Terran | 234 |
| Never researched | Terran | Zerg | 230 |
| Never researched | Zerg | Protoss | 158 |
| Never researched | Zerg | Terran | 181 |
| Never researched | Zerg | Zerg | 124 |
| Never upgraded | Protoss | Protoss | 346 |
| Never upgraded | Protoss | Terran | 236 |
| Never upgraded | Protoss | Zerg | 245 |
| Never upgraded | Terran | Protoss | 325 |
| Never upgraded | Terran | Terran | 399 |
| Never upgraded | Terran | Zerg | 231 |
| Never upgraded | Zerg | Protoss | 348 |
| Never upgraded | Zerg | Terran | 312 |
| Never upgraded | Zerg | Zerg | 297 |

## Detection scalars & versioning

Standalone constants the detectors depend on — dedup windows, muta/turret burst thresholds, cliff-drop corner boxes, the viewport window, and the detector version the embedded progamer pack is keyed to.

| Constant | Value | Meaning |
| --- | --- | --- |
| Detector version | 69 | Identifies the detection pipeline's output; the embedded progamer pack must be stamped with the same value. |
| Build dedup gap (s) | 3 | Repeat Build orders of the same building at the same tile, closer than this, are one event (double-tap / misclick); different-tile placements are kept. |
| Build dedup max second (s) | 240 | Past this second, dedup stops and every Build is observed as-is (a tile can be legitimately rebuilt on later). |
| Mutalisk burst window (s) | 30 | Window within which the Mutalisk morphs must cluster. |
| Mutalisk burst min count | 3 | Minimum Mutalisks in the window to count as a burst. |
| Turret burst window (s) | 60 | Window within which the Missile Turrets must cluster. |
| Turret burst min count | 3 | Minimum Missile Turrets in the window to count as a burst. |
| Cliff-drop corner width (px) | 150 | Width of the corner box a drop must land in to count as a cliff drop. |
| Cliff-drop corner height (px) | 150 | Height of that corner box. |
| Viewport window start (s) | 420 | Second from which viewport-multitasking is measured. |
| Viewport width (px) | 704 | Width of the screen viewport in map pixels. |
| Viewport height (px) | 512 | Height of the screen viewport in map pixels. |

## Early-game unit economics

What producing each early-game unit/building costs and does to supply. Supply Δ is the cap increase from supply structures (Pylon/Depot/Overlord = +8); supply cost is what a unit consumes. Build times match the Build times section.

| Subject | Minerals | Gas | Build time (s) | Supply Δ | Supply cost |
| --- | --- | --- | --- | --- | --- |
| Academy | 150 | 0 | 50 | 0 | 0 |
| Assimilator | 100 | 0 | 25 | 0 | 0 |
| Barracks | 150 | 0 | 50 | 0 | 0 |
| Bunker | 100 | 0 | 19 | 0 | 0 |
| Command Center | 400 | 0 | 75 | 0 | 0 |
| Creep Colony | 75 | 0 | 12 | 0 | 0 |
| Cybernetics Core | 200 | 0 | 38 | 0 | 0 |
| Drone | 50 | 0 | 12.6 | 0 | 1 |
| Engineering Bay | 125 | 0 | 38 | 0 | 0 |
| Evolution Chamber | 75 | 0 | 25 | 0 | 0 |
| Extractor | 50 | 0 | 25 | 0 | 0 |
| Factory | 200 | 0 | 50 | 0 | 0 |
| Forge | 150 | 0 | 25 | 0 | 0 |
| Gateway | 150 | 0 | 38 | 0 | 0 |
| Hatchery | 300 | 0 | 75 | 0 | 0 |
| Machine Shop | 50 | 0 | 25 | 0 | 0 |
| Marine | 50 | 0 | 15 | 0 | 1 |
| Nexus | 400 | 0 | 75 | 0 | 0 |
| Overlord | 100 | 0 | 25 | 8 | 0 |
| Photon Cannon | 150 | 0 | 31.5 | 0 | 0 |
| Probe | 50 | 0 | 12.6 | 0 | 1 |
| Pylon | 100 | 0 | 19 | 8 | 0 |
| Refinery | 100 | 0 | 25 | 0 | 0 |
| SCV | 50 | 0 | 12.6 | 0 | 1 |
| Spawning Pool | 200 | 0 | 50 | 0 | 0 |
| Starport | 150 | 0 | 44 | 0 | 0 |
| Sunken Colony | 50 | 0 | 12 | 0 | 0 |
| Supply Depot | 100 | 0 | 25 | 8 | 0 |
| Zealot | 100 | 0 | 25.2 | 0 | 2 |
| Zergling | 50 | 0 | 18 | 0 | 2 |

## Worker gather rates

Mineral income per worker per minute at a near base, used in early-game economy math.

| Worker | Minerals / min |
| --- | --- |
| Drone | 67.1 |
| Probe | 68.1 |
| SCV | 65 |

## Tech tree: producers

Which building produces each early-game unit. The engine won't run a Train order without its producer, so a surviving Train is strong evidence the producer existed — the spam filter relies on this.

| Unit | Produced by |
| --- | --- |
| Drone | Hatchery |
| Marine | Barracks |
| Overlord | Hatchery |
| Probe | Nexus |
| SCV | Command Center |
| Zealot | Gateway |
| Zergling | Spawning Pool |

## Tech tree: prerequisites

Buildings that must already exist before another can be placed (beyond the producer) — e.g. a Photon Cannon needs a Pylon and a Forge.

| Building | Requires |
| --- | --- |
| Academy | Barracks |
| Assimilator | Nexus |
| Bunker | Barracks |
| Citadel of Adun | Pylon, Cybernetics Core |
| Cybernetics Core | Pylon, Gateway |
| Factory | Barracks |
| Fleet Beacon | Pylon, Stargate |
| Forge | Pylon |
| Gateway | Pylon |
| Machine Shop | Factory |
| Observatory | Pylon, Robotics Facility |
| Photon Cannon | Pylon, Forge |
| Robotics Facility | Pylon, Cybernetics Core |
| Robotics Support Bay | Pylon, Robotics Facility |
| Stargate | Pylon, Cybernetics Core |
| Starport | Factory |
| Sunken Colony | Creep Colony, Spawning Pool |
| Templar Archives | Pylon, Citadel of Adun |

## Featuring strip order

The fixed left-to-right order of chips in the games-list "Featuring" strip — a mix of marker keys and game-event keys. Every key resolves to a marker or a game-event feature (next section), enforced by a test.

| # | Feature key |
| --- | --- |
| 1 | cannon_rush |
| 2 | bunker_rush |
| 3 | zergling_rush |
| 4 | proxy_gate |
| 5 | proxy_rax |
| 6 | proxy_factory |
| 7 | proxy_starport |
| 8 | manner_pylon |
| 9 | drop |
| 10 | reaver_drop |
| 11 | dt_drop |
| 12 | ht_drop |
| 13 | lurker_drop |
| 14 | mind_control |
| 15 | threw_nukes |
| 16 | made_recalls |
| 17 | made_maelstrom |
| 18 | offensive_nydus |
| 19 | bo_4_pool |
| 20 | bo_5_pool |
| 21 | bo_6_pool |
| 22 | bo_7_pool |
| 23 | bo_8_pool |
| 24 | bo_9_pool |
| 25 | bo_9_pool_speed |
| 26 | bo_9_pool_then_hatch |
| 27 | bo_9_overpool |
| 28 | bo_10_pool |
| 29 | bo_11_pool |
| 30 | bo_12_pool |
| 31 | bo_13_pool |
| 32 | bo_9_gas_8_pool |
| 33 | bo_9_gas_9_pool |
| 34 | bo_9_gas_10_pool |
| 35 | bo_9_gas_11_pool |
| 36 | bo_10_gas_9_pool |
| 37 | bo_9_pool_hatch |
| 38 | bo_early_hatch |
| 39 | bo_9_hatch |
| 40 | bo_10_hatch |
| 41 | bo_11_hatch |
| 42 | bo_12_hatch |
| 43 | bo_13_hatch |
| 44 | bo_14_hatch |
| 45 | nhatch_hydra |
| 46 | nhatch_muta |
| 47 | nhatch_lurker |
| 48 | bo_2_gate |
| 49 | bo_9_9_gate |
| 50 | bo_10_12_gate |
| 51 | bo_1_gate_core |
| 52 | bo_gate_core_expand |
| 53 | bo_17_nexus |
| 54 | bo_18_nexus |
| 55 | bo_19_nexus |
| 56 | bo_20_nexus |
| 57 | bo_21_nexus |
| 58 | bo_22_nexus |
| 59 | bo_23_nexus |
| 60 | bo_1_gate_robo |
| 61 | bo_1_gate_citadel |
| 62 | bo_1_gate_stargate |
| 63 | bo_gate_core_gate |
| 64 | bo_nexus_first |
| 65 | bo_11_nexus |
| 66 | bo_12_nexus |
| 67 | bo_13_nexus |
| 68 | bo_nexus_forge |
| 69 | bo_11_nexus_forge |
| 70 | bo_12_nexus_forge |
| 71 | bo_13_nexus_forge |
| 72 | bo_gate_expand |
| 73 | bo_forge_nexus_cannon |
| 74 | bo_forge_cannon_nexus |
| 75 | bo_p_cannon_rush_expand |
| 76 | bo_p_1gate_reaver |
| 77 | bo_p_1gate_expand_reaver |
| 78 | bo_p_gate_forge_cannon |
| 79 | bo_p_forge_cannon_gate |
| 80 | bo_p_forge_gate_cannon |
| 81 | bo_bbs |
| 82 | bo_cc_first |
| 83 | bo_13_cc |
| 84 | bo_14_cc |
| 85 | bo_t_1fact |
| 86 | bo_t_2fact |
| 87 | bo_t_fact_expand_1 |
| 88 | bo_t_fact_expand_2 |
| 89 | bo_t_fact_expand_3 |
| 90 | bo_t_fact_expand_4 |
| 91 | bo_t_fact_expand_5 |
| 92 | bo_t_fact_expand_6plus |
| 93 | bo_t_111 |
| 94 | bo_t_rax_cc |
| 95 | bo_15_cc |
| 96 | bo_16_cc |
| 97 | bo_17_cc |
| 98 | bo_18_cc |
| 99 | bo_19_cc |
| 100 | bo_20_cc |
| 101 | bo_t_rax_cc_fact |
| 102 | bo_15_cc_fact |
| 103 | bo_16_cc_fact |
| 104 | bo_17_cc_fact |
| 105 | bo_18_cc_fact |
| 106 | bo_19_cc_fact |
| 107 | bo_20_cc_fact |
| 108 | bo_t_rax_cc_academy |
| 109 | bo_15_cc_academy |
| 110 | bo_16_cc_academy |
| 111 | bo_17_cc_academy |
| 112 | bo_18_cc_academy |
| 113 | bo_19_cc_academy |
| 114 | bo_20_cc_academy |
| 115 | bo_t_rax_cc_rax |
| 116 | bo_15_cc_rax |
| 117 | bo_16_cc_rax |
| 118 | bo_17_cc_rax |
| 119 | bo_18_cc_rax |
| 120 | bo_19_cc_rax |
| 121 | bo_20_cc_rax |
| 122 | bo_t_2rax |
| 123 | t_comp_mech |
| 124 | t_comp_tankless |
| 125 | t_comp_goliath |
| 126 | t_comp_bio |
| 127 | bo_t_2starport_wraith |
| 128 | bo_t_2starport_valk |
| 129 | bo_t_3starport_wraith |
| 130 | bo_t_3starport_valk |
| 131 | double_stargate |
| 132 | crazy_zerg |
| 133 | guardians |
| 134 | carriers |
| 135 | battlecruisers |
| 136 | ten_plus_scouts |
| 137 | cliff_drop |

## Game-event featuring chips

Featuring chips for narrative game events that aren't markers (cannon rush, drop, mind control, …): each with a label and one or more unit icons.

| Key | Label | Icons |
| --- | --- | --- |
| bunker_rush | Bunker rush | bunker |
| cannon_rush | Cannon rush | photoncannon |
| drop | Drop | shuttle |
| dt_drop | DT drop | darktemplar |
| ht_drop | HT drop | hightemplar |
| lurker_drop | Lurker drop | lurker |
| mind_control | Mind control | darkarchon |
| proxy_factory | Proxy factory | factory |
| proxy_gate | Proxy gateway | gateway |
| proxy_rax | Proxy barracks | barracks |
| proxy_starport | Proxy starport | starport |
| reaver_drop | Reaver drop | reaver |
| zergling_rush | Zergling rush | zergling |

## Who won: what the evidence can answer

Every game has two results per player, not one: what happened to the player, and what happened to their side. They coincide only in 1v1; anywhere else a player can lose a game their team goes on to win, by leaving before it ends. screpdb derives both. The personal result is available far more often — 84% of a 3,364-replay corpus against 64% for the team result — because it needs only that player's own exit, while the team question needs every coalition resolved. StarCraft never records a defeat. A replay is a command log, and being destroyed issues no command, so "who lost" is never written down — only "who chose to leave". Two further gaps follow from that. The replay saver's own departure is not recorded either, because the recording ends at that moment; and any game that outlives the recording has an outcome the file cannot contain. Battle.net fills some of the gap, but it answers a different question: it reports what happened to one account, not who won the game. Each row below is a fact screpdb either has, infers, or must decline to state.

| Fact | Recorded in the replay | How screpdb gets it |
| --- | --- | --- |
| A player quit | Yes — a Leave Game command | Read directly |
| When they quit | Yes — the command's frame | Read directly |
| A player was destroyed | No — elimination issues no command | Inferred: an eliminated side stops acting and stops producing while its rival does neither |
| The replay saver quit | No — the recording ends at that instant | Assumed, but never used as evidence about their team: they are excluded from every survivor count |
| The saver's own outcome | No | Battle.net replay_result, for that account only |
| Who won, after the recording ends | No | Battle.net, only when some account reports a win |
| Who won, in a game nobody finished | No | Not derivable — no winner is credited |
| That a player lost, in a game with no winner | No | Inferred: they quit, or the recording ended at their exit, while a rival was still in the game |
| That a player lost the connection | Partly — their leave carries a Dropped reason | Read directly, or inferred for the saver from the phantom leave cluster their drop writes |
| That the saver conceded | No — their exit is not recorded | Inferred, unless the last opponent still in the game had produced nothing for 45s, in which case that opponent was probably already destroyed and the result stays unknown |
| Who won, after the saver dropped | No | Not derivable — the game continues off the recording |

## Who won: the decision procedure

Applied in order; the first step that yields an answer wins, and reaching the end means no winner is credited. "Coalition" is the end-of-game alliance clique in a melee game with more than two active players, and the static team otherwise — winners may therefore span two displayed teams. The replay saver is excluded from every survivor count: StarCraft records no Leave Game for them because the recording ends at their exit, so their departure is evidence about them and never about their team. screpdb does not use screp's WinnerTeam, whose "largest remaining team wins" credits a side whenever that unrecorded exit leaves the tally uneven. Declining to answer is a valid outcome and a common one — about 40% of a 3,364-replay corpus — because a game the recording does not see the end of has no winner to report. A disconnect is not a loss and not an unknown: it is its own outcome, and the only one a dropped saver's recording establishes.

| Step | Condition | Outcome |
| --- | --- | --- |
| 0 | Any opponent is a computer | Not scored. The game has no result of any kind, which is different from an unknown one |
| 1 | Only one side for any other reason | Nobody wins — there is nothing to compare. An end-of-game alliance is the exception: StarCraft will not start a one-sided game, so a single coalition there means the survivors allied into it |
| 2 | Exactly one coalition still holds a player who never left | That coalition wins — including the allied case, where it holds everyone left in the game |
| 3 | No coalition does — everyone but the saver quit | The saver's coalition wins: they were the last player in the game |
| 4 | ...and no saver is known either, typically an observer-saved replay | The last leaver's coalition wins |
| 5 | Two or more coalitions still hold a player, and all but one show the elimination signature below | The remaining coalition wins — a destroyed player issues no Leave Game |
| 6 | A coalition credited by 2, 3 or 4 itself shows that signature, and does not contain the saver | Overturned: the last-acting rival's coalition wins instead |
| 7 | None of the above | Nobody wins |
| last | The recording ends in a cluster of leaves caused by the saver losing the connection | Overrides everything above: the saver's own result is the disconnect, and nobody's is known — the game went on and resolved, just not on this recording |

## Who won: the elimination signature

Steps 5 and 6 of the procedure. A coalition that was wiped out cannot act after its last unit dies, and cannot Build, Train or Upgrade once its production buildings are gone — while the coalition that beat it keeps doing both until the recording stops. All four gates must hold. Times are seconds, measured back from the end of the recording, and each side is scored by its liveliest member. Chat and Leave Game are excluded from "acting": a player with nothing left on the map can still type, and can still quit. Calibrated on 59 hand-labelled games; it is tuned to miss rather than to misfire, so it never replaces a correct credit with a wrong one.

| Gate | Requirement | Value |
| --- | --- | --- |
| Saver provenance | When overturning (step 6) the credited coalition must not contain the replay saver — the recording ends at their exit, so their silence measures their own departure, not their team's. Step 5 needs no such guard: its evidence is the losers being provably dead, never the winner looking alive | — |
| Action lead | The credited coalition stopped acting at least this long before the last surviving rival did | 3 |
| Production lead | ...and stopped producing at least this long before that rival did | 15 |
| Production floor | ...and had produced nothing at all for at least this long | 20 |
| Minimum duration | Games shorter than this are not evaluated; the endgame is too compressed for either signal to separate | 120 |
| Counts as production | Build, Building Morph, Land, Tech, Train, Train Fighter, Unit Morph, Upgrade | — |

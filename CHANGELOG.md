# Changelog

## [2.10.0](https://github.com/marianogappa/screpdb/compare/v2.9.0...v2.10.0) (2026-12-30)


### New

* 1v1 workers and live APM in the Replay Viewer, StarCraft's own sound rules, and better attack framing ([#670](https://github.com/marianogappa/screpdb/issues/670)) ([9d79d85](https://github.com/marianogappa/screpdb/commit/9d79d857475264db9ec65607b0244f550dce436a))
* arrow keys move the map in the Replay Viewer's Manual view, with hints that teach the keys ([#661](https://github.com/marianogappa/screpdb/issues/661)) ([4340e7a](https://github.com/marianogappa/screpdb/commit/4340e7afaa84c36d004e11c33233649de03b6f69))
* Auto-cam follows early harass in every 1v1, skips long Shuttle trips and idle scouts, and prefers real battles ([#669](https://github.com/marianogappa/screpdb/issues/669)) ([05791dd](https://github.com/marianogappa/screpdb/commit/05791dda73309f4765048f5566567a0f5b421e09))
* download a pro's ShieldBattery games from their profile ([#644](https://github.com/marianogappa/screpdb/issues/644)) ([7e1890a](https://github.com/marianogappa/screpdb/commit/7e1890a4029d7d0e30795adc21a1688c1f622a31))
* Replay Viewer announces nuclear launches, keeps Auto-cam on the target, and says when a geyser or a base runs out ([#659](https://github.com/marianogappa/screpdb/issues/659)) ([b74872a](https://github.com/marianogappa/screpdb/commit/b74872aad8ceb3c59a30692b385283a0e98ad5e0))
* Replay Viewer callouts, opener build orders, broadcast style video panel and a smarter Observer ([#649](https://github.com/marianogappa/screpdb/issues/649)) ([9270b94](https://github.com/marianogappa/screpdb/commit/9270b9421d15333ffa7ed39f168da4ad899848e7))
* Replay Viewer fog of war follows the engine exactly, first person camera guesses scrolling and shows selections and clicks, calmer Observer ([#647](https://github.com/marianogappa/screpdb/issues/647)) ([9cf7f6c](https://github.com/marianogappa/screpdb/commit/9cf7f6cb443fc7e664daf9725e720c736b1ec158))
* Replay Viewer jumps straight to where you click, tells fights it used to miss, and summary videos keep to a length ([#657](https://github.com/marianogappa/screpdb/issues/657)) ([efb7759](https://github.com/marianogappa/screpdb/commit/efb77593aa2ea8045987c7af6786aa1ee0f8bfdc))
* Replay Viewer modes, highlight reels and a reviewed set of highlight plays ([#641](https://github.com/marianogappa/screpdb/issues/641)) ([dc22338](https://github.com/marianogappa/screpdb/commit/dc223380d2c55724e9e9290edc56daba84c41ac9))
* Replay Viewer selects groups, labels buildings and research, skips with the arrow keys and draws Protoss warp ins like the game ([#653](https://github.com/marianogappa/screpdb/issues/653)) ([026f602](https://github.com/marianogappa/screpdb/commit/026f6024d5ba9498000b3beae980e8c9e98299fc))
* Replay Viewer starts instantly, Auto-cam follows PvZ like a human observer, and simpler replay settings ([#651](https://github.com/marianogappa/screpdb/issues/651)) ([fd02589](https://github.com/marianogappa/screpdb/commit/fd02589a8de4de997005793b83ed08a827e34778))
* short cuts of highlight clips, one total per play, health bars and cargo in the Replay Viewer, and no more win chance ([#643](https://github.com/marianogappa/screpdb/issues/643)) ([9ef50c2](https://github.com/marianogappa/screpdb/commit/9ef50c25b4fe5109d6a700612c64501dd61213c9))
* the Replay Viewer plays game events as HD clips with sound, drawn from engine checkpoints ([#639](https://github.com/marianogappa/screpdb/issues/639)) ([bfa30a8](https://github.com/marianogappa/screpdb/commit/bfa30a8c5cc7abffc4bf5e7b354c4404951c858b))
* ZvZ turning points show the fight that decided the game, and Auto-cam follows Zerglings, Mutalisks and Spires ([#663](https://github.com/marianogappa/screpdb/issues/663)) ([efc1141](https://github.com/marianogappa/screpdb/commit/efc1141b5022cfed8188a5ef98a7249fc019cfd7))


### Fixed

* **bo:** don't repeat the Hatchery count after an N Hatch before Pool opener ([#630](https://github.com/marianogappa/screpdb/issues/630)) ([89bc3bf](https://github.com/marianogappa/screpdb/commit/89bc3bfac05466d6c2d394a1714932b12e666514))
* defensive Cannons and Bunkers are no longer called rushes, and Replay Viewer units use the players' real colours ([#655](https://github.com/marianogappa/screpdb/issues/655)) ([1dcb319](https://github.com/marianogappa/screpdb/commit/1dcb319fbec827fbedb738d9ef39a7835bcb82a5))
* failed attacks play to their end, videos start sooner and use far less memory, and many Replay Viewer fixes ([#665](https://github.com/marianogappa/screpdb/issues/665)) ([fe87453](https://github.com/marianogappa/screpdb/commit/fe874531c3fa84158a0f75c1b1d516503daa24e1))
* faster late jumps, less memory and disk use, and many Replay Viewer fixes ([#667](https://github.com/marianogappa/screpdb/issues/667)) ([76399da](https://github.com/marianogappa/screpdb/commit/76399da071237633a9adb08a73467d7752c760cb))
* manner pylons must block mining, and Hydra busts end at a Hydralisk drop and count every wave ([#652](https://github.com/marianogappa/screpdb/issues/652)) ([8c65a29](https://github.com/marianogappa/screpdb/commit/8c65a29358d31fe5251644d51be5bc87090ae74a))
* map images no longer show garbled tiles on some maps ([#635](https://github.com/marianogappa/screpdb/issues/635)) ([87e638b](https://github.com/marianogappa/screpdb/commit/87e638b4507dec6eaa58981ce3538e0d14b09d34))
* New Normal games open in the Replay Viewer, and screpdb works fully offline ([#654](https://github.com/marianogappa/screpdb/issues/654)) ([79e070c](https://github.com/marianogappa/screpdb/commit/79e070cadfd4eff4074780c941667aaaff578947))
* progamer timing ranges on the Build Orders tab are no longer minutes wide ([#637](https://github.com/marianogappa/screpdb/issues/637)) ([f07569f](https://github.com/marianogappa/screpdb/commit/f07569f57453051e563c7f9015b65cd1444c5563))

## [2.9.0](https://github.com/marianogappa/screpdb/compare/v2.8.0...v2.9.0) (2026-12-19)


### New

* build orders are named the way players say them, and each delay is explained once ([#613](https://github.com/marianogappa/screpdb/issues/613)) ([d37c563](https://github.com/marianogappa/screpdb/commit/d37c5637ca8317c9d373323a827e54819ed7497a))
* Build Orders tab compares each 1v1 player's milestone timings with progamer ranges and explains the first late one ([#597](https://github.com/marianogappa/screpdb/issues/597)) ([f6e2426](https://github.com/marianogappa/screpdb/commit/f6e2426f342aba5ed3f46848bfa51fab0543f4f8))
* Hold Lurkers surprise attacks are a game event, pill and turning point ([#598](https://github.com/marianogappa/screpdb/issues/598)) ([93a67e4](https://github.com/marianogappa/screpdb/commit/93a67e42bdcb9ad70db0ceaf60335f53d7d6e866))
* Korean names are part of each pro, so the Korean dashboard finds pros by them and shows both names ([#593](https://github.com/marianogappa/screpdb/issues/593)) ([a09bc6b](https://github.com/marianogappa/screpdb/commit/a09bc6ba669f9da5e331ee8785ee30ea7c68bb10))
* steps lost to a rush give the rush as their reason, and Zergling rush gets a summary pill ([#614](https://github.com/marianogappa/screpdb/issues/614)) ([3d500f5](https://github.com/marianogappa/screpdb/commit/3d500f534ba589ed8e614f15fcf2a169db194fd8))
* the Build Orders reasons show StarCraft's own mineral and gas icons ([#610](https://github.com/marianogappa/screpdb/issues/610)) ([80c45b6](https://github.com/marianogappa/screpdb/commit/80c45b6a38649bfbb1f761e7ce9bdc9c18decded))
* the Build Orders tab is one timeline that says why each step came late ([#607](https://github.com/marianogappa/screpdb/issues/607)) ([9f0f7e4](https://github.com/marianogappa/screpdb/commit/9f0f7e4edc6cad2e2fc52def2d46dbc340a0d711))
* the Korean dashboard shows progamers under their Korean names ([#592](https://github.com/marianogappa/screpdb/issues/592)) ([b5ea9c8](https://github.com/marianogappa/screpdb/commit/b5ea9c849f09f2496c3642a14401da0dfb90798c))
* unit composition opens army units in a more precise Timings tab, and updates show as a small top-bar pill ([#611](https://github.com/marianogappa/screpdb/issues/611)) ([0ed025e](https://github.com/marianogappa/screpdb/commit/0ed025e7ed993d07e482086e27f9dac3c87b2c63))


### Fixed

* a team game's open field fight is won against an enemy, not the winner's ally ([#588](https://github.com/marianogappa/screpdb/issues/588)) ([70790f9](https://github.com/marianogappa/screpdb/commit/70790f97ddb43eea528de716a373a730922a902b))
* a teammate inheriting an ally's base is no longer reported as a takeover ([#589](https://github.com/marianogappa/screpdb/issues/589)) ([7055547](https://github.com/marianogappa/screpdb/commit/705554787651ebda82178987585fde4eef8bbd5b))
* against Protoss a Zerg opener whose Mutas came before any Hydras is named after its Mutas, even when the Spire made Scourge first ([#617](https://github.com/marianogappa/screpdb/issues/617)) ([9cccba4](https://github.com/marianogappa/screpdb/commit/9cccba48018ddd22cd8b2849557723ded05740f4))
* Build Orders time a first gas or unit the replay's orders date late by when the engine saw it, and PvP Gate Expands with an early Gateway get their own progamer timings ([#616](https://github.com/marianogappa/screpdb/issues/616)) ([51baf8f](https://github.com/marianogappa/screpdb/commit/51baf8ff395ce01a3e370c8497bd4326976da0f3))
* **dashboard:** pro pages check every toon of the pro's accounts, open pages first ([#594](https://github.com/marianogappa/screpdb/issues/594)) ([d093460](https://github.com/marianogappa/screpdb/commit/d09346045083495e0bc20bf1de7b36dad69b6dd9))
* Game Events snap and arrow keys stop when leaving the game page ([#596](https://github.com/marianogappa/screpdb/issues/596)) ([a81b9b7](https://github.com/marianogappa/screpdb/commit/a81b9b735bd2ea39a10424aa455ad4af5b055084))
* game events, map snapshots and the Skill tab use the same game clock as the rest of the game page ([#601](https://github.com/marianogappa/screpdb/issues/601)) ([14ee07f](https://github.com/marianogappa/screpdb/commit/14ee07fbd0f141689e0c5e11308ba30dae16e199))
* insight card footers say "1 week" instead of a bare "week" ([#595](https://github.com/marianogappa/screpdb/issues/595)) ([d40f0ed](https://github.com/marianogappa/screpdb/commit/d40f0ed7735acd446ac0feb0c1bbb1ac878ee811))
* older games are only updated when you ask, and Stop ends the update right away ([#606](https://github.com/marianogappa/screpdb/issues/606)) ([57bae5e](https://github.com/marianogappa/screpdb/commit/57bae5ea6ae84b8483e22373f95ced1a56da90f4))
* progamer badges only name a pro when players outside the catalog rarely score that high, and bots get none ([#599](https://github.com/marianogappa/screpdb/issues/599)) ([178e64e](https://github.com/marianogappa/screpdb/commit/178e64ef4afdd7626e3cf94b5dfca9deef2d087d))
* the Korean dashboard's footer and feedback dialog show the KakaoTalk ID instead of Discord ([#603](https://github.com/marianogappa/screpdb/issues/603)) ([50f1ca1](https://github.com/marianogappa/screpdb/commit/50f1ca156e0dee650788e50c3d15ac359305076d))
* Timings tab shows where every unit started, not only slow builds ([#591](https://github.com/marianogappa/screpdb/issues/591)) ([0a23a4d](https://github.com/marianogappa/screpdb/commit/0a23a4d9a44ab1de90278e95a5bf9521fbe1dc91))
* unit counts on the game page include every Zergling and Scourge, and leave out units and buildings killed before they finished ([#600](https://github.com/marianogappa/screpdb/issues/600)) ([080d564](https://github.com/marianogappa/screpdb/commit/080d564ca7a2a695886bf7191762c7286d5c2087))
* Update older games shows how many games are left while they are being updated, instead of a button that does nothing ([#605](https://github.com/marianogappa/screpdb/issues/605)) ([43754c1](https://github.com/marianogappa/screpdb/commit/43754c1b3e1be55336d2ad8822ddb72102db27c9))

## [2.8.0](https://github.com/marianogappa/screpdb/compare/v2.7.1...v2.8.0) (2026-12-09)


### New

* a new Build Orders tab with each player's buildings, placement map and usual timings ([#582](https://github.com/marianogappa/screpdb/issues/582)) ([28b42f3](https://github.com/marianogappa/screpdb/commit/28b42f36b907e236a29e02af1f4a7b8089c701f8))
* built-in pros check ShieldBattery alongside Battle.net ([#581](https://github.com/marianogappa/screpdb/issues/581)) ([198c23b](https://github.com/marianogappa/screpdb/commit/198c23bda3f3847015deabad313ab964ea0d87b0))
* Hydra bust timing chart, plus Forge kills and Carrier pushes in Game Events ([#580](https://github.com/marianogappa/screpdb/issues/580)) ([69807e7](https://github.com/marianogappa/screpdb/commit/69807e70cd5db60d88d41e47ea9374565e8efdd0))


### Fixed

* one SC:R pill, Around lately on one row capped at 6 hours, no No anti-air chip ([#578](https://github.com/marianogappa/screpdb/issues/578)) ([6aeff38](https://github.com/marianogappa/screpdb/commit/6aeff387ada4b7046f13c8e7a9ca63697ab6707e))

## [2.7.1](https://github.com/marianogappa/screpdb/compare/v2.7.0...v2.7.1) (2026-12-06)


### New

* star games and leave a short note on them ([#575](https://github.com/marianogappa/screpdb/issues/575)) ([bbf41a2](https://github.com/marianogappa/screpdb/commit/bbf41a20dc656e3ba1a180f7ba4272b5fbd160ab))

## [2.7.0](https://github.com/marianogappa/screpdb/compare/v2.6.0...v2.7.0) (2026-12-06)


### New

* Carrier switch and Mutalisk arrival events and charts, Timings tab and new game events ([#573](https://github.com/marianogappa/screpdb/issues/573)) ([344b2da](https://github.com/marianogappa/screpdb/commit/344b2da13b43e77b472a9a876971b374a9415eb0))
* hotkey cards show the player's most typical game ([#566](https://github.com/marianogappa/screpdb/issues/566)) ([5731fcc](https://github.com/marianogappa/screpdb/commit/5731fcc34981a07c03ea748de7375b74b8c527ba))
* name build orders by exact building sequence and supply ([#571](https://github.com/marianogappa/screpdb/issues/571)) ([6e908b4](https://github.com/marianogappa/screpdb/commit/6e908b4bc9ccea58a7e98e2f2507e4893ae63cea))
* show the website icon and screpdb title on dashboard tabs ([#572](https://github.com/marianogappa/screpdb/issues/572)) ([80aa63a](https://github.com/marianogappa/screpdb/commit/80aa63a5cb2e715c357e0630272598b497f89866))
* spicy settings tab for all cores, updating older games and the replay limit ([#568](https://github.com/marianogappa/screpdb/issues/568)) ([f1776de](https://github.com/marianogappa/screpdb/commit/f1776de7e87735530ada785e6f98ef58171cac7b))

## [2.6.0](https://github.com/marianogappa/screpdb/compare/v2.5.0...v2.6.0) (2026-11-29)


### New

* Game Events show when a Terran transitions from bio to mech in TvZ ([#552](https://github.com/marianogappa/screpdb/issues/552)) ([0a7beee](https://github.com/marianogappa/screpdb/commit/0a7beee3d2196f2aa137da538572ff2ecca42009))
* hotkey chart shows every key, fits the screen and names the units on each hotkey ([#546](https://github.com/marianogappa/screpdb/issues/546)) ([b726261](https://github.com/marianogappa/screpdb/commit/b726261709b1dd400297d12b46f535aee3b1eb9f))
* send private feedback with screenshots and replays from the app ([#550](https://github.com/marianogappa/screpdb/issues/550)) ([d1ec30f](https://github.com/marianogappa/screpdb/commit/d1ec30ff567004e2ae2e4cdfffe9eabd61f20eab))
* session median APM and Skill, and complete copies measured by your own play ([#556](https://github.com/marianogappa/screpdb/issues/556)) ([770dfce](https://github.com/marianogappa/screpdb/commit/770dfce098f597937ca0e33624f2ce283b4cdf43))
* team game Skill tab shows how far each player is ahead or behind on every submetric ([#559](https://github.com/marianogappa/screpdb/issues/559)) ([ea76686](https://github.com/marianogappa/screpdb/commit/ea76686b49822becc8e80e4b2a46c775bd90fbc4))


### Fixed

* FlaSh is no longer a built-in progamer profile ([#561](https://github.com/marianogappa/screpdb/issues/561)) ([f4b34b4](https://github.com/marianogappa/screpdb/commit/f4b34b4493bc0f489c3d691e5b35001a81e26b59))
* harden the in-memory dashboard against concurrent map writes and goroutine panics ([#557](https://github.com/marianogappa/screpdb/issues/557)) ([ba5c121](https://github.com/marianogappa/screpdb/commit/ba5c121152a6e0b2a45ff4c730ff86bce6ad465f))
* old replays are no longer mistaken for FlaSh, and a progamer match now needs a clear lead ([#560](https://github.com/marianogappa/screpdb/issues/560)) ([ce48598](https://github.com/marianogappa/screpdb/commit/ce48598493b963950513505c72a9c1c593b53ba4))
* show game dates in the games list for every timezone ([#549](https://github.com/marianogappa/screpdb/issues/549)) ([f766b3a](https://github.com/marianogappa/screpdb/commit/f766b3ad7e84525d5137615f44aec9e60816a851))

## [2.5.0](https://github.com/marianogappa/screpdb/compare/v2.4.0...v2.5.0) (2026-11-22)


### Features

* **dashboard:** hotkey habits, tempo and closest layout on built-in players' Hotkeys tab ([#536](https://github.com/marianogappa/screpdb/issues/536)) ([4d92325](https://github.com/marianogappa/screpdb/commit/4d923252709e974fdd4b838141c8f5db791f193b))
* recognise all your profiles and link them with "You also play as" ([#532](https://github.com/marianogappa/screpdb/issues/532)) ([841965b](https://github.com/marianogappa/screpdb/commit/841965b4c930700550925b4eff594bf144392bf5))
* search the games list by player name ([#530](https://github.com/marianogappa/screpdb/issues/530)) ([0ff1006](https://github.com/marianogappa/screpdb/commit/0ff100655c61e6713b76fd597c9e7300fa1a888c))
* ShieldBattery support ([#531](https://github.com/marianogappa/screpdb/issues/531)) ([5bcbc54](https://github.com/marianogappa/screpdb/commit/5bcbc54efd4169ddb202e9374d5d8741202c26ba))
* skill-tiered insights for Beginner and Intermediate players ([#535](https://github.com/marianogappa/screpdb/issues/535)) ([d7cf8f7](https://github.com/marianogappa/screpdb/commit/d7cf8f7446b87797dd60539d0341c1abbcc4410c))
* You button opens the profile of your latest game ([#543](https://github.com/marianogappa/screpdb/issues/543)) ([d9009f5](https://github.com/marianogappa/screpdb/commit/d9009f5745d350fe14164e8684fc2dcf082ae8cd))


### Bug Fixes

* completed replays show only the user's own copy's chat ([#533](https://github.com/marianogappa/screpdb/issues/533)) ([4b3c252](https://github.com/marianogappa/screpdb/commit/4b3c2529edbbf5d4e862745b8fd96cab65d9268f))
* find ShieldBattery players by name in the games list, and tidy the I/O audit ([#542](https://github.com/marianogappa/screpdb/issues/542)) ([8d8f0d3](https://github.com/marianogappa/screpdb/commit/8d8f0d31aa0def920dfd3cb2ea4c5469bb05e298))
* fit the Skill card tier label inside its medal ([#534](https://github.com/marianogappa/screpdb/issues/534)) ([c3c31f2](https://github.com/marianogappa/screpdb/commit/c3c31f2507d9c0dbbebba427b8d35bca91b34b6c))

## [2.4.0](https://github.com/marianogappa/screpdb/compare/v2.3.0...v2.4.0) (2026-11-20)


### Features

* engine Muta arrival, Insights tab, HT and Lurker drops and clearer Game Events ([#523](https://github.com/marianogappa/screpdb/issues/523)) ([f44e3b6](https://github.com/marianogappa/screpdb/commit/f44e3b6bb090250f0388570032323742bef07e03))
* landing page on GitHub Pages replaces the WASM demo ([#525](https://github.com/marianogappa/screpdb/issues/525)) ([1e11b72](https://github.com/marianogappa/screpdb/commit/1e11b728f9101f83045f9ebc8276d39a020673e3))


### Bug Fixes

* localize Game Events base names and Korean word order ([#522](https://github.com/marianogappa/screpdb/issues/522)) ([516d587](https://github.com/marianogappa/screpdb/commit/516d587db52fc2dc94f272ae6fe524922f6acf63))

## [2.3.0](https://github.com/marianogappa/screpdb/compare/v2.2.1...v2.3.0) (2026-11-19)


### Features

* game insights for everyone, out of Labs ([#519](https://github.com/marianogappa/screpdb/issues/519)) ([48c203b](https://github.com/marianogappa/screpdb/commit/48c203b73f823674f7fff3299ab5ed1eaa7d4374))

## [2.2.1](https://github.com/marianogappa/screpdb/compare/v2.2.0...v2.2.1) (2026-11-19)


### Bug Fixes

* a game's report updates as soon as its further enhancement lands ([#516](https://github.com/marianogappa/screpdb/issues/516)) ([f3dac02](https://github.com/marianogappa/screpdb/commit/f3dac029c75f6f9f5a7823743e9d48d5a9e8933e))

## [2.2.0](https://github.com/marianogappa/screpdb/compare/v2.1.0...v2.2.0) (2026-11-19)


### Features

* Bump scmapanalyzer to watershed base shapes and base chokes ([#504](https://github.com/marianogappa/screpdb/issues/504)) ([d8fed94](https://github.com/marianogappa/screpdb/commit/d8fed9478f79ba70b94f0740c8a417ea106bc3f3))
* detect bot players and mark them with a bot badge ([#507](https://github.com/marianogappa/screpdb/issues/507)) ([588a4d8](https://github.com/marianogappa/screpdb/commit/588a4d87a812335404a080bd7e2226c7e71e8795))
* Labs game insights with turning points, event map highlights and holder-aware base names ([#511](https://github.com/marianogappa/screpdb/issues/511)) ([f45521f](https://github.com/marianogappa/screpdb/commit/f45521f25f314103d8382cff73ce44f4e42d9b85))


### Bug Fixes

* bump openbw-go to its SC:R desync fixes and recompute engine digests ([#509](https://github.com/marianogappa/screpdb/issues/509)) ([d1a57e0](https://github.com/marianogappa/screpdb/commit/d1a57e0ba3ffb2bc821aa87eaead40806012f3b1))

## [2.1.0](https://github.com/marianogappa/screpdb/compare/v2.0.0...v2.1.0) (2026-11-14)


### Features

* Skill card on the player summary, 3 month Skill window and 1v1 tug bars ([#499](https://github.com/marianogappa/screpdb/issues/499)) ([b95dd80](https://github.com/marianogappa/screpdb/commit/b95dd80bfd43c93a896d19b1624c575254f327f1))

## [2.0.0](https://github.com/marianogappa/screpdb/compare/v1.36.2...v2.0.0) (2026-11-10)


### ⚠ BREAKING CHANGES

* the engine-powered features are no longer opt-in.

### Features

* engine-powered features for everyone, plus video tour and safety video ([#496](https://github.com/marianogappa/screpdb/issues/496)) ([159b979](https://github.com/marianogappa/screpdb/commit/159b9796781090ea2c0da78e65c7ebf3097c42a1))

## [1.36.2](https://github.com/marianogappa/screpdb/compare/v1.36.1...v1.36.2) (2026-11-08)


### Bug Fixes

* **dashboard:** newer version replaces an older running instance instead of reopening it ([#493](https://github.com/marianogappa/screpdb/issues/493)) ([a5002a9](https://github.com/marianogappa/screpdb/commit/a5002a9e3bcaecdac622fc70d250535e15463b42))

## [1.36.1](https://github.com/marianogappa/screpdb/compare/v1.36.0...v1.36.1) (2026-11-08)


### Bug Fixes

* **update:** let Windows self-update past the sandboxed read-only check ([#490](https://github.com/marianogappa/screpdb/issues/490)) ([6998d95](https://github.com/marianogappa/screpdb/commit/6998d95577e0d10fb6e7e6bf13b0f045821f003f))

## [1.36.0](https://github.com/marianogappa/screpdb/compare/v1.35.1...v1.36.0) (2026-11-08)


### Features

* **events:** uncropped engine maps, nuke and recall outcomes, phase snapshots ([#487](https://github.com/marianogappa/screpdb/issues/487)) ([31be95b](https://github.com/marianogappa/screpdb/commit/31be95bafaeefb4ecf65d159e96f97dd9972b62b))
* **skill:** one-scale strips, worst-to-best submetrics and sturdier idle army and micro readings ([#488](https://github.com/marianogappa/screpdb/issues/488)) ([f0c7b68](https://github.com/marianogappa/screpdb/commit/f0c7b68ff403ce1c60922214cd857edcaaf7e67f))


### Bug Fixes

* **dashboard:** keep pro pages' Battle.net recent games current ([#485](https://github.com/marianogappa/screpdb/issues/485)) ([7419887](https://github.com/marianogappa/screpdb/commit/7419887e0e44528237867fd4939b9e9844a5693e))

## [1.35.1](https://github.com/marianogappa/screpdb/compare/v1.35.0...v1.35.1) (2026-11-08)


### Bug Fixes

* **dashboard:** show idle sprites for units baked from attack frames ([#481](https://github.com/marianogappa/screpdb/issues/481)) ([3d94007](https://github.com/marianogappa/screpdb/commit/3d94007e91918f9b468b834aa276fd594f787b95))
* **outcomes:** match undecided games to Battle.net by the replay file's MD5 ([#483](https://github.com/marianogappa/screpdb/issues/483)) ([8f41a30](https://github.com/marianogappa/screpdb/commit/8f41a30cb98612e4004d9500281f9bcac8a0a69c))

## [1.35.0](https://github.com/marianogappa/screpdb/compare/v1.34.0...v1.35.0) (2026-10-31)


### Features

* **dashboard:** Skill columns on player lists, one-line Skill chart and a Use Map Settings game type ([#478](https://github.com/marianogappa/screpdb/issues/478)) ([101a21a](https://github.com/marianogappa/screpdb/commit/101a21a1071360f24ee6888de90a327e11a9acc0))
* **engine:** use all cores while StarCraft is closed, and drop the battery pause ([#475](https://github.com/marianogappa/screpdb/issues/475)) ([b79f197](https://github.com/marianogappa/screpdb/commit/b79f19703d31703023ab7ac38baf6e413cd7696e))
* **events:** base ownership, focused event maps and a snapping Game Events layout ([#470](https://github.com/marianogappa/screpdb/issues/470)) ([d71e907](https://github.com/marianogappa/screpdb/commit/d71e907740db64c03c9147de03d7a9a2b2ac88b4))
* **skill:** micro actions replace spell usage on the Skill tab ([#476](https://github.com/marianogappa/screpdb/issues/476)) ([8ed2702](https://github.com/marianogappa/screpdb/commit/8ed2702e76ebead6d141ce2b5f034bc8ee2a2478))
* **skill:** one Players Skill tab replaces the Skill proxies, with unit-typed hotkeys and steady leave markers ([#472](https://github.com/marianogappa/screpdb/issues/472)) ([287bdc1](https://github.com/marianogappa/screpdb/commit/287bdc1c620669e3a66c30b65859bdfa0eb329ab))


### Bug Fixes

* **alliances:** mark team stacking bands from the stored timeline, and modernise the README screenshots ([#473](https://github.com/marianogappa/screpdb/issues/473)) ([e4ae6dc](https://github.com/marianogappa/screpdb/commit/e4ae6dc41161b7caea38f38c5758e18b4577622e))
* **fingerprint:** refresh per-player fingerprint outcomes when the corpus changes ([#469](https://github.com/marianogappa/screpdb/issues/469)) ([7f7eb41](https://github.com/marianogappa/screpdb/commit/7f7eb41b0a4eb7f6c3b97dee66c034ad2740a7c4))
* **outcomes:** name winners from the engine and settle undecided games from Battle.net ([#467](https://github.com/marianogappa/screpdb/issues/467)) ([94e4a5f](https://github.com/marianogappa/screpdb/commit/94e4a5f2346258c8eb591d94b5422ae41d68e0e1))
* **release:** keep the previous release as latest until the new one has its binaries ([#459](https://github.com/marianogappa/screpdb/issues/459)) ([71d54e1](https://github.com/marianogappa/screpdb/commit/71d54e16eb315a5fb0d82932efd16c800f8e2288))
* **session:** re-identify the user when the replay folder changes ([#474](https://github.com/marianogappa/screpdb/issues/474)) ([380f9fc](https://github.com/marianogappa/screpdb/commit/380f9fcc91e7bc7e55ce4b7da2d6ed62ffdd9953))


### Performance Improvements

* **engine:** reuse per-tick unit maps in the engine pass ([#477](https://github.com/marianogappa/screpdb/issues/477)) ([c43b9d5](https://github.com/marianogappa/screpdb/commit/c43b9d52b9c8fd28f7c1a45b854ce07203f30eed))

## [1.34.0](https://github.com/marianogappa/screpdb/compare/v1.33.0...v1.34.0) (2026-10-25)


### Features

* **skill:** player Skill tab with tiers, habits and Skill over time, replacing Skill proxies ([#463](https://github.com/marianogappa/screpdb/issues/463)) ([0e8d849](https://github.com/marianogappa/screpdb/commit/0e8d84900e42e99830a5f9d539749b28d030c95e))

## [1.33.0](https://github.com/marianogappa/screpdb/compare/v1.32.0...v1.33.0) (2026-10-20)


### Features

* **events:** curated, outcome-aware game events with a game-like engine overlay ([#460](https://github.com/marianogappa/screpdb/issues/460)) ([25197ba](https://github.com/marianogappa/screpdb/commit/25197bae9a753a674a2c46894799d5884431e385))

## [1.32.0](https://github.com/marianogappa/screpdb/compare/v1.31.0...v1.32.0) (2026-10-20)


### Features

* **windows:** install the downloaded app and fall back to a browser download when updates fail ([#456](https://github.com/marianogappa/screpdb/issues/456)) ([d37e34a](https://github.com/marianogappa/screpdb/commit/d37e34a90bb72d13d38524699d38d1c30ca61b52))

## [1.31.0](https://github.com/marianogappa/screpdb/compare/v1.30.0...v1.31.0) (2026-10-18)


### Features

* engine-enhanced reports and the Skill tab behind the Labs engine switch ([#451](https://github.com/marianogappa/screpdb/issues/451)) ([9b7ba7e](https://github.com/marianogappa/screpdb/commit/9b7ba7e33d4e8c6636d15f93716245112ceeb6eb))

## [1.30.0](https://github.com/marianogappa/screpdb/compare/v1.29.1...v1.30.0) (2026-10-13)


### Features

* **install:** one-line Windows installer, simpler install docs, install steps on release pages ([#448](https://github.com/marianogappa/screpdb/issues/448)) ([a75c03a](https://github.com/marianogappa/screpdb/commit/a75c03abfcd83bf57e41fc03b743c8d22fbd8087))

## [1.29.1](https://github.com/marianogappa/screpdb/compare/v1.29.0...v1.29.1) (2026-09-28)


### Bug Fixes

* **drops:** stop reporting Bunker unloads as drops ([#444](https://github.com/marianogappa/screpdb/issues/444)) ([39e6e9a](https://github.com/marianogappa/screpdb/commit/39e6e9a64c97c86e0a88069e3e5126abdc9b997a)), closes [#443](https://github.com/marianogappa/screpdb/issues/443)

## [1.29.0](https://github.com/marianogappa/screpdb/compare/v1.28.0...v1.29.0) (2026-09-27)


### Features

* **dashboard:** session habits, matchups and team-aware opponents on player pages ([#441](https://github.com/marianogappa/screpdb/issues/441)) ([af4ca77](https://github.com/marianogappa/screpdb/commit/af4ca77b68dc1c08cb3b9f6901a037e6acbaffdd)), closes [#382](https://github.com/marianogappa/screpdb/issues/382)
* ingest UMS replays whose map runs melee rules ([#440](https://github.com/marianogappa/screpdb/issues/440)) ([f865fc6](https://github.com/marianogappa/screpdb/commit/f865fc67c8b35e6fe4fd155591cddb7193234f0b)), closes [#306](https://github.com/marianogappa/screpdb/issues/306)


### Bug Fixes

* **earlyfilter:** stop dropping workers during backtrack re-admission ([#437](https://github.com/marianogappa/screpdb/issues/437)) ([0b034f9](https://github.com/marianogappa/screpdb/commit/0b034f907aed95ebfb5d13575e3723e8e7be2fd2)), closes [#272](https://github.com/marianogappa/screpdb/issues/272)
* **markers:** reject 6+ Fact Expa when no expansion is built ([#439](https://github.com/marianogappa/screpdb/issues/439)) ([6831d97](https://github.com/marianogappa/screpdb/commit/6831d979cb7afbb3e17aa983beab61d9a64780a4)), closes [#273](https://github.com/marianogappa/screpdb/issues/273)

## [1.28.0](https://github.com/marianogappa/screpdb/compare/v1.27.0...v1.28.0) (2026-09-20)


### Features

* **dashboard:** distinguish unknown from zero in Battle.net and fingerprint stats ([#433](https://github.com/marianogappa/screpdb/issues/433)) ([4cb5bb5](https://github.com/marianogappa/screpdb/commit/4cb5bb5abe19ae61e816557a8578a0b72832a7be)), closes [#333](https://github.com/marianogappa/screpdb/issues/333)
* **dashboard:** quieter game report, self-saving filters, and a lighter WASM demo ([#434](https://github.com/marianogappa/screpdb/issues/434)) ([f049fd3](https://github.com/marianogappa/screpdb/commit/f049fd32cc2ec2ead8cc7131e2e8b121a33e6d81))
* **dashboard:** remove gaming session feature flag, enable by default ([#340](https://github.com/marianogappa/screpdb/issues/340)) ([#431](https://github.com/marianogappa/screpdb/issues/431)) ([2b67ea7](https://github.com/marianogappa/screpdb/commit/2b67ea7c51eed9b8f8c90797a0eedaaf281382a3))
* **dashboard:** separate dropped games from losses and push Battle.net observations as they land ([#426](https://github.com/marianogappa/screpdb/issues/426)) ([0389f55](https://github.com/marianogappa/screpdb/commit/0389f55be6a92e7ea72dbd256064e1151b55c148)), closes [#424](https://github.com/marianogappa/screpdb/issues/424)
* **dashboard:** show how long ago each game was in the player profile game list ([#430](https://github.com/marianogappa/screpdb/issues/430)) ([28a73a9](https://github.com/marianogappa/screpdb/commit/28a73a93354f7828baae44538e538583de53eeb8))
* **dashboard:** tell a player's own result apart from their team's ([#428](https://github.com/marianogappa/screpdb/issues/428)) ([c6fe376](https://github.com/marianogappa/screpdb/commit/c6fe3767cb1cc80b4ed22cd38fd80427ac6f1c3f))


### Bug Fixes

* **crashreport:** move reports to crash/ subdir, add retention, and stop tests from leaking into real app-data ([#410](https://github.com/marianogappa/screpdb/issues/410)) ([#429](https://github.com/marianogappa/screpdb/issues/429)) ([a1026db](https://github.com/marianogappa/screpdb/commit/a1026dbf2e3194402f731fa213f5ff997fc5dc6b))
* **dashboard:** rename the confusing Became race filter to New race (Mind Control) ([#307](https://github.com/marianogappa/screpdb/issues/307)) ([#432](https://github.com/marianogappa/screpdb/issues/432)) ([e4f591b](https://github.com/marianogappa/screpdb/commit/e4f591b78ebf240022b59b3634c242bc9cf031dd))

## [1.27.0](https://github.com/marianogappa/screpdb/compare/v1.26.0...v1.27.0) (2026-09-13)


### Features

* **bnet:** pace Battle.net requests instead of capping them daily ([#423](https://github.com/marianogappa/screpdb/issues/423)) ([a6f867d](https://github.com/marianogappa/screpdb/commit/a6f867d4e02f8052e5fae0354928b0feffe27754))
* **dashboard:** cache map images as downscaled JPEG and prune the legacy PNG cache ([#415](https://github.com/marianogappa/screpdb/issues/415)) ([0c44d16](https://github.com/marianogappa/screpdb/commit/0c44d169e2f56d296059d07844d25eebea4d2392))
* **dashboard:** complete multiplayer games by fetching a co-player's replay ([#341](https://github.com/marianogappa/screpdb/issues/341)) ([#412](https://github.com/marianogappa/screpdb/issues/412)) ([d0c4c9b](https://github.com/marianogappa/screpdb/commit/d0c4c9b75224bf6cae4cde20f62d44ed0c4f9b66))
* **dashboard:** drop the legacy screp.db once the migration has run ([#414](https://github.com/marianogappa/screpdb/issues/414)) ([1a2fcf0](https://github.com/marianogappa/screpdb/commit/1a2fcf0b195553470ee935a5714ca31e4887b3f6)), closes [#413](https://github.com/marianogappa/screpdb/issues/413)
* **dashboard:** keep a Last Session entry when the gaming session is not live ([#422](https://github.com/marianogappa/screpdb/issues/422)) ([670708d](https://github.com/marianogappa/screpdb/commit/670708ddd6b992f2028a548f1eea5591c188eda8))
* **dashboard:** render session AKAs as pills, linked when the toon is a known player ([#408](https://github.com/marianogappa/screpdb/issues/408)) ([cd7bd62](https://github.com/marianogappa/screpdb/commit/cd7bd621d8a7aba1f27309508ea77c77587e3ab7)), closes [#397](https://github.com/marianogappa/screpdb/issues/397)
* **dashboard:** replace the Battle.net payload cache with a distilled profile store and a game archive ([#420](https://github.com/marianogappa/screpdb/issues/420)) ([1b9c06d](https://github.com/marianogappa/screpdb/commit/1b9c06d5e13ac3b301b5096aa9e2851f21b70217)), closes [#411](https://github.com/marianogappa/screpdb/issues/411) [#417](https://github.com/marianogappa/screpdb/issues/417)
* **identity:** confirm Battle.net and gateway at ingest, and surface identity as fingerprint / account-mapping badges ([#418](https://github.com/marianogappa/screpdb/issues/418)) ([54d5954](https://github.com/marianogappa/screpdb/commit/54d5954fba646703eba7b803f4a5b5e4e4fe9af6))
* **identity:** surface identity badges on the list surfaces and attribute pros from replay manifests ([#419](https://github.com/marianogappa/screpdb/issues/419)) ([71d00a4](https://github.com/marianogappa/screpdb/commit/71d00a4868615db07dd33abb0fe8f2d9a1150da3))


### Bug Fixes

* **bnet:** refresh stale profiles and show empty states for all players ([#405](https://github.com/marianogappa/screpdb/issues/405)) ([db37b33](https://github.com/marianogappa/screpdb/commit/db37b33ce6ee198681a9d4c2dff27546b3758911)), closes [#401](https://github.com/marianogappa/screpdb/issues/401)
* **dashboard:** give games with no determined winner a third result state ([#406](https://github.com/marianogappa/screpdb/issues/406)) ([cdc6ba6](https://github.com/marianogappa/screpdb/commit/cdc6ba6be3b744356615ddfd4a087c17675349f5)), closes [#400](https://github.com/marianogappa/screpdb/issues/400)
* **hotkeys:** correct Zerg hatchery hotkey group classification ([#403](https://github.com/marianogappa/screpdb/issues/403)) ([6c11f82](https://github.com/marianogappa/screpdb/commit/6c11f825003e9c6594adf65ca912d3c75a55fd94)), closes [#399](https://github.com/marianogappa/screpdb/issues/399)

## [1.26.0](https://github.com/marianogappa/screpdb/compare/v1.25.0...v1.26.0) (2026-09-06)


### Features

* **dashboard:** built-in progamer profiles and Battle.net play habits ([#370](https://github.com/marianogappa/screpdb/issues/370)) ([23f8419](https://github.com/marianogappa/screpdb/commit/23f8419821bc862efa0a0cbe7f42f7753b074031))
* **dashboard:** hotkey intel and players page rework ([#369](https://github.com/marianogappa/screpdb/issues/369)) ([981a880](https://github.com/marianogappa/screpdb/commit/981a880304b69679e2b6f9fdc3374facb624d405))
* **dashboard:** Korean UI with system-locale detection and footer language switcher ([#379](https://github.com/marianogappa/screpdb/issues/379)) ([f04b5fb](https://github.com/marianogappa/screpdb/commit/f04b5fb1eb6e05e0d80f0920631d8a82969fe709))
* **dashboard:** rebalance visual emphasis and filter from one omnibar ([#368](https://github.com/marianogappa/screpdb/issues/368)) ([8593a89](https://github.com/marianogappa/screpdb/commit/8593a89cb59e6a6acf7a93ab48566f604bfdd284))
* **dashboard:** serve the dashboard from an in-memory replay library ([#373](https://github.com/marianogappa/screpdb/issues/373)) ([802645d](https://github.com/marianogappa/screpdb/commit/802645d5ef8a99fd125aa7561805844dc49c6a7d))
* **library:** in-memory replay library core ([#372](https://github.com/marianogappa/screpdb/issues/372)) ([78d37b4](https://github.com/marianogappa/screpdb/commit/78d37b43c61b867ccf10d2266cd2887d817a5fd0))
* re-derive all expert golden-line timings from the curated progamer corpus ([#364](https://github.com/marianogappa/screpdb/issues/364)) ([cbdedf5](https://github.com/marianogappa/screpdb/commit/cbdedf5f8cfc2866128298c5ccca0cc3dbc7307b))
* remove SQLite and make MCP a thin client of the headless API ([#390](https://github.com/marianogappa/screpdb/issues/390)) ([f28b8b6](https://github.com/marianogappa/screpdb/commit/f28b8b6b11fe7397cf8b1083be2aa40e985cb5f3))
* store hotkey commands as an encoded blob column on players ([#357](https://github.com/marianogappa/screpdb/issues/357)) ([#367](https://github.com/marianogappa/screpdb/issues/367)) ([854d133](https://github.com/marianogappa/screpdb/commit/854d133424fc093faebbe700bf7adb214915b302))
* try screpdb with zero install via WebAssembly ([#385](https://github.com/marianogappa/screpdb/issues/385)) ([6d35af0](https://github.com/marianogappa/screpdb/commit/6d35af0e6b7943372310638bf1dff6d21679bcdc))


### Bug Fixes

* **bnet:** own the loopback connection so probes cannot log at all ([#391](https://github.com/marianogappa/screpdb/issues/391)) ([fd91105](https://github.com/marianogappa/screpdb/commit/fd91105fc5f62d214f2fbde375d139ec9a586fdd))
* **bnet:** stop bridge discovery logging unsolicited-response noise ([#388](https://github.com/marianogappa/screpdb/issues/388)) ([c150d9e](https://github.com/marianogappa/screpdb/commit/c150d9e5472fd13f6aeab81fb6a6b1e4bcbc2bf2))
* **dashboard:** cap the built-in progamer overlay at 15, race balanced ([#389](https://github.com/marianogappa/screpdb/issues/389)) ([4a1a9ae](https://github.com/marianogappa/screpdb/commit/4a1a9ae87a78ba9766f887b08f382a6e97d880b5))
* **dashboard:** collapse gateway repeats and drop the subject from the alias row ([#387](https://github.com/marianogappa/screpdb/issues/387)) ([c6e224e](https://github.com/marianogappa/screpdb/commit/c6e224e07da49d63c79eaa463f76a26ae90dcdea))
* **dashboard:** copy `brew update && brew upgrade screpdb` in the update hint ([#386](https://github.com/marianogappa/screpdb/issues/386)) ([9c27cd6](https://github.com/marianogappa/screpdb/commit/9c27cd6def0947c65f1a089edf8e83704dc15462))
* **dashboard:** make the Alliances tab open instantly on 8-player games ([#394](https://github.com/marianogappa/screpdb/issues/394)) ([bb4acb5](https://github.com/marianogappa/screpdb/commit/bb4acb57f1c3ece0e3adb0db84eac173aa9adfc0))
* **dashboard:** render the session games list like the main one ([#376](https://github.com/marianogappa/screpdb/issues/376)) ([1ca2b45](https://github.com/marianogappa/screpdb/commit/1ca2b453f83d788a1b07089f34a646c179f423a6))
* **dashboard:** stop mojibaking Battle.net battle tags ([#378](https://github.com/marianogappa/screpdb/issues/378)) ([2abf091](https://github.com/marianogappa/screpdb/commit/2abf09160b2f51ed278a22121f467e6706b324e4))
* render country flags on Windows and name countries in the flag tooltip ([#361](https://github.com/marianogappa/screpdb/issues/361)) ([#363](https://github.com/marianogappa/screpdb/issues/363)) ([7a21a0f](https://github.com/marianogappa/screpdb/commit/7a21a0f407307bc14171d706eb95e595e3474764))
* stop crediting mass-disconnect games as wins to the replay saver ([#366](https://github.com/marianogappa/screpdb/issues/366)) ([e50bad6](https://github.com/marianogappa/screpdb/commit/e50bad62009624179b42f38898a3e3bc88214682))
* **wasm-demo:** serve the browser preview from the GitHub Pages subpath ([#393](https://github.com/marianogappa/screpdb/issues/393)) ([86c9da5](https://github.com/marianogappa/screpdb/commit/86c9da505fb70de473347771f7abbf2e94cea193))

## [1.25.0](https://github.com/marianogappa/screpdb/compare/v1.24.1...v1.25.0) (2026-08-30)


### Features

* country flag beside every player ([#331](https://github.com/marianogappa/screpdb/issues/331)) ([#353](https://github.com/marianogappa/screpdb/issues/353)) ([61b9876](https://github.com/marianogappa/screpdb/commit/61b98767dfd7aa72477cae005522c452fcfb9eb7))
* derive game_source and lobby_kind from replay content ([#346](https://github.com/marianogappa/screpdb/issues/346)) ([#348](https://github.com/marianogappa/screpdb/issues/348)) ([d88f936](https://github.com/marianogappa/screpdb/commit/d88f936fba4dbff52d1506dfa6888b1cc133e880))
* detect the SC:R local web-api and surface connection state ([#350](https://github.com/marianogappa/screpdb/issues/350)) ([9230336](https://github.com/marianogappa/screpdb/commit/9230336dc9c5a32a41c98cf978c37f91815611cf))
* extract and store fingerprint feature vectors at ingest ([#342](https://github.com/marianogappa/screpdb/issues/342)) ([269ec70](https://github.com/marianogappa/screpdb/commit/269ec702c7f07a187bbf7eb500c3cee89628a843))
* fetch and cache player profiles from the SC:R bridge ([#329](https://github.com/marianogappa/screpdb/issues/329)) ([#352](https://github.com/marianogappa/screpdb/issues/352)) ([1f092e3](https://github.com/marianogappa/screpdb/commit/1f092e30798426baac246206307aef29f0008780))
* gaming session preview, honest fingerprint tiers, and player-pill polish ([#354](https://github.com/marianogappa/screpdb/issues/354)) ([f67c970](https://github.com/marianogappa/screpdb/commit/f67c970b33307e23df8faab579138d33dbf8ede3))
* identify players via fingerprint matching on player and game detail pages ([#347](https://github.com/marianogappa/screpdb/issues/347)) ([f0cf3ad](https://github.com/marianogappa/screpdb/commit/f0cf3ad480c2db64cea92beaa8ceec6b6055f5de))
* sanction loopback and GCS network access behind a new bnetfacade ([#349](https://github.com/marianogappa/screpdb/issues/349)) ([34e114e](https://github.com/marianogappa/screpdb/commit/34e114eae8ecdba22478583e010df8155bd2ac09))
* two-budget rate limiter for bridge calls and replay downloads ([#351](https://github.com/marianogappa/screpdb/issues/351)) ([1a5c9dd](https://github.com/marianogappa/screpdb/commit/1a5c9dd769ed85906ebf0cbe674b62e52543b734))

## [1.24.1](https://github.com/marianogappa/screpdb/compare/v1.24.0...v1.24.1) (2026-07-10)


### Bug Fixes

* **dashboard:** keep games-list Featuring column on one cropped row ([#299](https://github.com/marianogappa/screpdb/issues/299)) ([f6b6e00](https://github.com/marianogappa/screpdb/commit/f6b6e00368b688d4dda5e52abe101c874425e51f))

## [1.24.0](https://github.com/marianogappa/screpdb/compare/v1.23.2...v1.24.0) (2026-07-10)


### Features

* **dashboard:** single-instance startup, Quit button, and uninstall docs ([#296](https://github.com/marianogappa/screpdb/issues/296)) ([61ff31d](https://github.com/marianogappa/screpdb/commit/61ff31dd6877a89fac62c788f435fd421fdeecc0))

## [1.23.2](https://github.com/marianogappa/screpdb/compare/v1.23.1...v1.23.2) (2026-07-09)


### Bug Fixes

* **gui:** host tray in Medium launcher so it appears under the Low sandbox ([#292](https://github.com/marianogappa/screpdb/issues/292)) ([900e2e0](https://github.com/marianogappa/screpdb/commit/900e2e065d610f674e0e40804b1c191815128a25))

## [1.23.1](https://github.com/marianogappa/screpdb/compare/v1.23.0...v1.23.1) (2026-07-09)


### Bug Fixes

* **gui:** open dashboard browser from Medium launcher, add tray item ([#288](https://github.com/marianogappa/screpdb/issues/288)) ([c3cf34c](https://github.com/marianogappa/screpdb/commit/c3cf34cae24a32e186702fb8ced2075df952282b))

## [1.23.0](https://github.com/marianogappa/screpdb/compare/v1.22.0...v1.23.0) (2026-07-05)


### Features

* **ci:** auto-merge PRs labeled 'automerge' once checks pass ([#283](https://github.com/marianogappa/screpdb/issues/283)) ([12abacb](https://github.com/marianogappa/screpdb/commit/12abacbf1f8b3dc5fb4b6e272078d29f6597028e))

## [1.22.0](https://github.com/marianogappa/screpdb/compare/v1.21.1...v1.22.0) (2026-07-05)


### Features

* **release:** open Scoop bump PR as a GitHub App for hands-off auto-merge ([#281](https://github.com/marianogappa/screpdb/issues/281)) ([bf46a59](https://github.com/marianogappa/screpdb/commit/bf46a59c4a30e03206121667a34ab79a444efc15))

## [1.21.1](https://github.com/marianogappa/screpdb/compare/v1.21.0...v1.21.1) (2026-07-05)


### Bug Fixes

* **release:** run Scoop bump last so it can never strip release assets ([#277](https://github.com/marianogappa/screpdb/issues/277)) ([1cbacf8](https://github.com/marianogappa/screpdb/commit/1cbacf884e4785d4bfd9de2ddae82b9976c94749))

## [1.21.0](https://github.com/marianogappa/screpdb/compare/v1.20.0...v1.21.0) (2026-07-05)


### Features

* fix Zerg gas-trick opener undercount and curate round-13 build orders ([#274](https://github.com/marianogappa/screpdb/issues/274)) ([195d525](https://github.com/marianogappa/screpdb/commit/195d5257a47c47a5956f9264e12f934023f5b392))


### Bug Fixes

* **scoop:** unstick manifest at v1.20.0 and bump via PR, not blocked push ([#276](https://github.com/marianogappa/screpdb/issues/276)) ([dee8f85](https://github.com/marianogappa/screpdb/commit/dee8f85888297d576413a193781694fd4bd8b659))

## [1.20.0](https://github.com/marianogappa/screpdb/compare/v1.19.0...v1.20.0) (2026-07-04)


### Features

* copyable upgrade command, dismissable update banner, and self-update placement docs ([#266](https://github.com/marianogappa/screpdb/issues/266)) ([d1d0872](https://github.com/marianogappa/screpdb/commit/d1d08720c310c16d52d9a21919cd31668b7f3f7d))
* exempt catch-all residual openers from the beta tag ([#267](https://github.com/marianogappa/screpdb/issues/267)) ([35228fc](https://github.com/marianogappa/screpdb/commit/35228fcd729c659e7a0cef40007cc7d64175d81b))
* modernize MCP server for natural-language DB queries and add headless API mode ([#271](https://github.com/marianogappa/screpdb/issues/271)) ([32e0732](https://github.com/marianogappa/screpdb/commit/32e0732a989061dc9efa049738d5325908f9b948))

## [1.19.0](https://github.com/marianogappa/screpdb/compare/v1.18.0...v1.19.0) (2026-07-03)


### Features

* Go 1.26.4, round-11 beta curation, and test coverage to 81% ([#263](https://github.com/marianogappa/screpdb/issues/263)) ([7368239](https://github.com/marianogappa/screpdb/commit/7368239b0715f7c9d3378e4ebef6a4d5beee1647))


### Bug Fixes

* **ci:** stop Release double-run race; make bench README push best-effort ([#262](https://github.com/marianogappa/screpdb/issues/262)) ([7e96740](https://github.com/marianogappa/screpdb/commit/7e967402b4104b4a559e9f119d9a607ccc21f134))

## [1.18.0](https://github.com/marianogappa/screpdb/compare/v1.17.1...v1.18.0) (2026-07-02)


### Features

* flag team stacking sustained to game end below the 5-min bar ([#258](https://github.com/marianogappa/screpdb/issues/258)) ([4b5f560](https://github.com/marianogappa/screpdb/commit/4b5f56073981216b8c3d4445518d5d45976766d2))


### Bug Fixes

* **builddedup:** don't drop a produced expansion CC (factory-before-expa over-count) ([#259](https://github.com/marianogappa/screpdb/issues/259)) ([fbec72b](https://github.com/marianogappa/screpdb/commit/fbec72b571ec063175e543122a7ae4a006ba1d8a)), closes [#244](https://github.com/marianogappa/screpdb/issues/244)
* **dashboard:** show the package-manager upgrade command in the update label ([#255](https://github.com/marianogappa/screpdb/issues/255)) ([8cea499](https://github.com/marianogappa/screpdb/commit/8cea499c07bdac1429dafed97a8e17afbe09fb16))
* render resolved BO/marker labels on all surfaces + ingestion-speed benchmark ([#251](https://github.com/marianogappa/screpdb/issues/251), [#249](https://github.com/marianogappa/screpdb/issues/249)) ([#256](https://github.com/marianogappa/screpdb/issues/256)) ([d1601d5](https://github.com/marianogappa/screpdb/commit/d1601d523359515f0c7957b380f79ac066ed64dc))

## [1.17.1](https://github.com/marianogappa/screpdb/compare/v1.17.0...v1.17.1) (2026-07-02)


### Bug Fixes

* **release:** populate empty Homebrew tap on first bump ([#253](https://github.com/marianogappa/screpdb/issues/253)) ([57ff4d9](https://github.com/marianogappa/screpdb/commit/57ff4d923f66afa763ed1351f344c0b1f755bf23))

## [1.17.0](https://github.com/marianogappa/screpdb/compare/v1.16.0...v1.17.0) (2026-07-02)


### Features

* **install:** free first-install UX for macOS/Linux + rename GUI asset dashboard→gui ([#252](https://github.com/marianogappa/screpdb/issues/252)) ([0cb573f](https://github.com/marianogappa/screpdb/commit/0cb573fc0c184b200e7a8a652cd110f1e31385e4))
* **markers:** N Hatch Hydra/Muta/Lurker composition markers, dynamic N ([#245](https://github.com/marianogappa/screpdb/issues/245)) ([#246](https://github.com/marianogappa/screpdb/issues/246)) ([a5167bc](https://github.com/marianogappa/screpdb/commit/a5167bcd0509842476d4741c8e2cf245f623a9a6))
* **security:** Windows Low-integrity sandbox + single app-data root ([#237](https://github.com/marianogappa/screpdb/issues/237)) ([#250](https://github.com/marianogappa/screpdb/issues/250)) ([ae3b8ad](https://github.com/marianogappa/screpdb/commit/ae3b8adc824e9b9e36c07d4b7c6c6387e9efb50e))

## [1.16.0](https://github.com/marianogappa/screpdb/compare/v1.15.0...v1.16.0) (2026-07-01)


### Features

* **markers:** curation round 10 — remove betas, dynamic N Hatch Hydra, marker fixes ([#241](https://github.com/marianogappa/screpdb/issues/241)) ([f7b119c](https://github.com/marianogappa/screpdb/commit/f7b119c3f6dd824fccdb52272ac44ef5c34e7546))


### Bug Fixes

* **markers:** 3 Hatch Hydra counts bases at hydra-production start (+30s grace); curate wraiths, muta hit-n-run, 2jd ([#243](https://github.com/marianogappa/screpdb/issues/243)) ([e6f69df](https://github.com/marianogappa/screpdb/commit/e6f69df126922e932686287c1366ff081b9dd84c))

## [1.15.0](https://github.com/marianogappa/screpdb/compare/v1.14.0...v1.15.0) (2026-06-30)


### Features

* **markers:** Terran mech taxonomy — factories-before-expa naming + Goliath/Starport/Bunker openers ([#226](https://github.com/marianogappa/screpdb/issues/226), [#227](https://github.com/marianogappa/screpdb/issues/227)) ([#238](https://github.com/marianogappa/screpdb/issues/238)) ([f220d21](https://github.com/marianogappa/screpdb/commit/f220d21e985d4e62524f779a3821da9eb69d7927))


### Bug Fixes

* **ingest:** fix nil-player panic; make panics produce crash reports without killing the dashboard ([#234](https://github.com/marianogappa/screpdb/issues/234)) ([#240](https://github.com/marianogappa/screpdb/issues/240)) ([261c13a](https://github.com/marianogappa/screpdb/commit/261c13a2e7b83d340e89559ea52779e91582f8f9))

## [1.14.0](https://github.com/marianogappa/screpdb/compare/v1.13.0...v1.14.0) (2026-06-29)


### Features

* **markers:** Zerg pool/hatch opener curation (round 8) — supply-count fix, 13 Hatch rung, 3 Hatch Muta marker, fuzzy openers ([#235](https://github.com/marianogappa/screpdb/issues/235)) ([00956ad](https://github.com/marianogappa/screpdb/commit/00956ad9c6643e31ddac1de54c5f651ee3c19960))

## [1.13.0](https://github.com/marianogappa/screpdb/compare/v1.12.2...v1.13.0) (2026-06-27)


### Features

* **markers:** Maelstrom, Crazy Zerg & Guardians markers, 1st Observer/Mine pills, proxy overlays, and a beta tag for uncurated detections ([#233](https://github.com/marianogappa/screpdb/issues/233)) ([6c35ca5](https://github.com/marianogappa/screpdb/commit/6c35ca5e367bf9578244cbca6f479792ca9816dd))
* **markers:** retire reaver/DT/sair openers; add cannon-contain BOs, timing markers & manner pylon (closes [#225](https://github.com/marianogappa/screpdb/issues/225)) ([#229](https://github.com/marianogappa/screpdb/issues/229)) ([f58fee8](https://github.com/marianogappa/screpdb/commit/f58fee88882a7b7fd374ecd03bc6319950d764a5))
* **markers:** Terran air/specialist openers — unify 2 Port Wraith (TvT+TvZ), 2 Fact before Expa, BBS proxy + proxy starport (closes [#228](https://github.com/marianogappa/screpdb/issues/228)) ([#232](https://github.com/marianogappa/screpdb/issues/232)) ([a4dc492](https://github.com/marianogappa/screpdb/commit/a4dc49202ef7bfad646ac6aa0d3319710d66038c))


### Bug Fixes

* **earlyfilter,worldstate:** stop dropping early workers and misreading proxy bunkers on money maps ([#231](https://github.com/marianogappa/screpdb/issues/231)) ([0622ce3](https://github.com/marianogappa/screpdb/commit/0622ce385aa96bf408c5f569f506d862175c4103))

## [1.12.2](https://github.com/marianogappa/screpdb/compare/v1.12.1...v1.12.2) (2026-06-26)


### Bug Fixes

* **earlyfilter:** re-admit Cyber-Core-gated builds so 1 Gate Core isn't misread ([#220](https://github.com/marianogappa/screpdb/issues/220)) ([734cc61](https://github.com/marianogappa/screpdb/commit/734cc6180e3155d98dd4be0ebae7a5ef97558d7f))

## [1.12.1](https://github.com/marianogappa/screpdb/compare/v1.12.0...v1.12.1) (2026-06-25)


### Bug Fixes

* **ingest:** example-set re-ingest, post-save refresh, column swap ([#218](https://github.com/marianogappa/screpdb/issues/218)) ([2d27462](https://github.com/marianogappa/screpdb/commit/2d274620f967bb0cb3d72bd8cfa54d78127f520a)), closes [#213](https://github.com/marianogappa/screpdb/issues/213)

## [1.12.0](https://github.com/marianogappa/screpdb/compare/v1.11.0...v1.12.0) (2026-06-25)


### Features

* in-binary self-update from GitHub Releases ([#212](https://github.com/marianogappa/screpdb/issues/212)) ([#216](https://github.com/marianogappa/screpdb/issues/216)) ([ebc28c3](https://github.com/marianogappa/screpdb/commit/ebc28c3094849bcf57903c0f33a8edef6bfd4301))

## [1.11.0](https://github.com/marianogappa/screpdb/compare/v1.10.0...v1.11.0) (2026-06-25)


### Features

* **markers:** base-count bio (1-Base/2-Base), reaver expand modifier, reliable building counts ([#214](https://github.com/marianogappa/screpdb/issues/214)) ([fb81479](https://github.com/marianogappa/screpdb/commit/fb81479b54b5b355b159da8533298047f648d407))

## [1.10.0](https://github.com/marianogappa/screpdb/compare/v1.9.0...v1.10.0) (2026-06-24)


### Features

* **markers:** build-order modifiers, curated Zerg goldens, and opener accuracy fixes ([#210](https://github.com/marianogappa/screpdb/issues/210)) ([31ccca9](https://github.com/marianogappa/screpdb/commit/31ccca962f8345c7fedc018add9c75bc067ea1d7))

## [1.9.0](https://github.com/marianogappa/screpdb/compare/v1.8.0...v1.9.0) (2026-06-21)


### Features

* **dashboard:** rework unit composition into phased bars + spellcasts ([#207](https://github.com/marianogappa/screpdb/issues/207)) ([a3148c6](https://github.com/marianogappa/screpdb/commit/a3148c6a8b8ed5ede17a841c1d112deffa70cf16))
* **markers:** detect Mutalisk hit-and-run harass (closes [#194](https://github.com/marianogappa/screpdb/issues/194)) ([#209](https://github.com/marianogappa/screpdb/issues/209)) ([04f858a](https://github.com/marianogappa/screpdb/commit/04f858a995e3ca098a8c2cf70411a8bff063ed68))

## [1.8.0](https://github.com/marianogappa/screpdb/compare/v1.7.0...v1.8.0) (2026-06-21)


### Features

* **onboarding:** embedded sample replay set + ingest modal rework (closes [#203](https://github.com/marianogappa/screpdb/issues/203)) ([#206](https://github.com/marianogappa/screpdb/issues/206)) ([5f5d9a4](https://github.com/marianogappa/screpdb/commit/5f5d9a482224d6f0d7432d479f7111d917222049))


### Bug Fixes

* **bo:** gate Bunker Rush on offensive spatial event, not topology alone (closes [#164](https://github.com/marianogappa/screpdb/issues/164)) ([#202](https://github.com/marianogappa/screpdb/issues/202)) ([3decce0](https://github.com/marianogappa/screpdb/commit/3decce08866989cfa4007b0388bd6f2991848283))

## [1.7.0](https://github.com/marianogappa/screpdb/compare/v1.6.1...v1.7.0) (2026-06-20)


### Features

* **attacks:** live 1v1 bilateral-fight attack detection ([#186](https://github.com/marianogappa/screpdb/issues/186)) ([#197](https://github.com/marianogappa/screpdb/issues/197)) ([3f92885](https://github.com/marianogappa/screpdb/commit/3f92885964d58544fd4a5371b9192e35aade80a4))
* **nydus:** detect offensive nydus canals as a game event and marker (closes [#193](https://github.com/marianogappa/screpdb/issues/193)) ([#201](https://github.com/marianogappa/screpdb/issues/201)) ([2f7cb87](https://github.com/marianogappa/screpdb/commit/2f7cb87ed564c07f4c80b8b254324d0036515c30))


### Bug Fixes

* **rush:** detect bunker rush on standard 1v1 maps (closes [#195](https://github.com/marianogappa/screpdb/issues/195)) ([#200](https://github.com/marianogappa/screpdb/issues/200)) ([19f9e8c](https://github.com/marianogappa/screpdb/commit/19f9e8c58e32a3b2552edf6b0c7536de28db5ebc))
* **rush:** detect zergling rush into enemy's neutral natural on standard maps (closes [#196](https://github.com/marianogappa/screpdb/issues/196)) ([#199](https://github.com/marianogappa/screpdb/issues/199)) ([7d5f0c4](https://github.com/marianogappa/screpdb/commit/7d5f0c40e7fc05262bafe2eebd23ba25f79f7601))

## [1.6.1](https://github.com/marianogappa/screpdb/compare/v1.6.0...v1.6.1) (2026-06-17)


### Bug Fixes

* build-order and cliff-drop detection accuracy + coordinate-unit normalization ([#184](https://github.com/marianogappa/screpdb/issues/184)) ([c48b221](https://github.com/marianogappa/screpdb/commit/c48b22142f2254e912d73d23fa7a9ce78d64576a))

## [1.6.0](https://github.com/marianogappa/screpdb/compare/v1.5.0...v1.6.0) (2026-06-14)


### Features

* animated game-events map, games-list polish, and Wraith filter ([#180](https://github.com/marianogappa/screpdb/issues/180)) ([45349d7](https://github.com/marianogappa/screpdb/commit/45349d7d4bf6abfab7932374ea74ccba8513bcf9))
* preferred scene-named build orders via tiered fallback ([#183](https://github.com/marianogappa/screpdb/issues/183)) ([bcca66c](https://github.com/marianogappa/screpdb/commit/bcca66c1f57fb97bf0d4a9da3df4ada8686c7e15))

## [1.5.0](https://github.com/marianogappa/screpdb/compare/v1.4.0...v1.5.0) (2026-06-13)


### Features

* enrich production/research commands with inferred coordinates (closes [#175](https://github.com/marianogappa/screpdb/issues/175)) ([#178](https://github.com/marianogappa/screpdb/issues/178)) ([0dc3326](https://github.com/marianogappa/screpdb/commit/0dc3326e5bc9c3b1637e26384ac5acb9d1765860))

## [1.4.0](https://github.com/marianogappa/screpdb/compare/v1.3.0...v1.4.0) (2026-06-09)


### Features

* crash reporting, version footer & Scoop install (closes [#165](https://github.com/marianogappa/screpdb/issues/165)) ([#169](https://github.com/marianogappa/screpdb/issues/169)) ([7a0c5a2](https://github.com/marianogappa/screpdb/commit/7a0c5a2776a9b3370882d7f09378de9d9ecd53d7))
* drop first-unit efficiency aggregation, curate per-game report (closes [#166](https://github.com/marianogappa/screpdb/issues/166)) ([#168](https://github.com/marianogappa/screpdb/issues/168)) ([03eff8d](https://github.com/marianogappa/screpdb/commit/03eff8d13065bbfed3530303409bf3d11a70c758))
* UX improvements and Double Stargate marker (closes [#167](https://github.com/marianogappa/screpdb/issues/167)) ([#172](https://github.com/marianogappa/screpdb/issues/172)) ([9e8a2ab](https://github.com/marianogappa/screpdb/commit/9e8a2ab55d42d9813df3fd5e870439f85c5eacff))


### Bug Fixes

* count non-HP upgrades as researches in Never-researched marker (closes [#163](https://github.com/marianogappa/screpdb/issues/163)) ([#171](https://github.com/marianogappa/screpdb/issues/171)) ([05a57e9](https://github.com/marianogappa/screpdb/commit/05a57e967f0cb378c901eaaa541be0ad787400e4))

## [1.3.0](https://github.com/marianogappa/screpdb/compare/v1.2.0...v1.3.0) (2026-06-07)


### Features

* expert timings for composition Terran build orders (closes [#158](https://github.com/marianogappa/screpdb/issues/158)) ([#160](https://github.com/marianogappa/screpdb/issues/160)) ([1148f31](https://github.com/marianogappa/screpdb/commit/1148f31992b75fd87c419b1b32f56baeefec52c3))
* **markers:** composition-based Terran build orders (closes [#155](https://github.com/marianogappa/screpdb/issues/155)) ([#156](https://github.com/marianogappa/screpdb/issues/156)) ([10dc997](https://github.com/marianogappa/screpdb/commit/10dc997c75541ba8fd350f317343d96f0451456c))
* rework early-game event items layout & overlays (closes [#159](https://github.com/marianogappa/screpdb/issues/159)) ([#161](https://github.com/marianogappa/screpdb/issues/161)) ([684eb39](https://github.com/marianogappa/screpdb/commit/684eb393579fa02ae1fd77effad1409ea1df2798))

## [1.2.0](https://github.com/marianogappa/screpdb/compare/v1.1.2...v1.2.0) (2026-06-06)


### Features

* **dedup:** selection-tag build dedup — worker one-at-a-time + never-produced (closes [#152](https://github.com/marianogappa/screpdb/issues/152)) ([#153](https://github.com/marianogappa/screpdb/issues/153)) ([2329157](https://github.com/marianogappa/screpdb/commit/23291579d4bc8fb70ea747eaa5aa1a8f4a1df7c9))

## [1.1.2](https://github.com/marianogappa/screpdb/compare/v1.1.1...v1.1.2) (2026-06-02)


### Bug Fixes

* **dashboard:** repair broken Skill proxies tabs (closes [#147](https://github.com/marianogappa/screpdb/issues/147)) ([#148](https://github.com/marianogappa/screpdb/issues/148)) ([6390fea](https://github.com/marianogappa/screpdb/commit/6390fea86839c158601603a42cb50cc3317b1187))
* **events:** re-snapshot teams at Finalize so allies aren't shown attacking each other (closes [#146](https://github.com/marianogappa/screpdb/issues/146)) ([#150](https://github.com/marianogappa/screpdb/issues/150)) ([b8f6f3d](https://github.com/marianogappa/screpdb/commit/b8f6f3d54ba6c997b147490fab55f8246a11527d))
* **melee:** credit winners on multi-team melee games with late alliances (closes [#130](https://github.com/marianogappa/screpdb/issues/130)) ([#151](https://github.com/marianogappa/screpdb/issues/151)) ([204f680](https://github.com/marianogappa/screpdb/commit/204f68005cf8db08da29c6eb38fe6913c1e9ccd9))

## [1.1.1](https://github.com/marianogappa/screpdb/compare/v1.1.0...v1.1.1) (2026-05-31)


### Bug Fixes

* **markers:** require same tile for Build dedup, not just a 3s window (closes [#141](https://github.com/marianogappa/screpdb/issues/141)) ([#144](https://github.com/marianogappa/screpdb/issues/144)) ([896d8d6](https://github.com/marianogappa/screpdb/commit/896d8d613e9e05f20c503e4ac269b9f6ed9c499f))

## [1.1.0](https://github.com/marianogappa/screpdb/compare/v1.0.0...v1.1.0) (2026-05-31)


### Features

* **spec:** generated, test-backed SPECIFICATION.md (closes [#138](https://github.com/marianogappa/screpdb/issues/138)) ([#142](https://github.com/marianogappa/screpdb/issues/142)) ([7a3fc66](https://github.com/marianogappa/screpdb/commit/7a3fc66404a8f8dd77183129edaecf0171b1e030))

## [1.0.0](https://github.com/marianogappa/screpdb/compare/v0.25.0...v1.0.0) (2026-05-31)


### ⚠ BREAKING CHANGES

* removed the dashboard "Ask AI" feature, the --ai-vendor/ --ai-api-key/--ai-model flags, and the ingest --watch flag.

### Features

* gate all I/O behind facades; remove AI and fswatch ([#135](https://github.com/marianogappa/screpdb/issues/135)) ([#139](https://github.com/marianogappa/screpdb/issues/139)) ([194fe17](https://github.com/marianogappa/screpdb/commit/194fe17a5a113e5f132e068d00dab5e16d037814))

## [0.25.0](https://github.com/marianogappa/screpdb/compare/v0.24.0...v0.25.0) (2026-05-30)


### Features

* **build-orders:** expand coverage to ~all player-replays + dashboard pill UX ([#136](https://github.com/marianogappa/screpdb/issues/136)) ([6f4c8d8](https://github.com/marianogappa/screpdb/commit/6f4c8d81404ebe546a38c03a5316c6d5d290ac70))

## [0.24.0](https://github.com/marianogappa/screpdb/compare/v0.23.0...v0.24.0) (2026-05-17)


### Features

* alliance event context + DT-drop classification (closes [#133](https://github.com/marianogappa/screpdb/issues/133)) ([#134](https://github.com/marianogappa/screpdb/issues/134)) ([d550ac8](https://github.com/marianogappa/screpdb/commit/d550ac893a05bb247cd9fa6523ee5ee1521975fc))
* detect Drops with source/target inference ([#131](https://github.com/marianogappa/screpdb/issues/131)) ([f4cc17a](https://github.com/marianogappa/screpdb/commit/f4cc17abcb110fb68e044ab0f7f32302aa768045))

## [0.23.0](https://github.com/marianogappa/screpdb/compare/v0.22.0...v0.23.0) (2026-05-14)


### Features

* **dashboard:** games-list polish + per-player gate fix ([#129](https://github.com/marianogappa/screpdb/issues/129)) ([b25df42](https://github.com/marianogappa/screpdb/commit/b25df42488233a092726b5a9608b805451b8c531))
* **markers:** per-matchup gate for never_researched / never_upgraded in 1v1 ([#128](https://github.com/marianogappa/screpdb/issues/128)) ([2ee369b](https://github.com/marianogappa/screpdb/commit/2ee369bf21e476743658eb38be5e068547baee12))
* redesign Alliances tab with mutual-clique detection and contextual timeline ([#124](https://github.com/marianogappa/screpdb/issues/124)) ([f723f71](https://github.com/marianogappa/screpdb/commit/f723f71d42e3240563b23a1f88a05df2a1f1c2ce))

## [0.22.0](https://github.com/marianogappa/screpdb/compare/v0.21.0...v0.22.0) (2026-05-10)


### Features

* estimate recall destination + games-list polish ([#118](https://github.com/marianogappa/screpdb/issues/118)) ([610427d](https://github.com/marianogappa/screpdb/commit/610427d43973f5b2f16c38b52dee65c2e68b51b2))

## [0.21.0](https://github.com/marianogappa/screpdb/compare/v0.20.0...v0.21.0) (2026-05-09)


### Features

* player Summary tab with matchup/format cards and outlier pills ([#116](https://github.com/marianogappa/screpdb/issues/116)) ([83ea2b7](https://github.com/marianogappa/screpdb/commit/83ea2b77052e49cd6d43346da38329bdd871e3fb))

## [0.20.0](https://github.com/marianogappa/screpdb/compare/v0.19.1...v0.20.0) (2026-05-07)


### Features

* UI polish, mid-map attack fallback, viewport-rate fix, phase boundary fix ([#112](https://github.com/marianogappa/screpdb/issues/112)) ([908ae00](https://github.com/marianogappa/screpdb/commit/908ae00c5310011dff48a98855c10f597b3f0e98))

## [0.19.1](https://github.com/marianogappa/screpdb/compare/v0.19.0...v0.19.1) (2026-05-04)


### Bug Fixes

* **dashboard:** show cliff drop pill on replay summary featuring strip ([#107](https://github.com/marianogappa/screpdb/issues/107)) ([a100c47](https://github.com/marianogappa/screpdb/commit/a100c4703fa6bea6ac0e7c3d120859740cefc4b2))

## [0.19.0](https://github.com/marianogappa/screpdb/compare/v0.18.0...v0.19.0) (2026-05-03)


### Features

* **ingest:** ~50% faster replay ingest via map-analyzer caching ([#104](https://github.com/marianogappa/screpdb/issues/104)) ([d6c2d2e](https://github.com/marianogappa/screpdb/commit/d6c2d2e6419ea208a09ce4e737324557852563b2))

## [0.18.0](https://github.com/marianogappa/screpdb/compare/v0.17.1...v0.18.0) (2026-05-03)


### Features

* 1v1 TvZ Mutalisk-Turret timing marker + tab; quiet stale-replays nag ([0ebff06](https://github.com/marianogappa/screpdb/commit/0ebff06fd5aacc99ee8f81a9401f05847722a2ff))
* alliance topology tracking, fallback team derivation, team-stacking flag ([f882eeb](https://github.com/marianogappa/screpdb/commit/f882eeb7eb1a26cf055f8088e0714dbbdc9539bb))
* batch of UX, correctness, and performance improvements ([#101](https://github.com/marianogappa/screpdb/issues/101)) ([d445d24](https://github.com/marianogappa/screpdb/commit/d445d244755e7b3fa3651be5d14ae75fb927d9e4))
* BGH cliff-drop marker, settings migration stream, replay-filter simplification ([fbcdb54](https://github.com/marianogappa/screpdb/commit/fbcdb542d77e9369e5e7333ae8821cc3349bc2c6))
* dedup research/upgrade commands using Liquipedia game knowledge ([b08f47c](https://github.com/marianogappa/screpdb/commit/b08f47c947c1639c736846bb3e5d993aa880e6bb))
* discovered T/P build orders, Money-map UX, proxy chips, rush tightening ([b149ad8](https://github.com/marianogappa/screpdb/commit/b149ad8ee7653cbebef4f3c9af12a0c3c2e7b602))
* early-game spam filter + simplified Zerg build orders ([#103](https://github.com/marianogappa/screpdb/issues/103)) ([0fa0196](https://github.com/marianogappa/screpdb/commit/0fa0196ffc1444289db574f696103085ad9e97ab))
* empty-state ingest auto-open, footer credits, live ingest list, version awareness ([be5deb2](https://github.com/marianogappa/screpdb/commit/be5deb218a0d4b86acb6a619a5f57e66cd62b3fa))
* gate 1-1-1 on Money maps; compact game-list filters ([659e896](https://github.com/marianogappa/screpdb/commit/659e896a410e5f5b411e20d42b01d1618d139941))
* ingest profiler, UMS auto-discard + map-type filter, player report additions ([785e233](https://github.com/marianogappa/screpdb/commit/785e2334c89a1b8b7374681538b56babad724535))
* migrate markers into replay_events (registry-driven pills) ([#99](https://github.com/marianogappa/screpdb/issues/99)) ([ba4de8a](https://github.com/marianogappa/screpdb/commit/ba4de8a7c588891a24e78f97a20c8d803d45d794))
* per-replay analyzer version + bulk re-analyze stale replays ([4fe5294](https://github.com/marianogappa/screpdb/commit/4fe52940e192df7e9ce8f5209f85c378c9411ba4))
* phased Game Events list with colored names, inline icons, animated overlays ([a3abce1](https://github.com/marianogappa/screpdb/commit/a3abce1b9ea8e016e25a62f357fdef1e08be1866))
* refactor player report into tabs with lazy loading ([#102](https://github.com/marianogappa/screpdb/issues/102)) ([a9677b7](https://github.com/marianogappa/screpdb/commit/a9677b71d486f96b8b4a619b63ac90ba5230ccf1))
* unified Units tab with 0-4min scaled timeline ([007c392](https://github.com/marianogappa/screpdb/commit/007c3927d5ecf123f5635a47cedeaa7b6410db9b))


### Bug Fixes

* BO events now show 'X opens with Y' and use real ownership polygons ([fa49e00](https://github.com/marianogappa/screpdb/commit/fa49e008ca217a4dc134d049327dd02d56449e30))
* erase-data / --clean now actually drops tables ([f41a5c3](https://github.com/marianogappa/screpdb/commit/f41a5c380b847fa2b662348241a3304b3547ef3f))
* faster stale-replays hint tooltip + inline Dismiss button ([7962517](https://github.com/marianogappa/screpdb/commit/7962517bfca7e20e1fff338fbeecda03547d1e5d))
* filter same-team players from drop/attack/scout/nuke events ([8dc02f0](https://github.com/marianogappa/screpdb/commit/8dc02f0c175b2e918a2c7886e96f784a3b94bf5b))
* game-report polish — taller Units timeline, BO icons, scoped overlay redraw, summary-row reshape ([c907fdd](https://github.com/marianogappa/screpdb/commit/c907fdd5c464583ba95b616bffc808b7eb259b50))
* keep ingest WS alive while modal is closed so games-list polling works ([ef685e5](https://github.com/marianogappa/screpdb/commit/ef685e5632e069b0cd08c36dfee5895ecb8ee638))
* stamp analyzer_algorithm_version on every replay; tooltip stays put ([b51226b](https://github.com/marianogappa/screpdb/commit/b51226b542d0fcca90a0f7a68fb6be1680994c2b))
* tighten game-report phases, Units timeline sizing, no-team warnings ([6b97bf8](https://github.com/marianogappa/screpdb/commit/6b97bf89665a0b5a80e82348f7ca58d6425a234c))

## [0.17.1](https://github.com/marianogappa/screpdb/compare/v0.17.0...v0.17.1) (2026-04-22)


### Bug Fixes

* harden release artifact upload checks ([662db86](https://github.com/marianogappa/screpdb/commit/662db860c47bdf336d06330c8cf8bb819f92b715))
* harden release artifact upload checks ([817a871](https://github.com/marianogappa/screpdb/commit/817a87196fc1c2136838eb80c6fe6147d71fea2c))

## [0.17.0](https://github.com/marianogappa/screpdb/compare/v0.16.0...v0.17.0) (2026-04-22)


### Features

* Implement aliases feature. ([b192b9c](https://github.com/marianogappa/screpdb/commit/b192b9c1ad2d8b2bbc5bc3a38bbafdc90e3922eb))
* Implement aliases feature. ([c65f0ad](https://github.com/marianogappa/screpdb/commit/c65f0ad2c29f70bfcf27ba12aff77475c5dd44e3))
* Implement dashboard revamp. ([3989567](https://github.com/marianogappa/screpdb/commit/39895675674b8777c1527dc96abc7618f018e80e))
* Implement dashboard revamp. ([a59938b](https://github.com/marianogappa/screpdb/commit/a59938b96d8be6313099f5a1b3784c0d8407ad34))
* Implement See Replay backend endpoint. ([69d96a5](https://github.com/marianogappa/screpdb/commit/69d96a5cef469e73c4e456b9aee67488c198713b))
* Implement See Replay backend endpoint. ([fc7a07a](https://github.com/marianogappa/screpdb/commit/fc7a07ad333c85a9c38846266782fb40241d0f49))
* Implement significant dashboard improvements. ([d2465a1](https://github.com/marianogappa/screpdb/commit/d2465a107db1d295364239f91a111a02fba907ce))
* Implement significant Game Event improvements. ([9851881](https://github.com/marianogappa/screpdb/commit/98518819011dc3e7ca23e8403c76d9582e6f9b9f))
* Implements pattern orchestrator game events logic. ([594f191](https://github.com/marianogappa/screpdb/commit/594f191c2b27137c543c95fbbc181360e9038906))
* Implements pattern orchestrator game events logic. ([79230d2](https://github.com/marianogappa/screpdb/commit/79230d28111c15e60034fcd3edd77caf086a49fd))
* Player report improvements. ([2a726dc](https://github.com/marianogappa/screpdb/commit/2a726dcbd16ba8db544ec3898447f959678c327e))
* Significantly improve Game Events report. ([c2cdd00](https://github.com/marianogappa/screpdb/commit/c2cdd0085397b13225f84bdce66bdd832ec84c51))
* Support OpenAI, Gemini & Anthropic as LLM vendors. ([3506bf4](https://github.com/marianogappa/screpdb/commit/3506bf48c193acd7a2b7d02cd32ea4b3a24fb927))
* Support OpenAI, Gemini & Anthropic as LLM vendors. ([7e5a89b](https://github.com/marianogappa/screpdb/commit/7e5a89beee06ee167fe7250c9cb664623f056e41))
* UI improvements ([b6707f5](https://github.com/marianogappa/screpdb/commit/b6707f50803527c733f6b4f7a0a2d5a0c8d3a0c5))
* Upgrade map analysis. Fix schema issue. ([84b98b5](https://github.com/marianogappa/screpdb/commit/84b98b50b543b78b7bcfe5c588e76cc0d17a798f))
* Various improvements to game reports. ([1f22998](https://github.com/marianogappa/screpdb/commit/1f22998460c31ad4ea6d1e5b897d6ab1c3edcbf9))


### Bug Fixes

* added strategyOneDriveUser() to handle Replays inside OneDrive folder ([62aca55](https://github.com/marianogappa/screpdb/commit/62aca5528e6eccbca96e79df34300c6d18e4d8a9))
* adding handler path for Users on Windows11 who have their Replays in OneDrive folder ([ec58503](https://github.com/marianogappa/screpdb/commit/ec585031dc79f0e85f536524c6ef2e69b4c9d634))
* Chat commands misassigned. Better command assignment strategy. ([d52638c](https://github.com/marianogappa/screpdb/commit/d52638cceedb34826f3f743545a365977b5f6edf))
* Chat commands misassigned. Better command assignment stratgy. ([5b0891d](https://github.com/marianogappa/screpdb/commit/5b0891de5f0e4297ce4fa77e91223f877b369ef1))
* Fix dashboard slowness, post-load widgets in parallel. ([25c9eb7](https://github.com/marianogappa/screpdb/commit/25c9eb7bdc5993ebca08cb8853f666259db1c19f))
* Fix dashboard slowness, post-load widgets in parallel. ([8e03873](https://github.com/marianogappa/screpdb/commit/8e038734cf0878ad709aa09f01acbbffccc6f66f))
* Fix Gemini requests. ([81aef9b](https://github.com/marianogappa/screpdb/commit/81aef9b110d9483ca939ae99d7593332421f740f))
* Fix Gemini requests. ([0194fc3](https://github.com/marianogappa/screpdb/commit/0194fc3006f096439492dc6f1ddbd195aad7e845))
* make map image sync resilient in CI. ([b2e8075](https://github.com/marianogappa/screpdb/commit/b2e8075e3b97bcda3f904fa4fce689ff86411481))

## [0.16.0](https://github.com/marianogappa/screpdb/compare/v0.15.1...v0.16.0) (2026-02-13)


### Features

* Implement built-in frontend. ([a0626f4](https://github.com/marianogappa/screpdb/commit/a0626f4699b9c9b31c7e3ac913466b39953b983b))
* Implement built-in frontend. ([537bd50](https://github.com/marianogappa/screpdb/commit/537bd50bbe7e50294ac702684d755775d4ab19d5))
* Implement dashboard replay filtering. ([7dcfb38](https://github.com/marianogappa/screpdb/commit/7dcfb3816d559692a22fe07d167b5d9886f63ed7))
* Implement dashboard replay filtering. ([7d423bd](https://github.com/marianogappa/screpdb/commit/7d423bd1fa4060301e9ef6cf206c1e1a82112840))

## [0.15.1](https://github.com/marianogappa/screpdb/compare/v0.15.0...v0.15.1) (2026-02-12)


### Bug Fixes

* Implement performance improvements for SQLite ingestion. ([b2235e3](https://github.com/marianogappa/screpdb/commit/b2235e32d196a81a5498b9bdfb21bf334646209c))
* Implement performance improvements for SQLite ingestion. ([a0e5405](https://github.com/marianogappa/screpdb/commit/a0e5405966a66dfea81d781a2ef1d3a2a5e1fdb9))

## [0.15.0](https://github.com/marianogappa/screpdb/compare/v0.14.2...v0.15.0) (2026-02-11)


### Features

* **clean:** separated --clean from --clean-dashboard, now --clean-dashboard only cleans dashboards and --clean only cleans everything but keeps dashboards ([afe5881](https://github.com/marianogappa/screpdb/commit/afe5881c19264903119de6268bd52e5c1d2ea3ce))
* Default to dashboard command. Trigger ingest via UI. ([04f9ac6](https://github.com/marianogappa/screpdb/commit/04f9ac669c9153a2bb71ea1a9034fdf26c89a8a2))
* Default to dashboard command. Trigger ingest via UI. ([629c1cd](https://github.com/marianogappa/screpdb/commit/629c1cdccc15c878c641fd3850a48b3832d80be0))
* Remove color and TableColumns configs. ([30347b0](https://github.com/marianogappa/screpdb/commit/30347b0483b610b283ae692c6c0b30f8ad467bb6))
* Remove colouring configuration. ([385d9b8](https://github.com/marianogappa/screpdb/commit/385d9b89679bcf1ec43dcb4d1fefe33770c60fa9))
* separated --clean from --clean-dashboard ([62e636a](https://github.com/marianogappa/screpdb/commit/62e636ac2f60b499c946b5ee676649bba01e2dd6))
* Use SQLite as database layer. ([e78a65e](https://github.com/marianogappa/screpdb/commit/e78a65e0aae90c02b70a444e481fbc3d660efa8b))
* Use SQLite as database layer. ([8446810](https://github.com/marianogappa/screpdb/commit/84468109400ca6d484431612e459d0ebb9f7a5bf))


### Bug Fixes

* Add axis labels on charts. ([fee88b2](https://github.com/marianogappa/screpdb/commit/fee88b201c5bb23b4afd46170484a5195c079c53))
* Add axis labels on chorts. ([a82f760](https://github.com/marianogappa/screpdb/commit/a82f760568fdb2980356a8eca2ef6484c7901176))
* Separate concerns and remove unuseful comments ([274421c](https://github.com/marianogappa/screpdb/commit/274421c8ea43f0ac7f83d34d06aa7439641bdac5))

## [0.14.2](https://github.com/marianogappa/screpdb/compare/v0.14.1...v0.14.2) (2026-01-04)


### Bug Fixes

* Remember chosen variable values. Fix histogram charts. ([5bf0c89](https://github.com/marianogappa/screpdb/commit/5bf0c89bdbc6c2e7475d34a890b89329cca5b768))

## [0.14.1](https://github.com/marianogappa/screpdb/compare/v0.14.0...v0.14.1) (2026-01-01)


### Bug Fixes

* Make empty commit to trigger release. ([447d26b](https://github.com/marianogappa/screpdb/commit/447d26bfb6767fdc1c2a66295899736f8c3073cb))
* Make empty commit to trigger release. ([5c0941f](https://github.com/marianogappa/screpdb/commit/5c0941f9e8b533f06bee23715d1f9c8755fa94a3))

## [0.14.0](https://github.com/marianogappa/screpdb/compare/v0.13.4...v0.14.0) (2026-01-01)


### Features

* Add seconds_from_game_start to commands. ([055b1c5](https://github.com/marianogappa/screpdb/commit/055b1c52362b4a16727b987067c545c6fb9e7757))
* Add seconds_from_game_start to commands. ([4263854](https://github.com/marianogappa/screpdb/commit/4263854fbde6ac1165c6b850be517a94d52e4674))

## [0.13.4](https://github.com/marianogappa/screpdb/compare/v0.13.3...v0.13.4) (2025-11-26)


### Bug Fixes

* Revert "fix: Build binaries for important os/archs." ([d10f607](https://github.com/marianogappa/screpdb/commit/d10f60780bab895160b57f46e7e1f98ecba574ca))

## [0.13.3](https://github.com/marianogappa/screpdb/compare/v0.13.2...v0.13.3) (2025-11-26)


### Bug Fixes

* Build binaries for important os/archs. ([295ab3d](https://github.com/marianogappa/screpdb/commit/295ab3d7f6fc23671f54559521242df0e20481c5))

## [0.13.2](https://github.com/marianogappa/screpdb/compare/v0.13.1...v0.13.2) (2025-11-26)


### Bug Fixes

* Address all deprecations on GoReleaser job. ([d719810](https://github.com/marianogappa/screpdb/commit/d719810c533eea5e5ba31e3125718ebc5d83ff7c))

## [0.13.1](https://github.com/marianogappa/screpdb/compare/v0.13.0...v0.13.1) (2025-11-26)


### Bug Fixes

* Fix checksum violation bug ([6e6fa41](https://github.com/marianogappa/screpdb/commit/6e6fa41ff23cf7540d0bf971e8d866cd7bdeb496))
* Fixes checksum-related unique key violation. ([b0ac4f4](https://github.com/marianogappa/screpdb/commit/b0ac4f476be8e85bbfbb22df19f66b53e18ee39b))

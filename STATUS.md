# What entity does

Status as of 2026-12-25: **the AI core runs, all 178 vanilla goals are built** (BDS lists 7 more names it no longer runs),
entity definitions load and run their events, a mob's goals are built from its definition, its sensors and timers fire
its events, and its own state (age, breeding, taming, anger, healing, despawning, interactions, riding, transforming,
breathing, burning, leashing, attack cooldowns, floating, pushing and rail sensing, timers, teleporting, trails, area
attacks, genetics, the warden's anger and the rest, plus the attribute, equipment, physics, item and trading settings it
hands the engine) runs, ported from BDS 1.26.52 and 1.26.60. Every component in Mojang's vanilla entity files is read.
`netsync` sends a mob's packets the way BDS 1.26.60 does, with the engine deciding who sees what.

2026-12-25: `physics.Depenetration` is an actor's depenetration state on its own, with `Move` for things that are no mob
(lit TNT, falling blocks) to move through block boxes as BDS does, pushed out of a block they are less than a block deep
in the shortest way, sideways too; a mob's body keeps its state in the same type.

2026-12-23: component, attribute, event, family and field names are constants (`componentname`, `attribute`,
`eventname`, `family`, `filtername`, `jsonkey`) that an engine can use too. A biome filter now takes `=` as an operator, as every
other filter does.

2026-12-21: the pathfinder and all seven navigation types were compared with BDS 1.26.70: the code is the same as in
1.26.60. `path.Settings.HurtOverride` is now asked per block and position, so an engine can answer from the mob's damage
sensor, as BDS does (a fox paths past sweet berry bushes).

2026-12-21: honey and slime slow a mob whose middle is past the block's edge too: the block stood on is the highest one
under its whole box (`physics.Body.StandingOn`), as BDS 1.26.70, not the one under its middle.

2026-12-21: the `ball` push of `minecraft:pushable_by_entity` (the sulfur cube's kick) goes by how far the pusher moved
in its last tick (`PushWorld.Moved`), as BDS 1.26.70, not by its velocity, which a server does not know for a player.

2026-12-14: new `attribute` package: an actor attribute as BDS keeps it (default range, base, live range, value,
modifiers with UUIDs on the minimum, maximum or value, applied add, multiply base, multiply total then cap) and BDS's
load rules for a saved one. Helix's mobs and players use it.
`NameUUID` makes BDS's MD5 name UUID (version 3, its own half order), used for the armour knockback modifiers.

2026-12-10: `minecraft:shooter` without a `sound` plays the shoot level sound event when it fires, as BDS
1.26.60's default.

2026-12-10: `minecraft:ageable` pauses and resumes growth as BDS 1.26.60: a growing baby tries
`pause_growth_items` before its feed items, a paused one `reset_growth_items`; both restart its time as a baby and
fire `on_pause_growth` / `on_reset_growth`, a paused baby does not age, and feeding still moves its age.

2026-12-10: `minecraft:vertical_movement_action` raises actor flag 125 (can use vertical movement action), as BDS
does, so a harnessed happy ghast's rider can fly it up.

2026-12-27: `random_look_around` looks in any direction again when the definition gives no angles, as BDS
1.26.70 does; only `random_look_around_and_sit` stays within ±30° of the body. (2026-12-07 had both at ±30°.)

2026-12-27: `move_to_land` keeps going until the mob is out of the water; turtles hardly left pools.

2026-12-02: `definition.Instance.Init` tells how an actor came to be, so an engine can set the home of a
spawned or born mob.

2026-12-02: piglins. `admire_item` and `barter` run from the definition (`Items.StartAdmiring`, `StartBarter`),
`celebrate_hunt` starts with its special roll, a re-added component group restarts its components, `angry` filters run
on the target, the engine can tick `angry` after goals, and `ranged_attack` lowers the crossbow after its last shot.
`barter` holds move and look, so it waits for `admire_item`. `Goals.Update` keeps the goals of unchanged components
running through a component group change.
Not done: a removed group's component that another group still provides is not restarted. A removed
goal is still stopped first, which BDS's removal does not do.

2026-12-01: goal triggers run with their filters and target (a block target for move_to_block and go_home),
`block_sensor` takes any of its sources, `grows_crop` runs through `state.CropGrower`, and go_home fires on_failed
when the mob has no home, matching BDS (bees). `angry` alerts friends through `state.Env.Alert` when the engine
sets it, so an engine that only sees other mobs as views while one ticks can anger them later.

2026-11-29: `Items` can be a read-only view of another mob (`Items.Hands`, Body nil), so an engine can give
share_items another mob's shareables from a copy taken before the think phase.

2026-11-29: `economy_trade_table` now has BDS's defaults (`state.DefaultEconomyTradeTable`: hero demand
discount -4, nearby cured discount -20 down to -200, trade screen shown), which the cured discounts read.

2026-11-29: transformation's block assist now counts up to `block_radius` blocks when `block_max` is 0 or
missing, as BDS. Before, a zombie villager's cure ignored nearby beds and iron bars.

2026-11-29: `minecraft:apply_knockback_rules` reads `check_if_target_is_immersed_in_water`, and a preset's missing
values take BDS's defaults (power 0.4 both ways, vertical cap 0.4, slowdown scale 0.5; `state.DefaultKnockbackPreset`).

2026-11-29: zombies, husks, drowned, zombie villagers and vindicators break doors.
`nav.DoorBreaking` runs `minecraft:annotation.break_door` as BDS's system does: while the mob is stuck on a
door node it cracks the door, and after the break time of bumping into it breaks it. `break_time` now defaults to
12 seconds and `min_difficulty` to hard, as in BDS.

2026-11-29: mobs no longer look up when they look around. As in BDS, random_look_around aims at a
point one block away at the mob's head attach point, and look_at_player / look_at_entity aim at the target's head
attach point; both used the eyes, so a mob whose look control measures from its feet (zombies, skeletons...) turned
its head steeply up.

2026-11-26: swimming mobs no longer drift up out of the water. BDS's sway and generic swimming controls add their
0.02 lift only when liquid gravity would pull the mob (both its middle top and bottom out of solid water, or a sinking
navigation), now `physics.Body.LiquidPulls`, which hosts pass as `move.Body.InWater`; `move.Body.Eye` is documented as
the head attach point the swimming controls aim the look from.

2026-11-26: walking navigation's path update and wanted position were compared with BDS 1.26.60 and match, except
that the corner-cutting check for swimmers and fliers is as high as the mob's height rounded down plus one, not
rounded up (fixed). `physics.Body.MovementSpeed` is now documented as BDS's speed setting, which a host fills from
the move control's chosen speed rather than the movement attribute.

2026-11-25: the pathfinder's node classification and box check were compared line by line with BDS 1.26.60 and match,
except that BDS sizes the hurt-block search around a node by the mob's width rounded up, not its height, and that
only honey stops a step up from the block below (both fixed). The neighbour, step-up, drop and water node code match.
Navigation components now keep `blocks_to_avoid` (`Navigation.BlocksToAvoid`) for the engine to match into the
pathfinder's `Avoid`.

2026-11-15: ports can now be checked against BDS itself. `physics/oracle_test.go` reads a file from the private
BDS component oracle (BDS's own functions run on generated inputs) and requires the same answer bit for bit; collision
`clip` matches BDS 1.26.60 on 300,000 cases. The test skips when no oracle file is given.
`physics/oracle_after_test.go` does the same for a ground mob's after-move systems (gravity choice, apply gravity,
vertical drag, friction), called through BDS's own system objects on a live cow: all four match on 200,000 cases.
The oracle found three friction differences, now fixed: a tiny velocity zeroed by friction keeps its sign (-0), legacy
friction multiplies as 0.91 x (friction x modifier), and a new `Body.VerticalFriction` input also slows y (when BDS
sets that flag is not yet found, so it stays off).

## What works

- **Goals:** `goal` runs a mob's goals the way the BDS goal selector does (priorities, control
  flags, the target pass and the normal pass, NoAI).
- **Pathfinding:** `path` is the BDS pathfinder for walking and swimming mobs: A* search, node
  classification and costs.
- **Navigation:** `nav` has all seven navigation types (walk, float, generic, climb, swim, fly and
  hover): following a path, shortcuts, doors, sun avoidance, the stuck checks and fly gravity.
- **Movement:** `move` has the move controls (`minecraft:movement.*`); `physics` moves mobs like the
  BDS movement pipeline: travel types and speeds, swept box collision with depenetration and
  auto-step, gravity, drag, friction, climbing, jumping, swimming and floating, and the
  inside rules of honey and bubble columns (BDS 1.26.70 pushes, `physics.BubblePush`).
- **Behaviours:** `behavior` has all 178 goals: strolling, swimming, flying and hovering, panic, tempt,
  following, looking, breeding, avoiding, every common target goal, melee, ranged and charge
  attacks, and the mob-specific ones (squid, slime, creeper, ravager, breeze, goat, fox, phantom,
  nautilus, cat, the warden, frog, strider, panda, axolotl, wolf, turtle, silverfish, guardian, vex, allay, cat gifts, the copper golem, the wither and the ender dragon),
  the spell goals (summon_entity, send_event), and the
  villager and village goals (sleep, work, mingle, farming, hiding, trading, celebrating).
- **Definitions:** `definition` loads Mojang's entity files and runs them like BDS 1.26.60: the
  stack of component groups events add and remove, events (filters, randomize, sequence,
  first_valid, triggers, responses), filter groups and their operators, and entity properties
  with `set_property`.
- **Components:** `component` turns a mob's components into its goals the way BDS 1.26.60 does
  when its groups change: each `minecraft:behavior.*` becomes a goal with its JSON `priority` and
  `control_flags`, in the order the definition added them, and the old goals are dropped (running
  non-target goals are stopped first). It also reads the navigation and movement components. Every
  component name maps to a factory in a `Registry` that servers can change, `minecraft:` names
  included. Sounds, damage causes, filter tests, item and block descriptors and Molang go to the
  engine through a `Resolver`.
- **Sensors:** `sensor` runs `minecraft:timer`, `scheduler`, `environment_sensor`,
  `entity_sensor`, `target_nearby_sensor` and `damage_sensor`, which decide when the mob's events
  fire, and holds the `on_*` event components (`on_hurt`, `on_target_acquired` and the rest) for
  the engine or a goal to fire. The damage sensor decides whether damage is dealt and by how much;
  the damage itself is the engine's. `component.Sensors` reads them from the definition.
- **Mob state:** `state` runs `minecraft:ageable`, `breedable` (with `offspring`), `tameable`,
  `tamemount`, `angry`, `healable` and `despawn`, and raises the flags of the flag components
  (`is_baby`, `is_tamed`, `is_saddled` and the rest). It decides when a baby grows up, when a mob
  falls in love and which babies a mating makes, whether a taming try works, when anger ends and
  who else gets angry, what an item heals, and when a mob despawns. The engine owns the items,
  the player's hand, making the baby and the packets. `component.States` reads them from the
  definition.
- **Interactions and conditions:** `state` also runs `minecraft:interact` (which interaction a
  player gets, its cooldowns and `on_interact`), `giveable`, `nameable`, `rideable` (who may ride
  and be pulled in), `addrider`, `transformation` (the delay and block assist; the engine makes the
  new entity), `hurt_on_condition`, `breathable` (air supply, drowning and suffocation) and
  `burns_in_daylight`. Item work, riding itself and the blocks around the mob are the engine's.
- **Everything else:** `state` also runs `damage_over_time`, `drying_out_timer`, `instant_despawn`,
  `peek`, `ambient_sound_interval`, `heartbeat`, `bribeable`'s cooldown, `celebrate_hunt`, `explode`'s
  fuse, `teleport`, `trail`, `group_size`, `home`, `inside_block_notifier`, `area_attack`,
  `mob_effect`, `spawn_entity`, `block_sensor`, `combat_regeneration`, `trusting`, `genetics`,
  `anger_level`, `ravager_blocked` and `spell_effects`; writes the actor data of `variant`,
  `mark_variant`, `skin_id`, `color` and `color2`; reads `type_family`, `preferred_path`,
  `annotation.break_door`, `shareables` and the marker components; and reads the components whose
  work is the engine's (loot, inventory, trade tables, shooter, boostable, dash and the other rider
  controls, knockback rules, dweller, flocking, looked_at and the rest) into settings for it.
  Projectiles, NPCs, network bandwidth and the player's own values go to the engine as written.
- **Spawning:** `spawn` is the BDS natural spawner: the per-chunk tick, floor search, population
  caps, spawn rules (biome filters, herds, permutes, delays, density) and each mob class's own
  spawn check; structure spawn areas (fortress, swamp hut, monument, outpost: `areas.go`,
  read from BDS 1.21.3, numbers not found in 1.26.70; the captain's cap counts every pillager,
  unverified).
- **Entity packets:** `netsync` has BDS 1.26.60's network rules as functions (rotation bytes,
  the significance check, the MoveActorDelta header, the distance throttle, the 57-chunk view
  area), builders for every entity packet, and an optional `Sync` that keeps what each player last
  saw and writes one batch per player per tick in BDS's order. The engine decides who sees which
  entity, when it moved and which sounds play; every vanilla behaviour is an option it can turn
  off. The throttle matches all 4,764 unforced sends of a live BDS run.

## What is left

- **Component logic still missing:** flocking's steering and the
  1.26.60 versions of most of the last batch's systems (their logic is from BDS 1.21.3). The mob
  state logic is from BDS 1.21.3, like the sensors' tick logic: ageable's
  `pause_growth_items`, `reset_growth_items` and feeding, angry's `broadcast_anger_when_dying`,
  and offspring mutations and colours are read but not run. What `interact`, `giveable` and
  `rideable` do once picked is a BDS callback that was not read. Some goal JSON members that only a few goals use are not
  read yet and keep their BDS defaults. The sensors' tick logic is from BDS 1.21.3, not yet
  checked against 1.26.60.
- **Definition gaps:** the engine answers every filter test and runs every response except
  `set_property`; legacy filter members and the component order of equal-priority goals after
  group changes are not ported.
- **Entity packets:** players seeing players (AddPlayer), MoveActorDelta's Ticks value, the
  MobEquipment slot fields, the high bits of MoveActorAbsolute's flags, one per-entity value that
  makes BDS skip the throttle, and reading `conditional_bandwidth_optimization`'s conditional
  values. Not yet checked against BDS packet by packet in a capture.
- **Physics:** vehicles and gliding. The engine works out the push of a water current
  (`Body.UpdateLiquid` gives it the boxes to look in).
- **Spawning:** phantoms, the zombie special case and the delay filter's
  first value. BDS's two random streams are one `Rand` here, and the Guardian sky check uses sky
  light.
- **Small gaps in built goals:** the panic start component, the float rider component,
  hurt_by_target's alert_same_type and breed's stop details. Block lists match by block name only,
  not by states or tags. Small differences from BDS are logged and fixed in one refinement pass at
  the end.
- **1.26.60 check:** a scan of every goal's code against 1.26.52 found panic changed (it keeps
  running while the hurt still counts and picks a new spot when its path ends) and vanilla moved
  ranged_attack to its `attack_range`/`attack_interval` objects; both are in. 1.26.60 also added a
  sound event and moved "undefined" from 614 to 615, which every goal's "no sound" now uses. The scan compares
  constants, strings and calls, not every line, so a small change can still be missed.
- **Being tested in game, one mob at a time.** Helix runs its mobs on this library
  and each mob is compared with BDS in turn; most mobs still have to be gone through.
- **The API is not stable yet.** Names and behaviour may still change between commits.

## Every part

| Part | State |
|---|---|
| Goal selector | ✅ done |
| Pathfinding (walk, swim) | ✅ done |
| Navigation (all seven types) | ✅ done |
| Move controls, physics | 🟡 done except vehicles and gliding |
| Wandering: random_stroll, random_swim, random_fly, random_breach, random_hover, float_wander, swim_idle, swim_wander, random_look_around (and _and_sit), random_sitting | ✅ written from BDS |
| Following: follow_owner, follow_parent, follow_mob, teleport_to_owner, tempt, mount_pathing | ✅ written from BDS (tempt makes a following mob persistent, as BDS) |
| Looking: look_at_player, look_at_entity, look_at_target, look_at_trading_player | ✅ written from BDS |
| Survival: panic, float, swim_up_for_breath, flee_sun, restrict_sun, avoid_mob_type, avoid_block, run_around_like_crazy | 🟡 written from BDS; panic and float miss one component each |
| Moving to places: move_to_water, _lava, _liquid, _land, _block, _random_block, move_towards_target, move_towards_home/dwelling_restriction, stomp_turtle_egg | ✅ written from BDS |
| Breeding, sitting, timers: breed, stay_while_sitting, timer_flag_1 to 3 | 🟡 written from BDS; breed's stop details left |
| Targeting: nearest_attackable_target, nearest_prioritized_attackable_target, hurt_by_target, owner_hurt_by_target, owner_hurt_target, defend_trusted_target, defend_village_target, target_when_pushed | 🟡 written from BDS; hurt_by_target's alert_same_type left |
| Attacks: melee_attack, melee_box_attack, leap_at_target, ranged_attack, delayed_attack, stomp_attack, charge_attack, hold_ground, swell | ✅ written from BDS |
| Mob attacks: ocelotattack, fire_at_target, jump_around_target, move_around_target, aquatic_charge_attack, ram_attack, stalk_and_pounce_on_target, knockback_roar, swoop_attack, circle_around_anchor | ✅ written from BDS |
| Squid and slime goals (9) | ✅ written from BDS |
| Warden: emerge, dig, roar, sniff, investigate_suspicious_location, sonic_boom | ✅ written from BDS |
| Frog and strider: croak, rise_to_liquid_level | ✅ written from BDS |
| Panda, fox, axolotl, wolf, cat: lay_down, scared, sneeze, nap, find_cover, play_dead, beg, ocelot_sit_on_block | ✅ written from BDS (find_cover reads cooldown_time, 2026-12-19) |
| Items: pickup_items, equip_item, share_items, admire_item, barter, charge_held_item, drink_milk, drink_potion, eat_carried_item, snacking | 🟡 written from BDS, with the shareables, admire_item, barter and equip_item rules (`Items`); the inventory (`Container`), item data (stack sizes, damage, armor slots, recipes) and food use come from the engine |
| Roll, lay_egg, jump_to_block, silverfish_merge_with_stone, silverfish_wake_up_friends | ✅ written from BDS |
| Villagers and villages: move_to_poi, sleep, work, work_composter, mingle, hide, move_to_village, stroll_towards_village, move_through_village, explore_outskirts, move_indoors, move_outdoors, go_home, harvest_farm_block, fertilize_farm_block, raid_garden, inspect_bookshelf, celebrate, celebrate_survive, offer_flower, take_flower, trade_interest, trade_with_player | 🟡 written from BDS; POIs, villages, crops, items and trades come from the engine; trade_interest's item cycling and some defaults are simplified |
| Caravans, leaders, hovering: follow_caravan, follow_target_leader, hover, float_tempt | ✅ written from BDS 1.26.60 |
| Spells, guardian, vex, play: summon_entity, send_event, guardian_attack, vex_copy_owner_target, vex_random_move, play | ✅ written from BDS 1.26.60 |
| The allay: stay_near_noteblock, go_and_give_items_to_noteblock, go_and_give_items_to_owner | ✅ written from BDS 1.26.60 |
| drop_item_for, transport_items (moving items is the engine's, through hooks) | ✅ written from BDS 1.26.60 |
| use_kinetic_weapon, wither_random_attack_pos_goal, wither_target_highest_damage (the weapon, dash state and damage tally are the engine's, through hooks) | ✅ written from BDS 1.26.60 |
| The ender dragon: dragonholdingpattern, dragontakeoff, dragonlanding, dragonscanning, dragonflaming, dragonchargeplayer, dragonstrafeplayer, dragondeath (the node graph, path search, crystals and flight state are the engine's, through hooks) | ✅ written from BDS 1.26.60 |
| Natural spawning | 🟡 written from BDS; structure lists, phantoms and a few special cases left |
| Entity definitions: groups, events, filters, properties | ✅ written from BDS 1.26.60 |
| Building goals, navigation and movement from a definition | 🟡 written from BDS 1.26.60; some rarely used goal members keep their defaults |
| Sensors and timers: timer, scheduler, environment_sensor, entity_sensor, target_nearby_sensor, damage_sensor, on_* events | 🟡 defaults from BDS 1.26.60, tick logic from 1.21.3 |
| Mob state: ageable, breedable, offspring, tameable, tamemount, angry, healable, despawn, flag components | 🟡 defaults from BDS 1.26.60 where they decompile, logic from 1.21.3 |
| Interactions and conditions: interact, giveable, nameable, rideable, addrider, transformation, hurt_on_condition, breathable, burns_in_daylight | 🟡 defaults from BDS 1.26.60 where they decompile, logic from 1.21.3 |
| Leash, attributes and equipment: leashable (1.26.60 presets), leashable_to, the attribute components, attack, equipment, equippable, experience_reward, scale, attack_cooldown | 🟡 defaults from BDS 1.26.60 where found, logic from 1.21.3 |
| Physics-style components: physics, collision_box, custom_hit_test, pushable / pushable_by_entity (1.26.60 presets) / pushable_by_block, buoyant, rail_movement, rail_sensor, friction_modifier, air_drag_modifier, bounciness, water_movement, variable_max_auto_step, jump.static, jump.dynamic, block_movement_slowdown_immunity and the marker components (can_climb, can_fly, uses_legacy_friction, ...) | 🟡 pushing (all five push modes) and buoyancy (waves and bobbing) from BDS 1.26.60, rail sensor from 1.21.3; jump.dynamic feeds the hop control |
| Entity packets: movement, throttle, view, spawn, equipment, data, events | 🟡 written from BDS 1.26.60; AddPlayer and a few field values left |

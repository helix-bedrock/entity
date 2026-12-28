// Package componentname names the components of Minecraft's entity files, such as Ageable for
// "minecraft:ageable". It imports nothing, so every package can use it.
package componentname

// The components of entity files, by their identifier.
const (
	// AddRider is the "minecraft:addrider" component.
	AddRider = "minecraft:addrider"
	// AdmireItem is the "minecraft:admire_item" component.
	AdmireItem = "minecraft:admire_item"
	// Ageable is the "minecraft:ageable" component.
	Ageable = "minecraft:ageable"
	// AirDragModifier is the "minecraft:air_drag_modifier" component.
	AirDragModifier = "minecraft:air_drag_modifier"
	// AmbientSoundInterval is the "minecraft:ambient_sound_interval" component.
	AmbientSoundInterval = "minecraft:ambient_sound_interval"
	// AngerLevel is the "minecraft:anger_level" component.
	AngerLevel = "minecraft:anger_level"
	// Angry is the "minecraft:angry" component.
	Angry = "minecraft:angry"
	// AnnotationBreakDoor is the "minecraft:annotation.break_door" component.
	AnnotationBreakDoor = "minecraft:annotation.break_door"
	// AnnotationOpenDoor is the "minecraft:annotation.open_door" component.
	AnnotationOpenDoor = "minecraft:annotation.open_door"
	// ApplyKnockbackRules is the "minecraft:apply_knockback_rules" component.
	ApplyKnockbackRules = "minecraft:apply_knockback_rules"
	// AreaAttack is the "minecraft:area_attack" component.
	AreaAttack = "minecraft:area_attack"
	// Attack is the "minecraft:attack" component.
	Attack = "minecraft:attack"
	// AttackCooldown is the "minecraft:attack_cooldown" component.
	AttackCooldown = "minecraft:attack_cooldown"
	// Balloonable is the "minecraft:balloonable" component.
	Balloonable = "minecraft:balloonable"
	// Barter is the "minecraft:barter" component.
	Barter = "minecraft:barter"
	// BehaviorAdmireItem is the "minecraft:behavior.admire_item" component.
	BehaviorAdmireItem = "minecraft:behavior.admire_item"
	// BehaviorAquaticChargeAttack is the "minecraft:behavior.aquatic_charge_attack" component.
	BehaviorAquaticChargeAttack = "minecraft:behavior.aquatic_charge_attack"
	// BehaviorAvoidBlock is the "minecraft:behavior.avoid_block" component.
	BehaviorAvoidBlock = "minecraft:behavior.avoid_block"
	// BehaviorAvoidMobType is the "minecraft:behavior.avoid_mob_type" component.
	BehaviorAvoidMobType = "minecraft:behavior.avoid_mob_type"
	// BehaviorBarter is the "minecraft:behavior.barter" component.
	BehaviorBarter = "minecraft:behavior.barter"
	// BehaviorBeg is the "minecraft:behavior.beg" component.
	BehaviorBeg = "minecraft:behavior.beg"
	// BehaviorBreakDoor is the "minecraft:behavior.break_door" component.
	BehaviorBreakDoor = "minecraft:behavior.break_door"
	// BehaviorBreed is the "minecraft:behavior.breed" component.
	BehaviorBreed = "minecraft:behavior.breed"
	// BehaviorCelebrate is the "minecraft:behavior.celebrate" component.
	BehaviorCelebrate = "minecraft:behavior.celebrate"
	// BehaviorCelebrateSurvive is the "minecraft:behavior.celebrate_survive" component.
	BehaviorCelebrateSurvive = "minecraft:behavior.celebrate_survive"
	// BehaviorChargeAttack is the "minecraft:behavior.charge_attack" component.
	BehaviorChargeAttack = "minecraft:behavior.charge_attack"
	// BehaviorChargeHeldItem is the "minecraft:behavior.charge_held_item" component.
	BehaviorChargeHeldItem = "minecraft:behavior.charge_held_item"
	// BehaviorCircleAroundAnchor is the "minecraft:behavior.circle_around_anchor" component.
	BehaviorCircleAroundAnchor = "minecraft:behavior.circle_around_anchor"
	// BehaviorControlledByPlayer is the "minecraft:behavior.controlled_by_player" component.
	BehaviorControlledByPlayer = "minecraft:behavior.controlled_by_player"
	// BehaviorCroak is the "minecraft:behavior.croak" component.
	BehaviorCroak = "minecraft:behavior.croak"
	// BehaviorDefendTrustedTarget is the "minecraft:behavior.defend_trusted_target" component.
	BehaviorDefendTrustedTarget = "minecraft:behavior.defend_trusted_target"
	// BehaviorDefendVillageTarget is the "minecraft:behavior.defend_village_target" component.
	BehaviorDefendVillageTarget = "minecraft:behavior.defend_village_target"
	// BehaviorDelayedAttack is the "minecraft:behavior.delayed_attack" component.
	BehaviorDelayedAttack = "minecraft:behavior.delayed_attack"
	// BehaviorDig is the "minecraft:behavior.dig" component.
	BehaviorDig = "minecraft:behavior.dig"
	// BehaviorDoorInteract is the "minecraft:behavior.door_interact" component.
	BehaviorDoorInteract = "minecraft:behavior.door_interact"
	// BehaviorDragonChargePlayer is the "minecraft:behavior.dragonchargeplayer" component.
	BehaviorDragonChargePlayer = "minecraft:behavior.dragonchargeplayer"
	// BehaviorDragonFlaming is the "minecraft:behavior.dragonflaming" component.
	BehaviorDragonFlaming = "minecraft:behavior.dragonflaming"
	// BehaviorDragonHoldingPattern is the "minecraft:behavior.dragonholdingpattern" component.
	BehaviorDragonHoldingPattern = "minecraft:behavior.dragonholdingpattern"
	// BehaviorDragonLanding is the "minecraft:behavior.dragonlanding" component.
	BehaviorDragonLanding = "minecraft:behavior.dragonlanding"
	// BehaviorDragonScanning is the "minecraft:behavior.dragonscanning" component.
	BehaviorDragonScanning = "minecraft:behavior.dragonscanning"
	// BehaviorDragonStrafePlayer is the "minecraft:behavior.dragonstrafeplayer" component.
	BehaviorDragonStrafePlayer = "minecraft:behavior.dragonstrafeplayer"
	// BehaviorDragonTakeoff is the "minecraft:behavior.dragontakeoff" component.
	BehaviorDragonTakeoff = "minecraft:behavior.dragontakeoff"
	// BehaviorDragondeath is the "minecraft:behavior.dragondeath" component.
	BehaviorDragondeath = "minecraft:behavior.dragondeath"
	// BehaviorDrinkMilk is the "minecraft:behavior.drink_milk" component.
	BehaviorDrinkMilk = "minecraft:behavior.drink_milk"
	// BehaviorDrinkPotion is the "minecraft:behavior.drink_potion" component.
	BehaviorDrinkPotion = "minecraft:behavior.drink_potion"
	// BehaviorDropItemFor is the "minecraft:behavior.drop_item_for" component.
	BehaviorDropItemFor = "minecraft:behavior.drop_item_for"
	// BehaviorEatBlock is the "minecraft:behavior.eat_block" component.
	BehaviorEatBlock = "minecraft:behavior.eat_block"
	// BehaviorEatCarriedItem is the "minecraft:behavior.eat_carried_item" component.
	BehaviorEatCarriedItem = "minecraft:behavior.eat_carried_item"
	// BehaviorEatMob is the "minecraft:behavior.eat_mob" component.
	BehaviorEatMob = "minecraft:behavior.eat_mob"
	// BehaviorEmerge is the "minecraft:behavior.emerge" component.
	BehaviorEmerge = "minecraft:behavior.emerge"
	// BehaviorEquipItem is the "minecraft:behavior.equip_item" component.
	BehaviorEquipItem = "minecraft:behavior.equip_item"
	// BehaviorExploreOutskirts is the "minecraft:behavior.explore_outskirts" component.
	BehaviorExploreOutskirts = "minecraft:behavior.explore_outskirts"
	// BehaviorFertilizeFarmBlock is the "minecraft:behavior.fertilize_farm_block" component.
	BehaviorFertilizeFarmBlock = "minecraft:behavior.fertilize_farm_block"
	// BehaviorFindCover is the "minecraft:behavior.find_cover" component.
	BehaviorFindCover = "minecraft:behavior.find_cover"
	// BehaviorFindMount is the "minecraft:behavior.find_mount" component.
	BehaviorFindMount = "minecraft:behavior.find_mount"
	// BehaviorFindUnderwaterTreasure is the "minecraft:behavior.find_underwater_treasure" component.
	BehaviorFindUnderwaterTreasure = "minecraft:behavior.find_underwater_treasure"
	// BehaviorFireAtTarget is the "minecraft:behavior.fire_at_target" component.
	BehaviorFireAtTarget = "minecraft:behavior.fire_at_target"
	// BehaviorFleeSun is the "minecraft:behavior.flee_sun" component.
	BehaviorFleeSun = "minecraft:behavior.flee_sun"
	// BehaviorFloat is the "minecraft:behavior.float" component.
	BehaviorFloat = "minecraft:behavior.float"
	// BehaviorFloatTempt is the "minecraft:behavior.float_tempt" component.
	BehaviorFloatTempt = "minecraft:behavior.float_tempt"
	// BehaviorFloatWander is the "minecraft:behavior.float_wander" component.
	BehaviorFloatWander = "minecraft:behavior.float_wander"
	// BehaviorFollowCaravan is the "minecraft:behavior.follow_caravan" component.
	BehaviorFollowCaravan = "minecraft:behavior.follow_caravan"
	// BehaviorFollowFlock is the name of the follow flock goal, which fish have in code and no file names.
	BehaviorFollowFlock = "minecraft:behavior.follow_flock"
	// RiverFollowing is the name of the river following goal, which salmon have in code and no file names.
	RiverFollowing = "minecraft:river_following"
	// BehaviorFollowMob is the "minecraft:behavior.follow_mob" component.
	BehaviorFollowMob = "minecraft:behavior.follow_mob"
	// BehaviorFollowOwner is the "minecraft:behavior.follow_owner" component.
	BehaviorFollowOwner = "minecraft:behavior.follow_owner"
	// BehaviorFollowParent is the "minecraft:behavior.follow_parent" component.
	BehaviorFollowParent = "minecraft:behavior.follow_parent"
	// BehaviorFollowTargetCaptain is the "minecraft:behavior.follow_target_captain" component.
	BehaviorFollowTargetCaptain = "minecraft:behavior.follow_target_captain"
	// BehaviorGoAndGiveItemsToNoteblock is the "minecraft:behavior.go_and_give_items_to_noteblock"
	// component.
	BehaviorGoAndGiveItemsToNoteblock = "minecraft:behavior.go_and_give_items_to_noteblock"
	// BehaviorGoAndGiveItemsToOwner is the "minecraft:behavior.go_and_give_items_to_owner" component.
	BehaviorGoAndGiveItemsToOwner = "minecraft:behavior.go_and_give_items_to_owner"
	// BehaviorGoHome is the "minecraft:behavior.go_home" component.
	BehaviorGoHome = "minecraft:behavior.go_home"
	// BehaviorGuardianAttack is the "minecraft:behavior.guardian_attack" component.
	BehaviorGuardianAttack = "minecraft:behavior.guardian_attack"
	// BehaviorHarvestFarmBlock is the "minecraft:behavior.harvest_farm_block" component.
	BehaviorHarvestFarmBlock = "minecraft:behavior.harvest_farm_block"
	// BehaviorHide is the "minecraft:behavior.hide" component.
	BehaviorHide = "minecraft:behavior.hide"
	// BehaviorHoldGround is the "minecraft:behavior.hold_ground" component.
	BehaviorHoldGround = "minecraft:behavior.hold_ground"
	// BehaviorHover is the "minecraft:behavior.hover" component.
	BehaviorHover = "minecraft:behavior.hover"
	// BehaviorHurtByTarget is the "minecraft:behavior.hurt_by_target" component.
	BehaviorHurtByTarget = "minecraft:behavior.hurt_by_target"
	// BehaviorInspectBookshelf is the "minecraft:behavior.inspect_bookshelf" component.
	BehaviorInspectBookshelf = "minecraft:behavior.inspect_bookshelf"
	// BehaviorInvestigateSuspiciousLocation is the "minecraft:behavior.investigate_suspicious_location"
	// component.
	BehaviorInvestigateSuspiciousLocation = "minecraft:behavior.investigate_suspicious_location"
	// BehaviorJumpAroundTarget is the "minecraft:behavior.jump_around_target" component.
	BehaviorJumpAroundTarget = "minecraft:behavior.jump_around_target"
	// BehaviorJumpToBlock is the "minecraft:behavior.jump_to_block" component.
	BehaviorJumpToBlock = "minecraft:behavior.jump_to_block"
	// BehaviorKnockbackRoar is the "minecraft:behavior.knockback_roar" component.
	BehaviorKnockbackRoar = "minecraft:behavior.knockback_roar"
	// BehaviorLayDown is the "minecraft:behavior.lay_down" component.
	BehaviorLayDown = "minecraft:behavior.lay_down"
	// BehaviorLayEgg is the "minecraft:behavior.lay_egg" component.
	BehaviorLayEgg = "minecraft:behavior.lay_egg"
	// BehaviorLeapAtTarget is the "minecraft:behavior.leap_at_target" component.
	BehaviorLeapAtTarget = "minecraft:behavior.leap_at_target"
	// BehaviorLookAtEntity is the "minecraft:behavior.look_at_entity" component.
	BehaviorLookAtEntity = "minecraft:behavior.look_at_entity"
	// BehaviorLookAtPlayer is the "minecraft:behavior.look_at_player" component.
	BehaviorLookAtPlayer = "minecraft:behavior.look_at_player"
	// BehaviorLookAtTarget is the "minecraft:behavior.look_at_target" component.
	BehaviorLookAtTarget = "minecraft:behavior.look_at_target"
	// BehaviorLookAtTradingPlayer is the "minecraft:behavior.look_at_trading_player" component.
	BehaviorLookAtTradingPlayer = "minecraft:behavior.look_at_trading_player"
	// BehaviorMakeLove is the "minecraft:behavior.make_love" component.
	BehaviorMakeLove = "minecraft:behavior.make_love"
	// BehaviorMeleeAttack is the "minecraft:behavior.melee_attack" component.
	BehaviorMeleeAttack = "minecraft:behavior.melee_attack"
	// BehaviorMeleeBoxAttack is the "minecraft:behavior.melee_box_attack" component.
	BehaviorMeleeBoxAttack = "minecraft:behavior.melee_box_attack"
	// BehaviorMingle is the "minecraft:behavior.mingle" component.
	BehaviorMingle = "minecraft:behavior.mingle"
	// BehaviorMountPathing is the "minecraft:behavior.mount_pathing" component.
	BehaviorMountPathing = "minecraft:behavior.mount_pathing"
	// BehaviorMoveAroundTarget is the "minecraft:behavior.move_around_target" component.
	BehaviorMoveAroundTarget = "minecraft:behavior.move_around_target"
	// BehaviorMoveIndoors is the "minecraft:behavior.move_indoors" component.
	BehaviorMoveIndoors = "minecraft:behavior.move_indoors"
	// BehaviorMoveOutdoors is the "minecraft:behavior.move_outdoors" component.
	BehaviorMoveOutdoors = "minecraft:behavior.move_outdoors"
	// BehaviorMoveThroughVillage is the "minecraft:behavior.move_through_village" component.
	BehaviorMoveThroughVillage = "minecraft:behavior.move_through_village"
	// BehaviorMoveToBlock is the "minecraft:behavior.move_to_block" component.
	BehaviorMoveToBlock = "minecraft:behavior.move_to_block"
	// BehaviorMoveToLand is the "minecraft:behavior.move_to_land" component.
	BehaviorMoveToLand = "minecraft:behavior.move_to_land"
	// BehaviorMoveToLava is the "minecraft:behavior.move_to_lava" component.
	BehaviorMoveToLava = "minecraft:behavior.move_to_lava"
	// BehaviorMoveToLiquid is the "minecraft:behavior.move_to_liquid" component.
	BehaviorMoveToLiquid = "minecraft:behavior.move_to_liquid"
	// BehaviorMoveToPoi is the "minecraft:behavior.move_to_poi" component.
	BehaviorMoveToPoi = "minecraft:behavior.move_to_poi"
	// BehaviorMoveToRandomBlock is the "minecraft:behavior.move_to_random_block" component.
	BehaviorMoveToRandomBlock = "minecraft:behavior.move_to_random_block"
	// BehaviorMoveToVillage is the "minecraft:behavior.move_to_village" component.
	BehaviorMoveToVillage = "minecraft:behavior.move_to_village"
	// BehaviorMoveToWater is the "minecraft:behavior.move_to_water" component.
	BehaviorMoveToWater = "minecraft:behavior.move_to_water"
	// BehaviorMoveTowardsDwellingRestriction is the
	// "minecraft:behavior.move_towards_dwelling_restriction" component.
	BehaviorMoveTowardsDwellingRestriction = "minecraft:behavior.move_towards_dwelling_restriction"
	// BehaviorMoveTowardsHomeRestriction is the "minecraft:behavior.move_towards_home_restriction"
	// component.
	BehaviorMoveTowardsHomeRestriction = "minecraft:behavior.move_towards_home_restriction"
	// BehaviorMoveTowardsTarget is the "minecraft:behavior.move_towards_target" component.
	BehaviorMoveTowardsTarget = "minecraft:behavior.move_towards_target"
	// BehaviorNap is the "minecraft:behavior.nap" component.
	BehaviorNap = "minecraft:behavior.nap"
	// BehaviorNearestAttackableTarget is the "minecraft:behavior.nearest_attackable_target" component.
	BehaviorNearestAttackableTarget = "minecraft:behavior.nearest_attackable_target"
	// BehaviorNearestPrioritizedAttackableTarget is the
	// "minecraft:behavior.nearest_prioritized_attackable_target" component.
	BehaviorNearestPrioritizedAttackableTarget = "minecraft:behavior.nearest_prioritized_attackable_target"
	// BehaviorOcelotAttack is the "minecraft:behavior.ocelotattack" component.
	BehaviorOcelotAttack = "minecraft:behavior.ocelotattack"
	// BehaviorOcelotSitOnBlock is the "minecraft:behavior.ocelot_sit_on_block" component.
	BehaviorOcelotSitOnBlock = "minecraft:behavior.ocelot_sit_on_block"
	// BehaviorOfferFlower is the "minecraft:behavior.offer_flower" component.
	BehaviorOfferFlower = "minecraft:behavior.offer_flower"
	// BehaviorOpenDoor is the "minecraft:behavior.open_door" component.
	BehaviorOpenDoor = "minecraft:behavior.open_door"
	// BehaviorOwnerHurtByTarget is the "minecraft:behavior.owner_hurt_by_target" component.
	BehaviorOwnerHurtByTarget = "minecraft:behavior.owner_hurt_by_target"
	// BehaviorOwnerHurtTarget is the "minecraft:behavior.owner_hurt_target" component.
	BehaviorOwnerHurtTarget = "minecraft:behavior.owner_hurt_target"
	// BehaviorPanic is the "minecraft:behavior.panic" component.
	BehaviorPanic = "minecraft:behavior.panic"
	// BehaviorPetSleepWithOwner is the "minecraft:behavior.pet_sleep_with_owner" component.
	BehaviorPetSleepWithOwner = "minecraft:behavior.pet_sleep_with_owner"
	// BehaviorPickupItems is the "minecraft:behavior.pickup_items" component.
	BehaviorPickupItems = "minecraft:behavior.pickup_items"
	// BehaviorPlaceBlock is the "minecraft:behavior.place_block" component.
	BehaviorPlaceBlock = "minecraft:behavior.place_block"
	// BehaviorPlay is the "minecraft:behavior.play" component.
	BehaviorPlay = "minecraft:behavior.play"
	// BehaviorPlayDead is the "minecraft:behavior.play_dead" component.
	BehaviorPlayDead = "minecraft:behavior.play_dead"
	// BehaviorPlayerRideTamed is the "minecraft:behavior.player_ride_tamed" component.
	BehaviorPlayerRideTamed = "minecraft:behavior.player_ride_tamed"
	// BehaviorRaidGarden is the "minecraft:behavior.raid_garden" component.
	BehaviorRaidGarden = "minecraft:behavior.raid_garden"
	// BehaviorRamAttack is the "minecraft:behavior.ram_attack" component.
	BehaviorRamAttack = "minecraft:behavior.ram_attack"
	// BehaviorRandomBreach is the "minecraft:behavior.random_breach" component.
	BehaviorRandomBreach = "minecraft:behavior.random_breach"
	// BehaviorRandomFly is the "minecraft:behavior.random_fly" component.
	BehaviorRandomFly = "minecraft:behavior.random_fly"
	// BehaviorRandomHover is the "minecraft:behavior.random_hover" component.
	BehaviorRandomHover = "minecraft:behavior.random_hover"
	// BehaviorRandomLookAround is the "minecraft:behavior.random_look_around" component.
	BehaviorRandomLookAround = "minecraft:behavior.random_look_around"
	// BehaviorRandomLookAroundAndSit is the "minecraft:behavior.random_look_around_and_sit" component.
	BehaviorRandomLookAroundAndSit = "minecraft:behavior.random_look_around_and_sit"
	// BehaviorRandomSearchAndDig is the "minecraft:behavior.random_search_and_dig" component.
	BehaviorRandomSearchAndDig = "minecraft:behavior.random_search_and_dig"
	// BehaviorRandomSitting is the "minecraft:behavior.random_sitting" component.
	BehaviorRandomSitting = "minecraft:behavior.random_sitting"
	// BehaviorRandomStroll is the "minecraft:behavior.random_stroll" component.
	BehaviorRandomStroll = "minecraft:behavior.random_stroll"
	// BehaviorRandomSwim is the "minecraft:behavior.random_swim" component.
	BehaviorRandomSwim = "minecraft:behavior.random_swim"
	// BehaviorRangedAttack is the "minecraft:behavior.ranged_attack" component.
	BehaviorRangedAttack = "minecraft:behavior.ranged_attack"
	// BehaviorReceiveLove is the "minecraft:behavior.receive_love" component.
	BehaviorReceiveLove = "minecraft:behavior.receive_love"
	// BehaviorRestrictOpenDoor is the "minecraft:behavior.restrict_open_door" component.
	BehaviorRestrictOpenDoor = "minecraft:behavior.restrict_open_door"
	// BehaviorRestrictSun is the "minecraft:behavior.restrict_sun" component.
	BehaviorRestrictSun = "minecraft:behavior.restrict_sun"
	// BehaviorRiseToLiquidLevel is the "minecraft:behavior.rise_to_liquid_level" component.
	BehaviorRiseToLiquidLevel = "minecraft:behavior.rise_to_liquid_level"
	// BehaviorRoar is the "minecraft:behavior.roar" component.
	BehaviorRoar = "minecraft:behavior.roar"
	// BehaviorRoll is the "minecraft:behavior.roll" component.
	BehaviorRoll = "minecraft:behavior.roll"
	// BehaviorRunAroundLikeCrazy is the "minecraft:behavior.run_around_like_crazy" component.
	BehaviorRunAroundLikeCrazy = "minecraft:behavior.run_around_like_crazy"
	// BehaviorScared is the "minecraft:behavior.scared" component.
	BehaviorScared = "minecraft:behavior.scared"
	// BehaviorSendEvent is the "minecraft:behavior.send_event" component.
	BehaviorSendEvent = "minecraft:behavior.send_event"
	// BehaviorShareItems is the "minecraft:behavior.share_items" component.
	BehaviorShareItems = "minecraft:behavior.share_items"
	// BehaviorSilverfishMergeWithStone is the "minecraft:behavior.silverfish_merge_with_stone"
	// component.
	BehaviorSilverfishMergeWithStone = "minecraft:behavior.silverfish_merge_with_stone"
	// BehaviorSilverfishWakeUpFriends is the "minecraft:behavior.silverfish_wake_up_friends" component.
	BehaviorSilverfishWakeUpFriends = "minecraft:behavior.silverfish_wake_up_friends"
	// BehaviorSkeletonHorseTrap is the "minecraft:behavior.skeleton_horse_trap" component.
	BehaviorSkeletonHorseTrap = "minecraft:behavior.skeleton_horse_trap"
	// BehaviorSleep is the "minecraft:behavior.sleep" component.
	BehaviorSleep = "minecraft:behavior.sleep"
	// BehaviorSlimeAttack is the "minecraft:behavior.slime_attack" component.
	BehaviorSlimeAttack = "minecraft:behavior.slime_attack"
	// BehaviorSlimeFloat is the "minecraft:behavior.slime_float" component.
	BehaviorSlimeFloat = "minecraft:behavior.slime_float"
	// BehaviorSlimeKeepOnJumping is the "minecraft:behavior.slime_keep_on_jumping" component.
	BehaviorSlimeKeepOnJumping = "minecraft:behavior.slime_keep_on_jumping"
	// BehaviorSlimeRandomDirection is the "minecraft:behavior.slime_random_direction" component.
	BehaviorSlimeRandomDirection = "minecraft:behavior.slime_random_direction"
	// BehaviorSnacking is the "minecraft:behavior.snacking" component.
	BehaviorSnacking = "minecraft:behavior.snacking"
	// BehaviorSneeze is the "minecraft:behavior.sneeze" component.
	BehaviorSneeze = "minecraft:behavior.sneeze"
	// BehaviorSniff is the "minecraft:behavior.sniff" component.
	BehaviorSniff = "minecraft:behavior.sniff"
	// BehaviorSonicBoom is the "minecraft:behavior.sonic_boom" component.
	BehaviorSonicBoom = "minecraft:behavior.sonic_boom"
	// BehaviorSquidDive is the "minecraft:behavior.squid_dive" component.
	BehaviorSquidDive = "minecraft:behavior.squid_dive"
	// BehaviorSquidFlee is the "minecraft:behavior.squid_flee" component.
	BehaviorSquidFlee = "minecraft:behavior.squid_flee"
	// BehaviorSquidIdle is the "minecraft:behavior.squid_idle" component.
	BehaviorSquidIdle = "minecraft:behavior.squid_idle"
	// BehaviorSquidMoveAwayFromGround is the "minecraft:behavior.squid_move_away_from_ground"
	// component.
	BehaviorSquidMoveAwayFromGround = "minecraft:behavior.squid_move_away_from_ground"
	// BehaviorSquidOutOfWater is the "minecraft:behavior.squid_out_of_water" component.
	BehaviorSquidOutOfWater = "minecraft:behavior.squid_out_of_water"
	// BehaviorStalkAndPounceOnTarget is the "minecraft:behavior.stalk_and_pounce_on_target" component.
	BehaviorStalkAndPounceOnTarget = "minecraft:behavior.stalk_and_pounce_on_target"
	// BehaviorStayNearNoteblock is the "minecraft:behavior.stay_near_noteblock" component.
	BehaviorStayNearNoteblock = "minecraft:behavior.stay_near_noteblock"
	// BehaviorStayWhileSitting is the "minecraft:behavior.stay_while_sitting" component.
	BehaviorStayWhileSitting = "minecraft:behavior.stay_while_sitting"
	// BehaviorStompAttack is the "minecraft:behavior.stomp_attack" component.
	BehaviorStompAttack = "minecraft:behavior.stomp_attack"
	// BehaviorStompTurtleEgg is the "minecraft:behavior.stomp_turtle_egg" component.
	BehaviorStompTurtleEgg = "minecraft:behavior.stomp_turtle_egg"
	// BehaviorStrollTowardsVillage is the "minecraft:behavior.stroll_towards_village" component.
	BehaviorStrollTowardsVillage = "minecraft:behavior.stroll_towards_village"
	// BehaviorSummonEntity is the "minecraft:behavior.summon_entity" component.
	BehaviorSummonEntity = "minecraft:behavior.summon_entity"
	// BehaviorSwell is the "minecraft:behavior.swell" component.
	BehaviorSwell = "minecraft:behavior.swell"
	// BehaviorSwimIdle is the "minecraft:behavior.swim_idle" component.
	BehaviorSwimIdle = "minecraft:behavior.swim_idle"
	// BehaviorSwimUpForBreath is the "minecraft:behavior.swim_up_for_breath" component.
	BehaviorSwimUpForBreath = "minecraft:behavior.swim_up_for_breath"
	// BehaviorSwimWander is the "minecraft:behavior.swim_wander" component.
	BehaviorSwimWander = "minecraft:behavior.swim_wander"
	// BehaviorSwimWithEntity is the "minecraft:behavior.swim_with_entity" component.
	BehaviorSwimWithEntity = "minecraft:behavior.swim_with_entity"
	// BehaviorSwoopAttack is the "minecraft:behavior.swoop_attack" component.
	BehaviorSwoopAttack = "minecraft:behavior.swoop_attack"
	// BehaviorTakeBlock is the "minecraft:behavior.take_block" component.
	BehaviorTakeBlock = "minecraft:behavior.take_block"
	// BehaviorTakeFlower is the "minecraft:behavior.take_flower" component.
	BehaviorTakeFlower = "minecraft:behavior.take_flower"
	// BehaviorTargetWhenPushed is the "minecraft:behavior.target_when_pushed" component.
	BehaviorTargetWhenPushed = "minecraft:behavior.target_when_pushed"
	// BehaviorTeleportToOwner is the "minecraft:behavior.teleport_to_owner" component.
	BehaviorTeleportToOwner = "minecraft:behavior.teleport_to_owner"
	// BehaviorTempt is the "minecraft:behavior.tempt" component.
	BehaviorTempt = "minecraft:behavior.tempt"
	// BehaviorTimerFlag1 is the "minecraft:behavior.timer_flag_1" component.
	BehaviorTimerFlag1 = "minecraft:behavior.timer_flag_1"
	// BehaviorTimerFlag2 is the "minecraft:behavior.timer_flag_2" component.
	BehaviorTimerFlag2 = "minecraft:behavior.timer_flag_2"
	// BehaviorTimerFlag3 is the "minecraft:behavior.timer_flag_3" component.
	BehaviorTimerFlag3 = "minecraft:behavior.timer_flag_3"
	// BehaviorTradeInterest is the "minecraft:behavior.trade_interest" component.
	BehaviorTradeInterest = "minecraft:behavior.trade_interest"
	// BehaviorTradeWithPlayer is the "minecraft:behavior.trade_with_player" component.
	BehaviorTradeWithPlayer = "minecraft:behavior.trade_with_player"
	// BehaviorTransportItems is the "minecraft:behavior.transport_items" component.
	BehaviorTransportItems = "minecraft:behavior.transport_items"
	// BehaviorUseKineticWeapon is the "minecraft:behavior.use_kinetic_weapon" component.
	BehaviorUseKineticWeapon = "minecraft:behavior.use_kinetic_weapon"
	// BehaviorVexCopyOwnerTarget is the "minecraft:behavior.vex_copy_owner_target" component.
	BehaviorVexCopyOwnerTarget = "minecraft:behavior.vex_copy_owner_target"
	// BehaviorVexRandomMove is the "minecraft:behavior.vex_random_move" component.
	BehaviorVexRandomMove = "minecraft:behavior.vex_random_move"
	// BehaviorWitherRandomAttackPosGoal is the "minecraft:behavior.wither_random_attack_pos_goal"
	// component.
	BehaviorWitherRandomAttackPosGoal = "minecraft:behavior.wither_random_attack_pos_goal"
	// BehaviorWitherTargetHighestDamage is the "minecraft:behavior.wither_target_highest_damage"
	// component.
	BehaviorWitherTargetHighestDamage = "minecraft:behavior.wither_target_highest_damage"
	// BehaviorWork is the "minecraft:behavior.work" component.
	BehaviorWork = "minecraft:behavior.work"
	// BehaviorWorkComposter is the "minecraft:behavior.work_composter" component.
	BehaviorWorkComposter = "minecraft:behavior.work_composter"
	// BlockClimber is the "minecraft:block_climber" component.
	BlockClimber = "minecraft:block_climber"
	// BlockMovementSlowdownImmunity is the "minecraft:block_movement_slowdown_immunity" component.
	BlockMovementSlowdownImmunity = "minecraft:block_movement_slowdown_immunity"
	// BlockSensor is the "minecraft:block_sensor" component.
	BlockSensor = "minecraft:block_sensor"
	// BodyRotationAlwaysFollowsHead is the "minecraft:body_rotation_always_follows_head" component.
	BodyRotationAlwaysFollowsHead = "minecraft:body_rotation_always_follows_head"
	// BodyRotationBlocked is the "minecraft:body_rotation_blocked" component.
	BodyRotationBlocked = "minecraft:body_rotation_blocked"
	// Boostable is the "minecraft:boostable" component.
	Boostable = "minecraft:boostable"
	// Boss is the "minecraft:boss" component.
	Boss = "minecraft:boss"
	// Bounciness is the "minecraft:bounciness" component.
	Bounciness = "minecraft:bounciness"
	// BreakBlocks is the "minecraft:break_blocks" component.
	BreakBlocks = "minecraft:break_blocks"
	// Breathable is the "minecraft:breathable" component.
	Breathable = "minecraft:breathable"
	// Breedable is the "minecraft:breedable" component.
	Breedable = "minecraft:breedable"
	// Bribeable is the "minecraft:bribeable" component.
	Bribeable = "minecraft:bribeable"
	// Buoyant is the "minecraft:buoyant" component.
	Buoyant = "minecraft:buoyant"
	// BurnsInDaylight is the "minecraft:burns_in_daylight" component.
	BurnsInDaylight = "minecraft:burns_in_daylight"
	// CanClimb is the "minecraft:can_climb" component.
	CanClimb = "minecraft:can_climb"
	// CanFly is the "minecraft:can_fly" component.
	CanFly = "minecraft:can_fly"
	// CanJoinRaid is the "minecraft:can_join_raid" component.
	CanJoinRaid = "minecraft:can_join_raid"
	// CanPowerJump is the "minecraft:can_power_jump" component.
	CanPowerJump = "minecraft:can_power_jump"
	// CanStandOnBrittleIce is the "minecraft:can_stand_on_brittle_ice" component.
	CanStandOnBrittleIce = "minecraft:can_stand_on_brittle_ice"
	// CanStandOnPowderSnow is the "minecraft:can_stand_on_powder_snow" component.
	CanStandOnPowderSnow = "minecraft:can_stand_on_powder_snow"
	// CannotBeAttacked is the "minecraft:cannot_be_attacked" component.
	CannotBeAttacked = "minecraft:cannot_be_attacked"
	// CelebrateHunt is the "minecraft:celebrate_hunt" component.
	CelebrateHunt = "minecraft:celebrate_hunt"
	// CollisionBox is the "minecraft:collision_box" component.
	CollisionBox = "minecraft:collision_box"
	// Color is the "minecraft:color" component.
	Color = "minecraft:color"
	// Color2 is the "minecraft:color2" component.
	Color2 = "minecraft:color2"
	// CombatRegeneration is the "minecraft:combat_regeneration" component.
	CombatRegeneration = "minecraft:combat_regeneration"
	// ConditionalBandwidthOptimization is the "minecraft:conditional_bandwidth_optimization" component.
	ConditionalBandwidthOptimization = "minecraft:conditional_bandwidth_optimization"
	// CustomHitTest is the "minecraft:custom_hit_test" component.
	CustomHitTest = "minecraft:custom_hit_test"
	// DamageOverTime is the "minecraft:damage_over_time" component.
	DamageOverTime = "minecraft:damage_over_time"
	// DamageSensor is the "minecraft:damage_sensor" component.
	DamageSensor = "minecraft:damage_sensor"
	// DashAction is the "minecraft:dash_action" component.
	DashAction = "minecraft:dash_action"
	// Despawn is the "minecraft:despawn" component.
	Despawn = "minecraft:despawn"
	// DimensionBound is the "minecraft:dimension_bound" component.
	DimensionBound = "minecraft:dimension_bound"
	// DryingOutTimer is the "minecraft:drying_out_timer" component.
	DryingOutTimer = "minecraft:drying_out_timer"
	// Dweller is the "minecraft:dweller" component.
	Dweller = "minecraft:dweller"
	// EconomyTradeTable is the "minecraft:economy_trade_table" component.
	EconomyTradeTable = "minecraft:economy_trade_table"
	// EntitySensor is the "minecraft:entity_sensor" component.
	EntitySensor = "minecraft:entity_sensor"
	// EnvironmentSensor is the "minecraft:environment_sensor" component.
	EnvironmentSensor = "minecraft:environment_sensor"
	// EquipItem is the "minecraft:equip_item" component.
	EquipItem = "minecraft:equip_item"
	// Equipment is the "minecraft:equipment" component.
	Equipment = "minecraft:equipment"
	// Equippable is the "minecraft:equippable" component.
	Equippable = "minecraft:equippable"
	// ExhaustionValues is the "minecraft:exhaustion_values" component.
	ExhaustionValues = "minecraft:exhaustion_values"
	// ExperienceReward is the "minecraft:experience_reward" component.
	ExperienceReward = "minecraft:experience_reward"
	// Explode is the "minecraft:explode" component.
	Explode = "minecraft:explode"
	// FireImmune is the "minecraft:fire_immune" component.
	FireImmune = "minecraft:fire_immune"
	// Flocking is the "minecraft:flocking" component.
	Flocking = "minecraft:flocking"
	// FreeCameraControlled is the "minecraft:free_camera_controlled" component.
	FreeCameraControlled = "minecraft:free_camera_controlled"
	// FreezingImmune is the "minecraft:freezing_immune" component.
	FreezingImmune = "minecraft:freezing_immune"
	// FreezingVulnerable is the "minecraft:freezing_vulnerable" component.
	FreezingVulnerable = "minecraft:freezing_vulnerable"
	// FrictionModifier is the "minecraft:friction_modifier" component.
	FrictionModifier = "minecraft:friction_modifier"
	// GameEventMovementTracking is the "minecraft:game_event_movement_tracking" component.
	GameEventMovementTracking = "minecraft:game_event_movement_tracking"
	// Genetics is the "minecraft:genetics" component.
	Genetics = "minecraft:genetics"
	// Giveable is the "minecraft:giveable" component.
	Giveable = "minecraft:giveable"
	// GroupSize is the "minecraft:group_size" component.
	GroupSize = "minecraft:group_size"
	// GrowsCrop is the "minecraft:grows_crop" component.
	GrowsCrop = "minecraft:grows_crop"
	// Healable is the "minecraft:healable" component.
	Healable = "minecraft:healable"
	// Heartbeat is the "minecraft:heartbeat" component.
	Heartbeat = "minecraft:heartbeat"
	// Hide is the "minecraft:hide" component.
	Hide = "minecraft:hide"
	// Home is the "minecraft:home" component.
	Home = "minecraft:home"
	// HurtOnCondition is the "minecraft:hurt_on_condition" component.
	HurtOnCondition = "minecraft:hurt_on_condition"
	// InputGroundControlled is the "minecraft:input_ground_controlled" component.
	InputGroundControlled = "minecraft:input_ground_controlled"
	// InsideBlockNotifier is the "minecraft:inside_block_notifier" component.
	InsideBlockNotifier = "minecraft:inside_block_notifier"
	// Insomnia is the "minecraft:insomnia" component.
	Insomnia = "minecraft:insomnia"
	// InstantDespawn is the "minecraft:instant_despawn" component.
	InstantDespawn = "minecraft:instant_despawn"
	// Interact is the "minecraft:interact" component.
	Interact = "minecraft:interact"
	// Inventory is the "minecraft:inventory" component.
	Inventory = "minecraft:inventory"
	// IsBaby is the "minecraft:is_baby" component.
	IsBaby = "minecraft:is_baby"
	// IsCharged is the "minecraft:is_charged" component.
	IsCharged = "minecraft:is_charged"
	// IsChested is the "minecraft:is_chested" component.
	IsChested = "minecraft:is_chested"
	// IsCollidable is the "minecraft:is_collidable" component.
	IsCollidable = "minecraft:is_collidable"
	// IsDyeable is the "minecraft:is_dyeable" component.
	IsDyeable = "minecraft:is_dyeable"
	// IsHiddenWhenInvisible is the "minecraft:is_hidden_when_invisible" component.
	IsHiddenWhenInvisible = "minecraft:is_hidden_when_invisible"
	// IsIgnited is the "minecraft:is_ignited" component.
	IsIgnited = "minecraft:is_ignited"
	// IsIllagerCaptain is the "minecraft:is_illager_captain" component.
	IsIllagerCaptain = "minecraft:is_illager_captain"
	// IsPregnant is the "minecraft:is_pregnant" component.
	IsPregnant = "minecraft:is_pregnant"
	// IsRaidable is the "minecraft:is_raidable" component.
	IsRaidable = "minecraft:is_raidable"
	// IsSaddled is the "minecraft:is_saddled" component.
	IsSaddled = "minecraft:is_saddled"
	// IsShaking is the "minecraft:is_shaking" component.
	IsShaking = "minecraft:is_shaking"
	// IsSheared is the "minecraft:is_sheared" component.
	IsSheared = "minecraft:is_sheared"
	// IsStackable is the "minecraft:is_stackable" component.
	IsStackable = "minecraft:is_stackable"
	// IsStunned is the "minecraft:is_stunned" component.
	IsStunned = "minecraft:is_stunned"
	// IsTamed is the "minecraft:is_tamed" component.
	IsTamed = "minecraft:is_tamed"
	// ItemControllable is the "minecraft:item_controllable" component.
	ItemControllable = "minecraft:item_controllable"
	// ItemHopper is the "minecraft:item_hopper" component.
	ItemHopper = "minecraft:item_hopper"
	// JumpDynamic is the "minecraft:jump.dynamic" component.
	JumpDynamic = "minecraft:jump.dynamic"
	// JumpStatic is the "minecraft:jump.static" component.
	JumpStatic = "minecraft:jump.static"
	// Leashable is the "minecraft:leashable" component.
	Leashable = "minecraft:leashable"
	// LeashableTo is the "minecraft:leashable_to" component.
	LeashableTo = "minecraft:leashable_to"
	// LookedAt is the "minecraft:looked_at" component.
	LookedAt = "minecraft:looked_at"
	// Loot is the "minecraft:loot" component.
	Loot = "minecraft:loot"
	// ManagedWanderingTrader is the "minecraft:managed_wandering_trader" component.
	ManagedWanderingTrader = "minecraft:managed_wandering_trader"
	// MarkVariant is the "minecraft:mark_variant" component.
	MarkVariant = "minecraft:mark_variant"
	// MobEffect is the "minecraft:mob_effect" component.
	MobEffect = "minecraft:mob_effect"
	// MobEffectImmunity is the "minecraft:mob_effect_immunity" component.
	MobEffectImmunity = "minecraft:mob_effect_immunity"
	// MovementAmphibious is the "minecraft:movement.amphibious" component.
	MovementAmphibious = "minecraft:movement.amphibious"
	// MovementBasic is the "minecraft:movement.basic" component.
	MovementBasic = "minecraft:movement.basic"
	// MovementDolphin is the "minecraft:movement.dolphin" component.
	MovementDolphin = "minecraft:movement.dolphin"
	// MovementFly is the "minecraft:movement.fly" component.
	MovementFly = "minecraft:movement.fly"
	// MovementGeneric is the "minecraft:movement.generic" component.
	MovementGeneric = "minecraft:movement.generic"
	// MovementGlide is the "minecraft:movement.glide" component.
	MovementGlide = "minecraft:movement.glide"
	// MovementHover is the "minecraft:movement.hover" component.
	MovementHover = "minecraft:movement.hover"
	// MovementJump is the "minecraft:movement.jump" component.
	MovementJump = "minecraft:movement.jump"
	// MovementSkip is the "minecraft:movement.skip" component.
	MovementSkip = "minecraft:movement.skip"
	// MovementSoundDistanceOffset is the "minecraft:movement_sound_distance_offset" component.
	MovementSoundDistanceOffset = "minecraft:movement_sound_distance_offset"
	// MovementSway is the "minecraft:movement.sway" component.
	MovementSway = "minecraft:movement.sway"
	// Nameable is the "minecraft:nameable" component.
	Nameable = "minecraft:nameable"
	// NavigationClimb is the "minecraft:navigation.climb" component.
	NavigationClimb = "minecraft:navigation.climb"
	// NavigationFloat is the "minecraft:navigation.float" component.
	NavigationFloat = "minecraft:navigation.float"
	// NavigationFly is the "minecraft:navigation.fly" component.
	NavigationFly = "minecraft:navigation.fly"
	// NavigationGeneric is the "minecraft:navigation.generic" component.
	NavigationGeneric = "minecraft:navigation.generic"
	// NavigationHover is the "minecraft:navigation.hover" component.
	NavigationHover = "minecraft:navigation.hover"
	// NavigationSwim is the "minecraft:navigation.swim" component.
	NavigationSwim = "minecraft:navigation.swim"
	// NavigationWalk is the "minecraft:navigation.walk" component.
	NavigationWalk = "minecraft:navigation.walk"
	// NotPickableFromInside is the "minecraft:not_pickable_from_inside" component.
	NotPickableFromInside = "minecraft:not_pickable_from_inside"
	// Offspring is the "minecraft:offspring" component.
	Offspring = "minecraft:offspring"
	// OnDeath is the "minecraft:on_death" component.
	OnDeath = "minecraft:on_death"
	// OnEquipmentChanged is the "minecraft:on_equipment_changed" component.
	OnEquipmentChanged = "minecraft:on_equipment_changed"
	// OnFriendlyAnger is the "minecraft:on_friendly_anger" component.
	OnFriendlyAnger = "minecraft:on_friendly_anger"
	// OnHurt is the "minecraft:on_hurt" component.
	OnHurt = "minecraft:on_hurt"
	// OnHurtByPlayer is the "minecraft:on_hurt_by_player" component.
	OnHurtByPlayer = "minecraft:on_hurt_by_player"
	// OnIgnite is the "minecraft:on_ignite" component.
	OnIgnite = "minecraft:on_ignite"
	// OnStartLanding is the "minecraft:on_start_landing" component.
	OnStartLanding = "minecraft:on_start_landing"
	// OnStartTakeoff is the "minecraft:on_start_takeoff" component.
	OnStartTakeoff = "minecraft:on_start_takeoff"
	// OnTargetAcquired is the "minecraft:on_target_acquired" component.
	OnTargetAcquired = "minecraft:on_target_acquired"
	// OnTargetEscape is the "minecraft:on_target_escape" component.
	OnTargetEscape = "minecraft:on_target_escape"
	// OnWakeWithOwner is the "minecraft:on_wake_with_owner" component.
	OnWakeWithOwner = "minecraft:on_wake_with_owner"
	// OutOfControl is the "minecraft:out_of_control" component.
	OutOfControl = "minecraft:out_of_control"
	// Peek is the "minecraft:peek" component.
	Peek = "minecraft:peek"
	// Persistent is the "minecraft:persistent" component.
	Persistent = "minecraft:persistent"
	// Physics is the "minecraft:physics" component.
	Physics = "minecraft:physics"
	// PreferredPath is the "minecraft:preferred_path" component.
	PreferredPath = "minecraft:preferred_path"
	// Projectile is the "minecraft:projectile" component.
	Projectile = "minecraft:projectile"
	// Pushable is the "minecraft:pushable" component.
	Pushable = "minecraft:pushable"
	// PushableByBlock is the "minecraft:pushable_by_block" component.
	PushableByBlock = "minecraft:pushable_by_block"
	// PushableByEntity is the "minecraft:pushable_by_entity" component.
	PushableByEntity = "minecraft:pushable_by_entity"
	// RaidTrigger is the "minecraft:raid_trigger" component.
	RaidTrigger = "minecraft:raid_trigger"
	// RailMovement is the "minecraft:rail_movement" component.
	RailMovement = "minecraft:rail_movement"
	// RailSensor is the "minecraft:rail_sensor" component.
	RailSensor = "minecraft:rail_sensor"
	// RavagerBlocked is the "minecraft:ravager_blocked" component.
	RavagerBlocked = "minecraft:ravager_blocked"
	// ReflectProjectiles is the "minecraft:reflect_projectiles" component.
	ReflectProjectiles = "minecraft:reflect_projectiles"
	// RendersWhenInvisible is the "minecraft:renders_when_invisible" component.
	RendersWhenInvisible = "minecraft:renders_when_invisible"
	// Rideable is the "minecraft:rideable" component.
	Rideable = "minecraft:rideable"
	// RotationAxisAligned is the "minecraft:rotation_axis_aligned" component.
	RotationAxisAligned = "minecraft:rotation_axis_aligned"
	// RotationLockedToVehicle is the "minecraft:rotation_locked_to_vehicle" component.
	RotationLockedToVehicle = "minecraft:rotation_locked_to_vehicle"
	// Scale is the "minecraft:scale" component.
	Scale = "minecraft:scale"
	// Scheduler is the "minecraft:scheduler" component.
	Scheduler = "minecraft:scheduler"
	// Shareables is the "minecraft:shareables" component.
	Shareables = "minecraft:shareables"
	// Shooter is the "minecraft:shooter" component.
	Shooter = "minecraft:shooter"
	// Sittable is the "minecraft:sittable" component.
	Sittable = "minecraft:sittable"
	// SkinID is the "minecraft:skin_id" component.
	SkinID = "minecraft:skin_id"
	// SpawnEggInteraction is the "minecraft:spawn_egg_interaction" component.
	SpawnEggInteraction = "minecraft:spawn_egg_interaction"
	// SpawnEntity is the "minecraft:spawn_entity" component.
	SpawnEntity = "minecraft:spawn_entity"
	// SpellEffects is the "minecraft:spell_effects" component.
	SpellEffects = "minecraft:spell_effects"
	// SuspectTracking is the "minecraft:suspect_tracking" component.
	SuspectTracking = "minecraft:suspect_tracking"
	// Tameable is the "minecraft:tameable" component.
	Tameable = "minecraft:tameable"
	// Tamemount is the "minecraft:tamemount" component.
	Tamemount = "minecraft:tamemount"
	// TargetNearbySensor is the "minecraft:target_nearby_sensor" component.
	TargetNearbySensor = "minecraft:target_nearby_sensor"
	// Teleport is the "minecraft:teleport" component.
	Teleport = "minecraft:teleport"
	// TickWorld is the "minecraft:tick_world" component.
	TickWorld = "minecraft:tick_world"
	// Timer is the "minecraft:timer" component.
	Timer = "minecraft:timer"
	// TradeResupply is the "minecraft:trade_resupply" component.
	TradeResupply = "minecraft:trade_resupply"
	// TradeTable is the "minecraft:trade_table" component.
	TradeTable = "minecraft:trade_table"
	// Trail is the "minecraft:trail" component.
	Trail = "minecraft:trail"
	// Transformation is the "minecraft:transformation" component.
	Transformation = "minecraft:transformation"
	// Transient is the "minecraft:transient" component.
	Transient = "minecraft:transient"
	// Trust is the "minecraft:trust" component.
	Trust = "minecraft:trust"
	// Trusting is the "minecraft:trusting" component.
	Trusting = "minecraft:trusting"
	// TypeFamily is the "minecraft:type_family" component.
	TypeFamily = "minecraft:type_family"
	// UnderwaterMountBreathing is the "minecraft:underwater_mount_breathing" component.
	UnderwaterMountBreathing = "minecraft:underwater_mount_breathing"
	// UsesLegacyFriction is the "minecraft:uses_legacy_friction" component.
	UsesLegacyFriction = "minecraft:uses_legacy_friction"
	// UsesUniformAirDrag is the "minecraft:uses_uniform_air_drag" component.
	UsesUniformAirDrag = "minecraft:uses_uniform_air_drag"
	// VariableMaxAutoStep is the "minecraft:variable_max_auto_step" component.
	VariableMaxAutoStep = "minecraft:variable_max_auto_step"
	// Variant is the "minecraft:variant" component.
	Variant = "minecraft:variant"
	// VerticalMovementAction is the "minecraft:vertical_movement_action" component.
	VerticalMovementAction = "minecraft:vertical_movement_action"
	// VibrationDamper is the "minecraft:vibration_damper" component.
	VibrationDamper = "minecraft:vibration_damper"
	// VibrationListener is the "minecraft:vibration_listener" component.
	VibrationListener = "minecraft:vibration_listener"
	// WaterMovement is the "minecraft:water_movement" component.
	WaterMovement = "minecraft:water_movement"
)

package behavior

// ItemBody is the mob side the item components work on: its hands and
// armor, its hurt stamp and the item entities around it.
type ItemBody interface {
	ItemHolder
	Hurter
	// Armor is the item in an armor slot.
	Armor(slot int) Item
	// CanPickUpItem is the mob's own pick-up test for a stack (Mob).
	CanPickUpItem(it Item) bool
	// DropItem spawns the stack as an item entity at the mob.
	DropItem(it Item)
	// ItemOf is the stack an item entity holds; ok is false for other
	// entities.
	ItemOf(a Actor) (Item, bool)
	// SetItemCount sets the count of an item entity's stack, removing the
	// entity at 0 or less.
	SetItemCount(a Actor, n int32)
	// PickupDelay is an item entity's pick-up delay in ticks.
	PickupDelay(a Actor) int32
	// ItemOwner is the entity that dropped or threw an item entity, NoID
	// for none.
	ItemOwner(a Actor) ID
	// SendTakeItem sends TakeItemActor for the mob taking the item entity.
	SendTakeItem(a Actor)
	// ItemsOf is another entity's item components, nil for none. It may be a
	// read-only view (a copy taken before the think phase) with Body nil and
	// Hands set; share_items only reads it.
	ItemsOf(a Actor) *Items
}

// AdmireConfig is the JSON of minecraft:admire_item, in seconds.
type AdmireConfig struct {
	Duration     int32 `json:"duration"`
	HurtCooldown int32 `json:"cooldown_after_being_attacked"`
}

// DefaultAdmire returns the component's BDS defaults.
func DefaultAdmire() AdmireConfig {
	return AdmireConfig{Duration: 10, HurtCooldown: 10}
}

// AdmireState is AdmireItemComponent: the item the mob is admiring.
type AdmireState struct {
	Config   AdmireConfig
	Admiring bool
	Item     Item
	// End is the tick the admiring is over.
	End uint64
	// Giver is the entity that dropped the item, NoID for none.
	Giver ID
}

// BarterConfig is the JSON of minecraft:barter.
type BarterConfig struct {
	Table string `json:"barter_table"`
	// HurtCooldown is cooldown_after_being_attacked in seconds.
	HurtCooldown int32 `json:"cooldown_after_being_attacked"`
}

// DefaultBarter returns the component's BDS defaults.
func DefaultBarter() BarterConfig {
	return BarterConfig{HurtCooldown: 10}
}

// BarterState is BarterComponent: an item handed over to barter for.
type BarterState struct {
	Config  BarterConfig
	Pending bool
	// Giver is the entity that dropped the item and Item its name.
	Giver ID
	Item  string
}

// EquipState is EquipItemComponent: the stack pickup_items left for
// equip_item to put on.
type EquipState struct {
	Pending bool
	Item    Item
}

// PickupFlags are the pickup_items switches the pick-up rules read.
type PickupFlags struct {
	SameItems, ToHand, AnyItem, StopIfHolding bool
}

// Items is a mob's item components (minecraft:shareables, the engine's
// inventory, minecraft:admire_item, minecraft:barter and
// minecraft:equip_item) with the BDS rules the item goals use. A nil field is
// a component the mob does not have. Embedding *Items in a mob gives it the item goals' component
// hooks; only the goals of the mob that owns it may call it.
type Items struct {
	Body       ItemBody
	World      World
	Rules      ItemRules
	Shareables *ShareablesConfig
	Inventory  Container
	Admire     *AdmireState
	Barter     *BarterState
	Equip      *EquipState
	// Hands are the hand slots of a read-only view of another mob (what
	// ItemsOf gives share_items), read in place of Body, which is nil there.
	Hands []Item
}

// slot is the item in a hand slot: Body's, or a view's Hands.
func (i *Items) slot(k int) Item {
	if i.Body != nil {
		return i.Body.Slot(k)
	}
	if k >= 0 && k < len(i.Hands) {
		return i.Hands[k]
	}
	return Item{}
}

// HasShareables reports minecraft:shareables.
func (i *Items) HasShareables() bool { return i.Shareables != nil }

// HasInventory reports an inventory.
func (i *Items) HasInventory() bool { return i.Inventory != nil }

// Shareable reports shareables and an inventory, what share_items needs.
func (i *Items) Shareable() bool { return i.Shareables != nil && i.Inventory != nil }

// AddToInventory puts the stack in the inventory; false when nothing fit
// or there is none.
func (i *Items) AddToInventory(it Item) bool {
	if i.Inventory == nil {
		return false
	}
	_, ok := i.Inventory.Add(it)
	return ok
}

// StoreItem puts a stack back in the inventory.
func (i *Items) StoreItem(it Item) { i.AddToInventory(it) }

// CanStoreHand reports an inventory, an item in the main hand and room for
// it.
func (i *Items) CanStoreHand() bool {
	h := i.Body.Slot(SlotMainhand)
	return i.Inventory != nil && !h.Empty() && i.Inventory.CanAdd(h)
}

// EquipPending reports equip_item holding a stack to put on.
func (i *Items) EquipPending() bool { return i.Equip != nil && i.Equip.Pending }

// PickupWanted is pickup_items' test of one item entity (1.26.60):
// the shareables test gets can_pickup_any_item, and
// pickup_same_items_as_in_hand adds the hand's stacking rules.
func (i *Items) PickupWanted(a Actor, f PickupFlags) bool {
	it, ok := i.Body.ItemOf(a)
	if !ok || a.Removed() || i.Body.PickupDelay(a) > 0 {
		return false
	}
	if i.Shareables != nil && !i.WantsPickup(it, f.AnyItem, f.ToHand) {
		return false
	}
	if !f.SameItems {
		return true
	}
	r := i.Rules
	h := i.Body.Slot(SlotMainhand)
	if r.Stackable(h) {
		return r.Stacks(h, it)
	}
	if v, ok := r.Variant(it); ok {
		hv, _ := r.Variant(h)
		return hv == v
	}
	return h.Name == it.Name
}

// PickUp is pickup_items' take step once the mob is at the item entity:
// admire and barter hand-offs, the inventory, the equip_item hand-over and
// the take packet.
func (i *Items) PickUp(a Actor, f PickupFlags) {
	b, r := i.Body, i.Rules
	it, ok := b.ItemOf(a)
	if !ok || a.Removed() {
		return
	}
	if f.StopIfHolding && !i.hand(it).Empty() {
		return
	}
	n := it.Count
	var e *ShareableItem
	if i.Shareables != nil {
		n = i.pickupCount(it)
		e = i.entry(it)
	}
	admired := false
	if e != nil {
		admired = e.Admire && i.Admire != nil
		if admired {
			c := it
			c.Count = n
			i.startAdmiring(c, b.ItemOwner(a))
		}
		if e.Barter && i.Barter != nil {
			if !b.RecentlyHurt(i.Barter.Config.HurtCooldown * ticksPerSecond) {
				i.Barter.Pending, i.Barter.Giver, i.Barter.Item = true, b.ItemOwner(a), it.Name
			}
			b.SetItemCount(a, it.Count-n)
			return
		}
	}
	switch {
	case i.Inventory != nil && i.Shareables != nil && i.storeRoute(it, f.ToHand):
		if k := i.replaceSlot(it); k >= 0 {
			b.DropItem(i.Inventory.Slot(k))
			i.Inventory.SetSlot(k, Item{})
		}
		if admired {
			b.SetItemCount(a, it.Count-n)
		} else {
			i.addFrom(a, it, n)
		}
	case f.SameItems:
		i.addFrom(a, it, n)
	default:
		if h := i.hand(it); !h.Empty() && r.Stacks(h, it) {
			n = min(n, r.MaxStack(h)-h.Count)
		}
		if i.Equip != nil && (e == nil || !e.ConsumeItem) && n != 0 {
			c := it
			c.Count = n
			i.Equip.Pending, i.Equip.Item = true, c
		}
		b.SetItemCount(a, it.Count-n)
	}
	b.SendTakeItem(a)
}

// addFrom moves n of the item entity's stack into the inventory;
// what does not fit stays on the ground.
func (i *Items) addFrom(a Actor, it Item, n int32) {
	if i.Inventory == nil {
		return
	}
	c := it
	c.Count = n
	rest, _ := i.Inventory.Add(c)
	i.Body.SetItemCount(a, it.Count-n+rest.Count)
}

// startAdmiring is AdmireItemComponent's start: nothing while
// the mob is still in its hurt cooldown.
func (i *Items) startAdmiring(it Item, giver ID) {
	s := i.Admire
	if i.Body.RecentlyHurt(s.Config.HurtCooldown * ticksPerSecond) {
		return
	}
	s.Admiring, s.Item = true, it
	s.Giver = NoID
	if g := i.World.Actor(giver); g != nil && !g.Removed() {
		s.Giver = giver
	}
	s.End = i.World.CurrentTick() + uint64(int64(s.Config.Duration)*ticksPerSecond)
}

// StartAdmiring is minecraft:interact's admire hand-over: the mob admires
// one of the held item, the player as its giver, unless it was hurt within
// the cooldown. Nothing without admire_item.
func (i *Items) StartAdmiring(it Item, giver ID) {
	if i.Admire == nil || i.Body == nil {
		return
	}
	it.Count = 1
	i.startAdmiring(it, giver)
}

// StartBarter is minecraft:interact's barter hand-over (BDS 1.26.60): the
// item is taken for barter unless the mob was hurt within the cooldown.
// Nothing without barter.
func (i *Items) StartBarter(giver ID, item string) {
	if i.Barter == nil || i.Body == nil || i.Body.RecentlyHurt(i.Barter.Config.HurtCooldown*ticksPerSecond) {
		return
	}
	i.Barter.Pending, i.Barter.Giver, i.Barter.Item = true, giver, item
}

// BarterGiver is the entity that handed over the barter item and the
// item's name.
func (i *Items) BarterGiver() (ID, string) {
	if i.Barter == nil {
		return NoID, ""
	}
	return i.Barter.Giver, i.Barter.Item
}

// Admiring reports the admire component's admiring flag.
func (i *Items) Admiring() bool { return i.Admire != nil && i.Admire.Admiring }

// AdmireCooldown is the admire description's hurt cooldown in seconds.
func (i *Items) AdmireCooldown() (int32, bool) {
	if i.Admire == nil {
		return 0, false
	}
	return i.Admire.Config.HurtCooldown, true
}

// AdmiredItem is the item being admired.
func (i *Items) AdmiredItem() Item {
	if i.Admire == nil {
		return Item{}
	}
	return i.Admire.Item
}

// AdmireEnd is the tick the admiring ends.
func (i *Items) AdmireEnd() uint64 {
	if i.Admire == nil {
		return 0
	}
	return i.Admire.End
}

// EndAdmiring clears the admire component.
func (i *Items) EndAdmiring() {
	if i.Admire != nil {
		c := i.Admire.Config
		*i.Admire = AdmireState{Config: c, Giver: NoID}
	}
}

// KeepAdmired is admire_item's stop: the item goes into the inventory when
// the shareables store it, and the component is cleared.
func (i *Items) KeepAdmired(it Item) {
	if i.Inventory != nil && i.Shareables != nil && i.storeRoute(it, true) {
		i.Inventory.Add(it)
	}
	i.EndAdmiring()
}

// BarterPending reports an item handed over to barter for.
func (i *Items) BarterPending() bool { return i.Barter != nil && i.Barter.Pending }

// ClearBarter clears the hand-over.
func (i *Items) ClearBarter() {
	if i.Barter != nil {
		i.Barter.Pending = false
	}
}

// BarterCooldown is the barter description's hurt cooldown in seconds.
func (i *Items) BarterCooldown() int32 {
	if i.Barter == nil {
		return 0
	}
	return i.Barter.Config.HurtCooldown
}

// PendingEquip is the stack waiting for equip_item.
func (i *Items) PendingEquip() (Item, bool) {
	if i.Equip == nil || !i.Equip.Pending {
		return Item{}, false
	}
	return i.Equip.Item, true
}

// ClearPendingEquip drops the waiting stack.
func (i *Items) ClearPendingEquip() {
	if i.Equip != nil {
		i.Equip.Pending = false
	}
}

// ShareOffers appends what the mob may give away: with an empty
// hand one offer per kind of item in the inventory, else the hand.
func (i *Items) ShareOffers(dst []ShareOffer) []ShareOffer {
	if i.Inventory == nil {
		return dst
	}
	h := i.Body.Slot(SlotMainhand)
	if !h.Empty() {
		if n, _ := i.shareAmount(h, true); n != 0 {
			dst = append(dst, ShareOffer{Slot: -1, Item: h})
		}
		return dst
	}
	start := len(dst)
	for k := range i.Inventory.Size() {
		v := i.Inventory.Slot(k)
		if v.Empty() || i.offered(dst[start:], v) {
			continue
		}
		if n, out := i.shareAmount(v, false); n != 0 {
			dst = append(dst, ShareOffer{Slot: int32(k), Item: out})
		}
	}
	return dst
}

// offered reports an offer of the item's kind already in the list.
func (i *Items) offered(offers []ShareOffer, it Item) bool {
	for _, o := range offers {
		if i.Rules.SameKind(it, o.Item) {
			return true
		}
	}
	return false
}

// SharesWith reports a mob with shareables to share with.
func (i *Items) SharesWith(a Actor) bool {
	if !a.IsMob() {
		return false
	}
	o := i.Body.ItemsOf(a)
	return o != nil && o.Shareables != nil
}

// ShareWanted reports that the other mob wants more of the item than its
// hand holds, whatever the hand holds.
func (i *Items) ShareWanted(other Actor, it Item) bool {
	o := i.Body.ItemsOf(other)
	if o == nil {
		return false
	}
	var held int32
	if h := o.slot(SlotMainhand); !h.Empty() {
		held = h.Count
	}
	return o.WantAmount(it) > held
}

// TakeShare takes the offered stack out of the inventory: the slot's own
// item by count, a crafted one by its recipe's share of the slot's item.
func (i *Items) TakeShare(o ShareOffer) Item {
	if o.Slot < 0 || i.Inventory == nil || int(o.Slot) >= i.Inventory.Size() {
		return i.Body.Slot(SlotMainhand)
	}
	s := i.Inventory.Slot(int(o.Slot))
	if o.Item.Name == s.Name {
		i.Inventory.Take(s, o.Item.Count)
	} else if k, ok := i.Rules.Recipe(o.Item, s); ok {
		i.Inventory.Take(s, o.Item.Count*k)
	}
	return o.Item
}

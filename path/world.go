// Package path finds paths for mobs the way BDS's pathfinder does: an A*
// search over block nodes, each block classified into a node type with a
// cost.
package path

// Pos is a block position.
type Pos struct{ X, Y, Z int32 }

// Add returns p moved by o.
func (p Pos) Add(o Pos) Pos { return Pos{p.X + o.X, p.Y + o.Y, p.Z + o.Z} }

// Vec3 is a position in the world.
type Vec3 struct{ X, Y, Z float32 }

// Box is an axis-aligned box. A box with Min not below Max on some axis has
// no volume.
type Box struct{ Min, Max Vec3 }

// HasVolume reports whether the box encloses any space.
func (b Box) HasVolume() bool {
	return b.Min.X < b.Max.X && b.Min.Y < b.Max.Y && b.Min.Z < b.Max.Z
}

// Block is a block state as the World numbers it.
type Block uint32

// Props are block properties. Each bit is the bit BDS 1.26.52 uses, so a
// host can fill them from the same block classes.
type Props uint64

// The block properties the pathfinder reads, named after the blocks that
// have them in vanilla.
const (
	PropStairs        Props = 1 << 0
	PropSlab          Props = 1 << 1
	PropHopper        Props = 1 << 2
	PropTopSnow       Props = 1 << 3
	PropFenceGate     Props = 1 << 4
	PropLeaves        Props = 1 << 5
	PropFence         Props = 1 << 6 // fences and walls
	PropCarpet        Props = 1 << 7
	PropButton        Props = 1 << 8
	PropDoor          Props = 1 << 9
	PropTrapdoor      Props = 1 << 13
	PropSign          Props = 1 << 14
	PropSmallSolid    Props = 1 << 15 // carpet, shulker box, ender chest
	PropPressurePlate Props = 1 << 16
	// PropHurts marks blocks that hurt mobs standing in or on them: fire,
	// campfires, magma, sweet berry bushes, cactus.
	PropHurts Props = 1 << 22
	// PropHurtsOnContact marks blocks that hurt mobs that touch them:
	// cactus, sweet berry bushes.
	PropHurtsOnContact Props = 1 << 27
	// PropInnerFloor is bit 28: blocks with a floor inside them (cauldron,
	// composter). A mob standing in one aims at the top of its box.
	PropInnerFloor Props = 1 << 28
	// PropNoStepBox is bit 30 (honey): a mob in the block, or standing on it with
	// nothing or a carpet at its feet, cannot step up.
	PropNoStepBox Props = 1 << 30
)

// Material is a BDS MaterialType number.
type Material uint8

// The material types the pathfinder reads.
const (
	MaterialAir   Material = 0
	MaterialWater Material = 5
	MaterialLava  Material = 6
	// Material10 makes a node type NodeAvoid.
	Material10 Material = 10
	// MaterialPortal counts like a door for isFree and is blocked with
	// FlagAvoidMaterialPortal.
	MaterialPortal Material = 16
)

// Kind is a block the pathfinder treats specially, by its identity rather
// than its properties.
type Kind uint8

// The blocks with special rules.
const (
	KindOther Kind = iota
	KindAir
	KindMagma
	KindCampfire // campfire and soul campfire
	KindHoney
	KindIronDoor
	KindPowderSnow
	KindShelf
	KindScaffolding
	KindWater // water and flowing water
	KindChest
)

// BlockInfo is what the pathfinder knows about a block state. It must not
// change while a search runs.
type BlockInfo struct {
	Kind     Kind
	Props    Props
	Material Material
	// Solid matches BDS; SolidBlocking is BDS's blocks-motion test.
	Solid, SolidBlocking bool
	// MaterialSolid is the block material's solid flag, which the flier start tests above
	// and below the mob.
	MaterialSolid bool
	// Open is the state of open_bit (fence gates, trapdoors).
	Open bool
	// Extinguished is the state of a campfire.
	Extinguished bool
	// Arms are the sides a fence, pane or bar joins (the connection states), as Arm
	// bits. A mob that starts inside a fence uses them to find its way out.
	Arms uint8
	// NoWaterRise is the block flag (byte 184 bit 0 in BDS) that stops a
	// floating swimmer's start from rising through water.
	NoWaterRise bool
	// Flowing is set for flowing water; still water is the same Kind.
	Flowing bool
	// VisualTop is the top of the block's visual shape, as a height inside
	// the block (still water is lower than a full block).
	VisualTop float32
}

// World answers the pathfinder's block questions. A search calls it from one
// goroutine; it must stay valid for the whole search.
type World interface {
	// Block returns the block in the main layer at p.
	Block(p Pos) Block
	// Liquid returns the block in the liquid layer at p.
	Liquid(p Pos) Block
	// Info returns the static information for b. It is called often, so it
	// should be a table lookup.
	Info(b Block) *BlockInfo
	// CollisionBox returns b's collision box at p in world coordinates.
	CollisionBox(b Block, p Pos) Box
	// MinY returns the dimension's lowest block height.
	MinY() int32
	// Pathable reports whether a mob may move through b going from from
	// to to, as BDS decides it. By default
	// a block is pathable when its material does not block motion; doors,
	// slabs, top snow and liquids have their own rules.
	Pathable(b Block, from, to Pos) bool
}

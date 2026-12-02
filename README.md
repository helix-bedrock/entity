<div align="center">

<img src=".github/helix-mark.svg" alt="Helix" width="120">

<p>
  <b>Vanilla Minecraft: Bedrock Edition mob AI</b><br>
  Goals, pathfinding, movement, spawning and the entity packets
</p>

[![Minecraft](https://img.shields.io/badge/minecraft-v1.26.60_(Bedrock)-black)](https://feedback.minecraft.net/hc/en-us/sections/360001186971-Release-Changelogs)
[![Go](https://img.shields.io/badge/go-1.26-00ADD8?logo=go&logoColor=white)](https://go.dev/)
[![License](https://img.shields.io/badge/license-noncommercial-orange)](LICENSE)
[![Status](https://img.shields.io/badge/status-in_progress-orange)](STATUS.md)
[![Discord](https://img.shields.io/discord/1568071670097518763?label=discord&logo=discord&logoColor=white&color=5865F2)](https://discord.gg/Fbmc69Gqr7)

</div>

## Why entity?

Custom Bedrock servers usually write mob AI that only looks like vanilla: mobs wander, chase and
spawn differently, and farms and contraptions that depend on vanilla behaviour break. entity aims to
be a one-to-one copy of how BDS runs mobs, while every goal, number and physics step stays
replaceable. It is part of [Helix](https://github.com/helix-bedrock), but it is its own engine: it
talks to the world only through small interfaces (`World`, `Mob`, `Navigator`), so any Go server can
use it.

It is the project's **main focus right now**: every entity in the game, with a fully working AI
system.

## How it is checked

Everything comes from the decompiled Bedrock Dedicated Server (BDS) 1.26.52, and goals added or
changed since come from 1.26.60: the same rules, numbers and random draws in the same order, quirks
included. Each goal cites the BDS function addresses it was read from. The decompiled code is
**not** in this repo; it was only used to read how the game works.

## Quick Start

```shell
go get github.com/helix-bedrock/entity
```

```go
// w implements behavior.World; m implements behavior.Targeter for one of your mobs.
var goals goal.Selector
goals.Add(1, behavior.NewNearestAttackable(w, m, behavior.DefaultNearestAttackable))
goals.Add(6, behavior.NewStroll(w, m, behavior.DefaultStroll))
goals.Add(7, behavior.NewLookAt(w, m, behavior.DefaultLookAt))

goals.Tick(noAI) // every tick, from the mob's own tick
```

Each mob's goals run on that mob's tick, so mobs can be ticked on many threads.

## Packages

| Package | What it does |
|---|---|
| [`goal`](goal) | The goal selector |
| [`behavior`](behavior) | The vanilla goals (`minecraft:behavior.*`) |
| [`path`](path) | The pathfinder |
| [`nav`](nav) | The navigation components |
| [`move`](move) | The move controls |
| [`physics`](physics) | Mob movement and collision |
| [`definition`](definition) | Entity files: component groups, events, filters, properties |
| [`component`](component) | Builds a mob's goals, navigation, movement, sensors and state from its components |
| [`sensor`](sensor) | Timers, the scheduler and the sensors that fire a mob's events |
| [`state`](state) | A mob's own state components (age, breeding, taming, anger, riding, breathing and the rest) |
| [`spawn`](spawn) | The natural spawner (moving to Helix) |
| [`netsync`](netsync) | The entity packets, as BDS 1.26.60 sends them |

Items, inventories, players and spawning belong to the engine; entity reaches them through
interfaces.

## Roadmap

What works today, what is left and the state of every goal is in [STATUS.md](STATUS.md).

| Part | State |
|---|---|
| Goal selector, pathfinding, navigation | ✅ done |
| All 178 vanilla goals | 🟡 written from BDS; a few small gaps |
| Entity definitions (groups, events, filters, properties) | ✅ written from BDS 1.26.60 |
| Components, sensors and mob state | 🟡 every vanilla component read; some logic still from 1.21.3 |
| Physics | 🟡 water currents, slime, honey and riding done; a few parts left |
| Entity packets | 🟡 written from BDS 1.26.60; a few fields left |
| Tested in game | 🟡 running in [Helix](https://github.com/helix-bedrock/helix), one mob at a time |

**The goal is to match the latest Minecraft version exactly**, and to follow each Minecraft update.

## Contributing

- **Found a bug or a difference from vanilla?** Open an [issue](https://github.com/helix-bedrock/entity/issues)
- **Want to contribute code?** Read the [contributing guide](https://github.com/helix-bedrock/.github/blob/main/CONTRIBUTING.md)
  and the [AI policy](https://github.com/helix-bedrock/.github/blob/main/AI_POLICY.md)

## License

Noncommercial use only: [PolyForm Noncommercial 1.0.0](LICENSE) with Helix's
[extra permissions](ADDITIONAL-PERMISSIONS.md). Anyone may use it, run servers with it
(even ones that make money) and sell their own plugins, but nobody may sell Helix or its
code. Helix's game behaviour is re-engineered from Minecraft's Bedrock Dedicated Server;
see [NOTICE.md](NOTICE.md). Not an official Minecraft product. Not approved by or
associated with Mojang or Microsoft.

Mojang's vanilla data it reads lives in [helix-data](https://github.com/helix-bedrock/helix-data).

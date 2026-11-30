# terminator

a 2-player fighting game that runs entirely in the terminal. no client install, no browser tab — both players just SSH in, pick a name, and fight.

---

## what it is

i built this around a question: what's the minimum surface area someone needs to play a game with a friend? turns out it's just SSH. if you have a terminal you can play. the game itself runs on a server as a Go binary; it spins up an SSH server internally, and each connection gets handed a full TUI built with Bubble Tea. two players, one shared state, real-time physics, all over encrypted SSH.

the fighting itself is a small arcade game with:
- **jump arcs** — real parabolic gravity, `Vy` decays each tick, you can go airborne and kick from up there
- **a parry window** — tap block within 150ms of getting hit and you get a perfect parry: zero damage, attacker gets stunned, +20 SP for you. it's tight enough to feel rewarding when you land it
- **guard break** — holding block drains your guard meter. if it hits zero you're stunned for two seconds, wide open
- **double-tap dash** — press the same direction twice fast enough and you dash with motion blur (`░`) dust trails
- **super attack** — fill up 100 SP and fire the Mega Railgun, a full-width beam that shakes the arena border

a third person connecting becomes a spectator and watches the live match stream.

---

## how i built it

**the lobby/state model:** one global `Lobby` struct holds the game state and a map of subscriber channels. each SSH session gets its own channel and receives a copy of the state every frame (~15Hz). the game tick runs on its own goroutine with a mutex around any state mutation — inputs, physics, particle updates, knockback, all locked. this was the main design challenge: keeping the state consistent without blocking the render loop too long.

**physics tick vs render:** the game clock is a `setInterval` equivalent in Go — a `time.Ticker` at 66ms per tick. the Bubble Tea model just receives state snapshots and renders them. they're completely separate: the ticker pushes state, the TUI pulls it. this means the physics doesn't drift if someone's terminal is slow to redraw.

**the parry timing:** the `BlockTimer` counter starts at 1 when you press block. the parry check is `BlockTimer <= 3`, which at 66ms/tick gives roughly a 200ms window. i tweaked this by feel — too tight and nobody could land it, too loose and you could just mash block and parry everything.

**the sprites:** they're just hardcoded ASCII string slices. each fighter has 10 states (idle, punch, kick, jump, air kick, block, parry, hurt, guard break, super) and the view just picks the right slice based on the fighter's current `ActionState`. stamping them onto the arena is a rune-level write into a string slice representing the stage rows.

---

## what was hard

**coordinating SSH sessions without a framework.** `gliderlabs/ssh` does the heavy lifting but wiring its handler into Bubble Tea required feeding the SSH session's `stdin`/`stdout` directly into the TUI program as custom input/output. if you get it wrong nothing renders at all.

**the rune-stamping renderer.** pasting a 6-line ASCII sprite onto a 76-character-wide string grid means working at the rune level (not byte level — some characters are multi-byte). missed this at first and the sprites came out garbled. `[]rune(string)` and `string([]rune)` saved it.

**multiplayer state without overcomplicating it.** i avoided a proper ECS or event queue and just used one mutex-locked struct and broadcast channels. it works for two players. it would need rethinking at scale but for a demo game it's the right amount of complexity.

---

## how to run it

### option 1: download a release (no Go needed)

grab the single executable for your OS from the [GitHub Releases](https://github.com/nkundabella/multiplayer-terminal-game/releases) page and run it — it creates `host_key` automatically on first launch.

**Windows:**
```powershell
.\terminator-windows-amd64.exe
```

**macOS / Linux:**
```bash
chmod +x ./terminator-darwin-arm64   # or darwin-amd64 / linux-amd64
./terminator-darwin-arm64
```

### option 2: run from source

you need Go installed (1.21+).

```bash
cd game
go run main.go
```

then in two separate terminals:

```bash
ssh -p 2222 YourName@localhost
```

player 1 joins, waits. player 2 joins, fight starts. a third terminal connection becomes a spectator.

---

## controls

| key | action |
|-----|--------|
| `A` / `D` | walk left / right |
| `A A` / `D D` (double-tap) | dash with dust trail |
| `W` / `↑` | jump |
| `J` / `1` | cyber jab (fast, low damage) |
| `K` / `2` | plasma kick (heavy, knockback) |
| `W` then `K` | airborne dive kick |
| `L` / `3` / `S` / `↓` | block (hold = guard drain, tap on impact = perfect parry) |
| `Space` / `4` | mega railgun super (need 100 SP) |
| `Q` / `Esc` | quit |

---

## ai disclosure

i used an AI assistant while building this — mostly to get the initial SSH-to-BubbleTea wiring right (the first version that actually rendered something), and to sanity-check the mutex patterns. the physics system, the parry timing, the lobby architecture, the sprite design, and all the balancing decisions are mine. if something in the combat feel is off, that's on me too.

---

## project structure

```
terminator/
├── game/
│   ├── main.go           ← the whole game: SSH server, physics, TUI, sprites
│   ├── go.mod / go.sum   ← dependencies
│   ├── host_key          ← SSH host key (generated once, committed)
│   └── game_server.exe   ← prebuilt Windows binary (gitignored in prod)
└── README.md
```

---

## license

MIT.

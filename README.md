# 🥊 TERMINATOR: MECHA COMBAT ARENA
> *A Zero-Install, Real-Time Multiplayer Fighting Game Engine Built for the Terminal over SSH.*

---

## 🌟 Overview

**Terminator: Mecha Combat Arena** is an arcade-style, 2-player competitive fighting game rendered entirely inside the terminal. Players connect to the server via standard **SSH**—no game installations, web browsers, graphics drivers, or client software required. If a player has a command line (`Terminal`, `PowerShell`, `iTerm2`), they can drop straight into combat.

The game is designed with a **cyberpunk arcade aesthetic**, utilizing Unicode quadrant block elements for high-density sprite graphics, 24-bit TrueColor styling, dynamic particle physics, and frame-perfect combat mechanics inspired by *Street Fighter* and *Tekken*.

---

## 🛠️ The Technology Stack

```
                        ┌────────────────────────┐
                        │   SSH Client (Player)  │
                        └───────────┬────────────┘
                                    │  Encrypted SSH Connection (PTY)
                                    ▼
                        ┌────────────────────────┐
                        │    Gliderlabs SSH      │
                        └───────────┬────────────┘
                                    │  Pipes Stdin/Stdout
                                    ▼
┌────────────────────────────────────────────────────────────────────────┐
│                        Go (Golang) Application                         │
│                                                                        │
│   ┌────────────────────────┐              ┌────────────────────────┐   │
│   │   Bubble Tea Engine    │ ◄──────────► │    Lobby & Broadcast   │   │
│   │ (Model - Update - View)│  Go Channels │       Hub (Mutex)      │   │
│   └───────────┬────────────┘              └────────────────────────┘   │
│               │                                                        │
│               ▼                                                        │
│   ┌────────────────────────┐                                           │
│   │   Lip Gloss Styling    │                                           │
│   │ (TrueColor & Layouts)  │                                           │
│   └────────────────────────┘                                           │
└────────────────────────────────────────────────────────────────────────┘
```

### 1. **Go (Golang)**
- **Why Go?** Go provides lightweight concurrency via goroutines and channels, exceptional performance, and cross-platform compilation into a single dependency-free static binary.

### 2. **Charm.sh Bubble Tea (`github.com/charmbracelet/bubbletea`)**
- Implements **The Elm Architecture (TEA)** inside the terminal:
  - **Model:** Represents all game state (positions, velocities, shield stamina, health, animations, particles).
  - **Update:** Responds to keyboard inputs, network updates, and tick events.
  - **View:** Transforms state into formatted ANSI terminal buffer output.
- Operates on the terminal's **Alternate Screen Buffer** (`tea.WithAltScreen()`) so exiting the game restores the user's previous shell without clutter.

### 3. **Charm.sh Lip Gloss (`github.com/charmbracelet/lipgloss`)**
- The "CSS of the Terminal". Handles:
  - 24-bit TrueColor neon gradients (Cyan `#00F0FF`, Magenta `#FF007F`, Electric Purple `#BD00FF`, Gold `#FFE600`).
  - Double-line and rounded unicode borders.
  - Responsive layout alignment (horizontal splits, center alignment).

### 4. **Gliderlabs SSH (`github.com/gliderlabs/ssh`)**
- Acts as an in-process, pure Go SSH server.
- Instead of spawning bash or granting filesystem access, it intercepts the client's allocated pseudo-terminal (**PTY**) and redirects standard input/output straight into the Bubble Tea TUI.
- Manages cryptographic host key verification (`host_key`) to ensure secure encrypted sessions.

---

## 🕹️ Game Engine & Combat Mechanics

### 1. **Physics & Movement**
- **Parabolic Gravity Arc:** Jump impulse with gravity decay ($V_y$) allows jumping over rival attacks.
- **Double-Tap Quick Dash:** Rapidly pressing `A-A` or `D-D` performs a high-velocity dash with motion-blur dust trails (`░`).
- **Dynamic Knockback:** Heavy attacks physically push the opponent backward across the arena stage.

### 2. **Combat Systems**
- **Cyber Jab:** Fast, low-commitment head punch.
- **Plasma Kick:** Heavy impact kick dealing high damage and pushback.
- **Airborne Dive Kick:** High-altitude kick executed from mid-air that knocks rivals across the screen.
- **Mega Railgun Super:** Full-screen dual-barrel energy cannon beam that shatters the stage when Super Energy (`SP`) reaches 100.

### 3. **Defense & Counter Mechanics**
- **Precision Parry ("Just Frame"):** Tapping block within the first **150ms** of an incoming strike triggers a gold `⚡ PERFECT PARRY! ⚡`, completely negating damage, awarding +20 SP, and staggering the attacker into a counter-attack recovery window.
- **Guard Stamina & Guard Break:** Holding block drains shield stamina. Sustained defense under pressure results in a **Guard Break** (`💫`), leaving the player stunned and helpless for 2 seconds.

### 4. **Visual Effects (VFX)**
- **Hit Particles:** Directional impact sparks (`💥`, `✨`, `⚡`, `💨`) with physics drift.
- **Screen Shake:** Heavy impacts and Super beams dynamically vibrate the arena border.

---

## 👥 Multiplayer Architecture

- **Session Assignment:**
  - Client 1 = **Player 1 (`Cyber-Ninja`)**
  - Client 2 = **Player 2 (`War-Mech`)**
  - Client 3+ = **Spectators** (live match streaming)
- **Shared Lobby Hub:** State synchronization occurs via thread-safe Go channels (`sync.Mutex`). Any action or physics update on one client is broadcast in real time (~15Hz) to all connected players with near-zero latency.

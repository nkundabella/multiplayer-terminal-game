package main

import (
	crand "crypto/rand"
	"crypto/rsa"
	"crypto/x509"
	"encoding/pem"
	"fmt"
	"log"
	"math/rand"
	"os"
	"os/signal"
	"strings"
	"sync"
	"syscall"
	"time"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/gliderlabs/ssh"
)

const port = "2222"
const arenaWidth = 76
const stageHeight = 11 // 11 rows for jumping room and particles

// -----------------------------------------------------------------
// sprite sheets — 10 states per fighter, 6 rows each.
// p1 faces right, p2 faces left (mirrored manually, not flipped).
// -----------------------------------------------------------------

type FighterSprite struct {
	Idle       []string
	Punch      []string
	Kick       []string
	Jump       []string
	AirKick    []string
	Block      []string
	Parry      []string
	Hurt       []string
	GuardBreak []string
	Super      []string
}

// Player 1 (CYBER-NINJA: Facing Right)
var p1Sprites = FighterSprite{
	Idle: []string{
		"   ▄████▄   ",
		"  █▒░▀█▀░▒█  ",
		" ▓█████████▓ ",
		" ░▒███████▒░ ",
		"   ██   ██   ",
		"  ▄██   ██▄  ",
	},
	Punch: []string{
		"   ▄████▄    ",
		"  █▒░▀█▀░▒█  ",
		" ▓█████████▓═╬►⚡",
		" ░▒███████▒░ ",
		"   ██   ██   ",
		"  ▄██   ██▄  ",
	},
	Kick: []string{
		"    ▄████▄   ",
		"   █▒░▀█▀░▒█ ",
		"  ▓████████▓ ",
		"  ░▒███████▒░",
		"   ██  ▄████▓►💥",
		"  ▄██        ",
	},
	Jump: []string{
		"   ▄████▄   ",
		"  █▒░▀█▀░▒█  ",
		" ▓█████████▓ ",
		" ░▒███████▒░ ",
		"   ▄█▀ ▀█▄   ",
		"   ▀     ▀   ",
	},
	AirKick: []string{
		"   ▄████▄    ",
		"  █▒░▀█▀░▒█  ",
		" ▓█████████▓ ",
		"  ▀█▄  ▄████▓►💥",
		"    ▀█▄      ",
		"      ▀      ",
	},
	Block: []string{
		"   ▄████▄    ",
		"  █▒░▀█▀░▒█  ",
		" ▓█████████▓ ",
		" ░▒███████▒░ ",
		"  ███║█║███  ",
		"  ▀██║█║██▀  ",
	},
	Parry: []string{
		" ✨▄████▄✨  ",
		" ⚡█▒░▀█▀░▒█⚡ ",
		" ▓█████████▓ ",
		" ░▒███████▒░ ",
		"  ███║█║███  ",
		"  ▀██║█║██▀  ",
	},
	Hurt: []string{
		" 💥 ▄████▄   ",
		"   █>░▀█▀░<█ ",
		"   ▓███████▓ ",
		"   ░▒█████▒░ ",
		"    ██  ██   ",
		"   ▄██  ██▄  ",
	},
	GuardBreak: []string{
		" 💫 ▄████▄ 💫",
		"   █x░▀█▀░x█ ",
		"   ▓███████▓ ",
		"   ░▒█████▒░ ",
		"    ██  ██   ",
		"   ▄██  ██▄  ",
	},
	Super: []string{
		" ⚡ ▄████▄  ⚡",
		"   █▓░▀█▀░▓█ ",
		" ▓█████████▓═╬►═════███⚡💥",
		" ░▒███████▒░═╬►═════███⚡💥",
		"   ██   ██   ",
		"  ▄██   ██▄  ",
	},
}

// Player 2 (WAR-MECH: Facing Left)
var p2Sprites = FighterSprite{
	Idle: []string{
		"   ▄████▄   ",
		"  █▒░▀█▀░▒█  ",
		" ▓█████████▓ ",
		" ░▒███████▒░ ",
		"   ██   ██   ",
		"  ▄██   ██▄  ",
	},
	Punch: []string{
		"    ▄████▄   ",
		"   █▒░▀█▀░▒█ ",
		"⚡◄╬═▓█████████▓",
		"  ░▒███████▒░",
		"    ██   ██  ",
		"   ▄██   ██▄ ",
	},
	Kick: []string{
		"   ▄████▄    ",
		"  █▒░▀█▀░▒█  ",
		"  ▓████████▓ ",
		" ░▒███████▒░ ",
		"💥◄▓████▄  ██ ",
		"         ██▄ ",
	},
	Jump: []string{
		"   ▄████▄   ",
		"  █▒░▀█▀░▒█  ",
		" ▓█████████▓ ",
		" ░▒███████▒░ ",
		"   ▄█▀ ▀█▄   ",
		"   ▀     ▀   ",
	},
	AirKick: []string{
		"    ▄████▄   ",
		"   █▒░▀█▀░▒█ ",
		"  ▓█████████▓",
		"💥◄▓████▄  ▄█▀",
		"      ▄█▀    ",
		"      ▀      ",
	},
	Block: []string{
		"    ▄████▄   ",
		"   █▒░▀█▀░▒█ ",
		"  ▓█████████▓",
		"  ░▒███████▒░",
		"   ███║█║███ ",
		"   ▀██║█║██▀ ",
	},
	Parry: []string{
		"  ✨▄████▄✨ ",
		" ⚡█▒░▀█▀░▒█⚡ ",
		"  ▓█████████▓",
		"  ░▒███████▒░",
		"   ███║█║███ ",
		"   ▀██║█║██▀ ",
	},
	Hurt: []string{
		"   ▄████▄  💥",
		"  █>░▀█▀░<█  ",
		"  ▓███████▓  ",
		"  ░▒█████▒░  ",
		"    ██  ██   ",
		"   ▄██  ██▄  ",
	},
	GuardBreak: []string{
		" 💫 ▄████▄ 💫",
		"  █x░▀█▀░x█  ",
		"  ▓███████▓  ",
		"  ░▒█████▒░  ",
		"    ██  ██   ",
		"   ▄██  ██▄  ",
	},
	Super: []string{
		" ⚡ ▄████▄  ⚡",
		"  █▓░▀█▀░▓█  ",
		"💥⚡███═════◄╬═▓█████████▓",
		"💥⚡███═════◄╬═░▒███████▒░",
		"    ██   ██  ",
		"   ▄██   ██▄ ",
	},
}

const logoBanner = `
  ████████ ████████ ██████  ███    ███ ██ ███    ██  █████  ████████  ██████  ██████  
     ██    ██       ██   ██ ████  ████ ██ ████   ██ ██   ██    ██    ██    ██ ██   ██ 
     ██    █████    ██████  ██ ████ ██ ██ ██ ██  ██ ███████    ██    ██    ██ ██████  
     ██    ██       ██   ██ ██  ██  ██ ██ ██  ██ ██ ██   ██    ██    ██    ██ ██   ██ 
     ██    ████████ ██   ██ ██      ██ ██ ██   ████ ██   ██    ██     ██████  ██   ██ 
                    ═══ MECHA COMBAT PHYSICS ENGINE ═══`

// -----------------------------------------------------------------
// terminal styles — lipgloss is basically CSS for the terminal.
// -----------------------------------------------------------------

var (
	logoStyle = lipgloss.NewStyle().
			Foreground(lipgloss.Color("#FF0055")).
			Bold(true)

	p1Color = lipgloss.NewStyle().Foreground(lipgloss.Color("#00F0FF")).Bold(true)
	p2Color = lipgloss.NewStyle().Foreground(lipgloss.Color("#FF007F")).Bold(true)

	meterBorder = lipgloss.NewStyle().
			Border(lipgloss.DoubleBorder()).
			BorderForeground(lipgloss.Color("#BD00FF")).
			Padding(0, 2)

	alertStyle = lipgloss.NewStyle().
			Bold(true).
			Foreground(lipgloss.Color("#FFE600"))

	parryAlert = lipgloss.NewStyle().
			Bold(true).
			Foreground(lipgloss.Color("#FFD700")).
			Background(lipgloss.Color("#5E2D79")).
			Padding(0, 1)

	spectatorBadge = lipgloss.NewStyle().
			Foreground(lipgloss.Color("#A4B0BE")).
			Italic(true)
)

// -----------------------------------------------------------------
// game state and physics
// Fighter holds everything about one player: position, altitude, velocity,
// action state, timers, guard meter, super energy, combo counter.
// CombatState is the full snapshot that gets broadcast to every client.
// -----------------------------------------------------------------

type ActionState int

const (
	StateIdle ActionState = iota
	StatePunch
	StateKick
	StateJump
	StateAirKick
	StateBlock
	StateParry
	StateHurt
	StateGuardBreak
	StateSuper
)

// Dynamic Particle Spark
type Particle struct {
	X    int
	Y    int
	Char string
	Life int
}

type Fighter struct {
	ID        int
	Name      string
	HP        int
	MaxHP     int
	Shield    int // 0 to 100 Guard meter
	Energy    int // 0 to 100 Super meter
	Pos       int // Horizontal X
	Altitude  int // Vertical Y (0 = Ground, 1..4 = Airborne)
	Vy        int // Vertical velocity
	State     ActionState
	StateTime int
	Combo     int
	Wins      int

	// Realistic Mechanics
	BlockTimer    int // Ticks holding block (for parry window & guard decay)
	LastTapLeft   time.Time
	LastTapRight  time.Time
	IsDashing     bool
	DashDirection int
}

type CombatState struct {
	P1           *Fighter
	P2           *Fighter
	Spectators   int
	Round        int
	RoundTime    int
	FightStarted bool
	AnnounceText string
	CombatLog    []string
	Particles    []Particle
	ScreenShake  bool
}

type Lobby struct {
	mu          sync.Mutex
	subscribers map[int]chan CombatState
	nextID      int
	state       CombatState
}

var globalLobby = &Lobby{
	subscribers: make(map[int]chan CombatState),
	nextID:      1,
	state: CombatState{
		Round:        1,
		RoundTime:    99,
		FightStarted: false,
		AnnounceText: "WAITING FOR CHALLENGER (NEED 2 FIGHTERS)...",
		CombatLog:    []string{"⚡ Welcome to TERMINATOR: ADVANCED COMBAT ENGINE!"},
		Particles:    make([]Particle, 0),
	},
}

func init() {
	// game clock — 15Hz tick loop, independent of the render loop.
// physics, timers, particles, and state broadcasts all happen here.
// keeping this separate from BubbleTea means physics doesn't drift
// if someone's terminal is slow to redraw.
	go func() {
		ticker := time.NewTicker(66 * time.Millisecond)
		subTick := 0
		for range ticker.C {
			globalLobby.gameTick(&subTick)
		}
	}()
}

func (l *Lobby) gameTick(subTick *int) {
	l.mu.Lock()
	defer l.mu.Unlock()

	*subTick++
	// Every 15 ticks ~= 1 second
	if *subTick%15 == 0 && l.state.FightStarted && l.state.RoundTime > 0 {
		l.state.RoundTime--
		if l.state.RoundTime <= 0 {
			l.resolveTimeOut()
		}
	}

	l.state.ScreenShake = false

	// Update Particles
	activeParticles := make([]Particle, 0, len(l.state.Particles))
	for _, p := range l.state.Particles {
		p.Life--
		p.Y += rand.Intn(2) // Drift downwards slightly
		if p.Life > 0 && p.X >= 0 && p.X < arenaWidth && p.Y >= 0 && p.Y < stageHeight {
			activeParticles = append(activeParticles, p)
		}
	}
	l.state.Particles = activeParticles

	// Update Fighter Physics (Gravity, Shield Regrowth, State Timers)
	l.updateFighterPhysics(l.state.P1)
	l.updateFighterPhysics(l.state.P2)

	l.broadcastUnlocked()
}

func (l *Lobby) updateFighterPhysics(f *Fighter) {
	if f == nil {
		return
	}

	// 1. Gravity & Jump Physics
	if f.Altitude > 0 || f.Vy != 0 {
		f.Altitude += f.Vy
		f.Vy-- // Gravity pulling down
		if f.Altitude <= 0 {
			f.Altitude = 0
			f.Vy = 0
			if f.State == StateJump || f.State == StateAirKick {
				f.State = StateIdle
			}
		}
	}

	// 2. Action State Timers
	if f.StateTime > 0 {
		f.StateTime--
		if f.StateTime == 0 {
			if f.State == StateGuardBreak {
				f.Shield = 50 // Recover half shield after guard break
			}
			if f.Altitude > 0 {
				f.State = StateJump
			} else {
				f.State = StateIdle
			}
			f.IsDashing = false
		}
	}

	// 3. Shield Regeneration / Decay
	if f.State == StateBlock {
		f.BlockTimer++
		f.Shield -= 1 // Blocking continuously slowly drains stamina
		if f.Shield <= 0 {
			f.Shield = 0
			f.State = StateGuardBreak
			f.StateTime = 20 // Stunned for 20 frames!
			l.state.AnnounceText = fmt.Sprintf("💥 GUARD BREAK! %s is STUNNED!", f.Name)
			l.spawnSparks(f.Pos+6, stageHeight-f.Altitude-3, "💫", 8)
		}
	} else if f.State != StateGuardBreak {
		f.BlockTimer = 0
		if f.Shield < 100 {
			f.Shield += 1 // Naturally regenerate shield
		}
	}
}

func (l *Lobby) Join(name string) (int, chan CombatState) {
	l.mu.Lock()
	defer l.mu.Unlock()

	id := l.nextID
	l.nextID++

	ch := make(chan CombatState, 8)
	l.subscribers[id] = ch

	if l.state.P1 == nil {
		l.state.P1 = &Fighter{
			ID:       id,
			Name:     name,
			HP:       100,
			MaxHP:    100,
			Shield:   100,
			Pos:      6,
			Altitude: 0,
			State:    StateIdle,
			Energy:   20,
		}
		l.state.AnnounceText = fmt.Sprintf("🎮 %s JOINED AS P1 (CYBER-NINJA)! Waiting for P2...", name)
		l.state.AnnounceText = fmt.Sprintf("🎮 %s JOINED AS P1 (CYBER-NINJA)! Waiting for P2...", name)
	} else if l.state.P2 == nil {
		l.state.P2 = &Fighter{
			ID:       id,
			Name:     name,
			HP:       100,
			MaxHP:    100,
			Shield:   100,
			Pos:      arenaWidth - 20,
			Altitude: 0,
			State:    StateIdle,
			Energy:   20,
		}
		l.state.FightStarted = true
		l.state.RoundTime = 99
		l.state.AnnounceText = fmt.Sprintf("🔥 ROUND %d: %s VS %s — FIGHT!", l.state.Round, l.state.P1.Name, l.state.P2.Name)
	} else {
		l.state.Spectators++
		l.state.AnnounceText = fmt.Sprintf("👀 %s is spectating the battle!", name)
	}

	l.broadcastUnlocked()
	return id, ch
}

func (l *Lobby) Leave(id int) {
	l.mu.Lock()
	defer l.mu.Unlock()

	delete(l.subscribers, id)

	if l.state.P1 != nil && l.state.P1.ID == id {
		l.state.AnnounceText = fmt.Sprintf("🚪 %s (P1) forfeited the match!", l.state.P1.Name)
		l.state.P1 = nil
		l.state.FightStarted = false
	} else if l.state.P2 != nil && l.state.P2.ID == id {
		l.state.AnnounceText = fmt.Sprintf("🚪 %s (P2) forfeited the match!", l.state.P2.Name)
		l.state.P2 = nil
		l.state.FightStarted = false
	} else {
		if l.state.Spectators > 0 {
			l.state.Spectators--
		}
	}

	l.broadcastUnlocked()
}

func (l *Lobby) HandleInput(id int, key string) {
	l.mu.Lock()
	defer l.mu.Unlock()

	if !l.state.FightStarted || l.state.P1 == nil || l.state.P2 == nil {
		return
	}

	isP1 := l.state.P1.ID == id
	isP2 := l.state.P2.ID == id
	if !isP1 && !isP2 {
		return
	}

	attacker := l.state.P1
	defender := l.state.P2
	if isP2 {
		attacker = l.state.P2
		defender = l.state.P1
	}

	// Stunned / GuardBroken cannot act
	if attacker.State == StateHurt || attacker.State == StateGuardBreak {
		return
	}

	now := time.Now()
	distX := defender.Pos - attacker.Pos
	if distX < 0 {
		distX = -distX
	}
	distY := defender.Altitude - attacker.Altitude
	if distY < 0 {
		distY = -distY
	}

	switch key {
	// --- Movement & Double-Tap Dash ---
	case "left", "a":
		step := 2
		if now.Sub(attacker.LastTapLeft) < 300*time.Millisecond {
			step = 6 // DASH!
			attacker.IsDashing = true
			l.spawnSparks(attacker.Pos+12, stageHeight-attacker.Altitude-1, "░", 4)
		}
		attacker.LastTapLeft = now

		if isP1 {
			// P1 moves left (backwards) down to boundary
			if attacker.Pos-step >= 2 {
				attacker.Pos -= step
			} else {
				attacker.Pos = 2
			}
		} else {
			// P2 moves left (forward towards P1) - cannot walk through P1
			if attacker.Pos-step > defender.Pos+14 {
				attacker.Pos -= step
			} else {
				attacker.Pos = defender.Pos + 14
			}
		}

	case "right", "d":
		step := 2
		if now.Sub(attacker.LastTapRight) < 300*time.Millisecond {
			step = 6 // DASH!
			attacker.IsDashing = true
			l.spawnSparks(attacker.Pos, stageHeight-attacker.Altitude-1, "░", 4)
		}
		attacker.LastTapRight = now

		if isP1 {
			// P1 moves right (forward towards P2) - cannot walk through P2
			if attacker.Pos+step+14 < defender.Pos {
				attacker.Pos += step
			} else {
				attacker.Pos = defender.Pos - 14
			}
		} else {
			// P2 moves right (backwards) - cannot go beyond right wall (arenaWidth - 16)
			if attacker.Pos+step <= arenaWidth-16 {
				attacker.Pos += step
			} else {
				attacker.Pos = arenaWidth - 16
			}
		}

	// --- Jump (Parabolic Gravity Arc) ---
	case "up", "w":
		if attacker.Altitude == 0 {
			attacker.Altitude = 1
			attacker.Vy = 3 // Initial jump impulse
			attacker.State = StateJump
			l.spawnSparks(attacker.Pos+6, stageHeight-1, "💨", 3)
		}

	// --- Attacks ---
	case "j", "1": // Fast Punch
		if attacker.Altitude > 0 {
			attacker.State = StateAirKick
			attacker.StateTime = 4
			if distX <= 16 && distY <= 2 {
				l.applyHit(attacker, defender, 12, 10, "AIR DIVE PUNCH")
			}
		} else {
			attacker.State = StatePunch
			attacker.StateTime = 4
			if distX <= 16 && distY <= 1 {
				l.applyHit(attacker, defender, 8, 8, "CYBER JAB")
			}
		}

	case "k", "2": // Heavy Kick / Airborne Dive Kick
		if attacker.Altitude > 0 {
			attacker.State = StateAirKick
			attacker.StateTime = 5
			if distX <= 18 && distY <= 2 {
				l.applyHit(attacker, defender, 18, 15, "AIRBORNE DIVE KICK")
			}
		} else {
			attacker.State = StateKick
			attacker.StateTime = 5
			if distX <= 18 && distY <= 1 {
				l.applyHit(attacker, defender, 15, 15, "PLASMA KICK")
			}
		}

	// --- Dynamic Defense: Precision Parry vs Block ---
	case "l", "3", "s", "down":
		attacker.State = StateBlock
		attacker.StateTime = 6
		attacker.BlockTimer = 1 // Starts within the frame-perfect Parry window

	// --- Mega Railgun Super ---
	case "space", "u", "4":
		if attacker.Energy >= 100 {
			attacker.State = StateSuper
			attacker.StateTime = 8
			attacker.Energy = 0
			l.state.ScreenShake = true
			if distX <= 38 && distY <= 2 {
				l.applyHit(attacker, defender, 38, 0, "💥 MEGA RAILGUN CANNON")
			}
			l.state.AnnounceText = fmt.Sprintf("⚡ %s FIRED THE MEGA RAILGUN CANNON!", attacker.Name)
			l.spawnSparks(attacker.Pos+16, stageHeight-attacker.Altitude-3, "⚡", 10)
		} else {
			l.state.AnnounceText = fmt.Sprintf("⚠️ %s: Super Energy not ready (%d/100)!", attacker.Name, attacker.Energy)
		}
	}

	l.broadcastUnlocked()
}

func (l *Lobby) applyHit(att *Fighter, def *Fighter, dmg int, energyGain int, attackName string) {
	att.Energy += energyGain
	if att.Energy > 100 {
		att.Energy = 100
	}

	impactX := def.Pos + 6
	impactY := stageHeight - def.Altitude - 3

	// --- parry check: BlockTimer <= 3 gives ~200ms window (3 ticks × 66ms).
	// tight enough to feel like a skill, loose enough to actually land. ---
	if def.State == StateBlock && def.BlockTimer <= 3 {
		def.State = StateParry
		def.StateTime = 6
		def.Energy += 20 // Big bonus for parrying!
		att.State = StateHurt
		att.StateTime = 6 // Attacker gets stunned into counter window!
		att.Combo = 0

		l.spawnSparks(impactX, impactY, "✨", 12)
		l.state.AnnounceText = fmt.Sprintf("⚡ PERFECT PARRY! %s staggered %s!", def.Name, att.Name)
		l.state.CombatLog = append(l.state.CombatLog, fmt.Sprintf("✨ %s PERFECTLY PARRIED %s's %s! (Counter Window Open!)", def.Name, att.Name, attackName))
		return
	}

	// --- standard block: chip damage (20% of raw hit) + guard drain ---
	if def.State == StateBlock {
		def.Shield -= dmg
		chipDmg := dmg / 5
		def.HP -= chipDmg
		att.Combo = 0
		def.Energy += 5
		l.spawnSparks(impactX, impactY, "🛡️", 4)
		l.state.CombatLog = append(l.state.CombatLog, fmt.Sprintf("🛡️ %s DEFLECTED %s's %s! (%d chip dmg)", def.Name, att.Name, attackName, chipDmg))
	} else {
		// --- clean hit: apply damage, stun defender, push them back ---
		def.HP -= dmg
		def.State = StateHurt
		def.StateTime = 5
		att.Combo++
		l.state.ScreenShake = true

		// Dynamic Knockback Momentum
		push := 4
		if att.State == StateAirKick || att.State == StateSuper {
			push = 8
		}
		if att.Pos < def.Pos {
			if def.Pos+push <= arenaWidth-16 {
				def.Pos += push
			} else {
				def.Pos = arenaWidth - 16
			}
		} else if att.Pos > def.Pos {
			if def.Pos-push >= 2 {
				def.Pos -= push
			} else {
				def.Pos = 2
			}
		}

		l.spawnSparks(impactX, impactY, "💥", 8)
		logMsg := fmt.Sprintf("💥 %s landed %s on %s! (-%d HP)", att.Name, attackName, def.Name, dmg)
		if att.Combo > 1 {
			logMsg += fmt.Sprintf(" [COMBO x%d!]", att.Combo)
		}
		l.state.CombatLog = append(l.state.CombatLog, logMsg)
	}

	if len(l.state.CombatLog) > 4 {
		l.state.CombatLog = l.state.CombatLog[len(l.state.CombatLog)-4:]
	}

	if def.HP <= 0 {
		def.HP = 0
		att.Wins++
		l.state.AnnounceText = fmt.Sprintf("🏆 K.O.! %s DEFEATED %s IN ROUND %d!", att.Name, def.Name, l.state.Round)
		l.resetRound()
	}
}

func (l *Lobby) spawnSparks(x, y int, char string, count int) {
	for i := 0; i < count; i++ {
		offsetX := rand.Intn(7) - 3
		offsetY := rand.Intn(5) - 2
		l.state.Particles = append(l.state.Particles, Particle{
			X:    x + offsetX,
			Y:    y + offsetY,
			Char: char,
			Life: rand.Intn(4) + 2,
		})
	}
}

func (l *Lobby) resolveTimeOut() {
	if l.state.P1 == nil || l.state.P2 == nil {
		return
	}
	if l.state.P1.HP > l.state.P2.HP {
		l.state.P1.Wins++
		l.state.AnnounceText = fmt.Sprintf("⏰ TIME UP! %s wins by health advantage!", l.state.P1.Name)
		l.state.AnnounceText = fmt.Sprintf("⏰ TIME UP! %s wins by health advantage!", l.state.P1.Name)
	} else if l.state.P2.HP > l.state.P1.HP {
		l.state.P2.Wins++
		l.state.AnnounceText = fmt.Sprintf("⏰ TIME UP! %s wins by health advantage!", l.state.P2.Name)
		l.state.AnnounceText = fmt.Sprintf("⏰ TIME UP! %s wins by health advantage!", l.state.P2.Name)
	} else {
		l.state.AnnounceText = "⏰ TIME UP! DRAW GAME!"
	}
	l.resetRound()
}

func (l *Lobby) resetRound() {
	l.state.Round++
	l.state.RoundTime = 99
	if l.state.P1 != nil {
		l.state.P1.HP = 100
		l.state.P1.Shield = 100
		l.state.P1.Pos = 6
		l.state.P1.Altitude = 0
		l.state.P1.Vy = 0
		l.state.P1.State = StateIdle
		l.state.P1.Combo = 0
	}
	if l.state.P2 != nil {
		l.state.P2.HP = 100
		l.state.P2.Shield = 100
		l.state.P2.Pos = arenaWidth - 20
		l.state.P2.Altitude = 0
		l.state.P2.Vy = 0
		l.state.P2.State = StateIdle
		l.state.P2.Combo = 0
	}
}

func (l *Lobby) broadcastUnlocked() {
	for _, ch := range l.subscribers {
		select {
		case ch <- l.state:
		default:
		}
	}
}

// -----------------------------------------------------------------
// BubbleTea client model — receives CombatState snapshots from the
// lobby channel and renders them. input goes straight to HandleInput.
// -----------------------------------------------------------------

type model struct {
	myID      int
	myName    string
	lobbyCh   chan CombatState
	state     CombatState
	termWidth int
}

func waitForCombatUpdate(ch chan CombatState) tea.Cmd {
	return func() tea.Msg {
		return <-ch
	}
}

func (m model) Init() tea.Cmd {
	return waitForCombatUpdate(m.lobbyCh)
}

func (m model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case CombatState:
		m.state = msg
		return m, waitForCombatUpdate(m.lobbyCh)

	case tea.WindowSizeMsg:
		m.termWidth = msg.Width

	case tea.KeyMsg:
		switch msg.String() {
		case "ctrl+c", "esc", "q":
			return m, tea.Quit
		default:
			globalLobby.HandleInput(m.myID, msg.String())
		}
	}
	return m, nil
}

// -----------------------------------------------------------------
// View() — builds the full terminal frame from the current state.
// layout: logo → HUD bars → announce banner → arena stage → combat log
// -----------------------------------------------------------------

func (m model) View() string {
	var b strings.Builder

	// Logo
	b.WriteString(logoStyle.Render(logoBanner))
	b.WriteString("\n")

	// P1 & P2 Info
	p1Name := "WAITING..."
	p1HP := 0
	p1Shield := 0
	p1Energy := 0
	p1Wins := 0
	if m.state.P1 != nil {
		p1Name = m.state.P1.Name
		p1HP = m.state.P1.HP
		p1Shield = m.state.P1.Shield
		p1Energy = m.state.P1.Energy
		p1Wins = m.state.P1.Wins
	}

	p2Name := "WAITING..."
	p2HP := 0
	p2Shield := 0
	p2Energy := 0
	p2Wins := 0
	if m.state.P2 != nil {
		p2Name = m.state.P2.Name
		p2HP = m.state.P2.HP
		p2Shield = m.state.P2.Shield
		p2Energy = m.state.P2.Energy
		p2Wins = m.state.P2.Wins
	}

	// 20-segment colored bar
	// 20-segment colored bar
	renderBar := func(val int, max int, fillChar string, color string) string {
		segments := (val * 20) / max
		if segments < 0 {
			segments = 0
		}
		if segments > 20 {
			segments = 20
		}
		filled := strings.Repeat(fillChar, segments)
		empty := strings.Repeat("░", 20-segments)
		return lipgloss.NewStyle().Foreground(lipgloss.Color(color)).Bold(true).Render(filled) +
			lipgloss.NewStyle().Foreground(lipgloss.Color("#444444")).Render(empty)
	}

	p1Bar := renderBar(p1HP, 100, "█", "#00F0FF")
	p2Bar := renderBar(p2HP, 100, "█", "#FF007F")

	p1GuardBar := renderBar(p1Shield, 100, "🛡️", "#00CEC9")
	p2GuardBar := renderBar(p2Shield, 100, "🛡️", "#00CEC9")

	p1SuperBar := renderBar(p1Energy, 100, "⚡", "#FFE600")
	p2SuperBar := renderBar(p2Energy, 100, "⚡", "#FFE600")

	// Top Match HUD
	hudLeft := fmt.Sprintf("%s (W:%d)\nHP [%s] %03d\nGD [%s] %03d\nSP [%s] %03d",
		p1Color.Render("P1: "+p1Name), p1Wins, p1Bar, p1HP, p1GuardBar, p1Shield, p1SuperBar, p1Energy)

	timerBlock := lipgloss.NewStyle().
		Bold(true).
		Foreground(lipgloss.Color("#FFE600")).
		Background(lipgloss.Color("#2D1B69")).
		Padding(0, 2).
		Render(fmt.Sprintf("⏱️ %02d\nROUND %d", m.state.RoundTime, m.state.Round))

	hudRight := fmt.Sprintf("%s (W:%d)\nHP [%s] %03d\nGD [%s] %03d\nSP [%s] %03d",
		p2Color.Render("P2: "+p2Name), p2Wins, p2Bar, p2HP, p2GuardBar, p2Shield, p2SuperBar, p2Energy)

	hud := lipgloss.JoinHorizontal(lipgloss.Center, hudLeft, "      ", timerBlock, "      ", hudRight)
	b.WriteString(meterBorder.Render(hud))
	b.WriteString("\n\n")

	// Announcement Banner
	announceBanner := alertStyle.Render(fmt.Sprintf("  🔔 %s", m.state.AnnounceText))
	if strings.Contains(m.state.AnnounceText, "PARRY") {
		announceBanner = parryAlert.Render(fmt.Sprintf("  ⚡ %s ⚡", m.state.AnnounceText))
	}
	b.WriteString(announceBanner)
	b.WriteString("\n\n")

	// arena is 11 rows tall (rows 0-9 in a cell grid, row 10 is the ground ═══).
	// keeping style pointers out of the string buffer until serialization prevents
	// ANSI escape codes from eating column slots and clipping Player 2.
	grid := make([][]stageCell, stageHeight-1)
	for r := 0; r < stageHeight-1; r++ {
		row := make([]stageCell, arenaWidth)
		for c := 0; c < arenaWidth; c++ {
			row[c] = stageCell{ch: " "}
		}
		grid[r] = row
	}

	// Stamp P1 with vertical altitude offset
	if m.state.P1 != nil {
		sprite := p1Sprites.Idle
		switch m.state.P1.State {
		case StatePunch:
			sprite = p1Sprites.Punch
		case StateKick:
			sprite = p1Sprites.Kick
		case StateJump:
			sprite = p1Sprites.Jump
		case StateAirKick:
			sprite = p1Sprites.AirKick
		case StateBlock:
			sprite = p1Sprites.Block
		case StateParry:
			sprite = p1Sprites.Parry
		case StateHurt:
			sprite = p1Sprites.Hurt
		case StateGuardBreak:
			sprite = p1Sprites.GuardBreak
		case StateSuper:
			sprite = p1Sprites.Super
		}
		stampSpriteAt(grid, sprite, m.state.P1.Pos, m.state.P1.Altitude, &p1Color)
	}

	// Stamp P2 with vertical altitude offset
	if m.state.P2 != nil {
		sprite := p2Sprites.Idle
		switch m.state.P2.State {
		case StatePunch:
			sprite = p2Sprites.Punch
		case StateKick:
			sprite = p2Sprites.Kick
		case StateJump:
			sprite = p2Sprites.Jump
		case StateAirKick:
			sprite = p2Sprites.AirKick
		case StateBlock:
			sprite = p2Sprites.Block
		case StateParry:
			sprite = p2Sprites.Parry
		case StateHurt:
			sprite = p2Sprites.Hurt
		case StateGuardBreak:
			sprite = p2Sprites.GuardBreak
		case StateSuper:
			sprite = p2Sprites.Super
		}
		stampSpriteAt(grid, sprite, m.state.P2.Pos, m.state.P2.Altitude, &p2Color)
	}

	// Stamp Particles (Hit sparks, parry flashes, dust)
	for _, p := range m.state.Particles {
		if p.Y >= 0 && p.Y < len(grid) && p.X >= 0 && p.X < arenaWidth && p.Char != "" {
			setStageCell(grid[p.Y], p.X, p.Char, nil)
		}
	}

	stageLines := make([]string, stageHeight)
	for r := 0; r < stageHeight-1; r++ {
		var rowBuf strings.Builder
		var runBuf strings.Builder
		var curStyle *lipgloss.Style
		flushRun := func() {
			if runBuf.Len() == 0 {
				return
			}
			if curStyle != nil {
				rowBuf.WriteString(curStyle.Render(runBuf.String()))
			} else {
				rowBuf.WriteString(runBuf.String())
			}
			runBuf.Reset()
		}
		for _, cell := range grid[r] {
			if cell.style != curStyle {
				flushRun()
				curStyle = cell.style
			}
			if cell.ch != "" {
				runBuf.WriteString(cell.ch)
			}
		}
		flushRun()
		stageLines[r] = rowBuf.String()
	}
	stageLines[stageHeight-1] = strings.Repeat("═", arenaWidth) // Ground floor

	// screen-shake: on heavy hits the border turns red and the whole
	// arena shifts 1 character right. crude but it feels good.
	borderColor := "#BD00FF"
	indent := ""
	if m.state.ScreenShake {
		borderColor = "#FF0055"
		indent = " " // 1-character horizontal screen-shake vibration!
	}

	arenaContent := strings.Join(stageLines, "\n")
	b.WriteString(indent)
	b.WriteString(lipgloss.NewStyle().
		Border(lipgloss.RoundedBorder()).
		BorderForeground(lipgloss.Color(borderColor)).
		Padding(0, 2).
		Width(arenaWidth+6).
		Render(arenaContent))
	b.WriteString("\n\n")

	// Combat Log & Realistic Controls
	logContent := "📜 COMBAT LOG:\n" + strings.Join(m.state.CombatLog, "\n")
	controlsContent := "🎮 ADVANCED CONTROLS:\n" +
		"• Walk: [A]/[D]  • Dash: Double-tap [A-A] / [D-D]\n" +
		"• Jump Arc: [W] / [↑]  • Airborne Kick: [W] then [K]\n" +
		"• Attack: [J] Cyber Jab  |  [K] Plasma Kick\n" +
		"• PARRY DEFENSE: Tap [L] on impact for PERFECT PARRY!\n" +
		"• Block Guard: Hold [L] (Drains Shield / Guard Break)\n" +
		"• SUPER: [SPACE] Mega Railgun (Requires 100 SP)"

	bottomBar := lipgloss.JoinHorizontal(
		lipgloss.Top,
		lipgloss.NewStyle().Width(45).Render(logContent),
		"  │  ",
		lipgloss.NewStyle().Width(52).Render(controlsContent),
	)
	b.WriteString(bottomBar)
	b.WriteString("\n\n")

	// Current Role
	role := spectatorBadge.Render("👁️ You are currently Spectating.")
	if m.state.P1 != nil && m.state.P1.ID == m.myID {
		role = p1Color.Render("⚔️ You are PLAYER 1 [Cyber-Ninja]")
	} else if m.state.P2 != nil && m.state.P2.ID == m.myID {
		role = p2Color.Render("⚔️ You are PLAYER 2 [War-Mech]")
	}
	b.WriteString(fmt.Sprintf("%s   [Press 'Q' to quit]\n", role))

	return b.String()
}

type stageCell struct {
	ch    string
	style *lipgloss.Style
}

func setStageCell(row []stageCell, col int, ch string, style *lipgloss.Style) {
	w := lipgloss.Width(ch)
	if w <= 0 || col < 0 || col+w > len(row) {
		return
	}
	// Clear any wide char we are partially overwriting
	if col > 0 && row[col].ch == "" {
		row[col-1] = stageCell{ch: " "}
	}
	if col+w < len(row) && row[col+w].ch == "" {
		row[col+w] = stageCell{ch: " "}
	}
	row[col] = stageCell{ch: ch, style: style}
	for k := 1; k < w; k++ {
		row[col+k] = stageCell{ch: "", style: style}
	}
}

// stampSpriteAt writes an unstyled sprite slice with its style pointer into the
// arena cell grid so ANSI color codes are only emitted when serializing rows.
func stampSpriteAt(grid [][]stageCell, sprite []string, posX int, altitude int, style *lipgloss.Style) {
	baseRow := stageHeight - 2 - altitude

	for i := 0; i < len(sprite); i++ {
		targetRow := baseRow - (len(sprite) - 1 - i)
		if targetRow < 0 || targetRow >= len(grid) {
			continue
		}

		col := posX
		for _, r := range sprite[i] {
			ch := string(r)
			w := lipgloss.Width(ch)
			if w <= 0 {
				continue
			}
			if r != ' ' {
				setStageCell(grid[targetRow], col, ch, style)
			}
			col += w
		}
	}
}

// -----------------------------------------------------------------
// SSH server bootstrap — gliderlabs/ssh handles the protocol.
// each session gets piped into its own BubbleTea program as the
// input/output. no shell, no filesystem access, just the game.
// -----------------------------------------------------------------

func sshHandler(s ssh.Session) {
	_, winCh, isPty := s.Pty()
	if !isPty {
		fmt.Fprintln(s, "Terminal (PTY) required to play.")
		return
	}

	name := s.User()
	if strings.TrimSpace(name) == "" {
		name = fmt.Sprintf("Cyborg%d", rand.Intn(999))
	}

	playerID, lobbyCh := globalLobby.Join(name)
	defer globalLobby.Leave(playerID)

	m := model{
		myID:      playerID,
		myName:    name,
		lobbyCh:   lobbyCh,
		state:     globalLobby.state,
		termWidth: 80,
	}

	p := tea.NewProgram(
		m,
		tea.WithInput(s),
		tea.WithOutput(s),
		tea.WithAltScreen(),
	)

	go func() {
		for win := range winCh {
			p.Send(tea.WindowSizeMsg{Width: win.Width, Height: win.Height})
		}
	}()

	if _, err := p.Run(); err != nil {
		log.Printf("Session ended: %v", err)
	}
}

func ensureHostKey(path string) error {
	if _, err := os.Stat(path); err == nil {
		return nil
	}
	key, err := rsa.GenerateKey(crand.Reader, 2048)
	if err != nil {
		return err
	}
	block := &pem.Block{
		Type:  "RSA PRIVATE KEY",
		Bytes: x509.MarshalPKCS1PrivateKey(key),
	}
	return os.WriteFile(path, pem.EncodeToMemory(block), 0600)
}

func main() {
	server := &ssh.Server{
		Addr:    ":" + port,
		Handler: sshHandler,
	}
	if err := ensureHostKey("host_key"); err == nil {
		if err := server.SetOption(ssh.HostKeyFile("host_key")); err != nil {
			log.Printf("Could not load host_key (%v), using ephemeral host key...", err)
		}
	} else {
		log.Printf("Could not create host_key (%v), using ephemeral host key...", err)
	}

	stop := make(chan os.Signal, 1)
	signal.Notify(stop, os.Interrupt, syscall.SIGTERM)

	go func() {
		log.Printf("🥊 MECHA COMBAT PHYSICS ENGINE live on port %s...", port)
		log.Printf("👉 Connect: ssh -p %s <your_name>@localhost", port)
		if err := server.ListenAndServe(); err != nil && err != ssh.ErrServerClosed {
			log.Fatalf("Server error: %v", err)
		}
	}()

	<-stop
	log.Println("Shutting down Combat Arena...")
}
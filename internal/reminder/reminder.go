// Package reminder implements the adaptive reminder engine at the heart of
// waterline. It holds no GUI, notification, or storage code — it is a pure
// state machine over time, which is what makes it unit-testable without a
// display and safe to change without breaking the tray/notification layer.
//
// The scheduling policy is deliberately not "notify every N minutes forever."
// Research on the Fogg Behavior Model (B=MAP: Behavior = Motivation +
// Ability + Prompt) points at why most reminder apps get uninstalled: a
// Prompt (notification) that fires when the user has no ability or
// motivation to act just gets dismissed, and a dismissed prompt trains the
// user to dismiss the next one too — that's notification fatigue. Two
// concrete decisions follow from that:
//
//  1. Backoff instead of repetition. Two ignored prompts in a row push the
//     interval up (capped); one logged drink pulls it back down toward the
//     baseline. The schedule adapts to the user instead of nagging on a
//     fixed clock, which is also how habit-tracking research on variable
//     reinforcement suggests you avoid extinguishing the target behavior.
//  2. A waking-hours window. Firing at 2am or during a lunch meeting has no
//     ability behind it — it's a pure Signal with nothing to catch it, so it
//     is filtered out entirely rather than counted against the user.
package reminder

import "time"

const (
	DefaultIntervalMin   = 45
	MinIntervalMin       = 15
	MaxIntervalMin       = 120
	BackoffStepMin       = 15
	RecoveryStepMin      = 5
	SkipsBeforeBackoff   = 2
	DefaultWakeStartHour = 8
	DefaultWakeEndHour   = 22
)

// Config holds the user-tunable, rarely-changing preferences.
type Config struct {
	IntervalMin   int `json:"interval_min"`
	WakeStartHour int `json:"wake_start_hour"`
	WakeEndHour   int `json:"wake_end_hour"`
}

func DefaultConfig() Config {
	return Config{
		IntervalMin:   DefaultIntervalMin,
		WakeStartHour: DefaultWakeStartHour,
		WakeEndHour:   DefaultWakeEndHour,
	}
}

// State holds the fast-changing, per-day runtime data.
type State struct {
	Date             string    `json:"date"` // YYYY-MM-DD, local
	StreakToday      int       `json:"streak_today"`
	ConsecutiveSkips int       `json:"consecutive_skips"`
	IntervalMin      int       `json:"interval_min"` // current adapted interval
	LastLogged       time.Time `json:"last_logged"`
	MinutesSinceLast float64   `json:"minutes_since_last"`
}

func NewState(cfg Config, now time.Time) State {
	return State{
		Date:        dateKey(now),
		IntervalMin: cfg.IntervalMin,
	}
}

func dateKey(t time.Time) string {
	return t.Format("2006-01-02")
}

// Engine wraps Config + State and exposes the transitions the GUI layer
// drives: Tick (elapsed time), Drink (user logged water), Snooze (user
// deferred), SetInterval (user changed the baseline).
type Engine struct {
	Cfg   Config
	State State
}

func NewEngine(cfg Config, state State) *Engine {
	return &Engine{Cfg: cfg, State: state}
}

// ResetIfNewDay clears the per-day counters at local midnight rollover,
// without touching the user's configured baseline interval.
func (e *Engine) ResetIfNewDay(now time.Time) {
	if e.State.Date != dateKey(now) {
		e.State = State{
			Date:        dateKey(now),
			IntervalMin: e.State.IntervalMin,
		}
	}
}

// Tick advances the clock by elapsedMin minutes and reports whether a
// notification should fire now. It never fires outside waking hours, and
// resets the internal counter either way so a skipped waking-hours check
// doesn't cause a burst of notifications once it re-enters the window.
func (e *Engine) Tick(now time.Time, elapsedMin float64) (shouldNotify bool) {
	e.ResetIfNewDay(now)
	e.State.MinutesSinceLast += elapsedMin
	if e.State.MinutesSinceLast < float64(e.State.IntervalMin) {
		return false
	}
	e.State.MinutesSinceLast = 0
	return e.inWakingHours(now)
}

func (e *Engine) inWakingHours(now time.Time) bool {
	h := now.Hour()
	return h >= e.Cfg.WakeStartHour && h < e.Cfg.WakeEndHour
}

// Drink logs a completed drink: resets the skip streak, nudges the interval
// back toward the configured baseline (never below it — recovery is capped
// at the deliberate pace the user picked), and restarts the countdown.
func (e *Engine) Drink(now time.Time) {
	e.ResetIfNewDay(now)
	e.State.StreakToday++
	e.State.ConsecutiveSkips = 0
	e.State.LastLogged = now
	e.State.MinutesSinceLast = 0
	if e.State.IntervalMin > e.Cfg.IntervalMin {
		e.State.IntervalMin -= RecoveryStepMin
		if e.State.IntervalMin < e.Cfg.IntervalMin {
			e.State.IntervalMin = e.Cfg.IntervalMin
		}
	}
}

// Snooze defers by snoozeMin minutes. Every SkipsBeforeBackoff consecutive
// snoozes pushes the adapted interval up (capped at MaxIntervalMin) so the
// app stops interrupting at a pace the user has twice signaled is wrong.
func (e *Engine) Snooze(now time.Time, snoozeMin float64) {
	e.ResetIfNewDay(now)
	e.State.ConsecutiveSkips++
	if e.State.ConsecutiveSkips >= SkipsBeforeBackoff {
		e.State.IntervalMin += BackoffStepMin
		if e.State.IntervalMin > MaxIntervalMin {
			e.State.IntervalMin = MaxIntervalMin
		}
		e.State.ConsecutiveSkips = 0
	}
	target := float64(e.State.IntervalMin) - snoozeMin
	if target < 0 {
		target = 0
	}
	e.State.MinutesSinceLast = target
}

// SetInterval applies a user-chosen baseline immediately, clearing any
// in-progress backoff/recovery drift.
func (e *Engine) SetInterval(min int) {
	if min < MinIntervalMin {
		min = MinIntervalMin
	}
	if min > MaxIntervalMin {
		min = MaxIntervalMin
	}
	e.Cfg.IntervalMin = min
	e.State.IntervalMin = min
	e.State.ConsecutiveSkips = 0
}

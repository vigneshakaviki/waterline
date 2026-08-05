package reminder

import (
	"testing"
	"time"
)

func noon(day int) time.Time {
	return time.Date(2026, 1, day, 12, 0, 0, 0, time.UTC)
}

func TestTickFiresAtInterval(t *testing.T) {
	cfg := DefaultConfig()
	e := NewEngine(cfg, NewState(cfg, noon(1)))

	if e.Tick(noon(1), 44) {
		t.Fatal("should not notify before interval elapses")
	}
	if !e.Tick(noon(1), 1) {
		t.Fatal("should notify once interval elapses")
	}
}

func TestTickSkipsOutsideWakingHours(t *testing.T) {
	cfg := DefaultConfig()
	e := NewEngine(cfg, NewState(cfg, noon(1)))
	late := time.Date(2026, 1, 1, 23, 0, 0, 0, time.UTC)

	if e.Tick(late, 999) {
		t.Fatal("should not notify at 23:00, outside default 08-22 waking hours")
	}
}

func TestDrinkResetsCounterAndBumpsStreak(t *testing.T) {
	cfg := DefaultConfig()
	e := NewEngine(cfg, NewState(cfg, noon(1)))

	e.Tick(noon(1), 30)
	e.Drink(noon(1))

	if e.State.StreakToday != 1 {
		t.Fatalf("streak = %d, want 1", e.State.StreakToday)
	}
	if e.State.MinutesSinceLast != 0 {
		t.Fatalf("minutes since last = %v, want 0 (drinking resets the countdown)", e.State.MinutesSinceLast)
	}
	// must not immediately re-notify right after logging
	if e.Tick(noon(1), 1) {
		t.Fatal("should not notify 1 minute after a logged drink")
	}
}

func TestSnoozeBacksOffAfterTwoConsecutiveSkips(t *testing.T) {
	cfg := DefaultConfig()
	e := NewEngine(cfg, NewState(cfg, noon(1)))
	start := e.State.IntervalMin

	e.Snooze(noon(1), 10)
	if e.State.IntervalMin != start {
		t.Fatalf("interval should not change after only 1 skip, got %d", e.State.IntervalMin)
	}

	e.Snooze(noon(1), 10)
	if e.State.IntervalMin != start+BackoffStepMin {
		t.Fatalf("interval should back off by %d after 2 consecutive skips, got %d", BackoffStepMin, e.State.IntervalMin)
	}
}

func TestSnoozeBackoffCapsAtMax(t *testing.T) {
	cfg := DefaultConfig()
	e := NewEngine(cfg, NewState(cfg, noon(1)))
	e.State.IntervalMin = MaxIntervalMin

	e.Snooze(noon(1), 10)
	e.Snooze(noon(1), 10)

	if e.State.IntervalMin != MaxIntervalMin {
		t.Fatalf("interval should cap at %d, got %d", MaxIntervalMin, e.State.IntervalMin)
	}
}

func TestDrinkRecoversTowardBaselineNotBelowIt(t *testing.T) {
	cfg := DefaultConfig()
	e := NewEngine(cfg, NewState(cfg, noon(1)))
	e.State.IntervalMin = cfg.IntervalMin + BackoffStepMin // simulate a prior backoff

	e.Drink(noon(1))
	if e.State.IntervalMin != cfg.IntervalMin+BackoffStepMin-RecoveryStepMin {
		t.Fatalf("got %d", e.State.IntervalMin)
	}

	// repeated drinks should never push the interval below the configured baseline
	for i := 0; i < 10; i++ {
		e.Drink(noon(1))
	}
	if e.State.IntervalMin != cfg.IntervalMin {
		t.Fatalf("interval floor should be the configured baseline %d, got %d", cfg.IntervalMin, e.State.IntervalMin)
	}
}

func TestResetIfNewDayClearsStreakButKeepsInterval(t *testing.T) {
	cfg := DefaultConfig()
	e := NewEngine(cfg, NewState(cfg, noon(1)))
	e.Drink(noon(1))
	e.State.IntervalMin = 90

	e.ResetIfNewDay(noon(2))

	if e.State.StreakToday != 0 {
		t.Fatalf("streak should reset on a new day, got %d", e.State.StreakToday)
	}
	if e.State.IntervalMin != 90 {
		t.Fatalf("adapted interval should survive the day rollover, got %d", e.State.IntervalMin)
	}
}

func TestSetIntervalClampsToBounds(t *testing.T) {
	cfg := DefaultConfig()
	e := NewEngine(cfg, NewState(cfg, noon(1)))

	e.SetInterval(1)
	if e.State.IntervalMin != MinIntervalMin {
		t.Fatalf("got %d, want floor %d", e.State.IntervalMin, MinIntervalMin)
	}

	e.SetInterval(9999)
	if e.State.IntervalMin != MaxIntervalMin {
		t.Fatalf("got %d, want ceiling %d", e.State.IntervalMin, MaxIntervalMin)
	}
}

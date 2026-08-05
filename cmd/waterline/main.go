// Command waterline is a cross-platform tray app that reminds you to drink
// water on an interval that adapts to whether you're actually drinking.
// See internal/reminder for the adaptive-scheduling policy and why it
// exists; this file only wires that engine to the OS tray/notification
// layer and to disk.
package main

import (
	"fmt"
	"os"
	"strconv"
	"time"

	"fyne.io/systray"
	"github.com/gen2brain/beeep"

	"github.com/vigneshakaviki/waterline/assets"
	"github.com/vigneshakaviki/waterline/internal/config"
	"github.com/vigneshakaviki/waterline/internal/reminder"
)

const tickEvery = 30 * time.Second

var version = "dev" // overridden via -ldflags "-X main.version=..." in release builds

func main() {
	for _, arg := range os.Args[1:] {
		switch arg {
		case "-h", "--help":
			fmt.Println("waterline — adaptive water reminder tray app")
			fmt.Println("Usage: waterline")
			fmt.Println("Runs as a background tray app. No flags needed for normal use.")
			return
		case "-v", "--version":
			fmt.Println("waterline " + version)
			return
		}
	}
	systray.Run(onReady, onExit)
}

func onReady() {
	systray.SetTemplateIcon(assets.IconPNG, assets.IconPNG)
	systray.SetTooltip("waterline — adaptive water reminder")

	cfg := config.LoadConfig()
	state := config.LoadState(cfg, reminder.NewState(cfg, time.Now()))
	engine := reminder.NewEngine(cfg, state)

	mStreak := systray.AddMenuItem("", "Today's logged drinks")
	systray.AddSeparator()
	mDrink := systray.AddMenuItem("I drank 💧", "Log a drink and reset the timer")
	mSnooze := systray.AddMenuItem("Snooze 10 min", "Push the next reminder back 10 minutes")
	systray.AddSeparator()

	mInterval := systray.AddMenuItem("Interval", "Baseline minutes between reminders")
	intervalCh := make(chan int)
	for _, mins := range []int{30, 45, 60, 90} {
		item := mInterval.AddSubMenuItem(strconv.Itoa(mins)+" min", "Set baseline interval")
		go func(mins int) {
			for range item.ClickedCh {
				intervalCh <- mins
			}
		}(mins)
	}
	systray.AddSeparator()
	mQuit := systray.AddMenuItem("Quit", "Quit waterline")

	updateTitle := func() {
		mStreak.SetTitle(fmt.Sprintf("💧 %d today", engine.State.StreakToday))
		systray.SetTitle(fmt.Sprintf("💧 %d", engine.State.StreakToday))
	}
	save := func() { _ = config.SaveState(engine.State) }
	updateTitle()

	go func() {
		ticker := time.NewTicker(tickEvery)
		defer ticker.Stop()
		for {
			select {
			case <-ticker.C:
				if engine.Tick(time.Now(), tickEvery.Minutes()) {
					_ = beeep.Notify("💧 Water time", "Drink a glass, then click the tray icon to log it.", "")
				}
				save()
			case <-mDrink.ClickedCh:
				engine.Drink(time.Now())
				updateTitle()
				save()
				_ = beeep.Notify("Logged", fmt.Sprintf("%d today. Nice.", engine.State.StreakToday), "")
			case <-mSnooze.ClickedCh:
				engine.Snooze(time.Now(), 10)
				save()
			case mins := <-intervalCh:
				engine.SetInterval(mins)
				_ = config.SaveConfig(engine.Cfg)
				save()
			case <-mQuit.ClickedCh:
				systray.Quit()
				return
			}
		}
	}()
}

func onExit() {}

package main

import (
	"bufio"
	"fmt"
	"log"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/falt/toggletui/toggl"

	"github.com/gdamore/tcell/v2"
	"github.com/rivo/tview"
)

type App struct {
	app              *tview.Application
	client           *toggl.Client
	currentEntry     *toggl.TimeEntry
	todayEntries     []toggl.TimeEntry
	currentTimerView *tview.TextView
	todayListView    *tview.TextView
	statusView       *tview.TextView
	showElapsed      bool
	stopChan         chan bool
	lastSync         time.Time
	apiCallCount     int
	lastUserAction   time.Time
}

func main() {
	apiToken := getAPIToken()
	if apiToken == "" {
		log.Fatal("Failed to get API token")
	}

	client := toggl.NewClient(apiToken)

	app := &App{
		app:          tview.NewApplication(),
		client:       client,
		showElapsed:  true,
		stopChan:     make(chan bool),
	}

	if err := app.init(); err != nil {
		log.Fatal(err)
	}

	if err := app.app.Run(); err != nil {
		log.Fatal(err)
	}
}

func (a *App) init() error {
	// Create UI components
	a.currentTimerView = tview.NewTextView().
		SetDynamicColors(true).
		SetTextAlign(tview.AlignCenter)
	a.currentTimerView.SetBorder(true).SetTitle(" Current Timer ")

	a.todayListView = tview.NewTextView().
		SetDynamicColors(true).
		SetScrollable(true)
	a.todayListView.SetBorder(true).SetTitle(" Today's Entries ")

	a.statusView = tview.NewTextView().
		SetDynamicColors(true).
		SetTextAlign(tview.AlignCenter)

	// Layout
	flex := tview.NewFlex().
		SetDirection(tview.FlexRow).
		AddItem(a.currentTimerView, 7, 0, false).
		AddItem(a.todayListView, 0, 1, false).
		AddItem(a.statusView, 1, 0, false)

	// Key bindings
	a.app.SetInputCapture(func(event *tcell.EventKey) *tcell.EventKey {
		a.lastUserAction = time.Now()

		switch event.Rune() {
		case 't':
			a.showElapsed = !a.showElapsed
			a.updateCurrentTimer()
			return nil
		case 'r':
			a.refresh()
			return nil
		case 's':
			a.stopCurrentTimer()
			return nil
		case 'q':
			a.app.Stop()
			return nil
		}
		return event
	})

	a.app.SetRoot(flex, true)

	// Initial data load (without UI updates before app starts)
	current, err := a.client.GetCurrentTimeEntry()
	if err != nil {
		return err
	}
	a.currentEntry = current

	entries, err := a.client.GetTodayEntries()
	if err != nil {
		return err
	}
	a.todayEntries = entries
	a.apiCallCount = 2 // Counted the initial 2 API calls
	a.lastSync = time.Now()
	a.lastUserAction = time.Now()

	a.updateCurrentTimer()
	a.updateTodayList()
	a.updateStatusBar()

	// Start update ticker
	go a.updateLoop()

	return nil
}

func (a *App) refresh() error {
	// Get current entry
	current, err := a.client.GetCurrentTimeEntry()
	if err != nil {
		a.app.QueueUpdateDraw(func() {
			a.updateStatusBar()
			a.statusView.SetText(fmt.Sprintf("[red]Error: %v[white]", err))
		})
		return err
	}
	a.apiCallCount++
	a.currentEntry = current

	// Get today's entries
	entries, err := a.client.GetTodayEntries()
	if err != nil {
		a.app.QueueUpdateDraw(func() {
			a.updateStatusBar()
			a.statusView.SetText(fmt.Sprintf("[red]Error: %v[white]", err))
		})
		return err
	}
	a.apiCallCount++
	a.todayEntries = entries
	a.lastSync = time.Now()

	a.app.QueueUpdateDraw(func() {
		a.updateCurrentTimer()
		a.updateTodayList()
		a.updateStatusBar()
	})

	return nil
}

func (a *App) updateLoop() {
	uiTicker := time.NewTicker(1 * time.Second)
	syncCheckTicker := time.NewTicker(1 * time.Minute)
	defer uiTicker.Stop()
	defer syncCheckTicker.Stop()

	for {
		select {
		case <-uiTicker.C:
			// Update UI every second (no API calls)
			if a.currentEntry != nil && a.showElapsed {
				a.app.QueueUpdateDraw(func() {
					a.updateCurrentTimer()
					a.updateStatusBar()
				})
			}
		case <-syncCheckTicker.C:
			// Intelligent sync check
			a.smartSync()
		case <-a.stopChan:
			return
		}
	}
}

func (a *App) smartSync() {
	timeSinceSync := time.Since(a.lastSync)
	timeSinceUserAction := time.Since(a.lastUserAction)

	// Case 1: Timer is running - sync more frequently (every 3 minutes)
	if a.currentEntry != nil && timeSinceSync >= 3*time.Minute {
		a.refresh()
		return
	}

	// Case 2: Recent user activity - sync after 2 minutes of inactivity
	if timeSinceUserAction < 2*time.Minute && timeSinceSync >= 2*time.Minute {
		a.refresh()
		return
	}

	// Case 3: No timer, no activity - sync very rarely (every 10 minutes)
	if a.currentEntry == nil && timeSinceSync >= 10*time.Minute {
		a.refresh()
		return
	}

	// Case 4: Haven't synced in a long time (15 minutes) - force sync
	if timeSinceSync >= 15*time.Minute {
		a.refresh()
		return
	}
}

func (a *App) updateCurrentTimer() {
	a.currentTimerView.Clear()

	if a.currentEntry == nil {
		fmt.Fprintln(a.currentTimerView, "\n[gray]No timer running[white]")
		return
	}

	description := a.currentEntry.Description
	if description == "" {
		description = "[gray](no description)[white]"
	}

	elapsed := time.Since(a.currentEntry.Start)
	hours := int(elapsed.Hours())
	minutes := int(elapsed.Minutes()) % 60
	seconds := int(elapsed.Seconds()) % 60

	fmt.Fprintf(a.currentTimerView, "\n[green]Running:[white] %s\n", description)

	if a.showElapsed {
		fmt.Fprintf(a.currentTimerView, "[cyan]%02d:%02d:%02d[white]\n", hours, minutes, seconds)
	} else {
		fmt.Fprintln(a.currentTimerView, "[gray]Timer hidden[white]")
	}

	if a.currentEntry.ProjectID != nil {
		fmt.Fprintf(a.currentTimerView, "Project ID: %d\n", *a.currentEntry.ProjectID)
	}
}

func (a *App) updateTodayList() {
	a.todayListView.Clear()

	if len(a.todayEntries) == 0 {
		fmt.Fprintln(a.todayListView, "[gray]No entries for today[white]")
		return
	}

	var totalDuration time.Duration

	for _, entry := range a.todayEntries {
		description := entry.Description
		if description == "" {
			description = "(no description)"
		}

		var duration time.Duration
		if entry.Stop != nil {
			duration = entry.Stop.Sub(entry.Start)
		} else {
			duration = time.Since(entry.Start)
		}

		totalDuration += duration

		hours := int(duration.Hours())
		minutes := int(duration.Minutes()) % 60

		status := "[green]\u25cf[white]" // Running
		if entry.Stop != nil {
			status = "[gray]\u25cb[white]" // Stopped
		}

		projectInfo := ""
		if entry.ProjectID != nil {
			projectInfo = fmt.Sprintf(" [blue](Project: %d)[white]", *entry.ProjectID)
		}

		fmt.Fprintf(a.todayListView, "%s [yellow]%02d:%02d[white] %s%s\n",
			status, hours, minutes, description, projectInfo)
	}

	fmt.Fprintf(a.todayListView, "\n[cyan]Total: %02d:%02d[white]\n",
		int(totalDuration.Hours()), int(totalDuration.Minutes())%60)
}

func (a *App) stopCurrentTimer() {
	if a.currentEntry == nil {
		a.app.QueueUpdateDraw(func() {
			a.statusView.Clear()
			a.statusView.SetText("[yellow]No timer running[white]")
		})
		go func() {
			time.Sleep(2 * time.Second)
			a.app.QueueUpdateDraw(func() {
				a.updateStatusBar()
			})
		}()
		return
	}

	err := a.client.StopTimeEntry(a.currentEntry.WorkspaceID, a.currentEntry.ID)
	if err != nil {
		a.app.QueueUpdateDraw(func() {
			a.statusView.Clear()
			a.statusView.SetText(fmt.Sprintf("[red]Error: %v[white]", err))
		})
		return
	}
	a.apiCallCount++

	a.refresh()
}

func (a *App) updateStatusBar() {
	a.statusView.Clear()

	var syncText string
	if !a.lastSync.IsZero() {
		timeSince := time.Since(a.lastSync)
		if timeSince < time.Minute {
			syncText = fmt.Sprintf("[gray]Synced %ds ago[white]", int(timeSince.Seconds()))
		} else {
			syncText = fmt.Sprintf("[gray]Synced %dm ago[white]", int(timeSince.Minutes()))
		}
	} else {
		syncText = "[gray]Not synced[white]"
	}

	fmt.Fprintf(a.statusView, "%s | API: [cyan]%d[white]/30 | [yellow]t[white]=toggle [yellow]r[white]=refresh [yellow]s[white]=stop [yellow]q[white]=quit",
		syncText, a.apiCallCount)
}

func (a *App) setStatus(text string) {
	a.app.QueueUpdateDraw(func() {
		a.statusView.Clear()
		fmt.Fprintf(a.statusView, "%s | [yellow]t[white]=toggle [yellow]r[white]=refresh [yellow]s[white]=stop [yellow]q[white]=quit", text)
	})

	// Reset to default after 3 seconds
	go func() {
		time.Sleep(3 * time.Second)
		a.app.QueueUpdateDraw(func() {
			a.statusView.Clear()
			fmt.Fprint(a.statusView, "[yellow]t[white]=toggle [yellow]r[white]=refresh [yellow]s[white]=stop [yellow]q[white]=quit")
		})
	}()
}

func getAPIToken() string {
	// 1. Check environment variable
	if token := os.Getenv("TOGGL_API_TOKEN"); token != "" {
		return token
	}

	// 2. Check config file
	configPath := getConfigPath()
	if token := readTokenFromFile(configPath); token != "" {
		return token
	}

	// 3. Interactive setup
	fmt.Println("ToggleTUI - First Time Setup")
	fmt.Println("=============================")
	fmt.Println()
	fmt.Println("Get your API token from: https://track.toggl.com/profile")
	fmt.Println()
	fmt.Print("Enter your Toggl API token: ")

	reader := bufio.NewReader(os.Stdin)
	token, err := reader.ReadString('\n')
	if err != nil {
		log.Fatal("Failed to read API token:", err)
	}

	token = strings.TrimSpace(token)
	if token == "" {
		log.Fatal("API token cannot be empty")
	}

	// Save token to config file
	if err := saveTokenToFile(configPath, token); err != nil {
		log.Printf("Warning: Failed to save token to config file: %v", err)
		log.Println("You'll need to enter it again next time or set TOGGL_API_TOKEN environment variable")
	} else {
		fmt.Printf("\n✓ API token saved to: %s\n", configPath)
		fmt.Println("Starting ToggleTUI...\n")
	}

	return token
}

func getConfigPath() string {
	homeDir, err := os.UserHomeDir()
	if err != nil {
		return ".toggletui-token"
	}
	configDir := filepath.Join(homeDir, ".config", "toggletui")
	os.MkdirAll(configDir, 0700)
	return filepath.Join(configDir, "token")
}

func readTokenFromFile(path string) string {
	data, err := os.ReadFile(path)
	if err != nil {
		return ""
	}
	return strings.TrimSpace(string(data))
}

func saveTokenToFile(path string, token string) error {
	return os.WriteFile(path, []byte(token), 0600)
}

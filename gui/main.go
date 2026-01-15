package main

import (
	"encoding/json"
	"fmt"
	"image/color"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"sync"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/app"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/layout"
	"fyne.io/fyne/v2/theme"
	"fyne.io/fyne/v2/widget"
)

type ProxyType string

const (
	ProxyDeepSeek   ProxyType = "deepseek"
	ProxyOpenRouter ProxyType = "openrouter"
	ProxyOllama     ProxyType = "ollama"
)

type AppState struct {
	mu            sync.Mutex
	proxyManager  *ProcessManager
	ngrokManager  *ProcessManager
	proxyRunning  bool
	ngrokRunning  bool
	ngrokURL      string
	selectedProxy ProxyType
}

// Note: Process killing is now handled by ProcessManager

// DarkLogTheme is a custom theme for dark log display
type DarkLogTheme struct {
	fyne.Theme
}

func NewDarkLogTheme() *DarkLogTheme {
	return &DarkLogTheme{Theme: theme.DefaultTheme()}
}

func (t *DarkLogTheme) Color(name fyne.ThemeColorName, variant fyne.ThemeVariant) color.Color {
	switch name {
	case theme.ColorNameInputBackground:
		return LogBackground
	case theme.ColorNameForeground:
		return LogText
	case theme.ColorNamePlaceHolder:
		return color.RGBA{R: 150, G: 150, B: 180, A: 255}
	case theme.ColorNameDisabled:
		return color.RGBA{R: 180, G: 180, B: 200, A: 255} // Keep text visible when disabled
	}
	return t.Theme.Color(name, variant)
}

func main() {
	state := &AppState{
		selectedProxy: ProxyDeepSeek,
		proxyManager:  NewProcessManager("proxy"),
		ngrokManager:  NewProcessManager("ngrok"),
	}

	a := app.New()
	// Use modern theme for the whole app
	a.Settings().SetTheme(NewModernTheme())

	w := a.NewWindow("DeepSeek Proxy Manager")
	w.Resize(fyne.NewSize(600, 450))
	w.SetPadded(true)

	// Status indicators with modern colors
	proxyStatusIndicator := canvas.NewCircle(StatusStopped)
	proxyStatusIndicator.StrokeColor = color.RGBA{R: 255, G: 255, B: 255, A: 100}
	proxyStatusIndicator.StrokeWidth = 1
	proxyStatusIndicator.Resize(fyne.NewSize(14, 14))

	ngrokStatusIndicator := canvas.NewCircle(StatusStopped)
	ngrokStatusIndicator.StrokeColor = color.RGBA{R: 255, G: 255, B: 255, A: 100}
	ngrokStatusIndicator.StrokeWidth = 1
	ngrokStatusIndicator.Resize(fyne.NewSize(14, 14))

	proxyStatusLabel := widget.NewLabel("Stopped")
	ngrokStatusLabel := widget.NewLabel("Stopped")

	ngrokURLLabel := widget.NewLabel("Public URL: -")
	ngrokURLLabel.Wrapping = fyne.TextWrapWord

	// Log functions (simplified - just print to console)
	appendProxyLog := func(msg string) {
		timestamp := time.Now().Format("15:04:05")
		fmt.Printf("[Proxy %s] %s\n", timestamp, msg)
	}

	appendNgrokLog := func(msg string) {
		timestamp := time.Now().Format("15:04:05")
		fmt.Printf("[Ngrok %s] %s\n", timestamp, msg)
	}

	updateProxyStatus := func(running bool) {
		if running {
			proxyStatusIndicator.FillColor = StatusRunning
			proxyStatusLabel.SetText("Running")
			proxyStatusLabel.TextStyle = fyne.TextStyle{Bold: true}
		} else {
			proxyStatusIndicator.FillColor = StatusStopped
			proxyStatusLabel.SetText("Stopped")
			proxyStatusLabel.TextStyle = fyne.TextStyle{}
		}
		proxyStatusIndicator.Refresh()
		proxyStatusLabel.Refresh()
	}

	updateNgrokStatus := func(running bool) {
		if running {
			ngrokStatusIndicator.FillColor = StatusNgrok
			ngrokStatusLabel.SetText("Running")
			ngrokStatusLabel.TextStyle = fyne.TextStyle{Bold: true}
		} else {
			ngrokStatusIndicator.FillColor = StatusStopped
			ngrokStatusLabel.SetText("Stopped")
			ngrokStatusLabel.TextStyle = fyne.TextStyle{}
		}
		ngrokStatusIndicator.Refresh()
		ngrokStatusLabel.Refresh()
	}

	// Proxy type selection
	proxySelect := widget.NewSelect([]string{"DeepSeek", "OpenRouter", "Ollama"}, func(value string) {
		state.mu.Lock()
		switch value {
		case "DeepSeek":
			state.selectedProxy = ProxyDeepSeek
		case "OpenRouter":
			state.selectedProxy = ProxyOpenRouter
		case "Ollama":
			state.selectedProxy = ProxyOllama
		}
		state.mu.Unlock()
		appendProxyLog(fmt.Sprintf("Selected proxy: %s", value))
	})
	proxySelect.SetSelected("DeepSeek")

	// Proxy control buttons with modern styling
	var startProxyBtn, stopProxyBtn *widget.Button

	startProxyBtn = widget.NewButtonWithIcon("Start Proxy", theme.MediaPlayIcon(), func() {
		state.mu.Lock()
		if state.proxyRunning {
			state.mu.Unlock()
			return
		}
		state.mu.Unlock()

		go func() {
			err := startProxy(state, appendProxyLog)
			if err != nil {
				appendProxyLog(fmt.Sprintf("Error: %v", err))
				return
			}
			startProxyBtn.Disable()
			stopProxyBtn.Enable()
			updateProxyStatus(true)
			proxySelect.Disable()
		}()
	})
	startProxyBtn.Importance = widget.HighImportance

	stopProxyBtn = widget.NewButtonWithIcon("Stop Proxy", theme.MediaStopIcon(), func() {
		go func() {
			stopProxy(state, appendProxyLog)
			startProxyBtn.Enable()
			stopProxyBtn.Disable()
			updateProxyStatus(false)
			proxySelect.Enable()
		}()
	})
	stopProxyBtn.Importance = widget.DangerImportance
	stopProxyBtn.Disable()

	// Ngrok control buttons with modern styling
	var startNgrokBtn, stopNgrokBtn *widget.Button

	startNgrokBtn = widget.NewButtonWithIcon("Start Ngrok", theme.MediaPlayIcon(), func() {
		state.mu.Lock()
		if state.ngrokRunning {
			state.mu.Unlock()
			return
		}
		state.mu.Unlock()

		go func() {
			err := startNgrok(state, appendNgrokLog, func(url string) {
				ngrokURLLabel.SetText(fmt.Sprintf("Public URL: %s", url))
			})
			if err != nil {
				appendNgrokLog(fmt.Sprintf("Error: %v", err))
				return
			}
			startNgrokBtn.Disable()
			stopNgrokBtn.Enable()
			updateNgrokStatus(true)
		}()
	})
	startNgrokBtn.Importance = widget.HighImportance

	stopNgrokBtn = widget.NewButtonWithIcon("Stop Ngrok", theme.MediaStopIcon(), func() {
		go func() {
			stopNgrok(state, appendNgrokLog)
			startNgrokBtn.Enable()
			stopNgrokBtn.Disable()
			updateNgrokStatus(false)
			ngrokURLLabel.SetText("Public URL: -")
		}()
	})
	stopNgrokBtn.Importance = widget.DangerImportance
	stopNgrokBtn.Disable()

	// Layout - Proxy section
	proxyStatusRow := container.NewHBox(
		container.NewCenter(proxyStatusIndicator),
		proxyStatusLabel,
	)

	proxyTypeRow := container.NewHBox(
		widget.NewLabel("Type:"),
		proxySelect,
	)

	proxyButtonRow := container.NewHBox(startProxyBtn, stopProxyBtn)

	proxyCard := widget.NewCard("Proxy Server", "", container.NewVBox(
		proxyStatusRow,
		layout.NewSpacer(),
		proxyTypeRow,
		layout.NewSpacer(),
		proxyButtonRow,
	))
	proxyCard.Resize(fyne.NewSize(450, 160))

	// Layout - Ngrok section
	ngrokStatusRow := container.NewHBox(
		container.NewCenter(ngrokStatusIndicator),
		ngrokStatusLabel,
	)

	ngrokButtonRow := container.NewHBox(startNgrokBtn, stopNgrokBtn)

	ngrokCard := widget.NewCard("Ngrok Tunnel", "", container.NewVBox(
		ngrokStatusRow,
		layout.NewSpacer(),
		ngrokURLLabel,
		layout.NewSpacer(),
		ngrokButtonRow,
	))
	ngrokCard.Resize(fyne.NewSize(450, 160))

	// Main content with spacing
	content := container.NewVBox(
		container.NewPadded(proxyCard),
		layout.NewSpacer(),
		container.NewPadded(ngrokCard),
	)

	// Create a centered container with more padding
	centeredContent := container.NewCenter(container.NewPadded(content))

	w.SetContent(container.NewPadded(centeredContent))

	// Cleanup on close
	w.SetOnClosed(func() {
		// Stop processes if running
		if state.proxyRunning {
			stopProxy(state, appendProxyLog)
		}
		if state.ngrokRunning {
			stopNgrok(state, appendNgrokLog)
		}
	})

	appendProxyLog("Ready. Select proxy type and click 'Start Proxy'")
	appendNgrokLog("Ready. Start proxy first, then start ngrok for public access")
	w.ShowAndRun()
}

func getExecutableDir() string {
	execPath, err := os.Executable()
	if err != nil {
		return "."
	}
	return filepath.Dir(execPath)
}

func startProxy(state *AppState, logFn func(string)) error {
	state.mu.Lock()
	if state.proxyRunning {
		state.mu.Unlock()
		return nil
	}
	state.mu.Unlock()

	// Determine the executable name based on proxy type
	state.mu.Lock()
	proxyType := state.selectedProxy
	state.mu.Unlock()

	var exeName string
	switch proxyType {
	case ProxyDeepSeek:
		exeName = "proxy-deepseek"
	case ProxyOpenRouter:
		exeName = "proxy-openrouter"
	case ProxyOllama:
		exeName = "proxy-ollama"
	}

	if runtime.GOOS == "windows" {
		exeName += ".exe"
	}

	// Look for proxy executable
	execDir := getExecutableDir()
	var proxyPath string
	possiblePaths := []string{
		filepath.Join(execDir, exeName),
		filepath.Join(execDir, "..", exeName),
		filepath.Join(".", exeName),
		filepath.Join("..", "build", exeName),
		filepath.Join(".", "build", exeName),
	}

	for _, p := range possiblePaths {
		if _, err := os.Stat(p); err == nil {
			proxyPath = p
			break
		}
	}

	if proxyPath == "" {
		return fmt.Errorf("proxy executable not found. Build it first with: ./build.sh")
	}

	logFn(fmt.Sprintf("Starting proxy: %s", proxyPath))

	// Create log file for proxy output
	logDir := filepath.Join(execDir, "logs")
	os.MkdirAll(logDir, 0755)
	logFile := filepath.Join(logDir, fmt.Sprintf("proxy-%s.log", time.Now().Format("20060102-150405")))

	logFn(fmt.Sprintf("Proxy logs will be written to: %s", logFile))

	// Start proxy with output redirected to log file
	cmd := exec.Command(proxyPath)

	// Redirect stdout and stderr to log file
	logWriter, err := os.Create(logFile)
	if err != nil {
		return fmt.Errorf("failed to create log file: %v", err)
	}

	cmd.Stdout = logWriter
	cmd.Stderr = logWriter

	// Start the process
	if err := cmd.Start(); err != nil {
		logWriter.Close()
		return fmt.Errorf("failed to start proxy: %v", err)
	}

	state.mu.Lock()
	state.proxyRunning = true
	state.mu.Unlock()

	logFn(fmt.Sprintf("✓ Proxy started (PID: %d)", cmd.Process.Pid))
	logFn("Proxy logs are being written to file")

	// Monitor process in background
	go func() {
		err := cmd.Wait()
		logWriter.Close()

		state.mu.Lock()
		state.proxyRunning = false
		state.mu.Unlock()

		if err != nil {
			logFn(fmt.Sprintf("Proxy process ended with error: %v", err))
		} else {
			logFn("Proxy process ended normally")
		}
	}()

	return nil
}

func stopProxy(state *AppState, logFn func(string)) {
	state.mu.Lock()
	if !state.proxyRunning {
		state.mu.Unlock()
		return
	}
	state.mu.Unlock()

	logFn("Stopping proxy...")

	// Stop process using ProcessManager
	state.proxyManager.Stop()

	state.mu.Lock()
	state.proxyRunning = false
	state.mu.Unlock()

	logFn("Proxy stopped")
}

func startNgrok(state *AppState, logFn func(string), urlCallback func(string)) error {
	state.mu.Lock()
	if state.ngrokRunning {
		state.mu.Unlock()
		return nil
	}
	state.mu.Unlock()

	// Check if ngrok is installed
	ngrokPath, err := exec.LookPath("ngrok")
	if err != nil {
		return fmt.Errorf("ngrok not found. Please install from https://ngrok.com/download")
	}

	logFn(fmt.Sprintf("Found ngrok: %s", ngrokPath))

	// Check if proxy is running
	if !state.proxyRunning {
		logFn("WARNING: Proxy is not running. Start proxy first.")
	}

	// Create log file for ngrok output
	execDir := getExecutableDir()
	logDir := filepath.Join(execDir, "logs")
	os.MkdirAll(logDir, 0755)
	logFile := filepath.Join(logDir, fmt.Sprintf("ngrok-%s.log", time.Now().Format("20060102-150405")))

	logFn(fmt.Sprintf("Ngrok logs will be written to: %s", logFile))

	// Build ngrok command
	args := []string{"http", "9000"}

	// Add authtoken if available
	if authToken := os.Getenv("NGROK_AUTHTOKEN"); authToken != "" {
		// Set authtoken first
		authCmd := exec.Command(ngrokPath, "authtoken", authToken)
		authCmd.Run() // Ignore error
	}

	logFn("Starting ngrok tunnel...")

	// Start ngrok with output redirected to log file
	cmd := exec.Command(ngrokPath, args...)

	// Redirect output to log file
	logWriter, err := os.Create(logFile)
	if err != nil {
		return fmt.Errorf("failed to create log file: %v", err)
	}

	cmd.Stdout = logWriter
	cmd.Stderr = logWriter

	if err := cmd.Start(); err != nil {
		logWriter.Close()
		return fmt.Errorf("failed to start ngrok: %v", err)
	}

	state.mu.Lock()
	state.ngrokRunning = true
	state.mu.Unlock()

	logFn(fmt.Sprintf("✓ Ngrok started (PID: %d)", cmd.Process.Pid))
	logFn("Ngrok logs are being written to file")

	// Monitor ngrok process in background
	go func() {
		err := cmd.Wait()
		logWriter.Close()

		state.mu.Lock()
		state.ngrokRunning = false
		state.ngrokURL = ""
		state.mu.Unlock()

		if err != nil {
			logFn(fmt.Sprintf("Ngrok process ended with error: %v", err))
		} else {
			logFn("Ngrok process ended normally")
		}
	}()

	// Try to get URL from API after a delay
	go func() {
		time.Sleep(3 * time.Second)

		url, err := getNgrokURL()
		if err == nil && url != "" {
			logFn(fmt.Sprintf("✓ Got ngrok URL: %s", url))
			urlCallback(url)
			state.mu.Lock()
			state.ngrokURL = url
			state.mu.Unlock()
			logFn("Use this URL in Cursor settings")
		} else {
			logFn("Could not get ngrok URL automatically")
			logFn("Check ngrok dashboard: http://127.0.0.1:4040")
		}
	}()

	return nil
}

func stopNgrok(state *AppState, logFn func(string)) {
	state.mu.Lock()
	if !state.ngrokRunning {
		state.mu.Unlock()
		return
	}
	state.mu.Unlock()

	logFn("Stopping ngrok...")

	// Stop ngrok using ProcessManager
	state.ngrokManager.Stop()

	state.mu.Lock()
	state.ngrokRunning = false
	state.ngrokURL = ""
	state.mu.Unlock()

	logFn("Ngrok stopped")
}

// Note: Old readOutput functions removed as we now use buffered output

func getNgrokURL() (string, error) {
	// Try to get URL from ngrok API with proper JSON parsing
	cmd := exec.Command("curl", "-s", "http://127.0.0.1:4040/api/tunnels")
	output, err := cmd.Output()
	if err != nil {
		// Try alternative command
		cmd = exec.Command("wget", "-qO-", "http://127.0.0.1:4040/api/tunnels")
		output, err = cmd.Output()
		if err != nil {
			return "", fmt.Errorf("failed to query ngrok API: %v", err)
		}
	}

	// Parse JSON response
	var result struct {
		Tunnels []struct {
			PublicURL string `json:"public_url"`
			Config    struct {
				Addr string `json:"addr"`
			} `json:"config"`
		} `json:"tunnels"`
	}

	if err := json.Unmarshal(output, &result); err != nil {
		// Fallback to string parsing if JSON unmarshal fails
		return extractURLFromString(string(output))
	}

	// Find the first tunnel with a public URL
	for _, tunnel := range result.Tunnels {
		if tunnel.PublicURL != "" && strings.HasPrefix(tunnel.PublicURL, "https://") {
			return tunnel.PublicURL, nil
		}
	}

	return "", fmt.Errorf("no active tunnel found")
}

func extractURLFromString(output string) (string, error) {
	// Simple string parsing as fallback
	lines := strings.Split(output, "\n")
	for _, line := range lines {
		line = strings.TrimSpace(line)
		if strings.Contains(line, "\"public_url\"") {
			// Extract URL using string manipulation
			parts := strings.Split(line, "\"public_url\":")
			if len(parts) > 1 {
				urlPart := strings.TrimSpace(parts[1])
				// Remove quotes and trailing comma
				urlPart = strings.Trim(urlPart, "\",")
				urlPart = strings.TrimSpace(urlPart)
				if strings.HasPrefix(urlPart, "https://") {
					return urlPart, nil
				}
			}
		}
	}
	return "", fmt.Errorf("no URL found in output")
}

// Note: Port checking and URL testing removed for simplicity
// These functions were causing issues and are not critical

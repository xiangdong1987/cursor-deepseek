package main

import (
	"bufio"
	"fmt"
	"io"
	"os"
	"os/exec"
	"sync"
	"time"
)

// ProcessManager manages external processes with non-blocking output
type ProcessManager struct {
	mu     sync.Mutex
	cmd    *exec.Cmd
	pid    int
	name   string
	output chan string
	done   chan struct{}
}

// NewProcessManager creates a new process manager
func NewProcessManager(name string) *ProcessManager {
	return &ProcessManager{
		name:   name,
		output: make(chan string, 100), // Buffered channel
		done:   make(chan struct{}),
	}
}

// Start starts a process with the given command and arguments
func (pm *ProcessManager) Start(command string, args ...string) error {
	pm.mu.Lock()
	defer pm.mu.Unlock()

	// Kill existing process if any
	pm.stopInternal()

	// Create command
	pm.cmd = exec.Command(command, args...)

	// Get stdout and stderr pipes
	stdout, err := pm.cmd.StdoutPipe()
	if err != nil {
		return fmt.Errorf("failed to create stdout pipe: %v", err)
	}

	stderr, err := pm.cmd.StderrPipe()
	if err != nil {
		return fmt.Errorf("failed to create stderr pipe: %v", err)
	}

	// Start the process
	if err := pm.cmd.Start(); err != nil {
		return fmt.Errorf("failed to start %s: %v", pm.name, err)
	}

	pm.pid = pm.cmd.Process.Pid

	// Start output readers
	go pm.readOutput(stdout, "stdout")
	go pm.readOutput(stderr, "stderr")

	// Monitor process
	go pm.monitorProcess()

	return nil
}

// Stop stops the process
func (pm *ProcessManager) Stop() error {
	pm.mu.Lock()
	defer pm.mu.Unlock()
	return pm.stopInternal()
}

// stopInternal stops the process (internal, assumes lock is held)
func (pm *ProcessManager) stopInternal() error {
	if pm.cmd == nil || pm.cmd.Process == nil {
		return nil
	}

	// Try graceful shutdown first
	pm.cmd.Process.Signal(os.Interrupt)

	// Wait a bit then force kill
	select {
	case <-time.After(2 * time.Second):
		pm.cmd.Process.Kill()
	case <-pm.done:
		// Process already exited
	}

	pm.cmd = nil
	pm.pid = 0
	return nil
}

// readOutput reads from a pipe and sends to output channel
func (pm *ProcessManager) readOutput(reader io.Reader, source string) {
	scanner := bufio.NewScanner(reader)
	for scanner.Scan() {
		line := scanner.Text()
		if line != "" {
			select {
			case pm.output <- fmt.Sprintf("[%s] %s", source, line):
				// Line sent to channel
			default:
				// Channel full, drop line to avoid blocking
			}
		}
	}
}

// monitorProcess waits for process to exit
func (pm *ProcessManager) monitorProcess() {
	if pm.cmd == nil {
		return
	}

	err := pm.cmd.Wait()

	pm.mu.Lock()
	pm.cmd = nil
	pm.pid = 0
	pm.mu.Unlock()

	close(pm.done)

	if err != nil {
		pm.output <- fmt.Sprintf("[process] %s exited with error: %v", pm.name, err)
	} else {
		pm.output <- fmt.Sprintf("[process] %s exited normally", pm.name)
	}
}

// GetOutput returns the output channel
func (pm *ProcessManager) GetOutput() <-chan string {
	return pm.output
}

// IsRunning returns true if the process is running
func (pm *ProcessManager) IsRunning() bool {
	pm.mu.Lock()
	defer pm.mu.Unlock()
	return pm.cmd != nil && pm.cmd.Process != nil
}

// GetPID returns the process PID
func (pm *ProcessManager) GetPID() int {
	pm.mu.Lock()
	defer pm.mu.Unlock()
	return pm.pid
}

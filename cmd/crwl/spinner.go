package main

import (
	"fmt"
	"os"
	"sync"
	"time"
)

var brailleFrames = []rune("⠋⠙⠹⠸⠼⠴⠦⠧⠇⠏")

// spinner animates a status line on stderr while a scan runs. It no-ops when
// stderr is not a terminal, so piped output and CI logs stay clean.
type spinner struct {
	label string
	stop  chan struct{}
	done  sync.WaitGroup
	on    bool
}

func newSpinner(label string) *spinner {
	return &spinner{label: label, stop: make(chan struct{}), on: isTerminalFile(os.Stderr)}
}

func (s *spinner) start() {
	if !s.on {
		return
	}
	s.done.Add(1)
	go func() {
		defer s.done.Done()
		start := time.Now()
		t := time.NewTicker(90 * time.Millisecond)
		defer t.Stop()
		i := 0
		for {
			select {
			case <-s.stop:
				fmt.Fprint(os.Stderr, "\r\033[K") // clear the line
				return
			case <-t.C:
				frame := brailleFrames[i%len(brailleFrames)]
				fmt.Fprintf(os.Stderr, "\r\033[36m%c\033[0m %s  \033[2m%.0fs\033[0m",
					frame, s.label, time.Since(start).Seconds())
				i++
			}
		}
	}()
}

func (s *spinner) finish() {
	if !s.on {
		return
	}
	close(s.stop)
	s.done.Wait()
}

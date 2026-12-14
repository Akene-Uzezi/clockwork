package main

import (
	"bufio"
	"fmt"
	"os"
	"strings"
	"time"

	"github.com/Akene-Uzezi/protocolfortimer/pkg/server"
)

func printRemaining(remaining time.Duration) {
	fmt.Printf("\033[2K\r%02d:%02d remaining", int(remaining.Minutes()), int(remaining.Seconds())%60)
}

func printRemainingPomodoro(remaining time.Duration, cycle int, breaktime bool) {
	if breaktime {
		fmt.Printf("\033[2K\r breaktime %02d:%02d remaining", int(remaining.Minutes()), int(remaining.Seconds())%60)
	} else {
		fmt.Printf("\033[2K\r pomodoro %d %02d:%02d remaining", cycle, int(remaining.Minutes()), int(remaining.Seconds())%60)
	}
}

func parseInput(togglePause chan<- struct{}) {
	scanner := bufio.NewScanner(os.Stdin)
	for scanner.Scan() {
		cmd := strings.TrimSpace(scanner.Text())
		if cmd == "p" {
			togglePause <- struct{}{}
		}
		if cmd == "s" {
			os.Exit(0)
		}
		if cmd == "ss" {
			server := server.New(":3000", 5*time.Second, 10*time.Second)
			fmt.Println(server)
		}
	}
}

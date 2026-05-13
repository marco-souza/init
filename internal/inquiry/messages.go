package inquiry

import (
	"bufio"
	"fmt"
	"log/slog"
	"os"
	"strings"
)

type Message interface {
	Type() string
	Tool() string
}

type ConfirmTool struct {
	Name     string
	Message  string
	YesToAll bool
	Run      func() error
}

func (m *ConfirmTool) Tool() string {
	return m.Name
}

func (m *ConfirmTool) Type() string {
	return "confirm_tool"
}

func (t *ConfirmTool) Confirm() bool {
	fmt.Printf("Initialize %s [Y/n]? ", t.Tool())

	var answer string
	scanInput(&answer)

	if answer != "y" {
		slog.Info("skip, not confirmed", "tool", t.Tool(), "answer", answer)
		return false
	}

	return true
}

func scanInput(answer *string) {
	scanner := bufio.NewScanner(os.Stdin)
	if scanner.Scan() {
		input := scanner.Text()

		// Hit Enter
		if input == "" {
			input = "y"
		}

		if len(input) > 1 {
			slog.Warn("invalid input", "input", input)
			input = "n"
		}

		input = strings.ToLower(input)

		*answer = input
	}
}

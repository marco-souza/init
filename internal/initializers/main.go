package initializers

import (
	"bufio"
	"fmt"
	"log/slog"
	"os"
	"os/exec"
	"strings"
)

type Initializer struct {
	Name    string
	Command string
}

func (i *Initializer) Execute() error {
	cmd := exec.Command("zsh", "-c", i.Command)

	out, err := cmd.Output()
	if err != nil {
		slog.Error("failed to execute command", "error", err)
		return err
	}

	// TODO: validate output
	slog.Info("execution output: ", "output", out)

	return nil
}

func (i *Initializer) Confirm() (bool, error) {
	fmt.Printf("Initialize %s [Y/n]? ", i.Name)

	var answer string
	scanInput(&answer)

	if answer != "y" {
		slog.Info("skip, not confirmed", "name", i.Name, "answer", answer)
		return false, nil
	}

	return true, nil
}

func scanInput(answer *string) {
	scanner := bufio.NewScanner(os.Stdin)
	if scanner.Scan() {
		input := scanner.Text()

		fmt.Println("input", input)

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

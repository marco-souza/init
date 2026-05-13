package inquiry

import (
	"fmt"
	"log/slog"
)

func (q *Queue) Done() bool {
	return len(q.messages) <= 0
}

func (q *Queue) ProcessNext() error {
	if len(q.messages) <= 0 {
		slog.Info("message queue is empty", "queue", q)
		return nil
	}

	message, messages := q.messages[0], q.messages[1:]

	switch msg := message.(type) {
	case *ConfirmTool:
		var run = func() error {
			fmt.Println("initializing", msg.Tool())

			defer func() {
				q.messages = messages
			}()

			return msg.Run()
		}

		if msg.YesToAll {
			return run()
		}

		if msg.Confirm() {
			return run()
		}

		fmt.Println("skip, initialization not confirmed", msg.Tool())

	case *SelectTool:
		fmt.Println("select which stack you wanna use", msg.Tool())
	}

	q.messages = messages

	return nil
}

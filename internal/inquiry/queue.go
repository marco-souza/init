package inquiry

type Queue struct {
	messages []Message
}

func New() *Queue {
	return &Queue{}
}

func (q *Queue) Push(m Message) {
	q.messages = append(q.messages, m)
}

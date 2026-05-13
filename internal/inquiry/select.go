package inquiry

type SelectTool struct {
	Name    string
	Message string
	Options []string
}

func (m *SelectTool) Tool() string {
	return m.Name
}

func (m *SelectTool) Type() string {
	return "confirm_tool"
}

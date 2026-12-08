package app

import "github.com/egoist/mygo/ui"

// Draft controls own their editing signals. Commit the draft before invoking
// the caller's OnChange, which may validate or persist the edited value.
func boundSwitch(value *bool) ui.Element {
	state := ui.NewSignal(*value)
	return ui.Switch(state, "").OnChange(func() { *value = state.Peek() })
}

func boundText(value *string) *ui.TextInputElement {
	state := ui.NewSignal(*value)
	return ui.TextInput(state).OnChange(func() { *value = state.Peek() })
}

func boundTextBase(value *string) *ui.TextInputElement {
	state := ui.NewSignal(*value)
	return ui.TextInputBase(state).OnChange(func() { *value = state.Peek() })
}

func boundTextArea(value *string) *ui.TextAreaElement {
	state := ui.NewSignal(*value)
	return ui.TextArea(state).OnChange(func() { *value = state.Peek() })
}

func boundSelect(value *string, options []string) ui.Element {
	state := ui.NewSignal(*value)
	return ui.Select(state, options).OnChange(func() { *value = state.Peek() })
}

func boundSegmented(value *int, labels ...string) ui.Element {
	state := ui.NewSignal(*value)
	return segmented(state, func(v int) { *value = v }, labels...)
}

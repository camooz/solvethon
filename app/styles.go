package app

import (
	"charm.land/huh/v2"
	"charm.land/lipgloss/v2"
)

var (
	colorAccent  = lipgloss.Color("#7D56F4")
	colorMuted   = lipgloss.Color("#626262")
	colorDanger  = lipgloss.Color("#FF5C87")
	colorSuccess = lipgloss.Color("#5FA8D3")
)

func titleStyle() lipgloss.Style {
	return lipgloss.NewStyle().Bold(true).Foreground(colorAccent)
}

func labelStyle() lipgloss.Style {
	return lipgloss.NewStyle().Foreground(colorMuted).Width(16)
}

func valueStyle() lipgloss.Style {
	return lipgloss.NewStyle().Bold(true)
}

func mutedStyle() lipgloss.Style {
	return lipgloss.NewStyle().Foreground(colorMuted)
}

func selectedStyle() lipgloss.Style {
	return lipgloss.NewStyle().Bold(true).Foreground(colorSuccess)
}

func errorStyle() lipgloss.Style {
	return lipgloss.NewStyle().Foreground(colorDanger)
}

func boxStyle(width int) lipgloss.Style {
	return lipgloss.NewStyle().
		Border(lipgloss.RoundedBorder()).
		BorderForeground(colorAccent).
		Padding(1, 2).
		Width(width)
}

// examFormTheme styles huh forms with the app palette.
func examFormTheme() huh.ThemeFunc {
	return func(bool) *huh.Styles {
		t := huh.ThemeBase(true)
		t.Focused.Base = t.Focused.Base.BorderForeground(colorAccent)
		t.Focused.Card = t.Focused.Base
		t.Focused.Title = t.Focused.Title.Foreground(colorAccent).Bold(true)
		t.Focused.NoteTitle = t.Focused.NoteTitle.Foreground(colorAccent).Bold(true).MarginBottom(1)
		t.Focused.Description = t.Focused.Description.Foreground(colorMuted)
		t.Focused.ErrorIndicator = t.Focused.ErrorIndicator.Foreground(colorDanger)
		t.Focused.ErrorMessage = t.Focused.ErrorMessage.Foreground(colorDanger)
		t.Focused.TextInput.Cursor = t.Focused.TextInput.Cursor.Foreground(colorAccent)
		t.Focused.TextInput.Prompt = t.Focused.TextInput.Prompt.Foreground(colorAccent)
		t.Focused.TextInput.Placeholder = t.Focused.TextInput.Placeholder.Foreground(colorMuted)
		t.Focused.TextInput.Text = t.Focused.TextInput.Text.Foreground(colorSuccess)
		t.Focused.SelectSelector = t.Focused.SelectSelector.Foreground(colorAccent)
		t.Focused.NextIndicator = t.Focused.NextIndicator.Foreground(colorAccent)
		t.Focused.PrevIndicator = t.Focused.PrevIndicator.Foreground(colorAccent)
		t.Focused.FocusedButton = t.Focused.FocusedButton.
			Foreground(lipgloss.Color("#FFFDF5")).
			Background(colorAccent).
			Bold(true)
		t.Focused.BlurredButton = t.Focused.BlurredButton.
			Foreground(colorMuted).
			Background(lipgloss.Color("")).
			Bold(false)
		t.Blurred = t.Focused
		t.Blurred.Base = t.Focused.Base.BorderStyle(lipgloss.HiddenBorder())
		t.Blurred.Card = t.Blurred.Base
		t.Group.Title = t.Focused.Title
		t.Group.Description = t.Focused.Description
		return t
	}
}

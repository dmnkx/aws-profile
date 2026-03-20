package main

import (
	"aws-profile/pkg/aws"
	"fmt"
	"os"

	tea "charm.land/bubbletea/v2"
)

type model struct {
	cursor   int
	choices  []aws.Profile
	selected int
	done     bool
}

func initialModel(profiles []aws.Profile) model {
	return model{
		choices: profiles,
		cursor:  0,
	}
}

func (m model) Init() tea.Cmd {
	return nil
}

func (m model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.KeyPressMsg:
		switch msg.String() {
		case "ctrl+c", "q":
			return m, tea.Quit
		case "up", "k":
			if m.cursor > 0 {
				m.cursor--
			}
		case "down", "j":
			if m.cursor < len(m.choices)-1 {
				m.cursor++
			}
		case "enter", "space":
			m.selected = m.cursor
			m.done = true
			return m, tea.Quit
		}
	}

	return m, nil
}

func (m model) View() tea.View {
	s := "AWS Profile Selector\n\n"

	for i, choice := range m.choices {
		cursor := " "
		if m.cursor == i {
			cursor = ">"
		}

		s += fmt.Sprintf("%s %s\n", cursor, choice.Name)
	}

	s += "\nq 누르면 꺼져\n"

	v := tea.NewView(s)
	v.WindowTitle = "프로필 선택"

	return v
}

func main() {
	profiles, err := aws.GetProfiles()
	if err != nil {
		fmt.Printf("Error getting profiles: %v", err)
		os.Exit(1)
	}
	p := tea.NewProgram(initialModel(profiles))

	m, err := p.Run()
	if err != nil {
		fmt.Printf("Alas, there's been an error: %v", err)
		os.Exit(1)
	}

	if m, ok := m.(model); ok && m.selected > -1 {
		selectedProfile := m.choices[m.selected]
		fmt.Print(selectedProfile.Name)
	}
}

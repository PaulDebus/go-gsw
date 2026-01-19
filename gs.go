package main

import (
	"fmt"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/go-git/go-git/v5"
	"github.com/go-git/go-git/v5/plumbing"
)

type model struct {
	branches []*plumbing.Reference
	cursor   int
	head     *plumbing.Reference
	repo     *git.Repository
}

func (m model) Init() tea.Cmd {
	// Just return `nil`, which means "no I/O right now, please."
	return nil
}

func create_initial_model(repo *git.Repository) (*model, error) {

	head, err := repo.Head()
	if err != nil {
		fmt.Println("error: ", err)
		return nil, err
	}

	branchesit, err := repo.Branches()
	if err != nil {
		fmt.Println("error: ", err)
		return nil, err
	}
	branches := make([]*plumbing.Reference, 0)
	branchesit.ForEach(func(branch *plumbing.Reference) error {
		branches = append(branches, branch)
		return nil
	})
	branch_model := model{
		branches: branches,
		cursor:   0,
		head:     head,
		repo:     repo,
	}
	return &branch_model, nil
}

type successMsg string
type failureMsg int

func checkout_branch(repo *git.Repository, branch *plumbing.Reference) tea.Cmd {
	return func() tea.Msg {
		branchCoOpts := git.CheckoutOptions{
			Branch: plumbing.ReferenceName(branch.Name()),
			Force:  true,
		}
		w, err := repo.Worktree()
		if err = w.Checkout(&branchCoOpts); err != nil {
			return failureMsg(1)
		}
		return successMsg(branch.Name().Short())
	}
}

func (m model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {

	case failureMsg:
		fmt.Println("ooops")
		return m, tea.Quit

	case successMsg:
		fmt.Println("Switched to", msg)
		return m, tea.Quit

	// Is it a key press?
	case tea.KeyMsg:

		// Cool, what was the actual key pressed?
		switch msg.String() {

		// These keys should exit the program.
		case "ctrl+c", "q":
			return m, tea.Quit

		// The "up" and "k" keys move the cursor up
		case "up", "k":
			if m.cursor > 0 {
				m.cursor--
			}

		// The "down" and "j" keys move the cursor down
		case "down", "j":
			if m.cursor < len(m.branches)-1 {
				m.cursor++
			}

		// The "enter" key and the spacebar (a literal space) toggle
		// the selected state for the item that the cursor is pointing at.
		case "enter", " ":
			branch := m.branches[m.cursor]

			return m, checkout_branch(m.repo, branch)
		}
	}

	// Return the updated model to the Bubble Tea runtime for processing.
	// Note that we're not returning a command.
	return m, nil
}

func (m model) View() string {
	// The header
	s := "Select branch:\n"

	// Iterate over our choices
	for i, branch := range m.branches {
		name := branch.Name().Short()

		// Is the cursor pointing at this choice?
		cursor := " " // no cursor
		if m.cursor == i {
			cursor = ">" // cursor!
		}

		// Is this our current branch?
		current := " "
		if branch.Name() == m.head.Name() {
			current = "*"
		}

		// Render the row
		s += fmt.Sprintf("%s %s %s\n", cursor, current, name)
	}

	// Send the UI for rendering
	return s
}

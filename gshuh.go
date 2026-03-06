package main

import (
	"fmt"
	"github.com/charmbracelet/huh"
	"github.com/go-git/go-git/v5"
	"github.com/go-git/go-git/v5/plumbing"
)

func huhselect(repo *git.Repository, value *plumbing.Reference) (*huh.Form, error) {
	branchesit, err := repo.Branches()
	if err != nil {
		fmt.Println("error: ", err)
		return nil, err
	}
	branches := make([]huh.Option[*plumbing.Reference], 0)
	branchesit.ForEach(func(branch *plumbing.Reference) error {
		branches = append(branches, huh.NewOption(branch.Name().Short(), branch))
		return nil
	})

	res := huh.NewForm(
		huh.NewGroup(
			huh.NewSelect[*plumbing.Reference]().Title("Select a branch.").Options(branches...).Value(&value)))
	return res, nil

}

package main

import (
	"fmt"
	"os"

	// tea "github.com/charmbracelet/bubbletea"
	// "github.com/charmbracelet/huh"
	"github.com/go-git/go-git/v5"
	"github.com/go-git/go-git/v5/plumbing"
	"github.com/spf13/pflag"
)

type Args struct {
	root string
}

func parseArgs() Args {
	pflag.Parse()
	if pflag.NArg() < 1 {
		fmt.Println("Error: missing root folder")
		fmt.Printf("Usage: %s [options] <arg1> <arg2>...\n", os.Args[0])
		pflag.PrintDefaults() // Prints usage for defined flags
		os.Exit(1)
	}
	positionalArgs := pflag.Args()
	return Args{root: positionalArgs[0]}
}

func main() {
	args := parseArgs()
	repo, err := git.PlainOpen(args.root)
	if err != nil {
		fmt.Println("error: ", err)
		return
	}
	var branch plumbing.Reference
	form, err := huhselect(repo, &branch)
	err = form.Run()
	if err != nil {
		fmt.Println(err)
	}
	fmt.Println(branch.Hash())

	// branch_model, err := create_initial_model(repo)
	// p := tea.NewProgram(branch_model)
	// if _, err := p.Run(); err != nil {
	// 	fmt.Printf("Alas, there's been an error: %v", err)
	// 	os.Exit(1)
	// }
}

package main

import "fmt"
import "github.com/spf13/pflag"
import "os"
import "github.com/go-git/go-git/v5"

import "github.com/go-git/go-git/v5/plumbing"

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
	if (err != nil) {
		fmt.Println("error: ", err)
		return
	}
	branches, err := repo.Branches()
	if err != nil {
		fmt.Println("error: ", err)
		return
	}
	branches.ForEach(func(branch *plumbing.Reference) error {
	fmt.Println(branch.Name().Short())
	// branch.Hash().String(), 
	return nil
})
}

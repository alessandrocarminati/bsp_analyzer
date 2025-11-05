package main

import (
	"flag"
	"fmt"
	"os"
)
var (
	debug DebugData
	Build string
	Version string
	Hash string
	Rev string
	AppName string
)

func main() {
	var (
		bspBranch      string
		downBranch     string
		stableBranch   string
		torvaldsBranch string
		filePath       string
		debugS         string
		mode           string
		modev          int
	)

	flag.StringVar(&bspBranch, "bsp", "", "BSP branch (remote/branch)")
	flag.StringVar(&downBranch, "downstream", "", "Downstream branch (remote/branch)")
	flag.StringVar(&stableBranch, "stable", "", "Stable branch (remote/branch)")
	flag.StringVar(&torvaldsBranch, "torvalds", "", "Torvalds branch (remote/branch)")
	flag.StringVar(&filePath, "file", "", "Target file to analyze (relative path)")
	flag.StringVar(&debugS, "debug", "", "set debug level")
	flag.StringVar(&mode, "mode", "bsp-down", "Analysis mode: bsp-down, bsp-all, down-all")
	flag.Parse()

	debugLevel, err := DebugLevelFromString(debugS)
	debug = DebugData{
		CurrentLevel: debugLevel,
		FunctionName: true,
		Output:       os.Stderr,
	}

	if bspBranch == "" || downBranch == "" || stableBranch == "" || torvaldsBranch == "" || filePath == "" {
		fmt.Fprintf(os.Stderr, "%s v%s.%s (%s).%s\ntype %s --help\n", AppName, Version, Build, Hash, Rev, os.Args[0])
		os.Exit(1)
	}
	switch mode {
		case "bsp-down":
			modev = 1
		case "bsp-all":
			modev = 2
		case "down-all":
			modev = 3
		default:
			os.Exit(1)
		}

	debug.DebugPrintf(DebugInfo, "Fetching full commit hashes for all branches...\n")
	repo, err := fetchHashes(torvaldsBranch, stableBranch, bspBranch, downBranch)
	if err != nil {
		debug.DebugPrintf(DebugError, "%v\n", err)
		os.Exit(1)
	}
	debug.DebugPrintf(DebugInfo, "Done fetching hashes.\n")

	debug.DebugPrintf(DebugInfo, "Populating file details for %s...\n", filePath)
	if err := repo.populateFile(bspBranch, downBranch, torvaldsBranch, stableBranch, filePath); err != nil {
		debug.DebugPrintf(DebugError, "%v\n", err)
		os.Exit(1)
	}
	debug.DebugPrintf(DebugInfo, "Done populating file details.\n\n")

	switch modev {
	case 1:
		repo.genericComparison("bsp", "down")
		printRepo("BSP", repo.Bsp)

		repo.Bsp.ResetDeletedFlags()

		repo.genericComparison("down", "bsp")
		printRepo("down", repo.Down)
	case 2:
		repo.UniqueBSPCommits()
		printRepo("BSP", repo.Bsp)
	case 3:
		repo.UniqueDownCommits()
		printRepo("downstream", repo.Down)
	}
}

func printRepo(name string, index *CommitIndex) {
	fmt.Printf("=== %s (%d commits) ===\n", name, index.Count())
	index.IterateOrdered(func(c *CommitInfo) bool {
		c.PrintReportCommit()
		return true
	})
	fmt.Println()
}

package main

import (
//	"fmt"
	"strings"
)

type MatcherFunc func(a, b *CommitInfo) bool

// --- Individual Matchers --- //

func MatchByHash(a, b *CommitInfo) bool {
	return a.Hash != "" && b.Hash != "" && a.Hash == b.Hash
}

func MatchByTag(a, b *CommitInfo) bool {
	aHashes := append([]string{a.Hash}, a.UpstreamHashes...)
	bHashes := append([]string{b.Hash}, b.UpstreamHashes...)
	debug.DebugPrintf(DebugPedantic, "Need to compare a(%s) with b(%s)\n", a.Hash, b.Hash)
	for i, upa := range aHashes {
		for j, upb := range bHashes {
			debug.DebugPrintf(DebugPedantic, "Trying %s against %s (%d,%d)...\n", upa, upb, i,j)
			if upa == upb {
				debug.DebugPrintf(DebugDebug, "Match %s -> %s via tag %s\n", a.Hash, b.Hash, upa)
				return true
			}
		}
	}
	debug.DebugPrintf(DebugPedantic, "Failed\n")
	return false
}

func MatchByPatchID(a, b *CommitInfo) bool {
	return a.PatchID != "" && b.PatchID != "" && a.PatchID == b.PatchID
}

func MatchByMessageID(a, b *CommitInfo) bool {
	return a.MessageID != "" && b.MessageID != "" && a.MessageID == b.MessageID
}

func MatchByNormalizedSubject(a, b *CommitInfo) bool {
	return strings.EqualFold(a.NormalizedMsg, b.NormalizedMsg)
}

type Matcher struct {
	f MatcherFunc
	name string
}

var matchers = []Matcher{
	Matcher{MatchByHash, "hash"},
	Matcher{MatchByTag, "tag"},
	Matcher{MatchByPatchID, "patchid"},
	Matcher{MatchByMessageID, "messageid"},
	// MatchByNormalizedSubject, // fuzzy matching
}

// --- Core Analysis Logic --- //

func (r *Repo) UniqueBSPCommits() {
	debug.DebugPrintf(DebugInfo, "Starting BSP uniqueness analysis")

	if r.Bsp == nil || r.Torvalds == nil || r.Stable == nil || r.Down == nil {
		debug.DebugPrintf(DebugError, "One or more CommitIndex references are nil")
		return
	}

	total := r.Bsp.Count()
	debug.DebugPrintf(DebugInfo, "Analyzing %d BSP commits...\n", total)

	r.Bsp.IterateOrdered(func(bspCommit *CommitInfo) bool {
		if !bspCommit.haveFile {
			return true
		}
		if bspCommit.Deleted {
			return true
		}

		if matchInRepo(bspCommit, r.Torvalds, "Torvalds") {
			bspCommit.Deleted = true
			return true
		}
		if matchInRepo(bspCommit, r.Stable, "Stable") {
			bspCommit.Deleted = true
			return true
		}
		if matchInRepo(bspCommit, r.Down, "Down") {
			bspCommit.Deleted = true
			return true
		}

		return true
	})

	debug.DebugPrintf(DebugInfo, "BSP uniqueness analysis complete.\n")
}

func (r *Repo) UniqueDownCommits() {
	debug.DebugPrintf(DebugInfo, "Starting Downstream uniqueness analysis\n")

	if r.Down == nil || r.Torvalds == nil || r.Stable == nil || r.Bsp == nil {
		debug.DebugPrintf(DebugError, "One or more CommitIndex references are nil\n")
		return
	}

	total := r.Down.Count()
	debug.DebugPrintf(DebugInfo, "Analyzing %d Downstream commits...\n", total)

	r.Down.IterateOrdered(func(downCommit *CommitInfo) bool {
		if !downCommit.haveFile {
			return true
		}
		if downCommit.Deleted {
			return true
		}

		if matchInRepo(downCommit, r.Torvalds, "Torvalds") {
			downCommit.Deleted = true
			return true
		}
		if matchInRepo(downCommit, r.Stable, "Stable") {
			downCommit.Deleted = true
			return true
		}
		if matchInRepo(downCommit, r.Bsp, "Bsp") {
			downCommit.Deleted = true
			return true
		}

		return true
	})

	debug.DebugPrintf(DebugInfo, "Downstream uniqueness analysis complete.\n")
}

func (r *Repo) AnalysisReset() {
	debug.DebugPrintf(DebugInfo, "Resetting analysis delete flags across all repos")

	if r.Torvalds != nil {
		r.Torvalds.ResetDeletedFlags()
	}
	if r.Stable != nil {
		r.Stable.ResetDeletedFlags()
	}
	if r.Bsp != nil {
		r.Bsp.ResetDeletedFlags()
	}
	if r.Down != nil {
		r.Down.ResetDeletedFlags()
	}

	debug.DebugPrintf(DebugInfo, "Delete flags reset complete.")
}

func matchInRepo(bspCommit *CommitInfo, repo *CommitIndex, cause string) bool {
	found := false
	cnt := 0
	repo.IterateOrdered(func(other *CommitInfo) bool {
                if !other.haveFile {
                        return true
                }
		cnt ++
		if other.Deleted {
			return true
		}

		for _, match := range matchers {
			if match.f(bspCommit, other) {
				dl := DebugPedantic
				if match.name!="hash" {
					dl = DebugDebug
				}
				debug.DebugPrintf(dl, "%s matched by %s (%s) cnt=%d\n", bspCommit.Hash, match.name, cause, cnt)
				found = true
				return false
			}
		}
		return true
	})
	return found
}

func (r *Repo) genericComparison(targetS, sourceS string) {
	var target, source *CommitIndex

	debug.DebugPrintf(DebugInfo, "Starting genericComparison uniqueness analysis: %s vs %s\n", targetS, sourceS)

	switch targetS {
	case "down":
		debug.DebugPrintf(DebugInfo, "target=Down\n")
		target = r.Down
	case "bsp":
		debug.DebugPrintf(DebugInfo, "target=bsp\n")
		target = r.Bsp
	case "torvalds":
		debug.DebugPrintf(DebugInfo, "target=torvalds\n")
		target = r.Torvalds
	case "Stable":
		debug.DebugPrintf(DebugInfo, "target=stable\n")
		target = r.Stable
	}

	switch sourceS {
	case "down":
		debug.DebugPrintf(DebugInfo, "source=Down\n")
		source = r.Down
	case "bsp":
		debug.DebugPrintf(DebugInfo, "source=bsp\n")
		source = r.Bsp
	case "torvalds":
		debug.DebugPrintf(DebugInfo, "source=torvalds\n")
		source = r.Torvalds
	case "Stable":
		debug.DebugPrintf(DebugInfo, "source=stable\n")
		source = r.Stable
	default:
		source = nil
	}

	if target == nil || source == nil {
		debug.DebugPrintf(DebugError, "One or more CommitIndex references are nil")
		return
	}

	total := r.Down.Count()
	debug.DebugPrintf(DebugInfo, "Analyzing %d Downstream commits...\n", total)

	cnt :=0
	target.IterateOrdered(func(targetCommit *CommitInfo) bool {
		if !targetCommit.haveFile {
			return true
		}
		debug.DebugPrintf(DebugDebug, "Consider %s\n", targetCommit.Hash)
		if targetCommit.Deleted {
			debug.DebugPrintf(DebugDebug, "Already deleted\n")
			return true
		}

		if matchInRepo(targetCommit, source, "custom") {
			debug.DebugPrintf(DebugDebug, "remove %s ...\n", targetCommit.Hash)
			targetCommit.Deleted = true
			cnt ++
			return true
		}

		debug.DebugPrintf(DebugDebug, "Stay\n")
		return true
	})

	debug.DebugPrintf(DebugInfo, "%s vs %s uniqueness analysis complete.(delete %d)\n", targetS, sourceS, cnt)
}

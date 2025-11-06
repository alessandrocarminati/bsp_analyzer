package main

import (
	"bytes"
	"fmt"
	"os/exec"
	"regexp"
	"strings"
)

type Repo struct {
	Torvalds *CommitIndex
	Stable   *CommitIndex
	Bsp      *CommitIndex
	Down     *CommitIndex
}

func fetchHashes(torvaldsTree, stableTree, bspTree, downTree string) (*Repo, error) {
	repo := &Repo{
		Torvalds: NewCommitIndex(),
		Stable:   NewCommitIndex(),
		Bsp:      NewCommitIndex(),
		Down:     NewCommitIndex(),
	}

	debug.DebugPrintf(DebugDebug, "Find fork points\n")
	bspTorvaldsFork, err := gitMergeBase(bspTree, torvaldsTree)
	if err != nil {
		return nil, fmt.Errorf("finding bspTorvaldsFork: %w", err)
	}
	bspStableFork, err := gitMergeBase(bspTree, stableTree)
	if err != nil {
		return nil, fmt.Errorf("finding bspStableFork: %w", err)
	}
	downTorvaldsFork, err := gitMergeBase(downTree, torvaldsTree)
	if err != nil {
		return nil, fmt.Errorf("finding downTorvaldsFork: %w", err)
	}

	debug.DebugPrintf(DebugInfo, "bspTorvaldsFork=%s\n", bspTorvaldsFork)
	debug.DebugPrintf(DebugInfo, "bspStableFork=%s\n", bspStableFork)
	debug.DebugPrintf(DebugInfo, "downTorvaldsFork=%s\n", downTorvaldsFork)

	debug.DebugPrintf(DebugDebug, "Determine the earliest (lowest) fork\n")
	lowerFork := oldestFork(bspTorvaldsFork, downTorvaldsFork)

	debug.DebugPrintf(DebugDebug, "Collect hashes for each repo\n")
	if err := collectHashes(repo.Bsp, bspTorvaldsFork, bspTree); err != nil {
		return nil, fmt.Errorf("collect bsp hashes: %w", err)
	}
	if err := collectHashes(repo.Down, downTorvaldsFork, downTree); err != nil {
		return nil, fmt.Errorf("collect downstream hashes: %w", err)
	}
	if err := collectHashes(repo.Stable, lowerFork, stableTree); err != nil {
		return nil, fmt.Errorf("collect stable hashes: %w", err)
	}
	if err := collectHashes(repo.Torvalds, lowerFork, torvaldsTree); err != nil {
		return nil, fmt.Errorf("collect torvalds hashes: %w", err)
	}

	return repo, nil
}

func gitMergeBase(a, b string) (string, error) {
	out, err := exec.Command("git", "merge-base", a, b).Output()
	if err != nil {
		return "", err
	}
	return strings.TrimSpace(string(out)), nil
}

func collectHashes(idx *CommitIndex, start, tree string) error {
	rangeSpec := fmt.Sprintf("%s..%s", start, tree)
	cmd := exec.Command("git", "rev-list", "--reverse", rangeSpec)
	out, err := cmd.Output()
	if err != nil {
		return fmt.Errorf("rev-list %s: %v", rangeSpec, err)
	}

	lines := bytes.Split(out, []byte{'\n'})
	for _, line := range lines {
		hash := strings.TrimSpace(string(line))
		if hash == "" {
			continue
		}
		_ = idx.AddCommit(CommitInfo{Hash: hash})
	}
	return nil
}

func oldestFork(a, b string) string {
	ta := commitTimestamp(a)
	tb := commitTimestamp(b)
	if ta < tb {
		return a
	}
	return b
}

func commitTimestamp(hash string) int64 {
	out, err := exec.Command("git", "show", "-s", "--format=%ct", hash).Output()
	if err != nil {
		return 0
	}
	ts := strings.TrimSpace(string(out))
	var t int64
	fmt.Sscanf(ts, "%d", &t)
	return t
}

func (r *Repo) populateFile(bspTree, downTree, torvaldsBranch, stableBranch, file string) error {
	if err := populateFileBranch(bspTree, file, r.Bsp); err != nil {
		return fmt.Errorf("BSP: %w", err)
	}
	if err := populateFileBranch(downTree, file, r.Down); err != nil {
		return fmt.Errorf("Downstream: %w", err)
	}
	if err := populateFileBranch(torvaldsBranch, file, r.Torvalds); err != nil {
		return fmt.Errorf("Torvalds: %w", err)
	}
	if err := populateFileBranch(stableBranch, file, r.Stable); err != nil {
		return fmt.Errorf("Stable: %w", err)
	}
	return nil
}

func populateFileBranch(branch, file string, index *CommitIndex) error {
	cmd := exec.Command("git", "log", branch, "--pretty=format:%H", "--diff-filter=AM", "--", file)
	out, err := cmd.Output()
	if err != nil {
		return fmt.Errorf("populateFileBranch: failed to get file commits for %s: %w", file, err)
	}

	fileHashes := strings.Split(strings.TrimSpace(string(out)), "\n")

	for _, hash := range fileHashes {
		hash = strings.TrimSpace(hash)
		if hash == "" {
			continue
		}

		debug.DebugPrintf(DebugPedantic, "Extract all detailed info for this file-specific commit\n")
		c, err := extractCommitDetails(hash)
		if err != nil {
			return fmt.Errorf("extract details for %s: %w", hash, err)
		}

		existing := index.LookupByHash(hash)
		if existing != nil {
			*existing = *c
		} else {
			index.AddCommit(*c)
		}

		debug.DebugPrintf(DebugPedantic, "Mark as haveFile\n")
		index.AddHaveFileByHash(hash)
	}
	return nil
}

func extractCommitDetails(hash string) (*CommitInfo, error) {
	cmd := exec.Command("git", "show", "-s", "--format=%H%n%s%n%b", hash)
	out, err := cmd.Output()
	if err != nil {
		return nil, fmt.Errorf("git show %s failed: %w", hash, err)
	}

	lines := strings.SplitN(string(out), "\n", 3)
	if len(lines) < 2 {
		return nil, fmt.Errorf("unexpected git show output for %s", hash)
	}

	h := strings.TrimSpace(lines[0])
	subject := strings.TrimSpace(lines[1])
	body := ""
	if len(lines) > 2 {
		body = strings.TrimSpace(lines[2])
	}

	patchID := computePatchID(hash)
	messageID := extractMessageID(body)
	upstream := extractUpstreamHashes(body)

	return &CommitInfo{
		Hash:           h,
		Subject:        subject,
		PatchID:        patchID,
		MessageID:      messageID,
		NormalizedMsg:  normalizeMsg(subject),
		UpstreamHashes: upstream,
		haveFile:       true,
	}, nil
}

func computePatchID(hash string) string {
	show := exec.Command("git", "show", hash, "--pretty=format:")
	patch := exec.Command("git", "patch-id", "--stable")

	stdout, _ := show.StdoutPipe()
	patch.Stdin = stdout
	var out bytes.Buffer
	patch.Stdout = &out

	_ = show.Start()
	_ = patch.Start()
	_ = show.Wait()
	_ = patch.Wait()

	fields := strings.Fields(out.String())
	if len(fields) > 0 {
		return fields[0]
	}
	return ""
}

func extractMessageID(body string) string {
	re := regexp.MustCompile(`(?i)Message-ID:\s*<([^>]+)>`)
	if match := re.FindStringSubmatch(body); len(match) > 1 {
		return strings.TrimSpace(match[1])
	}
	return ""
}

func normalizeMsg(s string) string {
	s = strings.ToLower(s)
	s = strings.ReplaceAll(s, "-", " ")
	s = strings.ReplaceAll(s, "_", " ")
	s = regexp.MustCompile(`\s+`).ReplaceAllString(s, " ")
	return strings.TrimSpace(s)
}

func extractUpstreamHashes(body string) []string {
	patterns := []*regexp.Regexp{
		regexp.MustCompile(`(?i)upstream commit ([0-9a-f]{7,40})`),
		regexp.MustCompile(`(?i)git-commit:\s*([0-9a-f]{7,40})`),
		regexp.MustCompile(`(?i)\bcommit\s+([0-9a-f]{7,40})\b`),
	}
	var results []string
	for _, re := range patterns {
		for _, m := range re.FindAllStringSubmatch(body, -1) {
			results = append(results, m[1])
		}
	}
	return results
}

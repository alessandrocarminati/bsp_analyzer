package main

import (
	"fmt"
	"sync"
	"strings"
)

type CommitInfo struct {
	Hash            string
	Subject         string
	PatchID         string
	MessageID       string
	NormalizedMsg   string
	UpstreamHashes  []string
	Deleted         bool
	haveFile        bool
}

type CommitIndex struct {
	mu              sync.RWMutex
	commits         []*CommitInfo
	hashIndex       map[string]*CommitInfo
	patchIDIndex    map[string]*CommitInfo
	messageIDIndex  map[string]*CommitInfo
	haveFileIndex   []int
}

func NewCommitIndex() *CommitIndex {
	return &CommitIndex{
		commits:        make([]*CommitInfo, 0),
		hashIndex:      make(map[string]*CommitInfo),
		patchIDIndex:   make(map[string]*CommitInfo),
		messageIDIndex: make(map[string]*CommitInfo),
		haveFileIndex:  make([]int, 0),
	}
}

func (ci *CommitIndex) Count() int {
	ci.mu.RLock()
	defer ci.mu.RUnlock()
	return len(ci.commits)
}

func (ci *CommitIndex) AddCommit(commit CommitInfo) error {
	ci.mu.Lock()
	defer ci.mu.Unlock()

	if _, ok := ci.hashIndex[commit.Hash]; ok {
		return fmt.Errorf("commit with Hash '%s' already exists", commit.Hash)
	}
	cPtr := &commit

	ci.hashIndex[cPtr.Hash] = cPtr
	if cPtr.PatchID != "" {
		ci.patchIDIndex[cPtr.PatchID] = cPtr
	}
	if cPtr.MessageID != "" {
		ci.messageIDIndex[cPtr.MessageID] = cPtr
	}

	ci.commits = append(ci.commits, cPtr)

	if cPtr.haveFile {
		// TODO: error handling
	}

	return nil
}

func (ci *CommitIndex) RemoveCommitByHash(hash string) bool {
	ci.mu.Lock()
	defer ci.mu.Unlock()

	if cPtr, ok := ci.hashIndex[hash]; ok {
		cPtr.Deleted = true
		return true
	}
	return false
}

func (ci *CommitIndex) ResetDeletedFlags() {
	ci.mu.Lock()
	defer ci.mu.Unlock()

	for _, cPtr := range ci.commits {
		cPtr.Deleted = false
	}
}

func (ci *CommitIndex) LookupByHash(hash string) *CommitInfo {
	ci.mu.RLock()
	defer ci.mu.RUnlock()
	return ci.hashIndex[hash]
}

func (ci *CommitIndex) LookupByPatchID(patchID string) *CommitInfo {
	ci.mu.RLock()
	defer ci.mu.RUnlock()
	return ci.patchIDIndex[patchID]
}

func (ci *CommitIndex) LookupByMessageID(messageID string) *CommitInfo {
	ci.mu.RLock()
	defer ci.mu.RUnlock()
	return ci.messageIDIndex[messageID]
}

func (ci *CommitIndex) GetOrderedCommits() []*CommitInfo {
	ci.mu.RLock()
	defer ci.mu.RUnlock()

	commitsCopy := make([]*CommitInfo, len(ci.commits))
	copy(commitsCopy, ci.commits)
	return commitsCopy
}

func (ci *CommitIndex) IterateOrdered(f func(commit *CommitInfo) bool) {
    ci.mu.RLock()
    defer ci.mu.RUnlock()

    for _, commit := range ci.commits {
        if !f(commit) {
            break
        }
    }
}

func (ci *CommitIndex) addHaveFileIndex(commitIndex int) error {
	lenHF := len(ci.haveFileIndex)
	if lenHF > 0 {
		lastIndex := ci.haveFileIndex[lenHF-1]
		if commitIndex <= lastIndex {
			return fmt.Errorf("new index (%d) must be strictly greater than the last index (%d) in haveFileIndex", commitIndex, lastIndex)
		}
	}

	ci.haveFileIndex = append(ci.haveFileIndex, commitIndex)
	return nil
}

func (ci *CommitIndex) AddHaveFileByHash(hash string) error {
	ci.mu.Lock()
	defer ci.mu.Unlock()

	var targetIndex = -1
	for i, c := range ci.commits {
		if c.Hash == hash {
			targetIndex = i
			break
		}
	}

	if targetIndex == -1 {
		return fmt.Errorf("commit with hash '%s' not found in main index", hash)
	}

	ci.commits[targetIndex].haveFile = true

	return ci.addHaveFileIndex(targetIndex)
}

func (ci *CommitIndex) GetOrderedHaveFileCommits() []*CommitInfo {
	ci.mu.RLock()
	defer ci.mu.RUnlock()

	results := make([]*CommitInfo, 0, len(ci.haveFileIndex))
	for _, idx := range ci.haveFileIndex {
		if idx < len(ci.commits) {
			results = append(results, ci.commits[idx])
		}
	}
	return results
}

func (c *CommitInfo) PrintCommit(repo string) {
	if c == nil {
		debug.DebugPrintf(DebugPedantic, "--- Commit Info: <NIL POINTER> ---\n")
		return
	}

	debug.DebugPrintf(DebugPedantic, "%s> ", repo)
	debug.DebugPrintf(DebugPedantic, "%s (%t)| ", c.Hash, c.Deleted)
	debug.DebugPrintf(DebugPedantic, "%s| ", c.PatchID)
	debug.DebugPrintf(DebugPedantic, "%s| ", c.MessageID)
	debug.DebugPrintf(DebugPedantic, "%s| ", c.NormalizedMsg)
	debug.DebugPrintf(DebugPedantic, "[%s]| ", strings.Join(c.UpstreamHashes, ", "))
	debug.DebugPrintf(DebugPedantic, "%t| ", c.haveFile)
	debug.DebugPrintf(DebugPedantic, "%s\n", c.Subject)
}

func (c *CommitInfo) PrintReportCommit() {
        if c == nil {
                debug.DebugPrintf(DebugWarning, "--- Commit Info: <NIL POINTER> ---\n")
                return
        }

	if !c.Deleted && c.haveFile {
	        fmt.Printf("%s ", c.Hash)
        	fmt.Printf("%s\n", c.Subject)
	}
}

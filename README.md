# BSP Analyzer
A command-line tool for analyzing and comparing Linux kernel BSP branches 
against downstream, stable, and upstream (Torvalds) branches.
It is designed to help developers identify which patches are unique to a 
BSP, unique to a downstream, or shared/backported between the two.

# Overview
The tool works by comparing multiple Git branches in a shared kernel 
repository:

* **torvalds/master**  the mainline Linux kernel
* **stable/linux-x.x.y** the corresponding stable kernel branch
* **bsp/* ** your vendor BSP branch
* **downstream/* ** a downstream or product-specific branch derived 
  from the BSP

It automatically determines the common ancestor (*fork points*) of these 
branches, trims unrelated history, and then performs commit-level 
comparisons based on several progressively more tolerant matching methods.

# Commit Comparison Logic
The tool identifies corresponding commits using a pluggable sequence of 
matchers, applied in order of reliability:

1. **Exact hash match**: identical commits
2. **Backport tag match**: Upstream commit <hash> or 
   Git-commit: <hash> tags
3. **Patch-ID match**: based on normalized diff content
4. **Message-ID match**: for emailed patch tracking
5. **Fuzzy match**:  (planned) similarity-based message or diff 
   comparison

Each match type can be extended or replaced via a modular matcher interface.

# Data Model
Each commit is represented by a `CommitInfo` structure:

```
type CommitInfo struct {
    Hash           string   // Full commit hash
    Subject        string   // Commit subject line
    PatchID        string   // Computed patch-id
    MessageID      string   // Message-Id: from patch email
    NormalizedMsg  string   // Normalized subject for fuzzy matching
    UpstreamHashes []string // Backport or “Upstream commit” tags
    Deleted        bool     // Used during filtering
    HaveFile       bool     // True if commit touches target file
}
```

All commits for each branch are managed within a `CommitIndex`, an 
encapsulated data structure providing indexed and ordered lookup 
by hash, patch-id, message-id, and file relevance.

# Modes of Operation
The tool currently supports three primary comparison modes:

## bsp-down
Compares the BSP branch against the downstream branch.
* Reports commits unique to BSP
* Reports commits unique to downstream
* Automatically filters out shared history based on Torvalds 
  and Stable ancestry
* Uses all matching methods (hash, tag, patch-id, message-id)

This is the main operational mode used to identify what needs to 
be merged or ported between BSP and downstream.

## bsp-all
Analyzes the BSP branch against Torvalds and Stable, removing all 
commits that appear in either upstream branch.

The result shows BSP-only commits typically vendor or platform-specific 
changes that are not upstreamed and not backported.

This mode helps maintainers understand what still needs upstream 
submission or rebasing work.

## down-all
Similar to bsp-all, but applied to the downstream branch.
It removes commits found in Torvalds or Stable, leaving only 
downstream-specific changes.

This view is particularly useful for verifying what modifications the 
product team introduced beyond the BSP baseline.

# Repository Setup
The tool assumes a Git remote/branch naming layout similar to:

```
origin/master                   torvalds
stable/linux-6.6.y              stable
bsp/master                      bsp
downstream/master               downstream
```
All branches are fetched automatically before comparison.

# Example Usage
```
bsp_analyzer \
  --bsp bsp/master \
  --downstream downstream/master \
  --stable stable/linux-6.6.y \
  --torvalds origin/master \
  --file drivers/cpufreq/qcom-cpufreq-hw.c \
  --mode bsp-down
```
Outputs:

```
$ ./bsp_analyzer --bsp bsp/master --downstream downstream/master --stable stable/linux-6.6.y --torvalds origin/master  --file drivers/tty/serial/qcom_geni_serial.c

=== BSP (17445 commits) ===
4aa80000010aa68919ca2f939ee01fd1d1b8227a PENDING: tty: serial: qcom-geni-serial: add trace log support
fbf8000005e074bc61fb0ed575034063f99ec268 Merge tag 'v6.6.28' into qclinux.1.0
ba7100000e5c1c536c19ea806fad0e68faae37b7 PENDING: tty: serial: qcom-geni-serial: Increase Rx buffer size
48ee0000024ed8c4901492bd23702c26624a9006 PENDING: serial: qcom-geni: Support of uart firmware load from Linux
3b0f00000d98dda1e8748f8ae29365af38b6304c Merge tag 'v6.6.58' into qclinux.1.0
0e3d00000f15bcd06014a4e94dc7dd40bbe56f1e Merge "Merge tag 'v6.6.58' into qclinux.1.0"
d62c00000984439f4caa02c4d694f2a5b72a9e94 QCLINUX: Revert "PENDING: tty: serial: qcom-geni-serial: Increase Rx buffer size"
f8fa00000686b020ad992de6060eaed3b45728e6 PENDING: serial: qcom-geni: Optimize qcom_geni_uart_ports and increase UART ports to 5
5bfe000001329422218f934667ea4fd6411266bd PENDING: serial: qcom-geni-serial: Enable support for RS485 mode
aba200000b8726d884cd9ae6cabcb473bb9e5f73 Merge "PENDING: serial: qcom-geni: Optimize qcom_geni_uart_ports and increase UART ports to 5"
6fc4000003ce2dbbd9fcab4b871099c89e779cda PENDING: tty: serial: qcom-geni-serial: fix CTS control for UART in loopback mode
5c7600000e53733943c0fc30040598a92c443720 PENDING: serial: qcom-geni: Enable Serial on SA8255p platform
ab6c0000055f905731672167dce728c68f535aa8 PENDING: serial: qcom-geni: Add support for S2R feature
430f000009e53ca6f177436fdbaedb4ea0f72b46 PENDING: serial: qcom-geni: set lowest OPP during suspend to ensure proper resume
3048000007fc1bb969dd3f52817c300f6bdfc83d PENDING: qcom: Add sa7255p compatibles for core drivers

=== down (27634 commits) ===
466d00000521651d1b7cd50c0b1bb4077c0162b1 serial: qcom-geni: Load UART qup Firmware from linux side
be8400000d4ec4bf270c2455376d11f2de61bfb3 serial: qcom-geni: rename suspend functions
4cf4000001e1a0682d76f3ec9da90a714e986e90 serial: qcom-geni: drop unused receive parameter
81730000012bf231fa3a22ae0ad9d56c2abc4618 serial: qcom-geni: drop flip buffer WARN()
63d100000d3d82d0feeae8c73b055d330051e1b4 serial: qcom-geni: fix polled console corruption
6f3c00000115c72f9222295a556d62d5d1e00f7a serial: qcom-geni: disable interrupts during console writes
cc4a000004a16bbc1e215c091349a7c83a2c5e14 serial: qcom-geni: fix console corruption
b26d0000021273c88c2c4f5b4080338b8ca23859 serial: qcom-geni: introduce qcom_geni_serial_poll_bitfield()
c2ea00000275ae13f1ec5b1434f6c49cfff57430 serial: qcom-geni: fix arg types for qcom_geni_serial_poll_bit()
f97c0000087fefcf1fe19689cd9fdca11fe9c3eb serial: qcom-geni: fix false console tx restart
2ac300000bda6921896e52372aec2be2cf51ab37 serial: qcom-geni: do not kill the machine on fifo underrun
507700000ccf8df726df804ae316a8c52537b407 serial: qcom-geni: fix hard lockup on buffer flush
947c0000006cb80a2aa2cebbbbf0e546fbaf0238 serial: qcom-geni: fix soft lockup on sw flow control and suspend
35fa0000025ab9e08c4363f0f74efd612c8eb185 serial: meson+qcom: don't advance the kfifo twice
1788000001d9fa9aa61fc2917afe192c23d67f6a tty: serial: switch from circ_buf to kfifo
3bcb00000c2b8d67dbe7509da8d1461ee4445db7 Merge tag 'tty-6.9-rc1' of git://git.kernel.org/pub/scm/linux/kernel/git/gregkh/tty
9e9500000005b16af057e86c6bcc1197cd70a6af serial: qcom-geni: Don't cancel/abort if we can't get the port lock
dd4d00000e8ff2a72e4345c3c1b6450cadfa75d6 serial: qcom_geni: Convert to platform remove callback returning void
b8ba0000060d03bd7e24eab80f0820bdd19203ec serial: qcom-geni: Use port lock wrappers
```
# Future Work
Improve upstream detection using semantic diff and stable backport recognition.

Add fuzzy message/patch similarity to detect untagged but identical backports.

Extend modular matching and analysis framework for multi-file and multi-subsystem tracking.

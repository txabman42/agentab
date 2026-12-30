# ADR 0026: The release is a script and a draft

Status: accepted (2026-12-30). The owner of the project selected each item of the decision from a proposal with three options. A review corrected one reason and two limits on the same day: the draft holds back the archives, and it does not hold back the module. The owner accepted the corrected text on the same day.

## Context

A user installs agentab in one of two ways: with the Go tool, or with a binary. The first way needs only a tag. The second way needs a build for each system, a place to download from, and a way to check a download.

The proposal had three options:

- **A script of the project and a workflow that makes a draft.** No new tool.
- **goreleaser.** One configuration file and one more action. It makes archives, checksums, and a changelog, and it can sign. It is a new tool, and the release then depends on its versions.
- **No binaries.** Only `go install`.

The rules of the project that apply: a new dependency or a new tool needs a decision record with the reason. Each claim has a test. A public action (a tag, a release) is an action of a maintainer.

## Decision

1. **The archives come from `scripts/release.sh VERSION [FOLDER]`.** For each system it builds the binary with `CGO_ENABLED=0`, `-trimpath`, and `-ldflags "-s -w -X main.version=VERSION"`, and makes one archive `agentab_X.Y.Z_SYSTEM_ARCH.tar.gz` with the binary, the license, and the README. It writes `checksums.txt` with the SHA-256 of each archive. It accepts only a plain version (`v`, three numbers, and an optional part after a hyphen), because the version goes into the options of the linker. It makes no tag and publishes nothing.
2. **The systems are Linux and macOS, each for amd64 and arm64.** There is no binary for Windows in the first release.
3. **`.github/workflows/release.yml` starts on a tag `v*`.** It runs the linter, the tests, the test of the CI example, and the test of the release script. Then it runs the script and makes a **draft** release with the `gh` command. A maintainer reads the draft and publishes it. The job that makes the draft has the permission `contents: write`, and no other job has it.
4. **The first version is `v0.1.0`.** A version below 1.0 says that the text output and the JSON fields can change ([ADR 0017](0017-the-interface-of-the-compare-command.md)).
5. **The module path stays `github.com/txabman42/agentab`.**
6. **`make prove` and `make validate` are steps of a person before the tag,** not steps of the workflow. [`docs/releasing.md`](../releasing.md) has the steps and the reason.

## Reasons

- **No new tool.** The script is about 50 lines that the project owns and can read. The first release needs four builds, four archives, and one file of checksums. goreleaser does more than that, and each of its versions is a thing that the release must trust.
- **No Windows binary,** because no test of agentab ran on Windows. The CI runs on Linux, and the development machine is macOS. A binary with no test is a claim with no test. A Windows user can try `go install`, and the README says that agentab is not tested there.
- **A draft,** so that a person reads the archives and the checksums before users download a binary. The draft holds back the archives only. It does not hold back the module: the push of the tag makes the module public for `go install`, and the module proxy of Go can keep that version. So the push of the tag is the step that cannot be taken back, and the checks of a person come before it ([`docs/releasing.md`](../releasing.md)).
- **The tests of the release run where the release is made.** `scripts/release_test.sh` checks the calls that are wrong, the list of archives, the checksums, the content of each archive, the system of each binary, and the version text of the binary of the machine. It is not a part of `make check`, because it builds for four systems and `make check` must stay below 60 seconds. The workflow runs it before the script.

## Evidence

On the development machine (macOS, arm64, Go 1.25.3), with the version `v0.1.0`:

- The script made the four archives and the checksums, and the checksums agree.
- The binary of each system ran: macOS arm64 directly, macOS amd64 through the translation layer of the system, and the two Linux binaries in a container with no network (amd64 through the emulation of the container machine). Each printed `agentab v0.1.0` for `--version`.
- Each of the four binaries gave the recorded output of the README for the first comparison of the README, byte for byte.
- A second build gave the same four binaries, byte for byte.
- `go install github.com/txabman42/agentab/cmd/agentab@VERSION` gave a binary with the version of the tag. This was tested with a local module proxy and a test tag, because no tag exists on a remote.

## Limits

- **The workflow did not run.** A workflow runs only after a push, and no tag exists on a remote. The file is valid YAML, its actions are the three that the CI workflow uses at the same commits, and its commands ran on the development machine one by one. The first tag is its first run. If it fails, no release exists, but the module of that tag is public. A fault that is in the commit needs a new version, because a tag does not move after the push.
- **The Linux binaries ran in a container on macOS,** not on a Linux machine. The CI runs the tests on Linux.
- **No signature.** `checksums.txt` protects against a download that is damaged. It does not protect against a person who can change the release, because that person can change the checksums also. A user who needs more builds from the source.
- **The archives are not the same on two machines,** because an archive has the time of its files. The binaries are the same with the same version of Go.
- **An archive that is made on a Mac has the name of the account in it,** as the owner of each file, and it has attributes of macOS. The archives of a release come from the workflow, which runs on Linux. A maintainer does not upload an archive from their machine.
- **The macOS binaries have no signature of a developer.** macOS can refuse to start such a binary after a download with a browser. The README says so. This was not tested with a real download, because no release exists.
- **The version of Go is the latest 1.25 patch at the time of the workflow** (`go-version-file: go.mod`). The log of the workflow has the exact version.

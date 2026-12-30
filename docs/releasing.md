# How to make a release

A release is an action of a maintainer. The workflow makes a draft, and it publishes nothing.

## What a release is

- A tag `vX.Y.Z` on a commit of `main`.
- The module at that tag, for `go install github.com/txabman42/agentab/cmd/agentab@vX.Y.Z`.
- Four archives, one for each system: Linux and macOS, each for amd64 and arm64. An archive has the binary, the license, and the README. `checksums.txt` has the SHA-256 of each archive.

There is no binary for Windows. No test of agentab ran on Windows ([ADR 0026](adr/0026-the-release.md)).

## Before the tag

Do these steps on a clean copy of the commit that gets the tag.

1. **CI passed** for the commit on `main`.
2. **`make check`** passes.
3. **`make prove`** passes (about 5 minutes). It runs all cells of the simulation and compares the summary with the recorded output.
4. **`make validate`** passes (about 45 minutes, and the first run downloads the public results). It runs all checks on real data and compares each output with its recorded output.
5. **`CHANGELOG.md`** has the version with its date, and each change that a user can see.
6. **The README** says what the tool does at this commit. A person reads it: the test of the README finds a number that changed, and it does not find a sentence that is wrong.

CI does not run `make prove` and `make validate`. The reasons: they take 5 and 45 minutes, and `make validate` downloads data from three public sources that the project does not control. So these two commands are the work of a person, and steps 3 and 4 are not optional. A release with a recorded output that is out of date has a README that the tests did not check against the binary.

Run the two commands also when the statistics, the comparison, or an input reader changes ([`docs/testing.md`](testing.md), "How to run the tests").

## The tag and the draft

```sh
git tag -a v0.1.0 -m "agentab v0.1.0"
git push origin v0.1.0
```

The tag starts the workflow `.github/workflows/release.yml`. It runs the linter, the tests, the test of the CI example, and the test of the release script. Then it runs `sh scripts/release.sh v0.1.0 dist` and makes a **draft** release with the four archives and `checksums.txt`.

## Before you publish the draft

1. Read the draft: the name of the tag, the four archives, and `checksums.txt`.
2. Download the archive for your system and `checksums.txt`, and check them: `sha256sum --check --ignore-missing checksums.txt` (on macOS: `shasum -a 256 --check --ignore-missing checksums.txt`).
3. Run the binary: `agentab --version` must print `agentab v0.1.0`.
4. Optional: make the archives on your machine with `sh scripts/release.sh v0.1.0` in a clean copy of the tag. With the same version of Go, the binary in each archive is the same as the binary of the draft, byte for byte. The archives are not the same, because an archive has the time of its files.

Then publish the draft.

## After the release

1. `go install github.com/txabman42/agentab/cmd/agentab@v0.1.0` in a new folder, and `agentab --version`.
2. After the first release only: run the example workflow of [`examples/ci/`](../examples/ci/) one time in a repository. It did not run on GitHub before the first release.

## A version number

The text output and the JSON fields can change before version 1.0. A change of them is in `CHANGELOG.md` under "Changed" and has a decision record. A fix of a wrong verdict gets a new version at once, and the changelog says which data gave the wrong verdict.

## What the release does not have

No signature, no list of the parts of the software (SBOM), no package for a package manager, and no container image. The Go standard library is the only dependency of the binary. A user who wants more than a checksum builds from the source with `go install`.

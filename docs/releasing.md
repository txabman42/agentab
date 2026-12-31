# How to make a release

A release is an action of a maintainer. **The push of the tag is the step that cannot be taken back:** it makes the module public for `go install`. The workflow then makes a draft with the archives, and a maintainer publishes the draft.

## What a release is

- A tag `vX.Y.Z` on a commit of `main`.
- The module at that tag, for `go install github.com/txabman42/agentab/cmd/agentab@vX.Y.Z`.
- Four archives, one for each system: Linux and macOS, each for amd64 and arm64. An archive has the binary, the license, and the README. `checksums.txt` has the SHA-256 of each archive.

There is no binary for Windows. No test of agentab ran on Windows ([ADR 0026](adr/0026-the-release.md)).

## One time, before the repository is public

1. Turn on "Private vulnerability reporting" in the settings of the repository on GitHub. [`SECURITY.md`](../SECURITY.md) sends a reporter to the button "Report a vulnerability", and the button exists only with this setting.
2. Make the label `wrong verdict`. The template for the report of a wrong verdict uses it, and GitHub puts a label on an issue only if the label exists.

## Before the tag

Do these steps on a clean copy of the commit that gets the tag.

1. **CI passed** for the commit on `main`.
2. **`make check`** passes.
3. **`make prove`** passes (about 5 minutes). It runs all cells of the simulation and compares the summary with the recorded output.
4. **`make validate`** passes (about 45 minutes, and the first run downloads the public results). It runs all checks on real data and compares each output with its recorded output.
5. **`CHANGELOG.md`** has the version with its date, and each change that a user can see.
6. **The README and its three pages** (`docs/guide.md`, `docs/limits.md`, `docs/evidence.md`) say what the tool does at this commit. A person reads them: the test of these pages finds a number that changed, and it does not find a sentence that is wrong.

CI does not run `make prove` and `make validate`. The reasons: they take 5 and 45 minutes, and `make validate` downloads data from three public sources that the project does not control. So these two commands are the work of a person, and steps 3 and 4 are not optional. A release with a recorded output that is out of date has a README that the tests did not check against the binary.

Run the two commands also when the statistics, the comparison, or an input reader changes ([`docs/testing.md`](testing.md), "How to run the tests").

## The tag and the draft

```sh
git tag -a v0.1.0 -m "agentab v0.1.0"
git push origin v0.1.0
```

The tag starts the workflow `.github/workflows/release.yml`. It runs the linter, the tests, the tests of the two examples, and the test of the release script. Then it runs `sh scripts/release.sh v0.1.0 dist` and makes a **draft** release with the four archives and `checksums.txt`.

**The push of the tag makes the module public.** From that moment, `go install github.com/txabman42/agentab/cmd/agentab@v0.1.0` gives this version, and `@latest` gives it also. The Go module proxy can keep the version, and the checksum database of Go keeps its checksum. A tag that moves after that gives a checksum error to a user. So:

- Do not move a tag, and do not delete a tag, after the push.
- The draft holds back the four archives only. It does not hold back the module.
- If the workflow fails for a reason that is not in the commit, run it again. If the commit or the draft has a fault, correct it in a new version.

The workflow did not run before the first release. To see it run before `v0.1.0`, a maintainer can push a tag such as `v0.1.0-rc.1` first: the script accepts this form. This tag is public and permanent too, and `@latest` gives it until `v0.1.0` exists.

## Before you publish the draft

1. Read the draft: the name of the tag, the four archives, and `checksums.txt`.
2. Download the archive for your system and `checksums.txt`, and check them: `sha256sum --check --ignore-missing checksums.txt` (on macOS: `shasum -a 256 --check --ignore-missing checksums.txt`).
3. Run the binary: `agentab --version` must print `agentab v0.1.0`.
4. `go install github.com/txabman42/agentab/cmd/agentab@v0.1.0` in a new folder, and `agentab --version`. The module is public from the push of the tag, so this check is possible before the draft is published.
5. For the first release, on a Mac: download the macOS archive with a browser, unpack it, and start the binary. The binaries have no signature of a developer, so macOS can refuse the binary. The install part of [`docs/guide.md`](guide.md#install) tells a user what to do then. Check that its sentence is correct.
6. Optional: make the archives on your machine with `sh scripts/release.sh v0.1.0` in a clean copy of the tag. With the same version of Go, the binary in each archive is the same as the binary of the draft, byte for byte. The archives are not the same, because an archive has the time of its files. Do not upload an archive that you made on your machine: it has the name of your account as the owner of each file. The archives of a release come from the workflow.

Then publish the draft.

## After the release

After the first release only:

- Run the example workflow of [`examples/ci/`](../examples/ci/) one time in a repository. It did not run on GitHub before the first release.
- Read the start of the README on GitHub. The four badges must show the result of the CI on `main`, the Go version, the version of the release, and the license. A badge shows nothing before the repository is public, and the badge of the release shows a version only after the draft is published.

## A version number

The text output and the JSON fields can change before version 1.0. A change of them is in `CHANGELOG.md` under "Changed" and has a decision record. A fix of a wrong verdict gets a new version at once, and the changelog says which data gave the wrong verdict.

## What the release does not have

No signature, no list of the parts of the software (SBOM), no package for a package manager, and no container image. The Go standard library is the only dependency of the binary. A user who wants more than a checksum builds from the source with `go install`.

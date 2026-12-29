# BUILD-HOWTO

This procedure covers Ubuntu 24.04 LTS and Ubuntu 26.04 LTS, initial source
installation, official and isolated builds, verification, and rollback. Run
builds as an ordinary release-engineering account; use `sudo` only for
operating-system packages, `/usr/local`, and final installation.

## 1. Install operating-system prerequisites

The same packages are used on Ubuntu 24.04 and 26.04:

```bash
sudo apt-get update
sudo apt-get install -y \
  ca-certificates curl git make gcc libc6-dev python3 \
  openssh-client util-linux patch xz-utils tar gzip file \
  dpkg-dev debhelper lintian
```

`openssh-client` supplies system SSH, `ssh-keyscan`, and `ssh-keygen`.
`util-linux` supplies `script(1)`, which karvi uses for PTY-backed login
transcripts, and `setsid(1)`, which runs each lane of the verifiers in a
session of its own. `dpkg-dev`, `debhelper`, and `lintian` build and check
the Debian package ([§4.3](#43-build-the-debian-package)); the release
verifier builds one and fails without them.

## 2. Install the newest stable Go release

The following sequence asks the official Go download metadata for the newest
stable release matching the server architecture, verifies the published
SHA-256, and installs it under `/usr/local/go`.

```bash
set -euo pipefail

case "$(dpkg --print-architecture)" in
  amd64) GO_ARCH=amd64 ;;
  arm64) GO_ARCH=arm64 ;;
  *) echo "unsupported build architecture" >&2; exit 1 ;;
esac

GO_VERSION="$({
  curl -fsSL https://go.dev/dl/?mode=json
} | python3 -c '
import json, sys
for release in json.load(sys.stdin):
    if release.get("stable"):
        print(release["version"])
        break
')"

GO_FILE="${GO_VERSION}.linux-${GO_ARCH}.tar.gz"
export GO_FILE
GO_SHA256="$({
  curl -fsSL https://go.dev/dl/?mode=json
} | python3 -c '
import json, os, sys
name = os.environ["GO_FILE"]
for release in json.load(sys.stdin):
    for f in release.get("files", []):
        if f.get("filename") == name:
            print(f["sha256"])
            raise SystemExit
raise SystemExit("official archive not found")
')"

curl -fL "https://go.dev/dl/${GO_FILE}" -o "/tmp/${GO_FILE}"
printf '%s  %s\n' "$GO_SHA256" "/tmp/${GO_FILE}" | sha256sum -c -
sudo rm -rf /usr/local/go
sudo tar -C /usr/local -xzf "/tmp/${GO_FILE}"
sudo tee /etc/profile.d/go.sh >/dev/null <<'PROFILE'
export PATH=/usr/local/go/bin:$PATH
PROFILE
. /etc/profile.d/go.sh
go version
```

For a controlled/reproducible build, install the exact approved Go version
instead of automatically selecting the newest one. The authoritative minimum
is the `go` directive in karvi's `go.mod`.

## 3. Verify and extract the full source bundle

Check the bundle's signature and checksum first, as [section
10](#10-install-and-roll-back) checks the package's:

```bash
ssh-keygen -Y check-novalidate -n karvi-release -s SHA256SUMS.sig <SHA256SUMS
sha256sum -c --ignore-missing SHA256SUMS
tar -tzf karvi-v0.52.1-source-linux-amd64.tar.gz >/dev/null
tar -xzf karvi-v0.52.1-source-linux-amd64.tar.gz
cd karvi-v0.52.1
```

Review the release boundary before building:

```bash
cat VERSION
cat go.mod
```

## 4. Choose the build path

### 4.1 Official build

The source carries every module the build needs: `go.mod` names
golang.org/x/crypto v0.60.0, golang.org/x/sys v0.50.0, and golang.org/x/term
v0.48.0, `go.sum` holds their sums, and `vendor/` holds their sources. goldmark
v2.1.16 is vendored beside them for `tools/md-to-html` (`make html`); no
executable contains it. A build host needs no network. On a host with an
approved module proxy, `make deps` re-downloads the modules and checks them
against `go.sum` first:

```bash
export GOPROXY='https://proxy.golang.org,direct'   # or the approved internal proxy
export GOSUMDB='sum.golang.org'                    # or the approved internal sumdb

make deps            # optional on a connected host: download and verify
./scripts/verify-release.sh
```

`verify-release.sh` is the official build's gate. It asserts in source that
the native transport carries karvi's host-key callback in its handshake and
opens karvi's device session, and fails if its package references
`ssh-keyscan`, `os/exec`, or the system transport's ssh-keyscan comparison
(`CompareInsecure`, and `InspectRemote` behind it); runs `go mod verify`; and
builds the executable and checks its version, its build, and both transport
IDs. Then it runs these at once, each in a lane of its own. They are the
tests, `go vet`, and the race run under `-mod=vendor`; every smoke suite; and
the package with its checks. The parity suite
`scripts/native-smoke-test.sh` builds the fake device from the tree. It
runs every case as `command` and `run` over `system` and `native`, with its
own trust store, base directory, and `HOME`. It compares the records path by
path; no fake or daemon is left running, and the operator's trust store is
unchanged.
`scripts/native-smoke-test.sh` runs the parity suite alone, against
`bin/` or the executable `KARVI` names (no suite is a make target; only `make
build` and `make tools-build`, which `make checksums` runs, write `bin/`); `ONLY=S21
scripts/native-smoke-test.sh` runs one case.
[`docs/BUILD-QUALIFICATION.md`](docs/BUILD-QUALIFICATION.md) states the gates.

The scripts and the Go tests name each folder they make under `TMPDIR`,
`/tmp`, or `/dev/shm`: the test prefix, a short name, and a random part.
The scripts refuse a `TMPDIR` that is not `/tmp` or a folder below it.
The prefix is a setting, `KARVI_TEST_PREFIX`; unset or empty, it is
`karvitest.`. A prefix is two or more of a-z and 0-9, then a dot, no longer
than the default: `kt.`, for example. Every script and Go test refuses
another value before it makes a folder. It also refuses `tmp.` and `sem.`,
names of mktemp and of POSIX semaphores, and a prefix that could match
karvi's names, such as `karvi.`. The verifiers export the prefix in force
to every step. The names below are those under the default. One
fixture's folder has a fixed last part: `/tmp/karvitest.planner.home`. The
Go tests make their short folders `karvitest.go.*` and `.scratch.*` in `/tmp`
itself, for short socket paths. Their `karvitest.sock.*` go in `TMPDIR` when
it has 43 bytes or fewer (53 less the prefix's length), else in `/tmp`. Go
names its own work folders
(`go-build*`, `Test*`); outside a verifier, Go removes them unless it is
killed. Each verifier keeps the temporary files of its build, Go runs, and
package in a `karvitest.verify.` folder, removed at its end. The suites keep
their folders in `TMPDIR`, which may have 41 bytes less the prefix's length:
31 under the default, 38 under `kt.`. The verifiers
and `run_suites` warn once when such folders are already there: an earlier
run left them, or another run is under way. When no test runs, `rm -rf
/tmp/karvitest.* /dev/shm/karvitest.*` removes them and leaves karvi's own
`/tmp/karvi-<uid>`. The warning prints this command with the prefix in
force. A killed suite can leave a folder without permissions:
run `chmod -R u+rwX` on it first.

Do not use `go get ...@latest` in a release tree.

### 4.2 Verify the shipped executables without rebuilding

The bundle's `bin/` holds the executables of
[§4.1](#41-official-build), built with the release identity, and the scan
tool `secret-scan`. `CHECKSUMS.sha256` names each of them:

```bash
./scripts/verify-bundle.sh
```

It checks the checksums, the executable's schema counters against
`release/release-manifest.json`, its build, and both transport IDs, refuses Go
source that `gofmt` would change, compares the generated files, and
validates the example configurations. Then it tests and vets offline from
`vendor/` beside every suite, which runs against `bin/` as shipped. On a
host where karvi reads a configuration, a global or user file
or an exported `KARVI__` variable, it stops once the checksums pass and
names each one ([`docs/BUILD-QUALIFICATION.md`](docs/BUILD-QUALIFICATION.md)):
the suites assert karvi's defaults. Verify the bundle on a build host or in
a container with an init (`docker run --init`), then install it. To
reproduce the shipped bytes, rebuild with the release identity:

```bash
make build tools-build COMMIT=source-release-v$(cat VERSION)
sha256sum -c CHECKSUMS.sha256
```

### 4.3 Build the Debian package

The package carries `bin/`'s executables as they are, `karvi-sysutil` in
`/usr/sbin`, the manual pages, the documents under `/usr/share/doc/karvi`, the
service account's template unit `karvi-daemon@.service` where systemd finds a
package's units, and the per-operator and site units, cron scripts, hook
examples, tmpfiles rule, reference configuration, and schemas under
`/usr/share/karvi`, none of them active, with the keys that may sign a release
([`docs/FILES.md` §4.7](docs/FILES.md#47-what-the-package-installs)). It
reloads systemd when it is installed, upgraded, or removed, and enables, starts, and restarts nothing;
`sudo karvi-sysutil daemon install` sets the service account's daemon up
([`docs/OPERATIONS.md`, "A service account's daemon under
systemd"](docs/OPERATIONS.md#a-service-accounts-daemon-under-systemd)). It
depends on `openssh-client` and `adduser`. Building it needs the `dpkg-dev`
and `debhelper` packages, and no Go:

```bash
make deb                          # dist/karvi_<version>_amd64.deb
dpkg-deb -c dist/karvi_*_amd64.deb
```

In a release bundle the package is the release's, `VERSION`, and `bin/` must
hold the files `CHECKSUMS.sha256` lists; on the development line
(`CHANGELOG.md` headed `## Unreleased`) it is `VERSION+dev`, and `bin/` must
hold a build of the tree (`make build`), not the release's executables, which
karvi's identity tells apart (`karvi version`'s commit
`source-release-vVERSION`). The tree is built in a copy, so neither it nor its
parent gains a file but the package; `DIST=DIR make deb` writes it to `DIR`.
`scripts/check-deb.sh PACKAGE TREE` checks a package against the tree it was
built from: the executables, `karvi-sysutil`, the release signers and their
fingerprints in `README.md`, the template unit, the documents and example configurations under their own names, the units'
documentation, and `lintian` with the package's overrides. The release
verifier builds and checks the tree's package, and tests it as root in an
Ubuntu 26.04 container under Docker (`scripts/sysutil-smoke-test.sh PACKAGE`:
`karvi-sysutil`, the template unit, the maintainer scripts, and the service
account's daemon), never on the build host.

## 5. Direct Go build commands

The Makefile is preferred because it keeps the build metadata consistent.
The equivalent core commands are (no build tag is needed):

```bash
export CGO_ENABLED=0

go test -mod=vendor ./...
go vet  -mod=vendor ./...

go build -buildvcs=false -mod=vendor -trimpath \
  -ldflags='-s -w' -o bin/karvi-linux-amd64 ./cmd/karvi
go build -buildvcs=false -mod=vendor -trimpath -ldflags='-s -w' \
  -o bin/karvi-askpass-linux-amd64 ./cmd/karvi-askpass
go build -buildvcs=false -mod=vendor -trimpath -ldflags='-s -w' \
  -o bin/karvi-prune-linux-amd64 ./cmd/karvi-prune
go build -buildvcs=false -mod=vendor -trimpath -ldflags='-s -w' \
  -o bin/karvi-audit-linux-amd64 ./cmd/karvi-audit
```

## 6. Verify generated files and behavior

```bash
make generated-clean
./bin/karvi-linux-amd64 version --format json
./bin/karvi-linux-amd64 login --help
./bin/karvi-linux-amd64 command --help
./bin/karvi-linux-amd64 run --help
./bin/karvi-linux-amd64 config validate configs/development.toml
./scripts/smoke-test.sh
./scripts/halt-smoke-test.sh
./scripts/hostkey-smoke-test.sh
./scripts/transcript-smoke-test.sh
./scripts/display-smoke-test.sh
./scripts/v060-smoke-test.sh
./scripts/v061-smoke-test.sh
./scripts/v070-smoke-test.sh
./scripts/v080-smoke-test.sh
./scripts/v090-smoke-test.sh
```

The supplied smoke suite proves the following observable behavior:

- `accept-new` accepts new keys and rejects a mismatch;
- one mismatch in a multi-target run does not suppress later targets by
  default;
- `secure` rejects a missing enrollment;
- `insecure` warns and allows a mismatch;
- the optional host-key mismatch halt produces exit 114 and explicit unstarted
  records;
- display templates, border expansion, and local `--quiet` behave as
  configured;
- multiple command-mode commands use one fresh authenticated interactive
  OpenSSH shell, with ControlMaster and ControlPath explicitly disabled;
- semantic colors distinguish target, resolved address, labels/brackets,
  values, status, and borders; and
- `--debug` emits safe session/timing/hash diagnostics without passwords or raw
  command text;
- terminal-width layout ignores ANSI, splits complete display elements,
  relocates artifacts, and crops only borders;
- `--format json` emits valid pretty JSON using the configured indent; and
- two-target daemon execution persists and visibly reports both success and an
  outputless later-target failure.

## 7. SSH host-key configuration

The unified default is:

```toml
[ssh]
host-key-policy = "accept-new"
known-hosts-file = "auto"
```

Under `known-hosts-file = "auto"` the trust store is `known_hosts` in the
operator's private root: `<that path>/known_hosts` under a `basedir` set to a
path; otherwise `/opt/karvi/users/<user>/known_hosts` where the site made
`/opt/karvi/users`, `/var/lib/karvi/users/<user>/known_hosts` where it made
`/var/lib/karvi/users` alone, and `~/.local/share/karvi/known_hosts` where it
made neither. `karvi config show --explain ssh.known-hosts-file` names it on
its `resolved:` line.

For authenticated pre-enrollment, select `secure` and populate the store before
using `login`, `command`, or `run`, by
[`docs/SSH-HOST-KEY-POLICY.md`, "Controlled enrollment"](docs/SSH-HOST-KEY-POLICY.md#controlled-enrollment).

`ssh-keyscan` discovers a presented key; it does not authenticate that key.

## 8. Confirm the configuration and daemon/display boundary

`karvi version` names the schema counters this release requires, and
`release/release-manifest.json` lists every one. After an
upgrade an operator's own daemon needs nothing run: the next submission drains
a daemon of another build, an idle one replaced in the same invocation, a busy
one finishing its jobs and exiting while new ones are refused, the builds
stacked. `karvi daemon status` stacks each of the daemon's values over the
client's; to end the daemon rather than wait:

```bash
karvi daemon stop --grace
```

With no option, `daemon stop` and `daemon restart` refuse while the daemon
runs a job. `--grace` drains and waits for it to exit, `--after=DURATION`
drains and waits up to the limit before forcing, and `--force` stops
immediately; forced work still receives terminal records. The service
account's daemon under systemd is restarted by its administrator after an
upgrade or a rollback, `sudo systemctl restart karvi-daemon@karvi.service`
([`docs/OPERATIONS.md`, "Upgrade"](docs/OPERATIONS.md#upgrade)).

Validate configuration before a maintenance window:

```bash
./bin/karvi-linux-amd64 config validate
./bin/karvi-linux-amd64 config show | grep -E \
  'name.dns-timeout|telnet.read-timeout|display.(command|run).(border|last-border)'
./bin/karvi-linux-amd64 --version
```

Expected defaults include:

```toml
[name]
address-family-preference = "ipv6"
dns-timeout = "2s"

[telnet]
read-timeout = "60s"

[display.command]
border = "\n"
dynamic-border-length = 72
last-border = false

[display.run]
border = "\n"
dynamic-border-length = 72
last-border = false
```

`--ipv4`/`--4` and `--ipv6`/`--6` provide lock-aware, one-invocation overrides
for login, command, and run. Supplying both must fail with exit 4 before any
connection. A literal `--address`/`--management-address` continues to bypass
DNS.

Borders are separators between records. The default blank line appears only
between adjacent command records. `--border` selects a dynamic dash line;
`--noborder` suppresses configured and dynamic separators; combining both is a
usage error. Set the mode's `last-border = true` only when a trailing separator
is desired.

Validate the direct command error-echo path:

```bash
./bin/karvi command --debug --echo --host DEVICE \
  --cmd 'show clock' --cmd 'intentionally invalid command' \
  >command.out 2>command.debug
```

The prompt plus exact sent command must appear before both successful and
device-error output. Debug output must not contain credentials, raw command
text, or device output.

Confirm human and machine projections:

```bash
./bin/karvi command --border --host DEVICE --cmd 'show clock' --cmd 'show version'
./bin/karvi run --noborder --target DEVICE --transport system --format text --cmd 'show clock'
./bin/karvi run --target DEVICE --transport system --format jsonl --cmd 'show clock'
./bin/karvi run --target DEVICE --transport system --format json --cmd 'show clock' | python3 -m json.tool >/dev/null
```

Review [`docs/DISPLAY-CONFIGURATION.md`](docs/DISPLAY-CONFIGURATION.md) and
[`docs/OPERATIONS.md`](docs/OPERATIONS.md).

## 9. Refresh dependencies

A dependency change changes `go.mod`, `go.sum`, and `vendor/` together, so the
source carries the complete reviewed vendor tree and an offline host builds
without a network. Review the change before building:

```bash
git diff --stat -- go.mod go.sum vendor
go list -mod=vendor -m all
go mod verify        # on a connected host: the sums against the proxy
```

To regenerate the three from `go.mod` on a connected host, for example at a
dependency bump:

```bash
rm -rf vendor
go mod tidy
go mod verify
go mod vendor
```

## 10. Install and roll back

The package ([§4.3](#43-build-the-debian-package)), published with each
release beside the bundle, installs into `/usr/bin`; `apt` installs a package
file with its dependencies, `openssh-client` and `adduser`, where `dpkg -i`
refuses on a host without them; installing an earlier one rolls back.

A first install checks the release by hand, with `SHA256SUMS` and
`SHA256SUMS.sig` beside the package. The first command must print `Good` and
the fingerprint in [`README.md`](README.md#release-status): it accepts any key,
so compare the two. The second must print `OK` for the package:

```bash
ssh-keygen -Y check-novalidate -n karvi-release -s SHA256SUMS.sig <SHA256SUMS
sha256sum -c --ignore-missing SHA256SUMS
sudo apt install ./karvi_<version>_amd64.deb
karvi version --format json
sudo apt install --allow-downgrades ./karvi_<earlier>_amd64.deb   # roll back
```

On a host that reaches GitHub, `sudo karvi-sysutil self-update` does the
first three in one step: when the latest release's package is newer than the
installed one, it fetches the three files with curl, checks the signature
against the keys the installed package brought
(`/usr/share/karvi/release-signers`) and the package against `SHA256SUMS`, and
installs it with `apt-get`; `--check` only reports, `--proxy URL` goes through
an `http://` or `https://` proxy, and `-k` accepts any certificate, GitHub's
and the proxy's (`karvi-sysutil(8)`). It is refused without curl, beside the
bundle's install below, and without the package; a rollback is the command
above.

A minimized image, one whose dpkg excludes `/usr/share/doc/*` and
`/usr/share/man/*` (Docker's Ubuntu, the minimal cloud images), installs the
executables and `/usr/share/karvi` alone, no document or manual page; the
documents are in the bundle and the repository.

Without the package, the bundle installs itself into `/usr/local`, from the
extracted bundle after `./scripts/verify-bundle.sh` has passed
([§4.2](#42-verify-the-shipped-executables-without-rebuilding)); on a host
karvi is already configured on, as at an upgrade, the verifier refuses to
run, so verify the same bundle on a build host or in a container with an
init and install it here. Running an earlier bundle's script rolls back:

```bash
sudo ./scripts/install.sh
karvi version --format json
sudo ./scripts/install.sh            # from the earlier bundle: roll back
```

`scripts/install.sh` places the five executables under versioned names in
`/usr/local/lib/karvi` (`karvi-vVERSION` and the like), `karvi`,
`karvi-askpass`, `karvi-prune`, and `karvi-audit` linked from `/usr/local/bin`
and `karvi-sysutil` from `/usr/local/sbin`, each link replaced in one rename;
`karvi-sysutil`'s manual page in `/usr/local/share/man/man8`; the service
account's template unit in `/usr/local/lib/systemd/system`; and reloads
systemd. A host installed so finds the other units, cron scripts, hook
examples, and documents the package puts under `/usr/share/karvi` and
`/usr/share/doc/karvi` in the bundle's `packaging/`, `configs/`, `schema/`, and
`docs/`. Use one way or the other on a host: `/usr/local/bin` comes before
`/usr/bin` on the usual `PATH`, and systemd finds the template's bare `karvi`
in the same order.

Neither way enables or starts anything, nor sets up a model: a site that
chooses the service account's daemon runs `sudo karvi-sysutil daemon install`
under either ([`docs/OPERATIONS.md`, "A service account's daemon under
systemd"](docs/OPERATIONS.md#a-service-accounts-daemon-under-systemd)). After
an upgrade or a rollback, by either way, the template has been replaced and
systemd reloaded; a running instance keeps its program until `sudo systemctl
restart karvi-daemon@karvi.service`. An operator's own daemon is drained by
the next run of the installed karvi; after a rollback, an older karvi is
refused beside a newer daemon until the administrator ends it, the host
restarts, or it exits idle after `daemon.shutdown-idle-timer`.

Keep the source archive, `SHA256SUMS` and its signature, the test log, the dependency list,
and the `go version -m` output together as the local release record.

## 11. Evidence required from future AI or human development teams

Every release should provide:

- the exact version and its tag;
- SHA-256 for every distributed artifact;
- updated `go.mod` and `go.sum` plus an offline dependency path when needed;
- successful tests, vet, generated-file comparison, and smoke tests;
- executable `go version -m` output;
- schema/config breaking-change notes;
- implementation and qualification boundaries;
- installation and rollback instructions; and
- a statement of all remaining production gates.

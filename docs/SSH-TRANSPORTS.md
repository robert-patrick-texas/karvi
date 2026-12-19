<img width="1672" height="941" alt="Two Vikings on a winter dock watching karvi longships come in at dawn" src="../images/karvi-longships-at-dawn.png" />

# SSH transports and selection

## Goals

karvi owns the transport contract. Its SSH transports are `system`, the
OpenSSH executable, and `native`, karvi's own `x/crypto/ssh` connection in
every executable; Telnet is a gated third. `karvi version` lists the SSH
transports the running executable carries.

## Version inventory

Text output:

```bash
karvi --version
```

contains a repeatable section:

```text
ssh_transports:
  native: compiled-in
  system: external-executable
```

JSON consumers use `ssh_transports[]`, whose fields are `id`, `name`, and
`linkage`. The list is the same in every executable and independent of the
configuration.

## Configuration model

```toml
[ssh.login]
transport = "default"

[ssh.command]
transport = "default"

[ssh.run]
transport = "default"

[ssh.transports]
system = "ssh"
# alternate1 = "exec:./future-device-handler"
```

Mode selector resolution is:

| Mode | `default` result |
|---|---|
| `login` | `system` |
| `command` | `native` |
| `run` | `native` |

`native` and `telnet` name karvi's built-in transports; every other selector
names a slot under `ssh.transports`.

## Mapping values

- `ssh.transports.system = "ssh"` resolves `ssh` through `PATH`.
- A value containing `/` is a path. An absolute path is used as written. A
  relative path is resolved from the directory containing the resolved karvi
  executable, not from the caller's current directory.
- Any other slot is an OpenSSH-compatible program, written `exec:PROGRAM` or
  `exec:PATH`. `default` belongs to the `system` slot alone: a mode that
  selects another slot set to `default` is refused
  (`transport_custom_slot_default`).
- No slot takes a built-in transport's name: `ssh.transports.native` and
  `ssh.transports.telnet` are refused at load, as is any other slot whose
  value is not `exec:` (`transport_mapping_invalid`).
- `telnet` remains an explicit secondary selector and does not participate in
  the SSH version inventory.

A configured executable must be a regular executable file. Validation fails
before any network connection with the code for the specific cause — for example
`transport_mapping_missing`, `transport_mapping_invalid`, or
`transport_system_executable_unavailable`.
[`docs/ERROR-CODES.md`](ERROR-CODES.md) lists every code.

## Selection precedence

For one device, the resolver applies:

1. CLI transport override.
2. Explicit inventory transport selector.
3. Mode-specific `ssh.<mode>.transport`.
4. Mode default.
5. `native` or `telnet`, or a named slot's executable.

The selected transport's kind (`native` or `system`) is written to command
records. Nothing falls back from one transport to another.


## The device session

The platform's `channel` decides what a device's session asks of SSH, on
either transport ([`docs/COMMAND-SESSION.md`](COMMAND-SESSION.md)).

- **The shell** (every built-in but `linux`, `linux_shell` among them).
  `command` and `run` over the system transport open one fresh interactive
  `ssh -tt` process per device, with ControlMaster, ControlPath, and
  ControlPersist pinned off on the command line. One karvi session
  (`internal/devsession`) drives that shell: it waits for the first prompt,
  reaches the platform's privileged level with one enable attempt when the shell
  starts below it, sends the platform's paging commands, then sends every
  requested command and reads until the prompt returns. The same session drives
  the native transport's connection, so the two transports give the same records
  for the same commands. This avoids Cisco IOS XE servers that authenticate a
  master but refuse another session channel, and it never requests a second
  session channel or a replacement login between commands.
- **The exec channel** (built-in `linux`, and any table that sets `channel =
  "exec"`). One connection per device for its command list and one exec channel
  per command: on `system` an OpenSSH ControlMaster, its socket in
  `ssh.control-path-root` (at most 73 bytes, `control_path_root_too_long` at
  planning otherwise), and an `ssh -S` client per command; on `native` a session
  channel per command on karvi's own connection. One exec session
  (`internal/devsession`) settles both streams and classifies each command by
  its exit status, so the two transports give the same records but for what
  OpenSSH's client cannot do: name a signal (`exit_signal` `unnamed` on
  `system`) and ask the device to end a command given up (the notice
  `remote_command_not_stopped`). Telnet has no exec channel, and a target
  planned over telnet whose platform says `exec` is refused at planning.

What the session does beyond that is documented once, elsewhere; this
document only points there:

- **Host keys.** The unified policy (`ssh.host-key-policy`) runs in the
  handshake on both transports: OpenSSH's own check on `system`, karvi's
  callback in x/crypto's handshake on `native`, which runs no
  `ssh-keyscan` pre-scan and no subprocess.
  [`docs/SSH-HOST-KEY-POLICY.md`](SSH-HOST-KEY-POLICY.md).
- **Algorithms.** [SSH methods and keys](#ssh-methods-and-keys), below.
- **Timeouts and keepalives.** [`docs/TIMEOUTS.md`](TIMEOUTS.md); one
  command's own `--timeout` and `--maxbytes` are
  [`docs/COMMAND-SESSION.md`](COMMAND-SESSION.md)'s.
- **Blind sends and expectations.** A command ending in `\r` sequences or given
  `--blind-return` is sent and waited for `execution.blind-wait`; an `--expect`
  declaration answers a prompt the platform's pattern does not match.
  [`docs/TIMEOUTS.md`](TIMEOUTS.md) for the wait;
  [`docs/COMMAND-SESSION.md`](COMMAND-SESSION.md) for the declarations.
- **Session-init.** A `[session-init.NAME]` profile, selected for the device
  by `[[session-init-map]]`, runs after paging and before the requested
  commands ([`docs/COMMAND-SESSION.md`](COMMAND-SESSION.md)).
- **Platform admission.** The platform definition comes from
  `platform.Lookup`; `native` admits every built-in platform, so
  `native_platform_not_qualified` is unreachable on it. An
  unknown platform is refused before any connection (`platform_unknown`).
- **Parity.** `scripts/native-smoke-test.sh` runs every case as `command`
  and `run` over both transports against the fake, its IOS XE persona and its
  Linux persona for the exec channel and `linux_shell`, and compares the
  requested-command records path by path (`tools/paritycheck`); a difference
  by design is pinned per transport (`-pin`), not excluded. The cases are
  listed in the script.

## SSH methods and keys

Each transport offers the names of karvi's lists that it has, in their order,
then its own defaults. A list sets an order, not a limit, except for the weak
names below. `configs/reference.toml` holds karvi's lists. For each list (key
exchange, host key, cipher, MAC), the offer is:

1. The device's list: `[ssh-algorithms]`, or the profile
   (`[ssh-algorithms-profile.NAME]`) a `[[ssh-algorithms-map]]` rule selects.
   The transport skips a name it lacks.
2. Then the transport's own defaults that the list does not name: x/crypto's
   on `native`; on `system`, OpenSSH's built-in lists (`ssh -G -F none`). An
   included `~/.ssh/config` does not change them.
3. Less every prohibited name, and each weak name the list does not name.

The host-key list is then narrowed to the key types the store holds for the
device
([`docs/SSH-HOST-KEY-POLICY.md`](SSH-HOST-KEY-POLICY.md#which-key-types-are-offered)).
A transport with nothing left to offer for a list fails with
`ssh_algorithms_unavailable`.

- **Weak.** karvi's lists name `diffie-hellman-group14-sha1`, `ssh-rsa`, and
  `aes256-cbc`, for devices that offer nothing stronger. A list that leaves
  one out turns it off.
- **Off until a list names them.** A name a transport has that is in neither
  karvi's list nor its defaults: `aes128-cbc`, `aes192-cbc`, and
  `diffie-hellman-group1-sha1` among them. A list in `[ssh-algorithms]` or a
  profile turns one on.
- **Prohibited.** karvi prohibits `ssh-dss`, certificate, security-key
  (`sk-`), and `webauthn-` host keys, the ciphers `3des-cbc`, `blowfish-cbc`,
  `cast128-cbc`, `rijndael-cbc@lysator.liu.se`, the `arcfour` ciphers, and
  `none`, and the MD5, truncated, and 64-bit MACs. `ssh-algorithms.prohibit`
  adds a site's names, of any list. A list that names a prohibited name is
  refused (`config_ssh_algorithm_forbidden`); a profile cannot lift one. On
  `native`, prohibiting `curve25519-sha256@libssh.org` also removes
  `curve25519-sha256`: x/crypto sends the two together.
- **Checked at load.** A command checks every configured name as it loads
  the configuration, `config validate` and `config show` among them.
  `ssh methods` and `ssh check` do not: they show an OpenSSH that cannot be
  asked. A name is accepted when `native` has it, or the OpenSSH of
  `ssh.transports.system` or of an `exec:` slot (`ssh -Q`). Else it is refused
  (`config_ssh_algorithm_unknown`). When an OpenSSH cannot be asked and no
  other transport has the name, the refusal says why:
  `transport_system_executable_unavailable` or
  `transport_system_query_failed`.

**The operator's keys.** Planning skips a file of `ssh.identities` that fails
the file checks (owner, mode, type, size). It also skips a DSA key, a key
under a passphrase, and a hardware (`sk-`) key (`operator_key_skipped`). It
does not judge a key's type: every other file goes to the device's transport.
The transport passes over a key it cannot use. `native` names each such key
in `authentication_failed`'s message (`native passed over: PATH
(unsupported)`). OpenSSH says why in its own words (`Load key "…": invalid
format`). A device that takes none of the keys left, with no password, fails
with `authentication_failed`.

`karvi ssh methods` shows this host's offer for `[ssh-algorithms]`, and your
keys (`karvi ssh methods --help` explains each column). `karvi ssh check
DEVICE` shows one device's offer, its profile included. From a host with
OpenSSH 10.2 (`$LAB` is the example's folder):

```text
$ karvi ssh methods; echo "exit $?"
native  golang.org/x/crypto v0.60.0
system  OpenSSH_10.2p1
…
cipher                                  native  system
  aes256-gcm@openssh.com                on      on
…
  aes256-cbc                            -       on      weak
…
  aes128-cbc                            off     off
  aes192-cbc                            -       off
  prohibited  3des-cbc blowfish-cbc cast128-cbc rijndael-cbc@lysator.liu.se
              arcfour arcfour128 arcfour256 none
…
your keys                       native  system
  $LAB/home/.ssh/id_mldsa    no      no      x/crypto can't read it; OpenSSH can't load it
  $LAB/home/.ssh/id_ed25519  yes     yes
exit 0
```

## Build composition

There is one build, from the committed `go.mod`, `go.sum`, and `vendor/`:

```bash
make build
```

What every build carries:

- `internal/transport/native`: karvi's connection, x/crypto SSH with the
  host-key policy in the handshake and the algorithm lists, as a session
  stream, and the platforms the native transport admits.
- `internal/devsession`: the session both transports drive.
- `internal/fakedevice` and `cmd/karvi-fake-device`: the fake SSH device the
  tests and the parity suite run against.

The native transport runs no subprocess (no `ssh`, `ssh-keyscan`, or
askpass); `scripts/verify-release.sh` fails if its package names
`ssh-keyscan` or `os/exec`.

## Current limitations

Interactive login requires a system-compatible slot because it hands the
terminal to OpenSSH; another kind is refused as
`login_transport_not_interactive`. Every built-in platform is admitted on
`native`; its engineering evidence is the fake and the parity suite, and
what stands between the build and production use is the laboratory matrix
([`docs/CISCO-IOSXE-QUALIFICATION.md`](CISCO-IOSXE-QUALIFICATION.md)) and the
open production gates of [`ROADMAP.md`](../ROADMAP.md). External `exec:` slots
use the system process contract; a future device-handler protocol will require
its own versioned interface before general third-party handlers are advertised.

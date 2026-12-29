# SSH host-key policy

karvi retains one host-key policy and one karvi-owned trust store for `login`,
`command`, and `run`, whichever transport carries the session, system OpenSSH
or the native transport. Transport selection is documented in
[`SSH-TRANSPORTS.md`](SSH-TRANSPORTS.md).

## Configuration

```toml
[ssh]
host-key-policy = "accept-new"
known-hosts-file = "auto"
halt-run-on-host-key-mismatch = false
```

`host-key-policy` and `known-hosts-file` are lock-eligible. When the policy is
not locked, any operator may select `insecure`; lock the policy to forbid it.

## Policy modes

### `accept-new` — default

- The key of a device new to the transport is accepted and added to the karvi
  trust store. A device is new when the store holds no key of it that the
  transport reads, and no prohibited type
  ([Which key types are offered](#which-key-types-are-offered)).
- A matching enrolled key is accepted.
- A changed key is rejected as `host_key_changed`.
- A key a device sends after login is never learned.

System OpenSSH receives:

```text
StrictHostKeyChecking accept-new
UpdateHostKeys no
UserKnownHostsFile "<karvi-known-hosts>"
GlobalKnownHostsFile "/dev/null"
```

On `native`, karvi's callback in the SSH handshake reads the same
file: a key found under the device's identity must match; a device new to
`native` is enrolled as one line under the file lock (re-read while locked, so
two concurrent connections enrol once). No `ssh-keyscan` runs. When another
process holds that lock for 5 seconds, the device fails as
`host_key_enrollment_lock_failed` and nothing is stored
([`docs/SSH-TROUBLE.md`](SSH-TROUBLE.md#6-the-trust-stores-lock)). The wait
behind other devices of the same karvi does not count.

A session that stores a key says so on either transport, in the client and
through the daemon, on standard error, `--quiet` included, the device's name in
the target colour and the rest in the warning colour:

```text
! ssh accepted new host-key router1 (ED25519)
```

When the store holds keys of the device that the transport cannot read, the
line also names their types.

The device's first record carries the notice `host_key_enrolled` with the key
type, and its `<kind>.command` audit event `details.host_key_enrolled`.
`native` says it when its own enrollment wrote the line; over `system`
karvi takes OpenSSH's `Warning: Permanently added …` line from the standard
error of the exec master and the command session, the first one only and only
for a device new to `system` as the session began: OpenSSH writes
it at key exchange, before the device's banner, which can hold the same words.
A job that finds the key stored meanwhile by another says nothing. A login
runs OpenSSH at `LogLevel ERROR`, where it says nothing of the key (nor shows a
device's banner), so karvi reads the store before the session and, when the
device is new to `system`, again at the session's first password prompt,
OpenSSH having stored the key during key exchange, or at the session's end when
nothing was asked; the line comes then, and the login's `login.end` event names
the type. A login whose first contact overlaps another's with the same device
can say it of a key the other stored.

### `secure`

A matching key must already exist. A device new to the transport fails as
`host_key_not_enrolled`; on `native` the message names the stored key types
it cannot read. Mismatches fail as `host_key_changed`.

System OpenSSH receives `StrictHostKeyChecking yes`. On `native` the
handshake callback refuses a device new to it as `host_key_not_enrolled` and
a changed key as `host_key_changed`; the connection is closed before
authentication. A missing trust store is `host_key_not_enrolled` before any
connection. `karvi ssh check --enroll` makes the store and enrolls the keys
([below](#enroll-and-replace-with-karvi-ssh-check)).

### `insecure`

Unknown and changed keys are accepted, and nothing is stored; a revoked key is
refused ([Marked lines](#marked-lines)). A job under `insecure` says so once, at
its admission, in two lines on standard error in the warning colour, `--quiet`
included; through the daemon they ride the job's receipt (a daemon's job runs
under its client's policy). A login says them before its contact.

```text
! ssh host-key policy insecure: unknown and changed keys accepted;
!  connecting to devices with wrong keys and MITM attacks allowed
```

When the store holds the device under another key, the device's first record
carries the notice `host_key_mismatch_accepted` with both keys' public
fingerprints, the client shows `! ssh host-key mismatch DEVICE proceeding at
risk` in the error colour, and the audit event's `details` name both keys. A
new key is not announced.

System OpenSSH receives `StrictHostKeyChecking no` and isolated known-hosts
inputs; when the store holds a line for the device, plain or `@revoked`, karvi
runs a bounded `ssh-keyscan` comparison beside the connection (the one
`ssh-keyscan` left). When it cannot complete (not installed, past its five
seconds, the device refusing the extra connection, no usable key) the session
goes on uncompared, and the first record carries `host_key_not_compared` with a
short cause and the whole reason, shown as
`! ssh host-key DEVICE not compared: CAUSE`, one of `ssh-keyscan not installed`,
`ssh-keyscan timed out`, `ssh-keyscan failed`, `no usable key`,
`trust store unreadable`. On `native` the handshake callback accepts the key and
compares it to the enrolled one itself.

This mode permits machine-in-the-middle impersonation and should be locked out
in governed production environments.

## The identity a key is enrolled under

Both transports enrol and check a device's key under one identity, not
under its address:

| Device | Identity |
|---|---|
| canonical name `router1`, port 22 | `router1` |
| canonical name `router1`, port 2222 | `[router1]:2222` |

Another port on the same host may be another SSH server with another key,
so the port is part of the identity. The system transport passes the
identity to OpenSSH as `HostKeyAlias`, so OpenSSH neither looks up nor
writes the address; `native` looks up only the identity. A line
`accept-new` writes reads

```text
[router1]:2222 ssh-ed25519 AAAA... karvi-auto-enrolled
```

karvi refuses a device name that a store line would misread
(`host_key_identity_invalid`). Such a name holds a space, a comma, `*`, `?`,
`!`, `[`, `]`, or `\`, or begins with `@`, `#`, or `|`. karvi checks the full
name, after the name transform:

- One such name in the inventory refuses the whole inventory as it loads. The
  message names the file and the row.
- A name typed as a target is refused before the plan.

Rename the device, or take the character out with a name transform. Under every
policy, `system` also refuses a name with a quote, at the device's first
contact: OpenSSH would read it as another name.

## Marked lines

A line marked `@revoked` names a key refused wherever a device presents it:
`host_key_revoked` under every policy, `insecure` included, before
authentication, with nothing stored. On `native` the handshake callback
refuses it. Over `system` OpenSSH reads the store itself under `accept-new`
and `secure` and refuses the key, and karvi reports its refusal as
`host_key_revoked`; under `insecure`, where OpenSSH reads no store, the
`ssh-keyscan` comparison refuses it before the connection, and a comparison
that cannot complete goes on uncompared (`host_key_not_compared`).

```text
@revoked * ssh-ed25519 AAAA...
```

A revoked line is never an enrolled key: a device whose only line is one is
unknown, so `accept-new` enrols another key it presents and `secure` refuses
it as `host_key_not_enrolled`. A line marked `@cert-authority` is not an
enrolled key either: `native` takes no host certificates, and over `system`
OpenSSH reads the line itself. A line with any other marker is not read, as
OpenSSH reads none.

## Which key types are offered

A transport reads a stored key when it has a host-key algorithm for the key's
type. For an RSA key, that is `rsa-sha2-512`, `rsa-sha2-256`, or `ssh-rsa`.
`native` has what x/crypto has; `system` has what `ssh -Q HostKeyAlgorithms`
lists. So one transport may read a stored key that the other cannot: OpenSSH
10.2 reads no ML-DSA key. Under `accept-new` and `secure`:

- **The store holds a key the transport reads.** The transport offers only
  the host-key algorithms of those stored types, so the match is decided on a
  key the store knows. The device must present one of those keys; another key
  is `host_key_changed`. A device that offers a stored type only by a method
  the list leaves out fails with `ssh_algorithm_negotiation_failed`. When the
  transport has no algorithm to offer for any stored type, the device fails
  with `ssh_algorithms_unavailable` before any connection: no key was seen, so
  none changed. In both cases, if the device has another key the list allows,
  `karvi ssh check --enroll` adds it, and runs then use it.
- **The store holds keys, but none the transport reads and no prohibited
  type.** The device is new to this transport. `accept-new` learns the key
  it presents, and the notice names the stored types the transport cannot
  read. `secure` refuses it as `host_key_not_enrolled`.
- **The store holds no key the transport reads, and a prohibited type.** A
  type is prohibited when every algorithm for it is: `ssh-dss`, an `sk-` or
  certificate type, or a type whose algorithms `ssh-algorithms.prohibit`
  names. No key can match, and none is learned. The device fails with
  `host_key_type_prohibited` on both transports, before any connection. The
  message names the type and `karvi ssh check --replace`.

Under `insecure`, or for a device new to the transport, the transport offers
its whole host-key list
([`docs/SSH-TRANSPORTS.md`](SSH-TRANSPORTS.md#ssh-methods-and-keys)).

## Enroll and replace with `karvi ssh check`

`karvi ssh check` reads each key a device presents, one key exchange for each
type, and compares it with the store
([`docs/SSH-TROUBLE.md`](SSH-TROUBLE.md#5-karvi-ssh-check)). Two options
write the store:

- **`--enroll`** adds each key the device presents that the store lacks, and
  keeps the stored ones. It never edits a line. When the store holds another
  key of a presented type, karvi refuses the device: `TYPE changed: use
  --replace` (`host_key_changed`).
- **`--replace`** edits every plain line that names the device, as
  `sed s/old/new/` would: a line for the device alone, a line that also
  names an alias, and a hashed line. An alias is a short name, a long name,
  or an address. On each line, a stored key of a type the device presents
  becomes the presented key. The names, the comment, and the spacing stay. A
  line of a type the device does not present goes. A presented key that no
  line holds is added as a new line, `IDENTITY TYPE KEY karvi-ssh-check`. So
  `--replace` also enrolls a new device.
- **A pattern line.** A line `--replace` would change may hold a pattern
  (`*` or `?`) or a negation (`!`). karvi then refuses the device
  (`host_key_line_pattern`), and the message names the line. Edit that line
  by hand. A pattern line that holds the presented key is left as it is.
- **A line two devices share.** When `--replace` already changed a line for
  another device of the same command, karvi refuses the later device
  (`host_key_line_conflict`). The two devices disagree on the line's key.
  Find the right key, then split the line by hand.

Both options:

- Read every device first. A device not read in full keeps its lines.
- Then rewrite the store once, under its lock. The previous file stays as
  the store's name plus `.old` (`known_hosts.old`). With no change, nothing
  is written. When another process holds the lock for 5 seconds, no device's
  lines change (`host_key_enrollment_lock_failed`).
- Keep `@revoked` lines. A presented key the store marks revoked refuses the
  device (`host_key_revoked`); a revoked key is never added.
- Never add a prohibited key type, or one `native` cannot read. `--replace`
  removes the stored lines of such types.
- Make a missing store and its folder as `accept-new` does, under every
  policy. This is how a `secure` site enrolls.
- Write one audit event for each device whose lines changed: `ssh.enroll` or
  `ssh.replace`. Its `details` name the store (`known_hosts`) and each key
  `added` and `removed`, by type and fingerprint. The event is a `warning`
  when it removed a key, else `info`.

Under `accept-new`, OpenSSH on `system` appends to the store without karvi's
lock. Just before the rename, `ssh check` reads the store again if it
changed. An append after that check lands only in the `.old` file.

Here router1's lines name `[router1]:2201,[router1.example.net]:2201`, and its
ED25519 key changed: `--replace` puts the new key in the old key's place, and
both names stay. Line 6 of the store is `*:2202 ecdsa-sha2-nistp256 …`:

```text
$ karvi ssh check --site austin --exclude router4 --ssh-host-key-policy secure --replace; echo "exit $?"
[router1]:2201  replaced  added ssh-ed25519; removed ssh-ed25519
[router2]:2202  refused   line 6 holds a pattern; ecdsa-sha2-nistp256 gone
[router3]:2203  ok
3 devices: 1 ok, 1 replaced, 1 refused
exit 101
```

## Trust-store selection and permissions

`known-hosts-file = "auto"` selects `<basedir>/known_hosts`, the operator's
private root
([`docs/FILES.md`, section 1](FILES.md#1-how-karvi-chooses-each-place)):

| The host | The store under `auto` |
|---|---|
| the site made `/opt/karvi/users` (`sudo karvi setup shared`) | `/opt/karvi/users/<user>/known_hosts` |
| the site made `/var/lib/karvi/users` alone | `/var/lib/karvi/users/<user>/known_hosts` |
| neither | `~/.local/share/karvi/known_hosts` |
| `basedir` set to a path | `<that path>/known_hosts` |

There is no fallback location: a store elsewhere is not read.
`karvi config show --explain ssh.known-hosts-file` names the file on its
`resolved:` line, before anything exists.

In `accept-new` policy, karvi creates the store. In `secure` policy, absence is
a hard failure. The containing directory must be real, operator-owned, and
writable by neither group nor others (the private root karvi makes is `0750`);
the file must be regular, operator-owned, and non-symlink. One store for every
operator cannot pass these checks, so each operator has an own store.

karvi sets permissions only on what it creates and never changes the
permissions of a file that exists: an unacceptable mode is refused, not
repaired. For the store's mode that gives, the same with `"auto"` as with an
explicit path:

| Policy | No store | A store of mode `0600` | A store of any other mode |
|---|---|---|---|
| `accept-new` | created `0600` (its directory `0700` if missing) | used | refused: `host_key_trust_store_permission`, the message names `chmod 600`; the file is not changed |
| `secure` | refused: `host_key_not_enrolled` | used | refused the same way |
| `insecure` | continues; nothing is created | read, to warn of a mismatch | continues: it takes no trust from the store |

The directory, the file's type, and its owner are checked under all three
policies. A symbolic link at the store's path is refused and nothing is
created through it.

An explicit path may be configured. `~` is the operator's home from the
password database, `~user` is refused, and a relative path is taken from the
working directory of the invocation and made absolute, as in every place key
([`docs/FILES.md`](FILES.md#1-how-karvi-chooses-each-place)); a path whose
folder would be a place `sudo karvi setup shared` makes is refused before any
device (`shared_directory_absent`):

```toml
[ssh]
known-hosts-file = "~/trust/known_hosts"
```

## Controlled enrollment

[`karvi ssh check --enroll`](#enroll-and-replace-with-karvi-ssh-check) does
this; below is the way by hand.

The line must carry the device's identity (above), not the address
`ssh-keyscan` prints, or neither transport will find it. Scan the address
and port, rewrite the host field, and verify the fingerprint before
appending:

```bash
STORE=$(karvi config show --explain ssh.known-hosts-file | sed -n 's/^resolved: *//p')
mkdir -p -m 0700 "$(dirname "$STORE")"   # an existing one is left as it is
[ -e "$STORE" ] || install -m 0600 /dev/null "$STORE"

ADDRESS=192.0.2.10
PORT=22
IDENTITY=router1            # the inventory's canonical name on port 22;
                            # "[router1]:2222" for a device on port 2222
TMP="$(mktemp)"
ssh-keyscan -T 5 -p "$PORT" "$ADDRESS" | sed "s/^[^ ]* /$IDENTITY /" >"$TMP"
ssh-keygen -lf "$TMP"
```

Verify the fingerprint through an independent authoritative channel before
accepting it:

```bash
cat "$TMP" >>"$STORE"
chmod 0600 "$STORE"
rm -f "$TMP"
```

`ssh-keyscan` discovers the key presented on the network; it does not prove the
identity of that endpoint. karvi reads plain and hashed host fields; the
identity is a name the operator chose, so there is nothing to hide by
hashing it.

## Changed-key behavior in direct modes

`login` and `command` reject a mismatch under `accept-new` or `secure`, return
`ExitHostKeyFailure` (109), and print a stable diagnostic even when routine
narration is quiet.

Investigate replacement, reimaging, DNS/inventory changes, NAT/bastion changes,
or possible interception before changing the enrolled key. Then
`karvi ssh check DEVICE --replace` puts the new key in its place.

## Changed-key behavior in fleet runs

By default, a mismatch is a device-local failure. It is recorded as:

```json
{
  "status": "connection_error",
  "error": {
    "code": "host_key_changed",
    "category": "connection",
    "external": true
  }
}
```

Other devices continue unless an ordinary run halt or wave gate trips.

To make a mismatch a dedicated run-wide scheduling halt:

```toml
[ssh]
halt-run-on-host-key-mismatch = true
```

When enabled:

1. the first terminal `host_key_changed` or `host_key_revoked` result sets
   halt reason `host_key_mismatch`;
2. no new device is admitted;
3. all devices already in flight finish;
4. never-started command-plan entries are written as `not_started_halt` with
   reason `halt_host_key_mismatch`; and
5. the process returns `ExitHaltHostKeyMismatch` (114).

This control is orthogonal to `dispatch.halt-on-error-count`,
`dispatch.halt-on-error-percent`, and wave-local gates. It is checked as a
specific error-code halt before generic count/percentage evaluation.

`karvi-login(1)` (`man karvi login`), HOST KEYS, restates the policies,
the trust store, the identity, and the controlled enrollment for the
terminal; a change to one changes both.

## Diagnostics

```bash
karvi config validate /path/to/config.toml
karvi config show ssh.host-key-policy ssh.known-hosts-file ssh.halt-run-on-host-key-mismatch
STORE=$(karvi config show --explain ssh.known-hosts-file | sed -n 's/^resolved: *//p')
stat -c '%U %a %n' "$(dirname "$STORE")" "$STORE"
karvi ssh check router1     # the device's keys against the store; writes nothing
```

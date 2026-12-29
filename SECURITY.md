# karvi security

## Reporting a vulnerability

Report a suspected vulnerability privately to rob-karvi@rpatrick.com, not in
a public issue. Say what you observed, the release or commit you ran, and how
to reproduce it; do not include device credentials or transcripts from a
production network. Reports are acknowledged and answered by mail, and a fix
ships as a release whose changelog names the problem once the fix is
available. The sections below describe the security model the program
follows.


## SSH host-key policy

`ssh.host-key-policy` is the single host-identity policy for `karvi login`,
`karvi command`, and `karvi run`. It applies to both system OpenSSH and the
native transport.

### `accept-new` — the default

- A previously unknown key is accepted and persisted on first use.
- A later mismatch fails the connection.
- System OpenSSH is configured with `StrictHostKeyChecking accept-new`.
- The native transport checks the key in its own SSH handshake against the
  same file, and enrolls an unknown device's key under the file lock.
- First-use acceptance is vulnerable to an attacker already positioned in the
  path. Organizations requiring authenticated enrollment must use `secure`.

### `secure` — pre-enrollment required

- The trust file must already exist and contain a matching key.
- Unknown and changed keys fail before authentication.
- karvi does not create an empty trust file as a substitute for enrollment.
- Administrators should verify fingerprints through an independent trusted
  channel before adding a key.

### `insecure` — explicit risk acceptance

- Unknown and changed keys are accepted.
- A prominent machine-in-the-middle warning is written to stderr for every
  connection.
- When a karvi trust-store entry exists, karvi attempts a public-key comparison;
  a mismatch receives a distinct warning but remains allowed.
- A failed best-effort comparison also warns and remains allowed by policy.
- `insecure` MUST NOT be selected merely to work around an unexplained key
  change. It is intended only for explicitly approved environments whose risk
  model accepts host impersonation.

`insecure` disables both user and global known-hosts inputs for the actual
system-OpenSSH connection so a changed key cannot unexpectedly disable password
authentication while the operator has explicitly selected this mode. The
karvi-owned file remains available only as a comparison source for warnings.

## Releases

Each release's `SHA256SUMS` is signed with a key that is not on GitHub.
`sudo karvi-sysutil self-update` checks that signature against the keys in
`/usr/share/karvi/release-signers`, then the package against `SHA256SUMS`, and
installs nothing when a check fails, under `-k` too. The installed package
brings the keys, so check the first package by hand
([`BUILD-HOWTO.md` section 10](BUILD-HOWTO.md#10-install-and-roll-back)).

## Trust-store ownership and permissions

The automatic location is `known_hosts` in the operator's private root
(`basedir`), and nowhere else: `/opt/karvi/users/<user>/known_hosts` where the
site made the operators' roots, `~/.local/share/karvi/known_hosts` otherwise.
`karvi config show --explain ssh.known-hosts-file` names it on its `resolved:`
line.

The immediate directory must be a real, operator-owned directory that neither
group nor others can write. The file must be a real, operator-owned,
non-symlink regular file with mode `0600`. An explicit path is subject to the
same checks. Existing but invalid state is a hard error rather than a fallback
trigger.

## Secure enrollment

The recipe is
[`docs/SSH-HOST-KEY-POLICY.md`, "Controlled enrollment"](docs/SSH-HOST-KEY-POLICY.md#controlled-enrollment):
it finds the store by the `resolved:` line, writes each key under the device's
identity, and has the fingerprint verified before the line is appended.

`ssh-keyscan` discovers a key but does not authenticate it.

## Key rotation

A mismatch in `accept-new` or `secure` is a security event, not an automatic
rotation. Confirm the device change through an independent channel, remove only
the old entry, and enroll the verified replacement. Do not switch to `insecure`
as a silent rotation mechanism.

## Run failure isolation

A host-key failure belongs to one target. A multi-target run writes the failure
record and proceeds with other devices. Normal run-wide halt thresholds and
wave gates still apply. This isolation prevents one replaced or compromised
host from suppressing evidence for the rest of a fleet operation.

## Credential boundary

Passwords are resolved per operator and are not put in SSH arguments.
System OpenSSH receives them through the authenticated `karvi-askpass`
callback, which answers the username and the password each at most once per
connection and ends the connection at a second ask, a change prompt, or a
request without its token. In `karvi login` the operator answers a second ask,
a change prompt, or a device's prompt no list matches at the terminal instead;
the line typed goes to OpenSSH alone, never stored or logged.
The transport/driver adapter receives short-lived copies through karvi-owned
secret wrappers. Audit records contain the operator, device-facing username,
backend, and safe match metadata, never secret values.

A credential helper (`creds.helper`) runs as the operator in the client. Its
file is checked as a credential file is (the owner, no write by group or
others, no symlink unless allowed) and run through the descriptor checked; its
values are held as secrets for the invocation and put into no child's
environment, and its standard error is discarded. The file of `--credcsv` may be
readable and writable by its group, never by others, and may name no variable
([A one-off login](docs/OPERATIONS.md#a-one-off-login)).

A Redis or Vault store's certificate is verified, against `ca-file` alone when
one is named, unless `tls-verify = false`.

## Legacy cryptography

Legacy SSH algorithms are enabled only for explicitly scoped host patterns.
All-host patterns are rejected. Host-key policy and algorithm compatibility are
separate controls: accepting a key does not authorize weak algorithms, and
allowing a legacy algorithm does not bypass host identity verification.

## Telnet

Telnet requires both an explicit transport selection and
`security.allow-telnet=true`. It is never an SSH fallback and provides no host
identity or confidentiality.

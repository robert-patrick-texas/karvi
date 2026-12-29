# SSH troubleshooting

What to look at when an SSH session through karvi does not reach the device's
prompt: a `login` that sits after `login interactive session starting` with
nothing on the screen until a timeout ends it, or a `command` that ends in a
prompt timeout. The worked case is a Cisco Catalyst 9800-40 Wireless LAN
Controller, IOS XE like a Catalyst switch, on a production network; the methods
apply to any device.

A login gives the least to see. Past that debug line karvi hands the terminal to
OpenSSH (the `system` transport; a login takes no other) and runs it at
`LogLevel ERROR`, set in the configuration karvi generates for the session, so
OpenSSH's own account of how far it got is suppressed; and a login detects no
prompt, since the terminal is the operator's. Method 1 restores OpenSSH's
account; the others say what karvi chose and what the device sent.

## 1. OpenSSH at `-vvv` under karvi

`ssh.transports.system` names the executable the `system` transport runs, and
any executable will do ([`docs/SSH-TRANSPORTS.md`](SSH-TRANSPORTS.md)): point it
at a wrapper that runs OpenSSH with its debug on and its trace in a file.

```sh
#!/bin/sh
# OpenSSH at -vvv for one karvi session; the trace goes to a file, not the
# terminal, so the login's screen stays as it was.
exec /usr/bin/ssh -vvv -E "$HOME/karvi-ssh-debug.$$.log" "$@"
```

```bash
chmod 755 ~/bin/ssh-debug
karvi --debug --set 'ssh.transports.system="/home/OPERATOR/bin/ssh-debug"' login WLC
```

The path is absolute, or relative with a slash (from the karvi executable's
directory); a bare name is looked up on `PATH`. Everything else is karvi's own
invocation: the generated configuration, the algorithms, the credential through
the askpass broker, the trust store. `-vvv` on the command line wins over the
generated file's `LogLevel ERROR`, and `-E` keeps the trace off the terminal.
The same setting serves `command` over `--transport system` to a shell device.
Not an exec device (`linux`): karvi reads its master's own debug lines from the
master's standard error, which `-E` takes away. Not a `run` through the daemon
either: the daemon resolves the transport from the configuration it started
with. Under the wrapper OpenSSH writes its messages to the file and not to
karvi, so a command's record loses `credential.auth`, a first contact's
`host_key_enrolled`, and karvi's classification of what OpenSSH said: the trace
has them all. A login's first contact is still said, read from the trust store
([`docs/SSH-HOST-KEY-POLICY.md`](SSH-HOST-KEY-POLICY.md)).

Where the trace stops says which side is waiting:

| The trace's last lines | Waiting on | Usual causes |
|---|---|---|
| `Connecting to …`, no `Connection established` | TCP | the wrong address or port (see what `--debug` resolved: on a 9800 the wireless management interface or the service port, `GigabitEthernet0` in `Mgmt-intf`); an ACL or firewall |
| `Connection established`, no `Remote protocol version` | the SSH banner | the device's SSH server, its vty access class |
| `expecting SSH2_MSG_KEX_ECDH_REPLY` | key exchange | path MTU, or a middlebox dropping larger packets |
| `Next authentication method: keyboard-interactive` or `password`, then nothing | authentication | the device waiting on RADIUS or TACACS+ that does not answer, before it falls back to its local users |
| `Authenticated to …` and `channel 0: new session`, then nothing | the shell | the vty's exec side: the line's configuration, an `autocommand`, a login block, its exec timeout |
| `Timeout, server … not responding` | a session gone quiet | the keepalive: `ssh.server-alive-interval` × `ssh.server-alive-count-max`, 15 s × 3 by default |

What ends a stall: `ssh.connect-timeout` (10 s) bounds the TCP connection, the
handshake, and the key exchange (OpenSSH's `ConnectTimeout`); the keepalive runs
only once the session is up. Nothing on karvi's side bounds authentication: a
stall there lasts until the device gives up, on IOS XE its SSH authentication
timeout (`ip ssh time-out`).

The trace holds the address, the user name, the algorithms, and the host key,
never the password. Keep it private and remove it when done; a wrapper of this
kind is for the session being diagnosed, not for production use.

## 2. What karvi shows

- **`--debug` before the session:** the resolved address and where it came from,
  the port, the platform, the credential backend and the device user name, the
  SSH algorithm profile, the ICMP gate's result, and `system SSH interactive
  session starting binary=… address=… port=… host_key_policy=…`. Check the
  address and the port first.
- **`--debug`, what `system` offers:** `system SSH offer target=… address=…
  host_key_policy=… host-key=… kex=… ciphers=… macs=…` names each list as
  OpenSSH gets it. The host keys are narrowed to the stored types. Before
  that line, an `ssh -Q` or `ssh -G` that failed or timed out writes
  `system SSH query …`, with the command and why. The offer then lacks that
  answer.
- **`--debug` and the footer after it:** `system SSH interactive session failed
  code=… diagnostic=…` carries what OpenSSH wrote at `ERROR`, classified
  (`authentication_failed`, `connection_timeout`, `session_keepalive_timeout`,
  `host_key_changed`, …, each in [`docs/ERROR-CODES.md`](ERROR-CODES.md)); the
  footer's exit status names the same code.
- **A login the device refuses** is `authentication_failed` (exit 108), in the
  same words over `system` and `native`: `SSH authentication failed for USER at
  ADDRESS:PORT: `, then the reason. A password asked for a second time gives
  `device refused password` alone.
  - `device refused password`: the user name or the password is wrong, or the
    account is locked.
  - `device refused key`: the device holds none of the keys offered for this user.
  - `no login method left to offer`: karvi sent no password and no key. Both
    password methods are off, the device allows none that is on, or no key could
    be read.

  A device can end the login with a disconnect instead. The code is the same,
  and the message holds the device's own words:
  `Too many authentication failures` or `Authentication failed`. The password
  is wrong, or karvi offered more keys than the device takes.

  The message names each of the credential's keys passed over and why.
  `--debug` shows the transport's own words: `diagnostic=` holds OpenSSH's line,
  which lists the methods the device allows, and `native SSH connection login
  refused` holds x/crypto's.
- **While it hangs:** `ps -ef | grep karvi-ssh-` shows the exact `ssh` command
  line; the generated configuration is readable for the session's life in the
  scratch (`karvi config show tempdir` names it), `karvi-ssh-<pid>-*.conf`
  ([`docs/FILES.md`](FILES.md)); `karvi watch` shows the login running.
- **`login --record`:** the transcript holds every byte the device sent
  ([`docs/LOGIN-TRANSCRIPTS.md`](LOGIN-TRANSCRIPTS.md)). Whether anything came
  back at all, a banner or an escape sequence that drew nothing, is there; a
  session ended before its end keeps the raw bytes `script(1)` wrote.
- **The audit:** every login writes a `login.start` event and a `login.end`
  one, its outcome `complete` or `error`, with its code.

## 3. `command` beside the login

```bash
karvi --debug command WLC --cmd 'show clock' --transport system
karvi --debug command WLC --cmd 'show clock' --transport native
```

`command` shows more than a login. Over `system` it runs OpenSSH at `VERBOSE`
and classifies what OpenSSH says; its record's `credential.auth` names the
method that authenticated; and it detects the prompt, a missing one being
`command_session_prompt_timeout`. Raising `--set
'execution.prompt-timeout="60s"'` tells a slow prompt (a slow AAA answer) from
none. `native` is karvi's own x/crypto connection, another SSH stack altogether:
when it reaches the prompt and `system` does not, the difference is OpenSSH's or
the generated configuration's, and a plain `ssh -vvv` beside `ssh -vvv -F` a
copy of karvi's configuration finds the setting. Under `--debug`, `native` names
what its handshake chose once it completes: `native SSH connection negotiated
target=… address=… kex=… hostkey=… cipher=… mac=…`. A handshake that fails
names none, but a device chooses the same at every connection, so a completed
one names what a failed one used. A key the server takes is named as it signs,
with its algorithm: `native SSH connection key signs path=…
algorithm=rsa-sha2-512`; a key the server refuses writes no line. A failed
negotiation names the list at fault: its `karvi offered` against `the device
offered`. `karvi offered` is the transport's whole offer, its own defaults
included, with the host keys narrowed to the stored types.
[`docs/COMMAND-TROUBLESHOOTING.md`](COMMAND-TROUBLESHOOTING.md) reads a
command's capture.

A failure that only some connections meet, `cipher: message authentication
failed` or `invalid packet length` just after the key exchange, is the device
and karvi deriving different keys under one key exchange. The candidates are
the key exchanges both hold, in karvi's order from the first, which is the one
the negotiated line names: `--set 'ssh-algorithms.kex=["NAME"]'` before the
command word puts one first, so the device chooses it, and twenty runs of each
tell the one at fault. Catalyst
9300 switches on IOS XE 26.1.2 failed about a third of their connections under
`mlkem768x25519-sha256`, which karvi and the switch both put first, and one on
26.2.1 none. Over `system` the
same holds where the host's OpenSSH implements it (OpenSSH 10; 9.6 does not, and
offers the next in common). Until a switch moves to a release without the fault,
a profile its map rule selects puts other key exchanges first on both
transports, so the switch chooses one of them
([`docs/EXAMPLES.md`, chapter 94](EXAMPLES.md#94-the-negotiated-ssh-algorithms-in---debug-2026-11-03)):

```toml
[ssh-algorithms-profile.iosxe-26-1]
kex = ["curve25519-sha256", "curve25519-sha256@libssh.org", "ecdh-sha2-nistp521", "ecdh-sha2-nistp384", "ecdh-sha2-nistp256"]

[[ssh-algorithms-map]]
profile = "iosxe-26-1"
device-group = "iosxe-26-1"   # or name, address-cidr, site, platform
```

The transport's own defaults follow the profile's list, so
`mlkem768x25519-sha256` stays in the offer, after them. To keep it out on
every device, name it in `ssh-algorithms.prohibit`.

## 4. On the device

From the console or a session that works: `show users` and `show line vty` (is
the session there, and in what state), `show ip ssh`, `show aaa servers`, `show
logging`, and `debug ip ssh detail` during an attempt. They say whether the
device got past authentication on its side.

## 5. `karvi ssh check`

`karvi ssh check DEVICE` reads the device's SSH up to the login, then stops: no
key signs and no password is sent. It takes `run`'s target inputs and finds
each device as a run does. `karvi ssh check --help` and `karvi-ssh(1)` explain
each part of the report and each state.
[`docs/SSH-HOST-KEY-POLICY.md`](SSH-HOST-KEY-POLICY.md#enroll-and-replace-with-karvi-ssh-check)
covers `--enroll` and `--replace`.

One device gives a report:

```text
$ karvi ssh check router1 --ssh-host-key-policy secure; echo "exit $?"
[router1]:2201  127.0.0.1:2201  Cisco-1.25
kex
  device   mlkem768x25519-sha256 curve25519-sha256 curve25519-sha256@libssh.org
           …
  native   mlkem768x25519-sha256
  system   mlkem768x25519-sha256
…
host keys
  ssh-ed25519          SHA256:U9ca4mvvduHYLIgylSlGO4qGIRfx7F3Uwhcld5VQv44  ok
  ecdsa-sha2-nistp256  SHA256:90Uzw8mmqr9mz553TGzdA20r7x24HJtlHXghr0oq+6Q  ok
…
exit 0
```

More than one device gives a line each and a count line:

```text
$ karvi ssh check --site austin --ssh-host-key-policy secure; echo "exit $?"
[router1]:2201  new           no stored keys; offers ssh-ed25519, ecdsa-sha2-nistp256
[router2]:2202  new           no stored keys; offers ssh-ed25519
[router3]:2203  new           no stored keys; offers ssh-ed25519
[router4]:2204  incompatible  kex: device offers diffie-hellman-group1-sha1
4 devices: 3 new, 1 incompatible
exit 101
```

- **`login`:** it asks as the user a run logs in as, found by a run's own
  credential lookup. karvi asks nothing at the terminal; the credential
  helper runs once, as in a run. The check drops the password. When no
  source gives a user, `user` shows `unknown` and the code, and it asks as
  your login name; `--keys` then asks nothing.
  `--debug` names each user's source. A device's own text, such as an SSH
  debug message, can make this part wrong. OpenSSH writes its log to
  `/dev/stdout` here. On a host without it (a chroot without `/proc`), the
  part shows `Couldn't open logfile`.
- **`your keys`** (`--keys`, one device only): whether the device takes each
  file of `ssh.identities`.
- **`store`** (`--enroll` or `--replace`): each key added and removed, or why
  the store is unchanged.

The exit:

- **One device:** 0 when nothing is red. Else the first red's exit, as
  `command` exits for the same failure: 110 (device not read, or no method in
  common), 109 (host key), 2 (`ssh_algorithms_unavailable`: no method to offer
  for any stored key type). With `--enroll` or `--replace`, also 110 for a key
  type not read.
- **More than one device:** 0, or 101 when a line is red.
- **An audit event not written:** 111.
- **A refusal before any device is read** exits with its code's exit
  (`--keys` with two devices: 4).

## 6. The trust store's lock

karvi locks the trust store to add or replace a key. When another process holds
the lock for 5 seconds, karvi stores nothing and gives up:

```text
host_key_enrollment_lock_failed: known_hosts=/home/jsmith/.local/share/karvi/known_hosts: another process holds the trust store's lock; gave up after 5s
```

`command`, and `ssh check` of one device, exit 109. A `run`, and `ssh check` of
more devices, exit 101. A `command` or a `run` needs no lock for a device whose
key is stored: that device goes on. `ssh check --enroll` and `--replace` always
take the lock. A serial `run` waits 5 seconds again for each new device: stop it,
free the lock, and run it again.

1. Find the holder: `lslocks` names it (`fuser` also names each process that
   has the store open). Then look at its state:

   ```bash
   lslocks -o PID,COMMAND,PATH | grep known_hosts
   ps -o pid,stat,lstart,cmd -p PID
   ```

2. Look at `STAT`. `T` is a stopped process, such as a karvi stopped with Ctrl-Z:
   `kill -CONT PID` lets it finish, and `kill -KILL PID` ends it. Any other
   process is at work: let it finish.
3. Run the same karvi command again.

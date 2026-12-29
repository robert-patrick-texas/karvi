# Timeouts and keepalives

What bounds a device session in karvi, which configuration key sets each bound,
how the values relate, what each expiry records, and where each lives in the
code, the blind wait among them. The decisions are
[`docs/DESIGN.md`](DESIGN.md); [`docs/ERROR-CODES.md`](ERROR-CODES.md) holds the
codes, `configs/reference.toml` the keys. The `system` transport is OpenSSH's
`ssh`; `native` is karvi's own connection.

No timer ends an open session on its total age except
`execution.device-timeout`. The others bound one step each, prove the peer
alive, or belong to the operator (a cancel) and the daemon (its shutdown
grace).

## 1. Configuration keys

| Key (environment variable) · Default · Range (refused at load as `config_value_out_of_range`) · Bounds |
|---|
| **`ssh.connect-timeout` (`KARVI__SSH__CONNECT_TIMEOUT`)** · **Default:** 10s<br>**Range (refused at load as `config_value_out_of_range`):** 1s–5m<br>**Bounds:** `system`: the TCP connect (OpenSSH `ConnectTimeout`); also part of its first-prompt allowance |
| **`native-ssh.connect-timeout` (`KARVI__NATIVE_SSH__CONNECT_TIMEOUT`)** · **Default:** 10s<br>**Range (refused at load as `config_value_out_of_range`):** 1s–5m<br>**Bounds:** `native`: the TCP dial |
| **`native-ssh.handshake-timeout` (`KARVI__NATIVE_SSH__HANDSHAKE_TIMEOUT`)** · **Default:** 10s<br>**Range (refused at load as `config_value_out_of_range`):** 1s–5m<br>**Bounds:** `native`: the SSH handshake, authentication, and the PTY and shell requests; not the check of the device's host key, nor its wait for the trust store |
| **`telnet.connect-timeout` (`KARVI__TELNET__CONNECT_TIMEOUT`)** · **Default:** 10s<br>**Range (refused at load as `config_value_out_of_range`):** 1s–5m<br>**Bounds:** telnet: the TCP connect |
| **`execution.prompt-timeout` (`KARVI__EXECUTION__PROMPT_TIMEOUT`)** · **Default:** 10s<br>**Range (refused at load as `config_value_out_of_range`):** 1s–5m<br>**Bounds:** the first prompt after login; the prompt after each paging command |
| **`execution.enable-timeout` (`KARVI__EXECUTION__ENABLE_TIMEOUT`)** · **Default:** 10s<br>**Range (refused at load as `config_value_out_of_range`):** 1s–5m<br>**Bounds:** one privilege level's whole step, from the escalate command to that level's prompt |
| **`execution.command-timeout` (`KARVI__EXECUTION__COMMAND_TIMEOUT`)** · **Default:** 120s<br>**Range (refused at load as `config_value_out_of_range`):** 1s–12h<br>**Bounds:** each requested command |
| **`[session-init.NAME] command-timeout`** · **Default:** unset: `execution.command-timeout`<br>**Bounds:** each command of that session-init profile |
| **`--timeout DURATION`, a declaration on one requested command (a `--cmd` or a `--sudo`)** · **Default:** unset: `execution.command-timeout`<br>**Range (refused at load as `config_value_out_of_range`):** 1s–12h, when parsed; at most a set `execution.device-timeout`, at planning (`timeout_over_device_timeout`); refused on a blind command (`timeout_with_blind`)<br>**Bounds:** that command, in place of `execution.command-timeout` and over telnet of `telnet.read-timeout` too |
| **`--sleep DURATION`, a source in the command order** · **Default:** none<br>**Range (refused at load as `config_value_out_of_range`):** 1s–12h, when parsed; the device's total at most a set `execution.device-timeout`, at planning (`sleep_over_device_timeout`)<br>**Bounds:** the wait before the next requested command, under what remains of `execution.device-timeout`; a cancel ends it ([`docs/COMMAND-SESSION.md`](COMMAND-SESSION.md#sleeps-between-commands)) |
| **`execution.device-timeout` (`KARVI__EXECUTION__DEVICE_TIMEOUT`)** · **Default:** 0s (unbounded)<br>**Range (refused at load as `config_value_out_of_range`):** 0, or 1s–168h<br>**Bounds:** one device's whole command list, the session-init profile and the requested commands, from the prepared session |
| **`ssh.server-alive-interval` (`KARVI__SSH__SERVER_ALIVE_INTERVAL`), `ssh.server-alive-count-max` (`KARVI__SSH__SERVER_ALIVE_COUNT_MAX`)** · **Default:** 15s, 3<br>**Range (refused at load as `config_value_out_of_range`):** 0 disables, else 1s–10m; 1–100<br>**Bounds:** `system`: OpenSSH `ServerAliveInterval` (whole seconds, rounded up) and `ServerAliveCountMax` |
| **`native-ssh.keepalive-interval` (`KARVI__NATIVE_SSH__KEEPALIVE_INTERVAL`), `native-ssh.keepalive-count-max` (`KARVI__NATIVE_SSH__KEEPALIVE_COUNT_MAX`)** · **Default:** 15s, 3<br>**Range (refused at load as `config_value_out_of_range`):** 0 disables, else 1s–10m; 1–100<br>**Bounds:** `native`: karvi's `keepalive@openssh.com` requests |
| **`telnet.read-timeout` (`KARVI__TELNET__READ_TIMEOUT`)** · **Default:** 60s<br>**Range (refused at load as `config_value_out_of_range`):** 1s–12h<br>**Bounds:** telnet: each command whole, from the write to the prompt, the smaller of it and the command's timeout (not reset by output); a command given `--timeout` has that alone |
| **`execution.blind-wait` (`KARVI__EXECUTION__BLIND_WAIT`; `--blind-wait`)** · **Default:** 10s<br>**Range (refused at load as `config_value_out_of_range`):** 0–10m<br>**Bounds:** the prompt's return after a blind command (`--blind`, `--blind-return N` with 0–20 returns, or a command ending in `\r` sequences), in place of its command timeout; 0 sends and does not wait |

None of these keys but `execution.blind-wait` has a command-line option; each
is set for one invocation with `--set KEY=VALUE` before the mode. One command
takes its own timeout with `--timeout` after its `--cmd` or `--sudo`, the rest
of the list keeping the key's. A root command's `sudo` and its password are
inside its command timeout: a command that reads its input where `sudo` asked
for no password waits to it ([`docs/COMMAND-SESSION.md`, "Root commands on an
exec channel"](COMMAND-SESSION.md#root-commands-on-an-exec-channel)). Every range
in the table is enforced when the configuration loads
(`config_value_out_of_range`), and `execution.blind-wait`'s again when the plan
is drafted (`execution_plan_invalid`).

The invocation's values bound its job on every path. A job runs under its
client's configuration, which reaches the daemon in the plan's `configuration`
block, so every key on this page, the connect and handshake timeouts and the
keepalives among them, is the invocation's; the plan carries each command's
`--timeout` in `timeouts_ns` (0 for the key's) and its `--sleep` in `sleeps_ns`
(0 none), and the daemon's own values for these keys bound no job. A daemon's
plan check refuses a negative or miscounted `timeouts_ns` or `sleeps_ns`; the
client's load has checked every key's range.

## 2. How the values relate

| Phase | `system` | `native` | telnet |
|---|---|---|---|
| Connect | `ssh.connect-timeout` | `native-ssh.connect-timeout`, then `native-ssh.handshake-timeout` | `telnet.connect-timeout` |
| First prompt (login) | `ssh.connect-timeout` + `execution.prompt-timeout`, from the start of the `ssh` process | `execution.prompt-timeout`, after the handshake | `execution.prompt-timeout` |
| Enable, per privilege level | `execution.enable-timeout`: one deadline across the secret's prompt and the level's prompt | the same | the same (the second wait has what remains) |
| Each paging command | `execution.prompt-timeout` | the same | the same |
| Each command | the smaller of its command timeout (its `--timeout`, the profile's, or `execution.command-timeout`) and what remains of `execution.device-timeout` | the same | the smaller of those and `telnet.read-timeout`; with `--timeout`, the smaller of it and what remains of the device timeout |
| A blind command | `execution.blind-wait` in place of the command timeout, under what remains of `execution.device-timeout`; any blind returns are written with the command, before any read | the same | the same |
| An answered prompt (`--expect`) | the command's timeout (its `--timeout` when given), or the blind wait when the command is blind: one deadline across every prompt and answer, never reset; a pattern that never appears is `command_timeout` naming the last line seen and the count answered | the same | the same |
| The device's whole list | `execution.device-timeout`, from the prepared session | the same | the same |
| A peer gone silent | ended (count-max + 1) × interval after the last data received | ended (count-max + 1) × interval after the last device output | none |

- **The first-prompt allowance differs by transport.** The `ssh` process
  dials, authenticates, and starts the shell in one stretch karvi cannot see
  into, so `system` awaits the first prompt for the connect and prompt
  timeouts together; `native` times its dial and handshake itself and
  awaits the prompt for `execution.prompt-timeout` alone. A device whose
  first prompt is slower than the prompt timeout can open on `system` and be
  `command_session_prompt_timeout` on `native`.
- **The device clock** starts when the session is prepared. The ICMP gate,
  the capacity wait, connect, login, enable, and paging are outside it, each
  under its own bound.
- **The longest a list can run** with `execution.device-timeout = 0` is the
  sum of its commands' timeouts; with the key set, that value beside the
  separately bounded open.
- **Liveness and the command timeout:** a silent peer is ended by the
  smaller of (count-max + 1) × interval and the command's deadline; with
  keepalives off, only by the command timeout, as `command_timeout`.
- **An exec command on a silent peer** ends, as any command, at the first of
  the keepalives' end, the command's deadline, and the context's end (a
  cancel, a stop, `execution.device-timeout`); over `native` it waited for
  the keepalives alone. The deadline counts from before the channel's
  opening, and closes the connection to end an opening the peer has not
  answered: `command_timeout`, `… before it started; the connection was
  closed`. A command given up at its deadline or the output limit is
  stopped, and the peer has 2 s to close the channel: past them the
  connection is closed (`…; the device did not close the channel in 2s and
  the connection was closed`) and the rest of the device's list is not
  attempted. The context's end gives the peer 0.5 s, for an opening in
  flight to be answered and for the stopped command's channel to close, and
  closes the connection then, or as soon as the channel closes.
- **The trust store's lock** has a limit of its own, 5 s, with no key. It
  counts while another process holds the lock, for the first writer in this
  karvi's queue. The devices behind that writer do not count their turn, and
  they give up with it. In a serial run each new device waits the 5 s again. A karvi that stores many keys leaves the lock free for
  20 ms after each 250 ms, so that another karvi gets its turn.
- **The blind wait is not a timeout.** The operator declared the send blind,
  so the prompt's absence at the end of the wait is recorded as a success
  with the notice `prompt_not_observed_after_blind_send`, and the same when
  the stream ends during the wait (a real `reload`). A short command timeout
  does not cut a long confirm: the wait replaces it. The client's effective
  value travels in the execution plan (`blind_wait_ns`), so `--blind-wait`
  reaches the daemon, as the other timeouts do in the plan's `execution`
  block. Session-init profile commands are never blind.
- **Keepalive timing seen** against the fake with 1s × 2: 3.0s from the
  silence on `native`, 5.3–5.6s on `system`, where OpenSSH's own
  whole-second timers are the likely cause. At the defaults the difference
  is small beside the total.
- **The keepalive request** is the global request `keepalive@openssh.com`
  with want-reply on both transports, sent only when nothing has arrived for
  the interval. Any reply counts, a refusal included: no server implements
  the name, and the refusal the protocol requires is the proof of life. The
  name is not configurable.

## 3. What each expiry records

| Expired · Code · Category and record status · Retryable · `command` exit · The rest of the device's list |
|---|
| **First prompt** · **Category and record status:** timeout; `connection_error` (a failure at open) · **Retryable:** yes · **`command` exit:** 110<br>**Code:** `command_session_prompt_timeout`<br>**The rest of the device's list:** not attempted |
| **`execution.enable-timeout`** · **Category and record status:** device; `privilege_error` · **Retryable:** no · **`command` exit:** 107<br>**Code:** `privilege_failed`<br>**The rest of the device's list:** not attempted |
| **A paging command's prompt** · **Category and record status:** device; `device_error` · **Retryable:** no · **`command` exit:** 107<br>**Code:** `paging_disable_failed`<br>**The rest of the device's list:** not attempted |
| **A command's timeout** · **Category and record status:** timeout; `timeout` · **Retryable:** yes · **`command` exit:** 107<br>**Code:** `command_timeout`<br>**The rest of the device's list:** not attempted; the session is ended, under `--continue-device-on-error` too |
| **`execution.device-timeout`** · **Category and record status:** timeout; `timeout` · **Retryable:** yes · **`command` exit:** 107<br>**Code:** `device_timeout`<br>**The rest of the device's list:** `not_attempted_prior_command_failure`; the requested records are `not_attempted_session_init_failure` when a profile command was cut |
| **Keepalives unanswered** · **Category and record status:** connection; `connection_error` · **Retryable:** yes · **`command` exit:** 110<br>**Code:** `session_keepalive_timeout`<br>**The rest of the device's list:** not attempted |
| **`native`'s dial or handshake** · **Category and record status:** connection; `connection_error` · **Retryable:** yes · **`command` exit:** 110<br>**Code:** `native_session_open_failed`<br>**The rest of the device's list:** not attempted |
| **The trust store's lock (5 s)** · **Category and record status:** permission; `connection_error` · **Retryable:** no · **`command` exit:** 109<br>**Code:** `host_key_enrollment_lock_failed`<br>**The rest of the device's list:** not attempted ([`docs/SSH-TROUBLE.md`](SSH-TROUBLE.md#6-the-trust-stores-lock)) |
| **`execution.blind-wait` (the prompt absent after a blind command: `--blind`, a count, or the escape; its declared prompts answered as they appeared)** · **Category and record status:** `success`, all bytes read as the output, `prompt_observed` false · **Retryable:** — · **`command` exit:** 0<br>**Code:** none; the notice `prompt_not_observed_after_blind_send` (`reason` `blind_wait_expired`, or `session_ended` when the stream ended first)<br>**The rest of the device's list:** `not_attempted_prior_command_failure` naming the blind send, the device `command_session_lost`; as the last command the device succeeds |

- A failed `run` exits 101 whatever the code.
- The earlier of a command's own deadline and the device's names the code, on
  every transport, telnet included. A device deadline that has passed between
  two commands leaves the next one unsent under `device_timeout`, and the
  shell, still in step, is closed with the platform's exit commands.
- A timed-out command's record holds what settled by the cut; on the shell
  the session is closed without a graceful exit, since a desynchronised shell
  cannot serve another command, and on an exec channel the command is stopped
  and its connection serves the next, or is closed when the device does not
  close the channel within 2 s. After a blind command whose prompt did
  not return the session is likewise closed without the exit commands, the
  shell being out of step.
- A command timeout's message names the bound that expired: `command timed
  out after 45m0s (--timeout)`, `(execution.command-timeout)`, a profile's
  `(session-init.NAME.command-timeout)`, or over telnet
  `(telnet.read-timeout)` when its cap was the smaller.

## 4. Names in the code

| Setting | Go name | Where |
|---|---|---|
| First prompt | `devsession.Options.LoginTimeout` (fallback 40s) | `internal/devsession/session.go`; filled in `internal/transport/systemssh/systemssh.go` `Prepare` (`connectTimeout + promptTimeout`) and `internal/transport/native/native.go` (`promptTimeout`) |
| Enable | `devsession.Options.EnableTimeout` (fallback 10s); `stepCtx` in `escalate` | the same files; telnet: `enableTimeout`, `enableDeadline` in `internal/transport/telnet/telnet.go` |
| Paging | `devsession.Options.PromptTimeout` (fallback 10s) | the same files |
| Command | `platform.Command.Timeout`, `TimeoutSource` (`platform.DeclaredTimeout`, `platform.SessionTimeout`); the executor's `step.timeout`, `step.source`; `executionplan.SessionInitProfile.CommandTimeoutNS` | `internal/executor/executor.go` `sequence` |
| A command's own timeout | `executionplan.ExecutionPlan.TimeoutsNS`; the executor's `Options.TimeoutsNS`; the client's `optTimeout`, `checkDeclaredBound`, `declarationLists`, and the planner's `checkCommandBounds` | `executionplan/plan.go`; `internal/executor/executor.go`; `internal/cli/parse.go`, `internal/cli/work_commands.go`; `internal/planner/draft.go` |
| Blind send | `platform.Command.Blind` (the tolerance; `Timeout` is then the blind wait), `BlindReturns`; the executor's `step.blind`, `step.returns`, `Options.Blind`, `Options.BlindReturns`, `Options.BlindWait`; `executionplan.ExecutionPlan.Blind`, `BlindReturns`, `BlindWaitNS` (`BlindReturnsMax`, `BlindWaitMax`); the client's `Declaration`, `declarationLists`, and `declarations` | `internal/devsession/session.go` `Execute`; `internal/executor/executor.go` `sequence`; `executionplan/plan.go`; `internal/cli/work_commands.go` |
| Expect-and-send | `platform.Command.Expectations` (compiled); the session's `expecter`; the executor's `step.expect`, `Options.Expectations`; `executionplan.ExecutionPlan.Expectations`, `Expectation` (`ExpectationsMax`); the client's `splitExpect`, `Declaration`, `declarationLists`, and `declarations` | the same files; `internal/cli/parse.go` |
| Device | `deviceTimeout`, `deviceDeadline`, `deviceExpired`, `deviceCut`, `skipRest` | `internal/executor/executor.go`, the command loop |
| `native` connect, handshake | `DialRequest.ConnectTimeout`, `DialRequest.HandshakeTimeout` | `internal/transport/native/dial.go` |
| `native` keepalive | `DialRequest.KeepaliveInterval`, `DialRequest.KeepaliveCountMax`; `connection.keepalive`, `connection.lastRead`, `connection.lost`; the constant `keepaliveRequest` | `internal/transport/native/dial.go` |
| `system` keepalive | `processStream.aliveInterval`, `processStream.aliveCountMax`; `openSSHFailures`'s "not responding" form | `internal/transport/systemssh/stream.go`, `systemssh.go` |
| The keepalive timeout's wording | `devsession.KeepaliveTimeout(count, interval, detail)` | `internal/devsession/session.go` |
| Fixed waits, not configurable | `promptSettleDelay` (100ms, a prompt-shaped last line must stay unchanged); `shellEndGrace` (2s, the shell's end after the exit commands, none once the job is stopped or cancelled); `endWait` (500ms, the connection's end once a channel has shown one, one wait a connection); `execEndGrace` (2s, the device's close of an exec channel whose command was given up at its timeout or the limit); `execCutGrace` (500ms, at the context's end: the answer to an exec channel's opening in flight, and the device's close of the stopped command's channel); `abortWait` (500ms, a killed OpenSSH's end, and a master's after SIGTERM once the job is stopped or cancelled); `lockLimit` (5s, the trust store's lock while another process holds it) | `internal/devsession/session.go`, `exec.go`; `internal/transport/native/dial.go`; `internal/transport/systemssh/stream.go`, `exec.go`; `internal/hostkey/lock.go` |

## 5. Test and fixture labels

| Label | Meaning |
|---|---|
| Fake device flags `-login-delay`, `-enable-delay`, `-secret-delay`, `-slow` | the delay before the first prompt, before `Password:`, before the answer to the enable secret, before `show slow` answers, how long `show hold` holds its prompt after `show big`'s lines, and how long the Linux persona's `slow` runs (`cmd/karvi-fake-device`) |
| Fake device flag `-persona linux`; command `slow`; `Server.Signals()`, `Server.LeftRunning()` | the Linux persona answers exec requests from a table; `slow` runs for `-slow` unless a signal request ends it by that signal (`signal: NAME` on the fake's stderr), and a channel closed under it leaves it running (`left running: "slow"`) |
| Fake device commands `show reset`, `show close`; `Server.End()` | the device ends the connection during the command, by a TCP reset or by a close with no message; `End` does the same to every open connection |
| Fake device command `show mute`; `Server.Keepalives()` | the peer goes silent with the connection up, keepalive requests unanswered; the count of keepalive requests received |
| Fake device commands `clear counters`, `reload` | a `[confirm]` taking one unechoed key (a return or `y` confirms, `<confirm>` among the recorded lines; any other key abandons, `<abandon>`); after `clear counters` the prompt returns, after `reload` nothing more is written, the connection up |
| Fake device command `copy running-config startup-config`; flag `-unsaved` | a value prompt (`Destination filename [startup-config]? `, the trailing space kept) taking one echoed line, `<value:TEXT>` among the recorded lines (`<value:>` for the default), answered `Building configuration...` and `[OK]`; under `-unsaved` each shell starts with the running configuration modified, so `reload` first asks `System configuration has been modified. Save? [yes/no]: ` (`y`/`yes` saves, `n`/`no` skips, anything else re-asks) before its `[confirm]`, and the copy clears the state |
| Parity suite settings `COMMAND_TIMEOUT`, `EXECUTION`, `SSH`, `SHELL_OPENED` | the `[execution]` table's command timeout, further `[execution]` lines, further `[ssh]` lines, a shell that opens and receives no line (`scripts/native-smoke-test.sh`) |
| Parity cases S3, S15, S16, S17, S18, S19, S20, S21, S22, S23, S24 | the command timeout, the login allowance, the enable timeout, the device timeout, the keepalives, a blind send whose prompt returns, one whose prompt never returns under a 2 s blind wait, a value prompt answered by `--expect`, a mistyped pattern under the 2 s command timeout, a blind reload with the save and confirm declarations against an unsaved and a saved device |
| Evidence `ex39`, `ex40`, `ex41`, `ex42` | the timeouts before and after (Q1–Q4, B1–B4); the keepalives (K1, K2); the blind sends before (Q1–Q5) and after (B1–B4); expect-and-send before (A1–A4) and after (B1–B4) |

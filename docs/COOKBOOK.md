# karvi cookbook

This page shows how to do common network operations work with karvi. Each recipe gives the command, what it
prints, how to check the result, and what to do if it fails. Do [Before you start](#before-you-start) once. Then go
to the recipe you need:

- [The basics](#the-basics): one device, many devices, a rehearsal, where the output is, devices from hirdir, the exit
  codes.
- [Collect show output](#collect-show-output): a whole site, a CSV of versions, before and after a change.
- [Collect configurations as RANCID does](#collect-configurations-as-rancid-does): git, mail, every night.
- [Change a configuration](#change-a-configuration): one device first, then in waves.
- [Upgrade a Catalyst switch](#upgrade-a-catalyst-switch): copy, verify, install, activate, commit. Nexus too.
- [Turn off old SSH methods](#turn-off-old-ssh-methods): find the devices that need them, then prohibit them.
- [Call karvi from a script](#call-karvi-from-a-script): shell, Python, cron, long jobs.
- [Pipes](#pipes): other programs into karvi, and karvi into other programs.
- [When something fails](#when-something-fails).

**The output on this page** is karvi's own. A line of `...` shows where it is cut. The commands ran against karvi's
practice device (`cmd/karvi-fake-device`), not a real switch. It knows only a few commands, so your switches say more.

## Before you start

The recipes use two access switches and one core switch at each of two sites, `nyc` and `iad`. Put your own names and
addresses in their place.

**1. Make a work folder.** Every recipe runs from it. Some recipes also need `git`, `jq` and `python3`.

```bash
mkdir -p ~/karvi-work ~/.config/karvi
cd ~/karvi-work
```

**2. List your devices.** Save this as `~/karvi-work/inventory.csv`. Put no password in it. The platform `cisco_ios` is IOS and
IOS XE, and `cisco_nxos` is Nexus. The words under `site` and `groups` are your own.

```csv
name,management_address,platform,site,groups
nyc-sw1,192.0.2.11,cisco_ios,nyc,access
nyc-sw2,192.0.2.12,cisco_ios,nyc,access
nyc-core1,192.0.2.13,cisco_nxos,nyc,core
iad-sw1,198.51.100.11,cisco_ios,iad,access
iad-sw2,198.51.100.12,cisco_ios,iad,access
iad-core1,198.51.100.13,cisco_nxos,iad,core
```

**3. Tell karvi where the list is.** Save this as `~/.config/karvi/config.toml`:

```toml
[config]
schema-version = 6

[[inventory-source]]
name = "devices"
type = "csv"
path = "~/karvi-work/inventory.csv"
required = true
```

**4. Give karvi your login,** for this shell only. `read` keeps it out of the shell's history and out of every file.

```bash
read -rp 'User name: ' NETUSER
read -rsp 'Password: ' NETPASS; echo
read -rsp 'Enable secret (Enter for none): ' NETENABLE; echo
export NETUSER NETPASS NETENABLE
```

Without these variables karvi asks for the user name and the password at each command. It does not ask for the enable
secret. A job with no terminal needs a [credential file](#collect-every-night) instead.

**5. Try it.**

```bash
karvi config validate
karvi command nyc-sw1 show clock
```

```text
...
! ssh accepted new host-key nyc-sw1 (ED25519)
! nyc-sw1 [192.0.2.11] platform=cisco_ios user=netops backend=builtin-env-fallback transport=native
*10:00:00.000 UTC Tue Sep 15 2026
! exit=0 elapsed=616ms artifacts=/home/neteng/.local/share/karvi/jobs/261222/261222-181508-00
```

- **`accepted new host-key`** comes once for each device. karvi stores the key at the first contact, and refuses the
  device later if its key changes. To compare the key with the device's own first, run `karvi ssh check nyc-sw1`: it
  shows the key and stores nothing ([SSH host-key policy](SSH-HOST-KEY-POLICY.md)).
- **The last line** ends every job. `exit=0` means that the device answered. `artifacts=` is the folder with the output.

## The basics

### Run commands on one device

Give `--cmd` once for each command, in order. Put the command in single quotes, so that the shell does not take a `|` or a
`$` in it. For a longer list, put one command on each line of a file, and give the file with `--cf`.

```bash
karvi command nyc-sw1 --cmd 'show clock' --cmd 'show version'
printf '%s\n' 'show clock' 'show version' 'show users' >checks.txt
karvi command nyc-sw1 --cf checks.txt
karvi login --record nyc-sw1
```

The last line is a login by hand with a recording. Its line `! transcript=` names the file
([Login transcripts](LOGIN-TRANSCRIPTS.md)).

### Run commands on many devices

`karvi run` takes devices by name, from a file, by site, by group, by platform, or all of them:

```bash
karvi run --tl 'nyc-sw[1-2],iad-sw1' --cmd 'show clock'
printf '%s\n' nyc-sw1 iad-sw1 >devices.txt
karvi run --tf devices.txt --cmd 'show clock'
karvi run --device-group access --cmd 'show clock'
karvi run --all --exclude 'iad-*' --cmd 'show clock'
```

**Selectors add up.** `--site nyc --select-platform cisco_ios` is every device at `nyc`, **and** every `cisco_ios` device
at every other site. To narrow a set, take devices away: `--exclude` removes names, and a value that begins with `!`
removes what it matches. So look at the list before you run. `--dry-run` shows it, and contacts no device:

```bash
karvi run --site nyc --select-platform '!cisco_nxos' --dry-run --cmd 'show clock'
```

```text
...
device_contacted: false
...
targets: 2 (client 2, daemon 0)
- nyc-sw1: planned
...
- nyc-sw2: planned
...
```

karvi works on one device at a time unless you say more: `--dispatch parallel --workers 20` works on 20 at a time
([Dispatch](OPERATIONS.md#dispatch-serial-parallel-and-wave)). `--gather` shows alike answers once, so that the device
that differs stands out:

```bash
karvi run --all --dispatch parallel --workers 20 --gather --cmd 'show version'
karvi job list --last 5
```

**To find the output again,** take the job ID from `karvi job list`: `karvi job follow JOB-ID` shows it once more. The job's
folder, `artifacts=`, holds `output.NAME.txt` for each device, `failed-devices.txt` for the devices to run again, and
`commands.jsonl` for programs. These files hold what the device sent, secrets included
([The job's output files](OPERATIONS.md#the-jobs-output-files)).

### Log in once with another name

A new switch often has a login of its own. `--ce` asks for a user name and a password, for this command alone, and tries no
other login. `--pi` says that the device runs IOS or IOS XE, since your list does not have it. The two empty variables put aside
the login that you exported.

```bash
NETUSER= NETPASS= karvi login --ce --pi 192.0.2.50
```

For many such devices, put the logins in a file and give it with `--credcsv=FILE`
([A one-off login](OPERATIONS.md#a-one-off-login)).

### Take the device list from hirdir

[hirdir](https://github.com/robert-patrick-texas/hirdir) keeps the record of a site's devices, and gives them to other
tools as one JSON file, a bundle. An hourly job can fetch the file and keep your device list current. In hirdir, ask an
administrator for a service account with the role View-only and its token. Save the token in a file that you alone can
read:

```bash
touch ~/karvi-work/hirdir.header && chmod 600 ~/karvi-work/hirdir.header
read -rsp 'Token: ' TOKEN; echo
printf 'Authorization: Bearer %s\n' "$TOKEN" >~/karvi-work/hirdir.header; unset TOKEN
```

Add this as one line with `crontab -e`, with your own server's name. It writes to a second name first, so a failed fetch
leaves the last good list in place, and its error is in `fetch-devices.err`. To try it now, run the part from `cd` by
hand:

```text
5 * * * * cd $HOME/karvi-work && curl -fsS -H @hirdir.header -o devices.json.new https://inventory.example.net/hirdir/api/v1/exports/netops 2>>fetch-devices.err && mv devices.json.new devices.json
```

In `~/.config/karvi/config.toml`, put this source in the place of the CSV file's. `defaults.platform` is for a device
whose platform hirdir does not know:

```toml
[[inventory-source]]
name = "hirdir"
type = "bundle"
path = "~/karvi-work/devices.json"
defaults.platform = "generic"
```

Then look at the list. `enabled` is hirdir's word for a device that should be online, so a device in maintenance is not
in it:

```bash
karvi run --device-group enabled --dry-run --cmd 'show clock'
```

karvi leaves out each device that has no management address in hirdir. One warning gives their number and the first ten
names. One device name with a space, or with another character that karvi refuses, stops the whole list. Rename the device
in hirdir, or set `name-transform` in the source. The rules are in
[Target ranges and the inventory](OPERATIONS.md#target-ranges-and-the-inventory); the rule for names is under
"A name that OpenSSH would misread".

### Read the exit code

- **0:** every device took every command.
- **101:** one or more devices of a run failed. The others are done.
- **102 to 105:** the run stopped at a failure limit that you set. Some devices were not started.
- **107 to 110,** from `command` and `login`: the device refused a command or timed out (107), refused the login (108),
  showed a wrong host key (109), or could not be reached (110).
- **2 to 7:** nothing was sent. The configuration (2, 3), the command line (4), the device list (5), the credential (6) or
  a name (7) is wrong.

**An exit of 0 does not prove that the work is done.** It says that the switch took the command. karvi knows an answer
like `% Invalid input` as a failure. It does not know that a copy ran out of space. So check the result with a second
command. All codes are in [Error codes](ERROR-CODES.md).

## Collect show output

### Collect from a whole site, before and after a change

`--cd=FOLDER` (with the `=`) also writes one file for each device, named as the device. A device that fails keeps its old
file.

```bash
printf '%s\n' 'show vlan brief' 'show interface status' >state.txt
karvi run --site nyc --cd=before --cf state.txt
# make the change, then:
karvi run --site nyc --cd=after --cf state.txt
diff -r before after && echo 'no difference'
```

Each run ends with a line `! collection=`, and its `replace=3` counts the files written. If it counts fewer than the devices,
the comparison is not whole. `diff` prints the lines that differ, below the device's name. Clocks, counters and uptimes always
differ, so choose commands whose answer stays the same while nothing changes.

### Make a CSV of versions and serial numbers

This needs only Python's standard library. Save this as `~/karvi-work/versions.py`:

```python
"""Print a CSV of the version and serial number of every device in the inventory."""
import json
import re
import subprocess
import sys

command = ["karvi", "run", "--all", "--dispatch", "parallel", "--continue-device-on-error",
           "--format", "jsonl", "--cmd", "show version", "--cmd", "show inventory"]
run = subprocess.run(command, stdout=subprocess.PIPE, text=True, check=False)
if run.returncode not in (0, 101):  # 101: some devices failed, the others have answers
    sys.exit(f"karvi ended with exit {run.returncode}")
patterns = {"show version": r"(?:NXOS: version|, Version) ([^ ,\n]+)", "show inventory": r"SN: *([A-Z0-9]+)"}
rows = {}
for line in run.stdout.splitlines():
    record = json.loads(line)
    if "command" in record:  # the last line is the job's summary
        found = re.search(patterns[record["command"]], record["output"] or "")
        rows.setdefault(record["device"]["name"], []).append(found[1] if found else "unknown")
print("device,version,serial")
for name in sorted(rows):
    print(name, *rows[name], sep=",")
sys.exit(run.returncode)
```

```bash
python3 versions.py | tee versions.csv
```

```text
device,version,serial
iad-core1,17.09.04a,unknown
...
```

`--format jsonl` prints one JSON object for each command on each device. `--continue-device-on-error` goes on when a device
refuses one of the commands. `unknown` means that there was no answer to read: the practice device has no `show inventory`.
For a stack, this takes the first serial number.

## Collect configurations as RANCID does

`karvi crun` collects the configuration and the version of each device into one folder, one file for each device. It
replaces a file only when that device answered every command. [Collection](COLLECTION.md) has the detail: the commands
for each platform, the lines left out, and how to set your own.

### Collect, and keep the history in git

**1. Say where the files go.** Add this to `~/.config/karvi/config.toml`:

```toml
[crun]
directory = "~/karvi-work/configs"
mask = true
after = "~/karvi-work/crun-hook"
```

- **`mask = true`** writes `<removed>` in place of passwords, keys and SNMP communities. A masked file is safer in git and
  in mail. But it is not a full backup: after a restore you must type the secrets again.
- **`after`** names a program that karvi runs after each collection. The next step makes it.

**2. Make the git repository and the program.** The package has two examples. This one commits what changed and mails the
difference, through the host's own `sendmail`. The other, `crun-git-commit.example`, only commits.

```bash
install -m 755 /usr/share/karvi/crun/crun-diff-mail.example crun-hook
mkdir -p configs
git -C configs init -q
git -C configs config user.name 'karvi collection'
git -C configs config user.email 'noc@example.net'
export KARVI_CRUN_MAIL_TO=noc@example.net
```

**3. Collect.** Without `>/dev/null` you see each configuration on the screen too.

```bash
karvi crun --all --dispatch parallel >/dev/null
git -C configs log --stat --format=%s
```

```text
crun 261222-182512-00: 6 replaced, 0 kept, exit 0
...
```

Later commits hold only what changed. If nothing changed, there is no commit, and no mail unless a device failed. If a
device failed, its old file stays and the exit is 101. The mail names that device, and `karvi job list --failed` lists the
job. One device's history: `git -C configs log -p -- nyc-sw1`.

### Collect every night

At night no one can type a password, so the night's job gets a credential file. Use an account that can only read, if your
login server allows it. Your own commands go on with your own login. karvi refuses the file unless you alone can read it. So
make it, empty, before you write the password in it:

```bash
mkdir -p -m 700 ~/.karvi
touch ~/.karvi/credentials.csv && chmod 600 ~/.karvi/credentials.csv
```

Then save this as `~/.karvi/credentials.csv`, with your own values for the three words in capitals:

```csv
device_name,username,password,enable_password
*,USERNAME,PASSWORD,ENABLE-SECRET
```

Save this as `~/karvi-work/nightly.toml`:

```toml
[credential-backend.nightly]
type = "csv"
scope = "user"
path = "~/.karvi/credentials.csv"

[credential-policy.default]
backend-sequence = ["nightly"]

[[credential-policy-map]]
policy = "default"
name = "*"
```

`--config`, before the command word, adds a configuration file for this job alone. Run the job once by hand:

```bash
karvi --config ~/karvi-work/nightly.toml crun --all --no-daemon --dispatch parallel >/dev/null; echo "exit $?"
```

If it says `exit 0`, add this as one line with `crontab -e`:

```text
15 2 * * * KARVI_CRUN_MAIL_TO=noc@example.net flock -n $HOME/karvi-work/nightly.lock /usr/bin/karvi --config $HOME/karvi-work/nightly.toml crun --all --no-daemon --dispatch parallel >/dev/null 2>>$HOME/karvi-work/nightly.err
```

`--no-daemon` keeps the job inside cron's own process. `flock -n` skips a night when the last collection still runs. Keep
the standard output out of files: it holds each configuration whole, not masked. The job folders hold it too. The package
also has a systemd timer ([The schedule](COLLECTION.md#7-the-schedule)).

## Change a configuration

The safe order is always the same: read the list of devices, change one, check it, change the others a few at a time,
check them, save. The example adds an empty loopback interface, which carries no traffic. Save this as
`~/karvi-work/loopback.txt`:

```text
configure terminal
interface Loopback100
end
```

### One device first, then the others

```bash
karvi command nyc-sw1 --echo --cf loopback.txt
karvi command nyc-sw1 --cmd 'show running-config'
```

```text
...
nyc-sw1#configure terminal
Enter configuration commands, one per line.  End with CNTL/Z.

nyc-sw1(config)#interface Loopback100

nyc-sw1(config-if)#end
...
```

`--echo` shows the prompt and each command. Look for the change in the running configuration. Do not save yet: a change that
is not saved is gone after a reload, and that is a way back. Now read the list of the others, and change them:

```bash
karvi run --device-group access --exclude nyc-sw1 --dry-run --cf loopback.txt | grep -e '^targets:' -e '^- '
karvi run --device-group access --exclude nyc-sw1 --dispatch wave --start-width 1 --max-width 4 \
  --halt-on-error-count 1 --cf loopback.txt
```

```text
targets: 3 (client 3, daemon 0)
- nyc-sw2: planned
- iad-sw1: planned
- iad-sw2: planned
...
```

- **`--dispatch wave`** begins with `--start-width` devices at a time, and grows to `--max-width` at most. Always give
  `--max-width` for a change: without it, a large host works on many devices at once.
- **`--halt-on-error-count 1`** starts no more devices once one has failed. Those in progress finish.

Check the result on every device. Then save it: each answer must hold `[OK]`. `--expect 'QUESTION=ANSWER'` types the answer if
the device asks. Here the empty answer is Enter, for `Destination filename [startup-config]?`. The question is a regular
expression: put `\` before a `?` or a `[`. **Never put a password in an answer:** karvi records it in clear.

```bash
karvi run --device-group access --gather --cmd 'show running-config | include Loopback100'
karvi run --device-group access --cmd 'copy running-config startup-config' --expect 'Destination filename.*\?='
```

### A different file for each device, and a device that fails

Give `--cf` a folder with one file for each device, named as the device. A template tool can write it, or a loop. Here the
file for `iad-sw1` gets a typing error, to show what a failure looks like:

```bash
mkdir -p rendered
number=101
for switch in nyc-sw2 iad-sw1 iad-sw2; do
  printf '%s\n' 'configure terminal' "interface Loopback$number" 'end' >"rendered/$switch"
  number=$((number + 1))
done
sed -i 's/^interface/interfce/' rendered/iad-sw1
karvi run --tl 'nyc-sw2,iad-sw1,iad-sw2' --halt-on-error-count 1 --echo --cf rendered
```

```text
...
iad-sw1(config)#interfce Loopback102
                      ^
% Invalid input detected at '^' marker.
karvi: target=iad-sw1 status=device_error error=device_command_error: device reported a command error
karvi: target=iad-sw1 status=not_attempted_prior_command_failure command=3/3
...
```

karvi stops at the first command that a device refuses. **The lines before it are in the running configuration,** not
saved. Correct the file. Then run only the devices that failed or did not start. Take the folder from `artifacts=`, or ask
for your last failed job:

```bash
sed -i 's/^interfce/interface/' rendered/iad-sw1
job=$(karvi job list --failed --operator "$USER" --last 1 --format json | jq -r '.[0].path')
cat "$job/failed-devices.txt"
karvi run --tf "$job/failed-devices.txt" --cf rendered
```

`--dry-run` with a folder shows the commands that each device would get.

## Upgrade a Catalyst switch

For a Catalyst 9000 switch or stack with IOS XE in install mode.

> **The switch reloads, and its traffic stops.** All members of a stack reload. Use a change window. Have console access.
> Try the whole recipe on one lab switch first.

**None of this ran on a real switch.** karvi sent the commands for the Catalyst switch to the practice device, which refused
the install commands, since it does not know them. The Nexus `install all` and the commands that only the text names were
not sent. The switch commands and answers are from Cisco's
[upgrade guide](https://www.cisco.com/c/en/us/support/docs/switches/catalyst-9300-series-switches/216231-upgrade-guide-for-cisco-catalyst-9000-sw.html),
[command reference](https://www.cisco.com/c/en/us/td/docs/switches/lan/catalyst9300/software/release/17-12/command_reference/b_1712_9300_cr/system_management_commands.html)
and [release notes](https://www.cisco.com/c/en/us/td/docs/switches/lan/catalyst9300/software/release/17-12/release_notes/ol-17-12-9300/upgrading_the_switch_software.html)
for IOS XE 17.12. Read the release notes of your own release too: they say what is different.

### One switch

Take the checksum from Cisco's download page. `SERVER` is a web server of yours that holds the image and that the switch
can reach.

```bash
SW=nyc-sw1
IMAGE=cat9k_iosxe.17.12.04.SPA.bin
VERSION=17.12.04
SHA512='PASTE-THE-SHA512-CHECKSUM-HERE'
SERVER=http://192.0.2.200/images
printf '%s\n' 'show version' 'show boot' 'show switch' 'show install summary' 'dir flash:' >upgrade-checks.txt
```

**1. Look at the switch,** and keep what it says. Add your site's own checks to the file: uplinks, neighbors, routes.

```bash
karvi run --target "$SW" --continue-device-on-error --cd=upgrade-before --cf upgrade-checks.txt
```

Stop if one of these is not so:

- `show version`: the release is 16.6.2 or later. Older releases use other commands.
- `show boot`: the BOOT variable names `packages.conf`. If it names a `.bin` file, the switch is not in install mode.
  **And `Manual Boot = no`.** With `yes`, the switch stops at the ROMMON prompt after the reload, and the timer of step 5
  cannot bring it back. Correct it first: `no boot manual` in configuration mode, then save.
- `show switch`: every member of the stack is there, and is `Ready`.
- `dir flash:`: there is room for the image, and 1.5 GB more to unpack it. If not, look again after step 2. In a stack, look at
  each member: add `dir flash-2:`, and so on, to the file.

**2. Make room.** Do this **before** the copy, and never between the copy and the commit: it deletes every image file and
package that is not in use, a new one too. The switch cannot go back to a release whose files are gone.

```bash
karvi command "$SW" --cmd 'install remove inactive' \
  --expect 'Do you want to remove the above files\? \[y/n\]=y' --timeout 10m
```

`--expect` answers the switch's question, as in [the save](#one-device-first-then-the-others): never with a password.
`--timeout` gives the command before it more than the usual two minutes.

**3. Copy the image, and verify it.** The switch fetches the file. This does not stop traffic. The empty answer after `=` is
Enter, for the file name that the switch offers.

```bash
karvi command "$SW" --cmd "copy $SERVER/$IMAGE flash:" --expect 'Destination filename.*\?=' --timeout 45m \
  --cmd "verify /sha512 flash:$IMAGE $SHA512" --timeout 15m
```

**Go on only if the switch answers `Verified`.** If it answers `%Error verifying`, do steps 2 and 3 again. karvi ends with
`exit=0` in both cases, because the switch took the commands. So read the answer.

From IOS XE 17.15.1a the address must hold the full path on the server. If not, the switch says `No such file or directory`.
`ip http client source-interface` sets the interface that the switch fetches from.

**4. Save the configuration, and add the image.** This unpacks the image on every member, and does not reload. Go on only
if the answer holds `[OK]` and `SUCCESS: install_add`.

```bash
karvi command "$SW" --cmd 'copy running-config startup-config' --expect 'Destination filename.*\?=' \
  --cmd "install add file flash:$IMAGE" --timeout 30m
```

**5. Activate it. THE SWITCH RELOADS.** The timer is your way back: without a commit within 120 minutes, the switch reloads
again, on the old software. So a switch that you can no longer reach comes back by itself, if it has `Manual Boot = no`.

```bash
karvi command "$SW" --cmd 'install activate auto-abort-timer 120' \
  --expect 'Do you want to proceed\? \[y/n\]=y' --timeout 30m
```

As the switch goes down, karvi loses its session and ends with `exit=110`, mostly with `command_session_lost`. That is the
normal end of this step.

**6. Wait, then check.** This tries for about 30 minutes, and stops when the new version answers:

```bash
for try in $(seq 30); do
  sleep 60
  karvi command "$SW" --cmd 'show version' >now.txt 2>&1
  grep "Version $VERSION" now.txt && break
done
karvi run --target "$SW" --continue-device-on-error --cd=upgrade-after --cf upgrade-checks.txt
diff -r upgrade-before upgrade-after
```

`show install summary` gives the new version the state `U`: activated, not committed. Every member of a stack must be `Ready`
again. Check the traffic too.

**7. Commit, if all is well.** This stops the timer. The state becomes `C`, committed.

```bash
karvi command "$SW" --cmd 'install commit' --timeout 10m --cmd 'show install summary'
```

**Or go back.** Before the commit, this reloads the switch on the old software at once:

```bash
karvi command "$SW" --cmd 'install abort' --expect 'Do you want to proceed\? \[y/n\]=y' --timeout 30m
```

After the commit, `show install rollback` lists the releases still on flash, and `install rollback to id NUMBER` goes back to
one. Plan that as a new change window. So do step 2 again only some days later, when you are sure.

### A site, in waves

Do one switch by hand first, as above. Then list the others, and **read the list.** Check every switch in it as in step 1, and
take one that fails a check out of `upgrade-iad.txt`:

```bash
awk -F, '$4 == "iad" && $3 == "cisco_ios" {print $1}' inventory.csv | tee upgrade-iad.txt
karvi run --tf upgrade-iad.txt --continue-device-on-error --cd=upgrade-before --cf upgrade-checks.txt
```

**Copy the image to all of them, some hours before.** No switch reloads. The two numbers at the end must be the same:

```bash
karvi run --tf upgrade-iad.txt --dispatch parallel --workers 4 --prefix \
  --cmd 'install remove inactive' --expect 'Do you want to remove the above files\? \[y/n\]=y' --timeout 10m \
  --cmd "copy $SERVER/$IMAGE flash:" --expect 'Destination filename.*\?=' --timeout 45m \
  --cmd "verify /sha512 flash:$IMAGE $SHA512" --timeout 15m >staged.txt
grep -c 'Verified (' staged.txt
wc -l <upgrade-iad.txt
```

**Then activate in waves.** karvi's own waves cannot see that a switch came back after its reload. This script does one
wave: it verifies, saves, adds, activates, waits, checks the version and the stack members, and commits. It stops at the
first thing that is wrong. Save this as `~/karvi-work/upgrade-wave.sh`:

```bash
#!/bin/bash
# upgrade-wave.sh LIST IMAGE SHA512 VERSION: install an image that is on flash
# already, on all the switches in LIST at the same time. THE SWITCHES RELOAD.
# Without a commit, a switch goes back to its old software by itself.
set -u
list=$1 image=$2 sha512=$3 version=$4
want=$(grep -c '^[[:alnum:]]' "$list")
# answered TEXT OPTIONS...: how many switches have TEXT in their answer.
answered() {
  text=$1
  shift
  karvi run --tf "$list" --dispatch parallel --format jsonl "$@" |
    jq -r --arg text "$text" 'select(.command and ((.output // "") | contains($text))) | .device.name' |
    sort -u | wc -l
}
# must TEXT OPTIONS...: stop here unless every switch has TEXT in its answer.
must() {
  got=$(answered "$@")
  [ "$want" -gt 0 ] && [ "$got" -eq "$want" ] && return
  echo "$list: STOPPED: $got of $want switches answered \"$1\"" >&2
  exit 1
}
# members: each switch, and how many members of its stack are Ready.
members() {
  karvi run --tf "$list" --dispatch parallel --format jsonl --cmd 'show switch' |
    jq -r 'select(.command) | "\(.device.name) \([(.output // "") | scan("Ready")] | length)"' | sort
}

before=$(members)
must 'Verified (' --cmd "verify /sha512 flash:$image $sha512" --timeout 15m
must '[OK]' --cmd 'copy running-config startup-config' --expect 'Destination filename.*\?='
must 'SUCCESS: install_add' --cmd "install add file flash:$image" --timeout 30m
# Each session ends as its switch reloads, so this exit code says nothing.
karvi run --tf "$list" --dispatch parallel --cmd 'install activate auto-abort-timer 120' \
  --expect 'Do you want to proceed\? \[y/n\]=y' --timeout 30m
for try in $(seq 30); do
  sleep 60
  [ "$(answered "Version $version" --cmd 'show version')" -eq "$want" ] && [ "$(members)" = "$before" ] && break
done
must "Version $version" --cmd 'show version'
[ "$(members)" = "$before" ] || { echo "$list: STOPPED: a stack member is not Ready" >&2; exit 1; }
# Put your site's own checks here, before the commit: uplinks, neighbors, routes.
must 'SUCCESS: install_commit' --cmd 'install commit' --timeout 10m
echo "$list: $want switches run $version, committed"
```

Cut the list into waves, here of one switch each, and read them. Two switches that back each other up must not be in the same
wave. Give the folder a new name for each upgrade, here and in the loop: `mkdir` refuses an old one.

```bash
chmod 755 upgrade-wave.sh
mkdir waves-iad && split -d -l 1 upgrade-iad.txt waves-iad/wave. && grep -H . waves-iad/wave.*
```

**The next loop reloads the switches.** Run it inside `tmux` or `screen`, so that it goes on if your connection drops. A new
`tmux` window may not have your variables: set `IMAGE`, `SHA512`, `VERSION` and [your login](#before-you-start) in it first.

```bash
for wave in waves-iad/wave.*; do
  ./upgrade-wave.sh "$wave" "$IMAGE" "$SHA512" "$VERSION" || break
  mv "$wave" "waves-iad/done.${wave##*/}"
done
```

After `STOPPED`, look at the switches of that wave with `show install summary`. One in the state `U` goes back when its timer
ends, unless you commit it. Take a switch that has the new version in the state `C` out of the wave's file. After you correct
the fault, and with no switch in the state `U`, run the loop again: it begins at the wave that stopped.

### If the switch cannot fetch the image

**Prefer the fetch above.** The image comes from a server near the switch, and needs no password. karvi gives each copy a
time limit and a record, and can run it again. The checksum finds a damaged file, so plain HTTP will do.

The other way is to push the image from your own host with `scp`, to each address that karvi names. The switch needs
`ip scp server enable`, and your account needs privilege 15
([Cisco: Secure Copy](https://www.cisco.com/c/en/us/td/docs/switches/lan/catalyst9300/software/release/17-15/configuration_guide/sys_mgmt/b_1715_sys_mgmt_9300_cg/secure_copy.html)).
`-O` asks for the SCP protocol in place of SFTP. `scp` asks for each password, and keeps host keys of its own, not karvi's.

```bash
karvi run --tf upgrade-iad.txt --dry-run --format json --cmd 'show clock' |
  jq -r '.targets[].address.selected' |
  while read -r address; do
    scp -O "$IMAGE" "$NETUSER@$address:flash:$IMAGE" </dev/null || echo "$address: copy failed"
  done
```

### What differs on Nexus

On NX-OS one command, `install all`, does the work: it asks once, installs and reloads. Cisco's
[NX-OS upgrade guide](https://www.cisco.com/c/en/us/td/docs/dcn/nx-os/nexus9000/106x/upgrade/cisco-nexus-9000-series-nx-os-software-upgrade-and-downgrade-guide-106x/upgrade-or-downgrade-the-n9000-series-nx-os-software/upgrade-the-nx-os-software.html)
has no timer and no commit for it, so nothing goes back by itself. Its copy command, `copy scp://...`, asks for a password: do
that step by hand in a `karvi login`. Then compare the checksum with Cisco's, and read what the upgrade would do:

```bash
NXIMAGE=nxos64-cs.10.4.3.F.bin
karvi command nyc-core1 --cmd "show file bootflash:$NXIMAGE sha512sum" --timeout 15m
karvi command nyc-core1 --cmd "show install all impact nxos bootflash:$NXIMAGE" --timeout 30m
```

**The next command reloads the switch:**

```bash
karvi command nyc-core1 --cmd 'copy running-config startup-config' \
  --cmd "install all nxos bootflash:$NXIMAGE" --expect 'continue with the installation.*=y' --timeout 60m
```

Afterwards, check `show install all status` and `show version`. In a vPC pair, do one switch, wait until `show vpc` is good
again, then do the other. Do not use the option `non-interruptive`: it skips the error checks too. To go back,
first run `show incompatibility-all nxos bootflash:OLD-IMAGE`, and turn off each feature that it names. Then save, and run
`install all` with the old image. It reloads the switch.

## Turn off old SSH methods

karvi offers three weak SSH methods, so that it can reach old devices: `diffie-hellman-group14-sha1` (key exchange),
`ssh-rsa` (a host key signed with SHA-1), and `aes256-cbc` (cipher). It uses one only when the device offers nothing
stronger that karvi has. `ssh-rsa` here is the SHA-1 signature. A device with an RSA key that signs with `rsa-sha2-256` or
`rsa-sha2-512` is not affected.

**1. Find the devices that need one.** This asks every device what it offers, with the three turned off for this command alone.
It does not log in, and it changes nothing.

```bash
karvi --set 'ssh-algorithms.prohibit=["diffie-hellman-group14-sha1","ssh-rsa","aes256-cbc"]' ssh check --all
```

```text
[nyc-sw1]:22   ok
[old-rtr1]:22  incompatible  host key: device offers ssh-rsa
[old-rtr2]:22  incompatible  kex: device offers diffie-hellman-group14-sha1
3 devices: 1 ok, 2 incompatible
```

- **`incompatible`** names what the device offers instead. If it is one of the three, upgrade the device or give it a new key.
- **`failed`** means that karvi did not read the device, so you do not know yet. Check it again.

**2. If no device needs one, prohibit all three.** Add this to `~/.config/karvi/config.toml`. If the file has an `[ssh-algorithms]`
table already, add only the `prohibit` line to it.

```toml
[ssh-algorithms]
prohibit = ["diffie-hellman-group14-sha1", "ssh-rsa", "aes256-cbc"]
```

```bash
karvi config validate
karvi ssh methods
```

`karvi ssh methods` now shows the three on its `prohibited` lines. A device that offers nothing else fails with
`ssh_algorithm_negotiation_failed` before the login, so no password goes to it.

**3. If a few devices still need one, do not prohibit it:** nothing lifts `prohibit` for one device. Take the three out of karvi's
lists instead, and give the old device a list of its own. This prints the lists without them:

```bash
echo '[ssh-algorithms]'
karvi config show | grep -E '^ssh-algorithms\.(kex|host-key|ciphers) ' |
  sed -E 's/^ssh-algorithms\.//; s/, "(diffie-hellman-group14-sha1|ssh-rsa|aes256-cbc)"//'
```

Add what it prints to `config.toml`, in place of the `prohibit` line. Then add a profile for the old device:

```toml
[ssh-algorithms-profile.old]
kex = ["curve25519-sha256", "diffie-hellman-group14-sha256", "diffie-hellman-group14-sha1"]

[[ssh-algorithms-map]]
profile = "old"
name = "old-rtr2"
```

Put the weak method last: karvi uses the first name in the list that the device offers too. For `ssh-rsa` the profile's line is
`host-key`, and for `aes256-cbc` it is `ciphers`. Run `karvi ssh check --all` again: each device is `ok` or `new`. Take the profile
out when the device is upgraded. More on the lists: [SSH methods and keys](SSH-TRANSPORTS.md#ssh-methods-and-keys).

## Call karvi from a script

Answers go to standard output. Warnings and failures go to standard error. Give a script its login in the three variables
or in a [credential file](#collect-every-night), never on a command line.

```bash
karvi command nyc-sw1 --cmd 'show clock' >clock.txt || echo "nyc-sw1 failed, exit $?"
```

### Read the answers as data

`--format jsonl` prints a record on one line for each command on each device, then the job's summary on the last line. Only a
record has a `command`. A failed record has its reason in `.error.code`. `--format json` prints the same, indented for a person.

```bash
karvi run --all --dispatch parallel --format jsonl --cmd 'show clock' >clock.jsonl
jq -r 'select(.command) | "\(.device.name) \(.status) \(.output | rtrimstr("\n"))"' clock.jsonl
jq -r 'select(.final_status) | "exit \(.primary_exit_code), failed \(.device_counts.fail)"' clock.jsonl
```

```text
nyc-sw1 success *10:00:00.000 UTC Tue Sep 15 2026
...
exit 0, failed 0
```

### Check, act, check again

A script that anyone can run twice looks first, changes only what is missing, and proves the result before it saves. Save
this as `~/karvi-work/ensure-loopback.sh`:

```bash
#!/bin/bash
# ensure-loopback.sh DEVICE: add interface Loopback100 where it is missing.
set -u
device=$1
has_it() {
  answer=$(karvi command "$device" --nof --cmd 'show running-config') || exit
  grep -qx 'interface Loopback100' <<<"$answer"
}
has_it && { echo "$device: nothing to do"; exit 0; }
karvi command "$device" --cf loopback.txt || exit
has_it || { echo "$device: the interface is still missing; not saved" >&2; exit 1; }
saved=$(karvi command "$device" --cmd 'copy running-config startup-config' --expect 'Destination filename.*\?=') || exit
[[ $saved == *'[OK]'* ]] || { echo "$device: changed, but not saved" >&2; exit 1; }
echo "$device: changed and saved"
```

`bash ensure-loopback.sh iad-sw1` runs it. On the practice device, which takes the interface and forgets it, the second
check finds the fault and the script ends with `exit 1`. A bare `exit` after `||` ends the script with karvi's own code.
`--nof` keeps no job folder.

**From Python,** run karvi with `subprocess` and read its JSON lines, as `versions.py` does
[above](#make-a-csv-of-versions-and-serial-numbers).

**From cron,** use a [credential file](#collect-every-night) and the full path of `karvi` and of each file. Add `--no-daemon`
to `run` and `crun`. Tell someone when the exit code is not 0.

### Start a long job, leave, and come back

`--detach` hands the job to karvi's own background process, the daemon, and returns at once. The job goes on when you close
the terminal.

```bash
job=$(karvi run --all --detach --format json --cmd 'show slow' | jq -r '.job_id')
karvi watch --once --format table --filter "$job"
karvi job follow "$job"
```

`job follow` shows the job from its start, and ends with the job's exit code. Ctrl-C stops the display, not the job.
`karvi watch` alone shows all jobs on a live screen. `karvi job cancel JOB-ID --reason 'wrong change window'` stops a job.
What a device has done already stays done.

## Pipes

**Devices from another command.** `--tf -` reads names from standard input, one on each line. If no name comes, karvi
refuses the run (exit 5). It never takes "no names" as "every device".

```bash
awk -F, '$4 == "nyc" && $5 == "access" {print $1}' inventory.csv | karvi run --tf - --cmd 'show clock'
```

**Commands from another command.** `--cf -` reads commands from standard input. One line can use it for the names or for the
commands, not both.

```bash
{ echo 'configure terminal'; seq -f 'interface Loopback%g' 101 102; echo 'end'; } | karvi run --target nyc-sw1 --cf -
```

**Many jobs from one program.** `karvi stream` reads devices, options and commands line by line, and runs them at each
`--go`. `--purge-targets` empties the list of devices, which otherwise stays for the next job
([Stream mode](OPERATIONS.md#stream-mode)). Here each line of a work list becomes a job:

```bash
printf '%s\n' 'nyc-sw1,show clock' 'iad-sw1,show users' >work.csv
while IFS=, read -r device command; do
  printf '%s\n' '--purge-targets' "--target $device" "$command" '--go'
done <work.csv | karvi stream
```

**Output into grep and awk.** `--prefix` puts the device's name before each line, so a filter does not lose it. **In a script,
do not pipe karvi into `grep -q`.** It ends at its first match and closes the pipe while karvi still writes. karvi is then
stopped, and under `set -o pipefail` the line fails although the text is there. Write to a file first, as the last line does:

```bash
karvi run --select-platform cisco_ios --prefix --cmd 'show version' | grep 'IOS XE Software, Version'
karvi run --select-platform cisco_ios --prefix --cmd 'show version' |
  awk '/IOS XE Software, Version/ {count[$NF]++} END {for (v in count) print count[v], v}'
karvi command nyc-sw1 --cmd 'show version' >version.txt && grep -q 'Version 17' version.txt && echo 'runs 17'
```

## When something fails

The line that begins with `karvi: target=` names the device and the reason. The word after `error=` is a code from
[Error codes](ERROR-CODES.md).

- **`host_key_changed`:** the device shows another key than the one karvi stored. Find out why first: a replaced switch, a
  new key, or someone between you and the device. Compare the key that `karvi ssh check nyc-sw2` shows with the device's own.
  Only then store it, with `karvi ssh check --replace nyc-sw2`
  ([Enroll and replace](SSH-HOST-KEY-POLICY.md#enroll-and-replace-with-karvi-ssh-check)).
- **`authentication_failed`:** the user name or the password is wrong. Try one device before you run on many: a wrong
  password sent to a whole site can lock the account. `karvi run --target nyc-sw1 --dry-run --cmd 'show clock'` shows the user
  name, and where the login came from ([The credential prompts](OPERATIONS.md#the-credential-prompts)).
- **`privilege_failed`:** the enable secret is wrong or missing. Set `NETENABLE`, or `enable_password` in the credential file.
- **`native_session_open_failed`:** there is no connection. The text after it says why, such as `connection refused`. The same
  dry run shows the address that karvi uses ([SSH troubleshooting](SSH-TROUBLE.md)).
- **`device_command_error`:** the device refused the command. `karvi command nyc-sw1 --echo --cmd 'show inventory'` shows the
  prompt and the command above the answer ([Command-mode troubleshooting](COMMAND-TROUBLESHOOTING.md)).
- **`command_timeout`:** the prompt did not come back in time. The device was slow, or it asked a question that no `--expect`
  answered: look at the last line of the output. Add `--expect` or a longer `--timeout` after that `--cmd`
  ([Timeouts](TIMEOUTS.md)).

**Run the failed devices again** as in [A device that fails](#a-different-file-for-each-device-and-a-device-that-fails). For a
job that did not use a folder of files, give the job's own list of commands: `--cf "$job/commands.txt"`. That list does not
hold an `--expect` or a `--timeout`. For a job that had one, write its line again, with `--tf "$job/failed-devices.txt"` in
place of the devices.

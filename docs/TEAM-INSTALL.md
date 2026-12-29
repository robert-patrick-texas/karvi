# Install for a team

This page sets up karvi on one host for a team. Each person signs in to the host with their own account, and karvi
runs as that person. The team shares its work. Each person keeps their own secrets.

| The team shares | Each person keeps |
|---|---|
| jobs and their output | device passwords |
| collected configurations | trusted host keys |
| login transcripts | their own daemon |
| the watch screen | their own settings |

Do not give the team one shared login. The audit trail would then name one account for everyone's work.

Do these steps before people use karvi on the host. karvi does not move the jobs and host keys that are already in a
person's home folder.

## Before you start

You need:

- an Ubuntu 24.04 or 26.04 host (amd64) that reaches your devices by SSH;
- room under `/opt` for 31 days of job output;
- `sudo` on that host, for steps 1 to 5;
- an account on the host for each person;
- the package, `karvi_<version>_amd64.deb`, and the files `SHA256SUMS` and `SHA256SUMS.sig`, from the
  [releases page](https://github.com/robert-patrick-texas/karvi/releases).

The examples use the group `netops` and the people `alice` and `bob`. Put your own names in their place. The output
shown is karvi's own, from its practice device, not a real switch.

## 1. Install the package

The first command must print `Good` and the fingerprint that [`README.md`](../README.md#release-status) gives. The
second must print `OK` for the package. If one does not, stop there.

```bash
ssh-keygen -Y check-novalidate -n karvi-release -s SHA256SUMS.sig <SHA256SUMS
sha256sum -c --ignore-missing SHA256SUMS
sudo apt install ./karvi_<version>_amd64.deb
```

## 2. Make the group

Everyone who uses karvi on this host must be in the group. karvi refuses anyone else once step 3 is done.

```bash
sudo groupadd netops
sudo usermod -aG netops alice
sudo usermod -aG netops bob
```

Each person then signs out and signs in again. Until then, their session is not in the group.

## 3. Make the shared folders

```bash
sudo karvi setup shared --group netops
sudo karvi setup tab
```

The first command prints each folder it makes:

```text
created  /opt/karvi/shared  group netops  mode 2770
created  /opt/karvi/shared/jobs  group netops  mode 2770
created  /opt/karvi/shared/crun  group netops  mode 2770
created  /opt/karvi/shared/transcripts  group netops  mode 2770
created  /opt/karvi/users  group netops  mode 1770
created  /dev/shm/karvi  group netops  mode 3770
created  /dev/shm/karvi/scoreboards  group netops  mode 3770
created  /dev/shm/karvi/capacity  group netops  mode 2770
created  /dev/shm/karvi/capacity/devices  group netops  mode 2770
created  /etc/tmpfiles.d/karvi.conf  mode 0644
```

The second command turns on Tab completion for bash.

Everyone in the group can read the output of every job, and that output can hold secrets. Other accounts on the host
cannot read it. Keep the mode `2770`: with `--mode 2775`, they can list the job IDs and the collected devices.

Everyone in the group can also change or delete the collected configurations.

## 4. Write the site's settings

Save your device list as `inventory.csv`. Put no password in it.

```csv
name,management_address,platform,site,groups
nyc-sw1,192.0.2.11,cisco_ios,nyc,access
iad-sw1,198.51.100.11,cisco_ios,iad,access
```

Save the settings as `config.toml`:

```toml
[config]
schema-version = 6

[[inventory-source]]
name = "site"
type = "csv"
path = "/etc/karvi/inventory.csv"
required = true

# Each person's own file (step 6).
[credential-backend.personal]
type = "csv"
scope = "user"
path = "~/.karvi/credentials.csv"

[credential-policy.default]
backend-sequence = ["personal"]

[[credential-policy-map]]
policy = "default"
name = "*"

# Nobody can change these for their own runs. The first two keep every job in
# the shared folders. The third keeps the default, accept-new: karvi trusts a
# new device's first key, and refuses a changed key.
[config-lock]
"sharedroot" = true
"output.root" = true
"ssh.host-key-policy" = true
```

Put both files in place:

```bash
sudo install -d -m 0755 /etc/karvi
sudo install -m 0640 -g netops inventory.csv /etc/karvi/inventory.csv
sudo install -m 0644 config.toml /etc/karvi/config.toml
```

## 5. Remove old work every day

This timer removes jobs and transcripts after 31 days. When the disk has less than 5% free, it removes the oldest
finished ones sooner. It never removes running jobs or collected configurations.

```bash
sudo cp /usr/share/karvi/systemd/system/karvi-prune.service /etc/systemd/system/
sudo cp /usr/share/karvi/systemd/system/karvi-prune.timer /etc/systemd/system/
sudo systemctl daemon-reload
sudo systemctl enable --now karvi-prune.timer
```

## 6. Set up each person

Each person makes their own password file. These commands leave a file that is already there as it is:

```bash
install -d -m 0700 ~/.karvi
[ -e ~/.karvi/credentials.csv ] || install -m 0600 /dev/null ~/.karvi/credentials.csv
```

Then they add their device login to it with an editor. The `*` means every device:

```csv
device_name,username,password,enable_password
*,alice,********,********
```

The file holds the passwords as plain text, so anyone with `sudo` on the host can read them.
[The credential CSV](CREDENTIAL-CSV.md) shows how to use another login for some devices.

To log in once with another user name or password, leave the file as it is and add `--ce` to the command: karvi asks for
both. For a file of logins, your own or a colleague's, add `--credcsv=FILE`. The rules, and how a site forbids both options:
[A one-off login](OPERATIONS.md#a-one-off-login).

## 7. Check it

Alice runs:

```bash
karvi config validate
karvi config show basedir output.root scoreboards | grep resolved
karvi run --target nyc-sw1 --cmd 'show clock'
```

```text
valid: true
digest: 16a91c56618223555e0ea1354701f944adfc46cf962a33d08c2d90aa197a9c13
sources: /etc/karvi/config.toml
warnings: 0
resolved:   /opt/karvi/users/alice
resolved:   /opt/karvi/shared/jobs
resolved:   /dev/shm/karvi/scoreboards
daemon started socket=/opt/karvi/users/alice/socket/d.sock
! ssh accepted new host-key nyc-sw1 (ED25519)
! nyc-sw1 [192.0.2.11] platform=cisco_ios user=alice backend=personal transport=native
*10:00:00.000 UTC Tue Sep 15 2026
! exit=0 elapsed=760ms artifacts=/opt/karvi/shared/jobs/261227/261227-211729-00
```

Bob runs:

```bash
karvi job list
```

```text
  JOB-ID            TIME      STATUS      OPERATOR  MODE    DONE   FAIL  TARGET
  261227-211729-00  0m01s     complete    alice     run     1/1       0  nyc-sw1
```

Bob sees Alice's job, so the team is set up. `karvi job follow JOB-ID` shows Bob its output. Only Alice can cancel it.

## Add or remove a person

To add a person, put them in the group. Then they do [step 6](#6-set-up-each-person).

```bash
sudo usermod -aG netops carol
```

To remove a person, take them out of the group. Then end what they left running: it keeps its access, even after they
sign out. The second command stops all their programs on the host, running jobs too.

```bash
sudo gpasswd -d bob netops
sudo loginctl terminate-user bob
```

If you added them to `adm` (below), also run `sudo gpasswd -d bob adm`. Their jobs stay in the shared folders until
the timer removes them.

## Read the team's audit trail

`karvi-audit` shows each person their own jobs. A member of the group `adm` sees everyone's. That group can also read
the host's other system logs, so add only the people who need it.

```bash
sudo usermod -aG adm alice
```

## Run jobs with nobody signed in

This step is optional. It makes an account named `karvi` for scheduled work, with a daemon that systemd keeps running:

```bash
sudo karvi-sysutil daemon install --group netops
```

The team can read this account's jobs. Only the account itself can send jobs to its daemon. With the settings of step 4,
it needs its own password file, `/opt/karvi/users/karvi/.karvi/credentials.csv`, owned by `karvi` with mode `0600`.
See [A service account's daemon under systemd](OPERATIONS.md#a-service-accounts-daemon-under-systemd).

## Upgrade

The host needs `curl` and a way to reach GitHub:

```bash
sudo karvi-sysutil self-update
```

The team does nothing. Each person's next job starts a daemon of the new version. If their old daemon still runs a job,
karvi refuses with `daemon_draining`: they try again when that job ends.

If you made the `karvi` account, restart its daemon when it runs no job. A restart cancels a job that does not end
within 60 seconds.

```bash
sudo systemctl restart karvi-daemon@karvi.service
```

See [Upgrade](OPERATIONS.md#upgrade).

## When something fails

- **`base_directory_unavailable ... permission denied`:** the person is not in the group, or has not signed in again
  since you added them. `id` shows the groups of their session.
- **`credential_file_mode_unsafe`:** the password file's mode is not `0600`. Run
  `chmod 600 ~/.karvi/credentials.csv`.
- **`credential_csv_row_invalid ... the row has no selector`:** the row names no device. Put `*` in `device_name`.
- **`config_lock_violation`:** the site locked that setting in `/etc/karvi/config.toml`.
- **A shared folder has the wrong group or mode:** run `sudo karvi setup shared --group netops` again. It repairs the
  folder and prints `repaired`.

## Related pages

- [The shared trees](OPERATIONS.md#the-shared-trees): what `setup shared` makes, and why.
- [Files and directories](FILES.md): every place karvi uses, with its owner and mode.
- [SSH host keys](SSH-HOST-KEY-POLICY.md): how each person's trusted keys work.
- [The cookbook](COOKBOOK.md): what to do next.

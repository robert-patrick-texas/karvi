# karvi v0.53.0 artifact index

The release's artifacts are generated beside the source tree and published
as the assets of the GitHub release `karvi-v0.53.0`
(https://github.com/robert-patrick-texas/karvi/releases):

- `karvi-v0.53.0-source-linux-amd64.tar.gz` — the complete source with
  the vendored dependencies, this evidence, and the qualified Linux/amd64
  executables (both transports; one build);
- `karvi_0.53.0_amd64.deb` — the Debian package built from that bundle: the
  same four executables in `/usr/bin` and `karvi-sysutil` in `/usr/sbin`,
  the manual pages, the documents and example configurations under
  `/usr/share/doc/karvi`, the service account's template unit
  `karvi-daemon@.service`, enabled by nothing until `karvi-sysutil daemon
  install`, and the units and timers, cron scripts, `crun` hook examples,
  tmpfiles rule, reference configuration, and schemas under
  `/usr/share/karvi`, none of them active, with the keys that may sign a
  release;
- `SHA256SUMS` — the checksums of both;
- `SHA256SUMS.sig` — its signature ([`BUILD-HOWTO.md`
  §10](../BUILD-HOWTO.md#10-install-and-roll-back) checks it); and
- `karvi_0.53.0_amd64.deb.sha256` — the package's checksum, published this one
  time for a host on 0.52.1 or older, whose `karvi-sysutil package update`
  reads it and checks no signature.

Every release is installed as new, from its package or its bundle
([`BUILD-HOWTO.md`
§3](../BUILD-HOWTO.md#3-verify-and-extract-the-full-source-bundle) and
[§10](../BUILD-HOWTO.md#10-install-and-roll-back)); no source patch is shipped,
and between two public tags the source difference is `git diff`
(`karvi-v0.52.1..karvi-v0.53.0`). Releases before 0.24.0 were made from the
maintainer's private history and their bundles are not published.

The build workflow is [`BUILD-HOWTO.md`](../BUILD-HOWTO.md); the qualification
evidence is [`release/BUILD-RESULT.md`](BUILD-RESULT.md) and
`release/evidence/`.

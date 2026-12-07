# AutoDeploy — pending work (as of 2026-11-27, origin/main = b121591)

Plan 24 is code-complete and pushed, proven on the mac only. Progress numbers unchanged: 13/18 outcomes,
~92% weighted, gates 14/15 (open: gate 3). Everything left is real-host proof, which needs the VPS.
Detail lives in `tasks/24-plan.md` ("VPS round checklist") and `tasks/24-E-plan.md`.

## 1. Owner actions (block everything else)

- [ ] **GitHub release setup** (commands in `docs/operations/releases.md`)
  - [ ] Generate the release signing key
  - [ ] Environment `release` with you as required reviewer and a `v*` tag deployment rule
  - [ ] Environment secret `AUTODEPLOY_RELEASE_SIGNING_KEY`
  - [ ] Give Claude the public key → commit it to `release-signing/allowed_signers` and the block in `deploy/host/install.sh`
  - [ ] Publish the key fingerprint out of band
  - [ ] `v*` tag ruleset; protect `main`
  - [ ] Offline backup of the key (delete the local copy only after confirming the backup)
- [ ] **Buy the servers**
  - [ ] VPS 1: Ubuntu 24.04 x86_64, ports 22/80/443 open at the provider
  - [ ] Domain with an A record → VPS 1
  - [ ] VPS 2 (small) for the two-server test (24-F)
- [ ] **Gate decision (D5)**: when to flip `executorEnabled`/`activationEnabled` in committed code. The first
      real release must not be cut before this decision.

## 2. VPS round (run top to bottom; full text in `tasks/24-plan.md`)

Mark each step with date + evidence when done. Never mark a public proof done early.

- [ ] 1. Owner GitHub setup (section 1 above)
- [ ] 2. VPS + DNS (section 1 above)
- [ ] 3. Gate flip decision
- [ ] 4. First signed release (dry run first, tag, reviewer approval, verify on the VPS with the real key)
- [ ] 5. Fresh-VPS one-command install (only the command + browser; record timings)
- [ ] 6. Browser `/setup` + local agent auto-enroll (24-C, 24-D)
- [ ] 7. Public ACME / Let's Encrypt end to end — closes gate 3
- [ ] 8. First deploy: bind, push, healthy deploy; build secret mounts; blue/green; rollback
- [ ] 9. Upgrade and downgrade (`install.sh` newer tag; downgrade refusal; `uninstall.sh`)
- [ ] 10. 24-E: "Create GitHub App" against real GitHub (permission keys, conversion response, restart under
       systemd, env-file precedence note, wrong-App recovery SQL)
- [ ] 11. Two-host test (24-F): add server 2, deploy and route on it
- [ ] 12. 24h retention check on a continuously running host
- [ ] 13. Backup/restore drill (last)
- [ ] 14. Close out: IMPLEMENTATION_STATUS numbers and gates

How we run it: one step at a time, verify before moving on. Claude stages commands/scripts; the owner runs
anything needing root on the VPS.

## 2b. Acer round (acer available again, 2026-11-27) — no VPS needed

The acer is a LAN host (private CA, `lan` mode, not reachable from the internet). It can prove a large part of
the VPS round early, so the VPS round shrinks to what truly needs a public IP.

Can prove on the acer:
- [ ] Round 9 (owner chose 2026-11-27, double-confirmed): wipe with `uninstall.sh --yes --destroy-data`, then a
      fresh lan install of b121591 (gate-flipped acer build) via the manual sequence (install-checkout,
      install-app --mode lan, private-ca, create-credentials, migrate, enable-github --kek-only, setup code,
      enroll-local --wait). Staged as ~/autodeploy-stage/round9.sh.
- [x] Round 9 ran 2026-11-27 15:23-15:33: wipe OK, fresh lan install b121591 (binaries match SHA256SUMS), /setup done,
      agent enrolled (server naniacer), preflight-app 64/0/1 skipped, preflight-checkout 28/0. Stopped (not removed)
      old containers autodeploy-rt-37/-39/-41 (owner decides later).
- [x] 24-E PROVEN on the acer against real GitHub: "Create GitHub App" → app_id 5950438 created, control plane exit 75,
      systemd restart, App loaded from the database (manifest permission keys + real conversion response OK).
- [x] App installed via the /github button and repository bound (environment demo-prod), 2026-12-07. Earlier note: The owner installed from GitHub's side → callback without state → 400 (by design).
      Next: GitHub Settings → Applications → Installed GitHub Apps → Configure → Uninstall; then /github "Install
      GitHub App" (tunnel up) → only select repositories → Install → confirm on the callback → repo in the dropdown.
- [x] First deploy PROVEN on the acer 2026-12-07 11:54 (attempt 1, demo-prod, nginx static repo, App created and installed
      via the browser): build, health gate, authorized route revision 1, switched; https://demo.autodeploy.test 200, TLS valid.
      Order that works: bind → Deploy head (stays queued) → Route → Config (saving it starts the job).
- [ ] RESUME HERE: second deploy (blue/green switch + predecessor stopped), rollback, then build secret mounts.
- Mac access for the acer UI: /etc/hosts `127.0.0.1 autodeploy.autodeploy.test` (done), round9 CA trusted in the System
  keychain (done), tunnel each session:
  `sudo ssh -i /Users/nani/.ssh/autodeploy_laptop -o IdentitiesOnly=yes -o UserKnownHostsFile=/Users/nani/.ssh/known_hosts -N -L 443:127.0.0.1:443 nani@192.168.1.24`
- NOT on the acer: `install.sh` (public mode / Let's Encrypt only; lan refused) — stays VPS step 5.
- [ ] Browser `/setup` with the printed code; `admin setup-token` for a lost code; `enroll-local.sh --wait`,
      real runuser / `/run` token handling, agent start, preflights after auto-enroll (VPS step 6)
- [ ] 24-E on real GitHub: "Create GitHub App" works from a LAN origin because GitHub's redirects are
      browser-side and the conversion call is outbound. Proves manifest permission keys, real conversion
      response, KEK storage, exit-75 restart under systemd, install flow afterwards (most of VPS step 10).
      Needs a host with NO earlier App in `github_app_registrations` (fresh install, or the prior-App notice
      is what we will see — that is itself a useful check of the guard). Webhook delivery is NOT provable
      (private address).
- [ ] Build secret mounts (`RUN --mount=type=secret`) on a real build; blue/green + rollback (dev part of step 8)
- [ ] Upgrade over an older build; downgrade refusal; `uninstall.sh` (VPS step 9, lan mode)
- [ ] Backup/restore drill on a scratch DB (step 13; owner wanted it last — can stay last)

Still VPS-only: signed release download (step 4), public ACME / gate 3 (step 7), webhook push → deploy on
the public origin, two-host agent (public mode only, step 11), 24h retention on the final host (step 12).

## 3. Optional mac-side code work (does not block the VPS round)

- [ ] Fix `GOOS=windows go vet` failure: `internal/admincli/enrolllocal.go:175` (`syscall.O_NOFOLLOW`, from
      24-D). Small, but outside GitHub setup → needs owner OK.
- [ ] `secrets secret verify` also checks the GitHub App envelopes (today only startup decrypts them). Small.
- [ ] Later (after the VPS proves 24-E): rewrap the App envelopes so their KEK can be retired.
- [ ] Later: supported wrong-App recovery after `webhook_deliveries` rows exist (FK RESTRICT blocks it today).

## 3b. Gaps found in round 9 (decide + fix)

- [x] **Committed 2026-12-07, not pushed** (was staged on the acer only, `kit-b121591-r9`): `enroll-local.sh` now passes exit 20-23 through
      (was always 1), so install.sh's exit 4 "setup pending" works; `enroll_local_test.sh` asserts 20/21/22/23; host
      tests re-run green on the mac 2026-12-07 (enroll_local_test, install_sh_test).
- [ ] GitHub-side install → `/github/setup/callback` without `state` → bare 400. Show a clear page ("start the install
      from AutoDeploy's Install button") instead.
- [ ] Manifest sets `setup_on_update: true` but the callback accepts only `setup_action=install` → any later change
      of the repo selection on GitHub ends in 400. Decide: drop `setup_on_update`, or handle `update` (re-check the
      installation via the App JWT, then reconcile repositories).
- [ ] "Refresh GitHub repositories" only refreshes an already-recorded installation; it cannot adopt one installed from
      GitHub's side. Decide whether to support adoption (verify installation belongs to the App owner).
- [ ] Environments page links Config/Route for a bound environment that has no job yet; both answer a bare 400
      (`environmentOwnedBy` needs an `agent_jobs` row). Seen on the acer 2026-12-07. Fix: hide the links or show the
      "deploy once first" page; longer term, let a binding count as ownership (security review needed).
- [ ] Login gives no message on a refused sign-in, and `admin reset-password` prints one generic failure for unknown user,
      short password and mismatch. Confusing in practice (2026-12-07); the login part is by design (ADR 0006).
- [ ] **Checkout exit 125 (acer attempt 2, 2026-12-07)**: `watchPeerDisconnect` in checkout-exec treated an EINTR from
      poll as a client disconnect and cancelled a healthy git step. Fixed on the mac with a test that failed before the fix
      (`peer_watch_linux_test.go`); committed 2026-12-07, NOT on the acer yet. Same exit code as old attempts 24 and 28
      (no diagnostic line then, so same cause is likely, not proven).
- [ ] Decide: a helper-side cancel (exit 125) is reported as "Configuration problem" (permanent, no auto retry); it should
      probably be transient.

## 4. Cleanup (owner decision; RULE-01: confirm twice before any delete)

- [x] `internal/web/flow_pages_test.go.x` — untracked stray, deleted 2026-12-07 (owner confirmed twice)
- [ ] Stopped old demo containers on the acer: autodeploy-rt-37, -39, -41
- [ ] Test databases in container `ad-e1-pg` (fresh2–6, m1, m2, ad_e3, ad_e3b, ad_final, autodeploy_test) and
      the container itself
- [ ] 4 `setup_c_*` databases in `autodeploy-pg18-verify`
- `deploy/host/install.sh.bak2` is gitignored — leave it.

## Suggested order for tonight

1. Owner turns on the acer; Claude checks it (`ssh autodeploy-laptop`: build running, services, disk) — read-only.
2. Owner decides upgrade-in-place vs fresh reinstall on the acer (fresh = `uninstall.sh`, removes the demo
   install; needed to test "Create GitHub App" from a clean state).
3. Acer round (section 2b), one step at a time; Claude stages kit + scripts, owner runs the sudo line.
4. In parallel when convenient: GitHub release setup + buy the servers (section 1).
5. Optional mac-side fixes (section 3) if approved.
6. Then the VPS round, now limited to the VPS-only items.

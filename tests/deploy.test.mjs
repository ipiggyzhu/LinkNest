import assert from 'node:assert/strict'
import { spawnSync } from 'node:child_process'
import { lstatSync, mkdtempSync, mkdirSync, readFileSync, readlinkSync, readdirSync, rmSync, statSync, utimesSync, writeFileSync } from 'node:fs'
import { tmpdir } from 'node:os'
import { join, resolve } from 'node:path'
import test from 'node:test'
import { fileURLToPath } from 'node:url'

const root = resolve(fileURLToPath(new URL('..', import.meta.url)))
const composeSource = readFileSync(join(root, 'deploy/docker-compose.yaml'), 'utf8')
const commandMatch = composeSource.match(/command:\n\s+- \|\n((?:[ \t]{8}[^\n]*\n)+)/)
assert.ok(commandMatch, 'backup service must have a literal shell command')
const backupCommand = commandMatch[1]
  .split('\n')
  .filter(Boolean)
  .map((line) => line.slice(8))
  .join('\n')
  .replaceAll('$$', '$')
const backupFunction = backupCommand.match(/backup_once\(\) \{[\s\S]*?\n\}/)?.[0]
assert.ok(backupFunction, 'backup service must define backup_once for one atomic backup attempt')

function runBackup({ fail = false } = {}) {
  const dir = mkdtempSync(join(tmpdir(), 'linknest-backup-test-'))
  const bin = join(dir, 'bin')
  const backupDir = join(dir, 'backups')
  mkdirSync(bin)
  mkdirSync(backupDir)
  writeFileSync(join(bin, 'pg_dump'), `#!/bin/sh\nprintf 'partial archive'\n${fail ? 'exit 1' : 'exit 0'}\n`, { mode: 0o755 })
  writeFileSync(join(backupDir, 'linknest-last-good.dump'), 'last-good', { mode: 0o600 })
  const command = backupFunction.replaceAll('/backups', backupDir)
  const result = spawnSync('/bin/sh', ['-c', `umask 077\n${command}\nbackup_once`], {
    encoding: 'utf8',
    env: { ...process.env, PATH: `${bin}:${process.env.PATH}` },
  })
  return { dir, backupDir, result }
}

test('database backup publishes a private complete file by atomic rename', (t) => {
  const { dir, backupDir, result } = runBackup()
  t.after(() => rmSync(dir, { recursive: true, force: true }))

  assert.equal(result.status, 0, result.stderr)
  const files = readdirSync(backupDir).sort()
  const generated = files.find((name) => name.startsWith('linknest-') && name !== 'linknest-last-good.dump')
  assert.ok(generated, `backup missing among ${files.join(', ')}`)
  assert.equal(statSync(join(backupDir, generated)).mode & 0o777, 0o600)
  assert.equal(readFileSync(join(backupDir, generated), 'utf8'), 'partial archive')
  assert.equal(files.some((name) => name.endsWith('.tmp')), false)
})

test('complete backup service command is valid POSIX shell', () => {
  const result = spawnSync('/bin/sh', ['-n', '-c', backupCommand], { encoding: 'utf8' })
  assert.equal(result.status, 0, result.stderr)
})

test('failed database backup removes partial output and preserves previous backup', (t) => {
  const { dir, backupDir, result } = runBackup({ fail: true })
  t.after(() => rmSync(dir, { recursive: true, force: true }))

  assert.equal(result.status, 0, result.stderr)
  assert.deepEqual(readdirSync(backupDir).sort(), ['linknest-last-good.dump'])
  assert.equal(readFileSync(join(backupDir, 'linknest-last-good.dump'), 'utf8'), 'last-good')
})

test('successful backup removes expired dumps after publishing a new one', (t) => {
  const { dir, backupDir, result } = runBackup()
  t.after(() => rmSync(dir, { recursive: true, force: true }))
  const old = join(backupDir, 'linknest-expired.dump')
  writeFileSync(old, 'expired', { mode: 0o600 })
  const expired = new Date(Date.now() - 16 * 24 * 60 * 60 * 1000)
  utimesSync(old, expired, expired)
  // runBackup has already executed once. Execute the extracted function again with the old file present.
  const command = backupFunction.replaceAll('/backups', backupDir)
  const cleanup = spawnSync('/bin/sh', ['-c', `umask 077\n${command}\nbackup_once`], { encoding: 'utf8', env: { ...process.env, PATH: `${join(dir, 'bin')}:${process.env.PATH}` } })
  assert.equal(result.status, 0, result.stderr)
  assert.equal(cleanup.status, 0, cleanup.stderr)
  assert.equal(readdirSync(backupDir).includes('linknest-expired.dump'), false)
})

test('upgrade starts a stopped existing database and backs it up before pulling the new service', (t) => {
  const { dir, installDir, log, result } = runInstall({ postgres: 'stopped' })
  t.after(() => rmSync(dir, { recursive: true, force: true }))

  assert.equal(result.status, 0, result.stderr)
  const calls = readFileSync(log, 'utf8')
  assert.ok(calls.indexOf('compose up -d postgres') >= 0, calls)
  assert.ok(calls.indexOf('pg_dump') > calls.indexOf('compose up -d postgres'), calls)
  assert.ok(calls.indexOf('pg_dump') < calls.indexOf('compose pull'), calls)
  assert.equal(statSync(join(installDir, 'backups')).mode & 0o777, 0o700)
  assert.equal(statSync(join(installDir, 'config.yaml')).mode & 0o777, 0o644)
  assert.equal(statSync(join(installDir, 'Caddyfile')).mode & 0o777, 0o644)
  assert.equal(statSync(join(installDir, '.env')).mode & 0o777, 0o600)
  const backup = readdirSync(join(installDir, 'backups')).find((name) => name.endsWith('.dump'))
  assert.ok(backup)
  assert.equal(statSync(join(installDir, 'backups', backup)).mode & 0o777, 0o600)
})

test('new install leaves container-readable config files and private env/backups', (t) => {
  const { dir, installDir, log, result } = runInstall({ firstInstall: true, noStart: true })
  t.after(() => rmSync(dir, { recursive: true, force: true }))

  assert.equal(result.status, 0, result.stdout + result.stderr)
  assert.equal(statSync(join(installDir, 'config.yaml')).mode & 0o777, 0o644)
  assert.equal(statSync(join(installDir, 'Caddyfile')).mode & 0o777, 0o644)
  assert.equal(statSync(join(installDir, '.env')).mode & 0o777, 0o600)
  assert.equal(statSync(join(installDir, 'backups')).mode & 0o777, 0o700)
  assert.match(result.stderr, /同机其他用户可读取数据库密码和 secret_key/)
})

test('failed upgrade backup leaves partial output out of the backup directory and aborts upgrade', (t) => {
  const { dir, installDir, log, result } = runInstall({ postgres: 'running', failDump: true })
  t.after(() => rmSync(dir, { recursive: true, force: true }))

  assert.notEqual(result.status, 0)
  assert.equal(readdirSync(join(installDir, 'backups')).length, 0)
  const calls = readFileSync(log, 'utf8')
  assert.equal(calls.includes('compose pull'), false, calls)
  assert.equal(calls.includes('compose up -d --remove-orphans'), false, calls)
})

test('upgrade stops before backup when PostgreSQL cannot be started or found', (t) => {
  for (const options of [{ startFails: true }, { noPostgresID: true }]) {
    const { dir, installDir, log, result } = runInstall({ postgres: 'stopped', ...options })
    t.after(() => rmSync(dir, { recursive: true, force: true }))
    assert.notEqual(result.status, 0)
    assert.equal(readdirSync(join(installDir, 'backups')).length, 0)
    assert.equal(readFileSync(log, 'utf8').includes('pg_dump'), false)
  }
})

test('upgrade stops before backup if PostgreSQL does not become healthy', (t) => {
  const { dir, installDir, log, result } = runInstall({ postgres: 'stopped', unhealthyPostgres: true })
  t.after(() => rmSync(dir, { recursive: true, force: true }))
  assert.notEqual(result.status, 0)
  assert.equal(readdirSync(join(installDir, 'backups')).length, 0)
  assert.equal(readFileSync(log, 'utf8').includes('pg_dump'), false)
})

test('upgrade rejects an empty database dump', (t) => {
  const { dir, installDir, log, result } = runInstall({ postgres: 'running', emptyDump: true })
  t.after(() => rmSync(dir, { recursive: true, force: true }))
  assert.notEqual(result.status, 0)
  assert.deepEqual(readdirSync(join(installDir, 'backups')), [])
  assert.equal(readFileSync(log, 'utf8').includes('compose pull'), false)
})

test('upgrade removes a temporary dump when it cannot publish the backup', (t) => {
  const { dir, installDir, log, result } = runInstall({ postgres: 'running', failPublish: true })
  t.after(() => rmSync(dir, { recursive: true, force: true }))
  assert.notEqual(result.status, 0)
  assert.deepEqual(readdirSync(join(installDir, 'backups')), [])
  assert.equal(readFileSync(log, 'utf8').includes('compose pull'), false)
})

function runInstall({ postgres, firstInstall = false, noStart = false, failDump = false, emptyDump = false, startFails = false, noPostgresID = false, unhealthyPostgres = false, failPublish = false }) {
  const dir = mkdtempSync(join(tmpdir(), 'linknest-install-test-'))
  const installDir = join(dir, 'install')
  const sourceDir = join(dir, 'source')
  const bin = join(dir, 'bin')
  const log = join(dir, 'docker.log')
  mkdirSync(installDir)
  mkdirSync(sourceDir)
  mkdirSync(bin)
  for (const name of ['docker-compose.yaml', 'Caddyfile', 'config.example.yaml']) {
    writeFileSync(join(sourceDir, name), readFileSync(join(root, 'deploy', name)))
  }
  mkdirSync(join(installDir, 'pgdata'))
  mkdirSync(join(installDir, 'backups'))
  mkdirSync(join(installDir, 'caddy-data'))
  if (!firstInstall) {
    writeFileSync(join(installDir, 'pgdata', 'PG_VERSION'), '16\n')
    writeFileSync(join(installDir, '.env'), 'LINKNEST_VERSION=v-test\nLINKNEST_API_HOST=api.test\nLINKNEST_ADMIN_HOST=admin.test\nLINKNEST_PORTAL_HOST=portal.test\nPOSTGRES_PASSWORD=secret\n', { mode: 0o600 })
    writeFileSync(join(installDir, 'config.yaml'), 'public_url: "https://api.test"\nadmin_url: "https://admin.test"\nportal_url: "https://portal.test"\n', { mode: 0o600 })
    writeFileSync(join(installDir, 'Caddyfile'), 'old caddy config\n', { mode: 0o600 })
  }
  writeFileSync(join(bin, 'docker'), `#!/bin/sh
printf '%s\\n' "$*" >> "$TEST_DOCKER_LOG"
case "$*" in
  info|"compose version") exit 0 ;;
  "compose ps -q postgres") if [ "$TEST_NO_POSTGRES_ID" != 1 ] && { [ "$TEST_POSTGRES" = running ] || grep -q 'compose up -d postgres' "$TEST_DOCKER_LOG"; }; then printf 'postgres-id\\n'; fi; exit 0 ;;
  "compose ps -aq postgres") printf 'postgres-id\\n'; exit 0 ;;
  "compose up -d postgres") [ "$TEST_START_FAIL" != 1 ] ;;
  "compose exec -T postgres pg_dump"*) [ "$TEST_EMPTY_DUMP" = 1 ] || printf 'partial archive\\n'; [ "$TEST_FAIL_DUMP" != 1 ] ;;
  "compose pull") exit 0 ;;
  "compose up -d --remove-orphans") exit 0 ;;
  "compose ps -q server") printf 'server-id\\n'; exit 0 ;;
  "inspect -f "*) if [ "$TEST_UNHEALTHY_POSTGRES" = 1 ] && echo "$*" | grep -q postgres-id; then printf 'starting\\n'; else printf 'healthy\\n'; fi; exit 0 ;;
  "compose exec -T server linknest-server version") printf 'v-test\\n'; exit 0 ;;
  *) exit 0 ;;
esac
`, { mode: 0o755 })
  writeFileSync(join(bin, 'sleep'), '#!/bin/sh\nexit 0\n', { mode: 0o755 })
  writeFileSync(join(bin, 'chmod'), `#!/bin/sh
case "$*" in *pre-upgrade*.tmp*) [ "$TEST_FAIL_PUBLISH" != 1 ] || exit 1 ;; esac
exec /bin/chmod "$@"
`, { mode: 0o755 })
  const args = [join(root, 'deploy/install.sh'), '--dir', installDir, '--from-dir', sourceDir, '--no-install-docker', '--version', 'v-test']
  if (firstInstall) args.push('--host', 'panel.test', '--admin-path', 'admin-random')
  if (noStart) args.push('--no-start')
  const result = spawnSync('/bin/bash', args, {
    encoding: 'utf8',
    env: {
      ...process.env,
      PATH: `${bin}:${process.env.PATH}`,
      TEST_DOCKER_LOG: log,
      TEST_POSTGRES: postgres,
      TEST_FAIL_DUMP: failDump ? '1' : '0',
      TEST_EMPTY_DUMP: emptyDump ? '1' : '0',
      TEST_START_FAIL: startFails ? '1' : '0',
      TEST_NO_POSTGRES_ID: noPostgresID ? '1' : '0',
      TEST_UNHEALTHY_POSTGRES: unhealthyPostgres ? '1' : '0',
      TEST_FAIL_PUBLISH: failPublish ? '1' : '0',
    },
    timeout: 20_000,
  })
  return { dir, installDir, log, result }
}

test('Makefile installs the lnest alias alongside a command-line GOBIN override', (t) => {
  const dir = mkdtempSync(join(tmpdir(), 'linknest-gobin-test-'))
  t.after(() => rmSync(dir, { recursive: true, force: true }))
  const bin = join(dir, 'bin')
  const fakeGo = join(dir, 'go')
  mkdirSync(bin)
  writeFileSync(fakeGo, `#!/bin/sh
if [ "$1" = install ]; then
  [ "$FAKE_GO_FAIL" != 1 ] || exit 10
  target="$GOBIN"
  [ -n "$target" ] || target="$FAKE_GOPATH/bin"
  mkdir -p "$target"
  printf '#!/bin/sh\\nexit 0\\n' > "$target/linknest"
  chmod 755 "$target/linknest"
  exit 0
fi
if [ "$1" = env ] && [ "$2" = GOBIN ]; then printf '%s\\n' "$GOBIN"; exit 0; fi
if [ "$1" = env ] && [ "$2" = GOPATH ]; then printf '%s\\n' '${dir}/gopath'; exit 0; fi
exit 12
`, { mode: 0o755 })
  const makefile = readFileSync(join(root, 'Makefile'), 'utf8')
  const target = makefile.match(/^install-cli:\n((?:\t[^\n]*\n)+)/m)?.[1]
  assert.ok(target, 'Makefile must define an install-cli recipe')
  const recipe = target
    .split('\n')
    .filter(Boolean)
    .map((line) => line.replace(/^\t/, ''))
    .join('\n')
    .replaceAll('$(GOBIN)', bin)
    .replaceAll('$$', '$')
  const result = spawnSync('/bin/sh', ['-c', recipe], { cwd: root, encoding: 'utf8', env: { ...process.env, PATH: `${dir}:${process.env.PATH}`, FAKE_GOPATH: join(dir, 'gopath') } })
  assert.equal(result.status, 0, result.stdout + result.stderr)
  assert.equal(statSync(join(bin, 'linknest')).isFile(), true)
  assert.equal(lstatSync(join(bin, 'lnest')).isSymbolicLink(), true)

  const oldTarget = join(dir, 'old-linknest')
  writeFileSync(oldTarget, '#!/bin/sh\nexit 0\n', { mode: 0o755 })
  rmSync(join(bin, 'lnest'))
  const symlink = spawnSync('/bin/ln', ['-s', oldTarget, join(bin, 'lnest')], { encoding: 'utf8' })
  assert.equal(symlink.status, 0, symlink.stderr)
  const failed = spawnSync('/bin/sh', ['-c', recipe], {
    cwd: root,
    encoding: 'utf8',
    env: { ...process.env, PATH: `${dir}:${process.env.PATH}`, FAKE_GOPATH: join(dir, 'gopath'), FAKE_GO_FAIL: '1' },
  })
  assert.notEqual(failed.status, 0)
  assert.equal(readlinkSync(join(bin, 'lnest')), oldTarget, 'failed go install must leave the previous lnest alias unchanged')
})

test('Makefile uses GOPATH bin when GOBIN is unset', (t) => {
  const dir = mkdtempSync(join(tmpdir(), 'linknest-gopath-test-'))
  t.after(() => rmSync(dir, { recursive: true, force: true }))
  const gopath = join(dir, 'gopath')
  const bin = join(dir, 'go-bin')
  const fakeGo = join(dir, 'go')
  writeFileSync(fakeGo, `#!/bin/sh
if [ "$1" = install ]; then
  target="$GOBIN"
  [ -n "$target" ] || target="$FAKE_GOPATH/bin"
  mkdir -p "$target"
  printf '#!/bin/sh\\nexit 0\\n' > "$target/linknest"
  chmod 755 "$target/linknest"
  exit 0
fi
if [ "$1" = env ] && [ "$2" = GOBIN ]; then printf '%s\\n' "$GOBIN"; exit 0; fi
if [ "$1" = env ] && [ "$2" = GOPATH ]; then printf '%s\\n' "$FAKE_GOPATH"; exit 0; fi
exit 12
`, { mode: 0o755 })
  const makefile = readFileSync(join(root, 'Makefile'), 'utf8')
  const target = makefile.match(/^install-cli:\n((?:\t[^\n]*\n)+)/m)?.[1]
  assert.ok(target)
  const recipe = target.split('\n').filter(Boolean).map((line) => line.replace(/^\t/, '')).join('\n').replaceAll('$(GOBIN)', '').replaceAll('$$', '$')
  const result = spawnSync('/bin/sh', ['-c', recipe], { cwd: root, encoding: 'utf8', env: { ...process.env, PATH: `${dir}:${process.env.PATH}`, FAKE_GOPATH: gopath } })
  assert.equal(result.status, 0, result.stdout + result.stderr)
  assert.equal(statSync(join(gopath, 'bin', 'linknest')).isFile(), true)
  assert.equal(lstatSync(join(gopath, 'bin', 'lnest')).isSymbolicLink(), true)
  assert.notEqual(bin, join(gopath, 'bin'))
})

test('Makefile puts the lnest alias in the first GOPATH when multiple paths are configured', (t) => {
  const dir = mkdtempSync(join(tmpdir(), 'linknest-gopath-list-test-'))
  t.after(() => rmSync(dir, { recursive: true, force: true }))
  const first = join(dir, 'first')
  const second = join(dir, 'second')
  const fakeGo = join(dir, 'go')
  writeFileSync(fakeGo, `#!/bin/sh
if [ "$1" = install ]; then
  mkdir -p '${first}/bin'
  printf '#!/bin/sh\\nexit 0\\n' > '${first}/bin/linknest'
  exit 0
fi
if [ "$1" = env ] && [ "$2" = GOBIN ]; then printf '\\n'; exit 0; fi
if [ "$1" = env ] && [ "$2" = GOPATH ]; then printf '%s:%s\\n' '${first}' '${second}'; exit 0; fi
exit 12
`, { mode: 0o755 })
  const makefile = readFileSync(join(root, 'Makefile'), 'utf8')
  const target = makefile.match(/^install-cli:\n((?:\t[^\n]*\n)+)/m)?.[1]
  assert.ok(target)
  const recipe = target.split('\n').filter(Boolean).map((line) => line.replace(/^\t/, '')).join('\n').replaceAll('$(GOBIN)', '').replaceAll('$$', '$')
  const result = spawnSync('/bin/sh', ['-c', recipe], { cwd: root, encoding: 'utf8', env: { ...process.env, PATH: `${dir}:${process.env.PATH}` } })
  assert.equal(result.status, 0, result.stdout + result.stderr)
  assert.equal(lstatSync(join(first, 'bin', 'lnest')).isSymbolicLink(), true)
  assert.equal(readlinkSync(join(first, 'bin', 'lnest')), 'linknest')
})

import { expect, mock, test } from 'claude-code/testing'
import type { On } from 'claude-code'
import type { Engine } from 'claude-code/testing'

import { words } from '../hooks/words'

// The band as Claude Desktop draws it, over a computer where claude-switcher answers as told.

const NOW = Date.parse('2026-10-20T12:00:00Z')
const HOME = 'C:\\Users\\me'
const INSTALLED = `${HOME}\\AppData\\Local\\Programs\\claude-switcher\\claude-switcher.exe`
const ACCOUNT = 'aaaaaaaa-aaaa-aaaa-aaaa-aaaaaaaaaaaa'
const DESKTOP: Record<string, string> = {
  USERPROFILE: HOME,
  LOCALAPPDATA: `${HOME}\\AppData\\Local`,
  CLAUDE_CODE_ENTRYPOINT: 'claude-desktop',
  CLAUDE_CODE_ACCOUNT_UUID: ACCOUNT,
}
const work = {
  name: 'work',
  current: true,
  left: '18% left · 54% this week',
  limits: [
    { kind: 'five_hour', used: 82 },
    { kind: 'seven_day', used: 46 },
  ],
}
const personal = { name: 'personal', current: false, left: '91% left · 76% this week', limits: [] }

type Host = {
  env?: Record<string, string>
  profiles?: object[]
  /** `lastBackgroundSwitch`, as it stands when asked. */
  last?: () => object | undefined
  /** Where claude-switcher is. */
  at?: string[]
  /** What it says when it refuses a switch. */
  refuses?: string
  store?: Record<string, unknown>
}

/** A session that began on such a computer; what ran and what was said, as it goes on. */
async function begin($: Engine, on: On, { env = DESKTOP, profiles = [work, personal], last, at = [INSTALLED], refuses, store = {} }: Host = {}) {
  const clock = mock.clock(on, { now: NOW })
  const runs: { argv: string[]; cwd?: string }[] = []
  const toasts: string[] = []
  const stored = new Map(Object.entries(store))
  on('env.get', (_$, e) => ({ value: env[e.name] }))
  on('store.get', (_$, e) => ({ value: stored.get(e.key) }))
  on('store.set', (_$, e) => {
    stored.set(e.key, e.value)
    return { value: undefined }
  })
  on('ui.toast', (_$, e) => {
    toasts.push(e.text ?? '')
    return { value: undefined }
  })
  on('session.start', (_$, e) => ({ cwd: e.cwd }))
  on('session.id', () => ({ value: 'the-session' }))
  on('session.measure', (_$, e) => ({ changed: e.changed }))
  on('process.run', (_$, e) => {
    const [program = '', ...argv] = e.argv
    if (!at.includes(program)) {
      return { deny: `${program}: not found` }
    }
    const said = { exitCode: 0, stdout: '', stderr: '', isStdoutTruncated: false, isStderrTruncated: false }
    if (argv[0] === 'version') {
      return { value: said }
    }
    runs.push({ argv, cwd: e.init?.cwd })
    if (argv[0] === 'list') {
      return { value: { ...said, stdout: JSON.stringify({ profiles, lastBackgroundSwitch: last?.() }) } }
    }
    return { value: argv[0] === 'switch' && refuses ? { ...said, exitCode: 3, stderr: `✗ ${refuses}\n` } : said }
  })
  await $.session.start({ cwd: 'C:\\project', surface: 'desktop', isInteractive: true })
  await clock.settle()
  return { clock, runs, toasts, stored }
}

const band = ($: Engine, props: object = {}, surface: 'desktop' | 'terminal' = 'desktop') =>
  $.ui.mount({
    plugin: 'switch-account',
    surface,
    component: 'AbovePrompt',
    props: { hasSurvey: false, isCollapsed: false, isWorking: false, maxRows: 5, bodyColumns: 140, scroll: { offset: 0, bodyRows: 40 }, view: {}, ...props },
  })
const press = ($: Engine, key: string) => $.ui.press({ plugin: 'switch-account', key })
const pick = ($: Engine, value: string) => $.ui.select({ plugin: 'switch-account', key: 'account', value })

test('shows what is left of the account in use, and of the others in the picker', async ($, on) => {
  await begin($, on)
  const ui = await band($)
  expect(await ui.find({ type: 'Text', text: '18% now' })).toBeDefined()
  expect(await ui.find({ type: 'Text', text: '54% this week' })).toBeDefined()
  expect((await ui.find({ key: 'account' }))?.props).toMatchObject({
    value: 'work',
    options: [
      { value: 'work', label: 'work' },
      { value: 'personal', label: 'personal · 91% left · 76% this week' },
    ],
  })
})

test('asks before it switches, and takes the chat along', async ($, on) => {
  const { runs } = await begin($, on)
  await band($)
  await pick($, 'personal')
  expect(await (await band($)).find({ type: 'Text', text: 'Switch to personal?' })).toBeDefined()
  expect(runs.filter(run => run.argv[0] === 'switch')).toHaveLength(0)

  await press($, 'switch')
  expect(runs.find(run => run.argv[0] === 'switch')?.argv).toEqual(['switch', 'personal', '--background', '--json', '--bring', 'the-session'])
  expect(await (await band($)).find({ type: 'Text', text: words.going('personal') })).toBeDefined()
})

test('leaves the chat here when asked to, the next time too', async ($, on) => {
  const { runs, stored } = await begin($, on)
  await band($)
  await pick($, 'personal')
  await band($)
  await press($, 'bring')
  await band($)
  await press($, 'switch')
  expect(runs.find(run => run.argv[0] === 'switch')?.argv).toEqual(['switch', 'personal', '--background', '--json'])
  expect(stored.get('bring')).toBe(false)
})

test('Cancel puts the picker back on the account in use', async ($, on) => {
  const { runs } = await begin($, on)
  await band($)
  await pick($, 'personal')
  await band($)
  await press($, 'cancel')
  expect((await (await band($)).find({ key: 'account' }))?.props.value).toBe('work')
  expect(runs.filter(run => run.argv[0] === 'switch')).toHaveLength(0)
})

test('says that Claude is still answering', async ($, on) => {
  await begin($, on)
  await band($)
  await pick($, 'personal')
  expect(await (await band($, { isWorking: true })).find({ type: 'Text', text: words.askWorking[0] })).toBeDefined()
})

test('says why claude-switcher refused', async ($, on) => {
  await begin($, on, { refuses: 'Desktop is signed in to another account.' })
  await band($)
  await pick($, 'personal')
  await band($)
  await press($, 'switch')
  expect(await (await band($)).find({ text: words.failed('personal', 'Desktop is signed in to another account.') })).toBeDefined()
  await press($, 'dismiss')
  expect(await (await band($)).find({ key: 'account' })).toBeDefined()
})

test('says why Claude did not close', async ($, on) => {
  let last: object | undefined
  const { clock } = await begin($, on, { last: () => last })
  await band($)
  await pick($, 'personal')
  await band($)
  last = { to: 'personal', state: 'running', at: new Date(NOW).toISOString() }
  await press($, 'switch')
  last = { to: 'personal', state: 'failed', error: 'Claude Desktop is open.', at: new Date(NOW).toISOString() }
  await clock.advance(2_000)
  expect(await (await band($)).find({ text: words.failed('personal', 'Claude Desktop is open.') })).toBeDefined()
})

test('tells once, after the switch, where you are', async ($, on) => {
  const last = () => ({ to: 'work', state: 'done', at: new Date(NOW - 20_000).toISOString() })
  const { toasts, stored } = await begin($, on, { last })
  expect(toasts).toEqual([words.arrived('work')])
  expect(stored.get('told')).toBe(last().at)
})

test('says nothing of a switch it told of, or of an old one', async ($, on) => {
  const { toasts } = await begin($, on, { last: () => ({ to: 'work', state: 'done', at: new Date(NOW - 3_600_000).toISOString() }) })
  expect(toasts).toHaveLength(0)
})

test('hands over the limits, and never runs in the project', async ($, on) => {
  const { clock, runs } = await begin($, on)
  const rateLimits = [{ kind: 'five_hour', percentUsed: 23.5, resetsAt: '2026-10-20T13:42:00Z' }]
  for (let i = 0; i < 2; i++) {
    await $.session.measure({ context: { window: 1_000_000 }, rateLimits, changed: ['rateLimits'] })
    await clock.settle()
  }
  const handed = runs.filter(run => run.argv[0] === '_limits')
  expect(handed).toHaveLength(1)
  expect(handed[0]?.argv.slice(1)).toEqual([ACCOUNT, '[{"kind":"five_hour","used":23.5,"resets":"2026-10-20T13:42:00Z"}]'])
  expect(runs.every(run => run.cwd === HOME)).toBe(true)
})

test('finds claude-switcher on the PATH too', async ($, on) => {
  await begin($, on, { at: ['claude-switcher'] })
  expect(await (await band($)).find({ key: 'account' })).toBeDefined()
})

test('says where to get claude-switcher', async ($, on) => {
  await begin($, on, { at: [] })
  expect(await (await band($)).find({ type: 'Text', text: words.missing })).toBeDefined()
})

test('asks for an update of one that cannot switch from here', async ($, on) => {
  await begin($, on, { profiles: [{ name: 'work', current: true }] })
  expect(await (await band($)).find({ type: 'Text', text: words.old })).toBeDefined()
})

test('/switch lists the accounts and asks to go to one', async ($, on) => {
  await begin($, on)
  const say = async (args: string) =>
    (await $.command.run({ command: 'switch', args, origin: { kind: 'composer' }, presentation: { isFullscreen: false, columns: 100 } })).text
  expect(await say('')).toBe('● work · 18% left · 54% this week\n○ personal · 91% left · 76% this week')
  expect(await say('nobody')).toContain(words.unknown('nobody'))
  expect(await say('work')).toBe(words.already('work'))
  expect(await say('Personal')).toBe(words.confirm('personal'))
  expect(await (await band($)).find({ key: 'switch' })).toBeDefined()
})

test('does nothing outside Claude Desktop', async ($, on) => {
  const { runs } = await begin($, on, { env: { ...DESKTOP, CLAUDE_CODE_ENTRYPOINT: 'cli' } })
  expect(runs).toHaveLength(0)
  expect(await (await band($, {}, 'terminal')).find({ key: 'account' })).toBeUndefined()
})

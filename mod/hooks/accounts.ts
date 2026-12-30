import type { EngineInterface, SessionRateLimit } from 'claude-code'

// What claude-switcher knows and does, through its command line.

export type Limit = { kind: string; used: number; resets?: string }
export type Account = {
  name: string
  current: boolean
  /** What is left of its limits in words: "18% left · 54% this week"; empty when never seen. */
  left: string
  limits: Limit[]
}
/** The last switch asked for here. It outlives the Claude it was asked in, so the next one tells how it went. */
export type LastSwitch = { to: string; state: 'starting' | 'running' | 'done' | 'failed'; error?: string; at: string }

export type Accounts =
  | { kind: 'loading' }
  | { kind: 'missing' } // claude-switcher is not on this computer
  | { kind: 'old' } // it is, from before it could switch from here
  | { kind: 'ready'; list: Account[]; last?: LastSwitch }

let known: Accounts = { kind: 'loading' }
export const accounts = () => known

const NAME = 'claude-switcher'
let program: { path: string; cwd?: string } | undefined

/** Runs claude-switcher. Undefined when it is not installed. */
async function run($: EngineInterface, args: string[]) {
  const home = (await $.env.get('USERPROFILE')) ?? (await $.env.get('HOME'))
  const local = await $.env.get('LOCALAPPDATA')
  // Where its installers put it comes first, then the PATH. Windows looks for a bare name in the
  // working folder before the PATH, so that is never the project: anything could lie there.
  const places = [local ? `${local}\\Programs\\${NAME}\\${NAME}.exe` : `${home}/.local/bin/${NAME}`, NAME]
  for (const path of program ? [] : places) {
    try {
      const { exitCode } = await $.process.run([path, 'version', '--short'], { cwd: home, timeoutMs: 10_000 })
      if (exitCode === 0) {
        program = { path, cwd: home }
        break
      }
    } catch {
      // Not there.
    }
  }
  return program && $.process.run([program.path, ...args], { cwd: program.cwd, timeoutMs: 30_000 })
}

/** Reads the accounts anew and redraws. */
export async function refresh($: EngineInterface): Promise<Accounts> {
  try {
    const done = await run($, ['list', '--json'])
    known = done ? read(done.stdout) : { kind: 'missing' }
  } catch (error) {
    $.ui.log(`reading the accounts: ${String(error)}`, { to: 'debug' })
  }
  $.ui.invalidate('ui.render')
  return known
}

function read(json: string): Accounts {
  const { profiles, lastBackgroundSwitch } = JSON.parse(json) as { profiles: Account[]; lastBackgroundSwitch?: LastSwitch }
  return profiles.some(one => one.left === undefined) ? { kind: 'old' } : { kind: 'ready', list: profiles, last: lastBackgroundSwitch }
}

/**
 * Asks claude-switcher to switch to `name` once Claude has closed, and to take chat `session` along.
 * Answers why not, when it refuses.
 */
export async function switchTo($: EngineInterface, name: string, session?: string): Promise<string | undefined> {
  try {
    const done = await run($, ['switch', name, '--background', '--json', ...(session ? ['--bring', session] : [])])
    return done?.exitCode === 0 ? undefined : (done?.stderr ?? '').replace(/^\W+/, '').trim() || `${NAME} did not answer`
  } catch (error) {
    return String(error)
  }
}

let recorded = ''

/** Hands claude-switcher the limits of the account in use, so they still show when another one is. */
export async function recordLimits($: EngineInterface, limits: readonly SessionRateLimit[]) {
  const account = await $.env.get('CLAUDE_CODE_ACCOUNT_UUID')
  const now = JSON.stringify(limits.map(one => ({ kind: one.kind, used: one.percentUsed, resets: one.resetsAt })))
  if (!account || !limits.length || now === recorded) {
    return
  }
  recorded = now
  try {
    await run($, ['_limits', account, now])
    await refresh($)
  } catch (error) {
    $.ui.log(`recording the limits: ${String(error)}`, { to: 'debug' })
  }
}

import type { Elements, EngineInterface, RenderElement } from 'claude-code'

import { accounts, refresh, switchTo } from './accounts'
import type { Account, Accounts, Limit } from './accounts'
import { words } from './words'

// The line above the prompt: what is left of the account in use, and the accounts to switch to.

type Desktop = Elements['desktop']
type Site = { surface: 'desktop'; component: 'AbovePrompt'; props: { isWorking: boolean; bodyColumns: number } }

type Mode =
  | { kind: 'idle' }
  | { kind: 'ask'; to: string }
  | { kind: 'going'; to: string }
  | { kind: 'note'; text: string }

let mode: Mode = { kind: 'idle' }
let bring = true
// The picker keeps showing what was picked until it is drawn as another one.
let picker = 0

function become($: EngineInterface, next: Mode) {
  mode = next
  $.ui.invalidate('ui.render')
}

// --- What happens --------------------------------------------------------------------------

const FRESH_MS = 5 * 60_000
const LOOK_AGAIN_MS = 2_000
const LONGEST_SWITCH_MS = 2 * 60_000

/** A session begins: reads the accounts and, right after a switch, tells how it went. */
export async function start($: EngineInterface) {
  try {
    await $.command.register({ name: 'switch', description: words.command, argumentHint: words.commandHint, immediate: true })
  } catch (error) {
    $.ui.log(`registering /switch: ${String(error)}`, { to: 'debug' })
  }
  bring = (await $.store.get('bring')) !== false
  $.clock.every(FRESH_MS, () => void refresh($)) // a limit that filled up again shows

  const now = await refresh($)
  const last = now.kind === 'ready' ? now.last : undefined
  if (!last || (await $.clock.now()) - Date.parse(last.at) > FRESH_MS || (await $.store.get('told')) === last.at) {
    return
  }
  if (last.state === 'done' || last.state === 'failed') {
    await $.store.set('told', last.at)
    $.ui.toast(last.state === 'done' ? words.arrived(last.to) : words.failed(last.to, last.error ?? ''))
  }
}

function pick($: EngineInterface, name: string) {
  picker += 1
  become($, { kind: 'ask', to: name })
}

async function go($: EngineInterface, to: string) {
  become($, { kind: 'going', to })
  const refused = await switchTo($, to, bring ? await $.session.id() : undefined)
  if (refused) {
    return become($, { kind: 'note', text: words.failed(to, refused) })
  }
  await watch($, to, await $.clock.now())
}

/** Claude closes any moment. When it does not, the switch says why. */
async function watch($: EngineInterface, to: string, since: number) {
  const now = await refresh($)
  const last = now.kind === 'ready' ? now.last : undefined
  if (last?.state === 'failed') {
    await $.store.set('told', last.at)
    return become($, { kind: 'note', text: words.failed(to, last.error ?? '') })
  }
  if (last?.state === 'done' || (await $.clock.now()) - since > LONGEST_SWITCH_MS) {
    return become($, { kind: 'idle' })
  }
  $.clock.after(LOOK_AGAIN_MS, () => void watch($, to, since))
}

async function toggleBring($: EngineInterface) {
  bring = !bring
  $.ui.invalidate('ui.render')
  await $.store.set('bring', bring)
}

/** `/switch` lists the accounts, `/switch work` asks to go there. */
export function switchCommand($: EngineInterface, args: string): string {
  const now = accounts()
  if (now.kind !== 'ready') {
    return now.kind === 'old' ? `${words.old} ${words.link}` : `${words.missing} ${words.link}`
  }
  const list = now.list.map(one => `${one.current ? '●' : '○'} ${label(one)}`).join('\n')
  const name = args.trim()
  if (!name) {
    return list
  }
  const found = now.list.find(one => one.name.toLowerCase() === name.toLowerCase())
  if (!found) {
    return `${words.unknown(name)}\n${list}`
  }
  if (found.current) {
    return words.already(found.name)
  }
  pick($, found.name)
  return words.confirm(found.name)
}

// --- What shows ----------------------------------------------------------------------------

// Pressing a Button focuses it, and the focus draws the band again: were that a new tree, the
// press would be lost with the old one (anthropics/claude-code#99395). The same picture is the same tree.
let drawn: { from: string; tree: RenderElement } | undefined

/** The band, or undefined when there is nothing to show. */
export function drawBand($: EngineInterface, e: Site): RenderElement | undefined {
  const now = accounts()
  if (now.kind === 'loading') {
    return undefined
  }
  const { isWorking, bodyColumns } = e.props
  const from = JSON.stringify([now, mode, bring, picker, isWorking, bodyColumns < NARROW])
  if (drawn?.from !== from) {
    drawn = { from, tree: band($, $.ui.resolve(e), now, isWorking, bodyColumns < NARROW) }
  }
  return drawn.tree
}

const NARROW = 72
const line = { justifyContent: 'space-between', alignItems: 'center', gap: 'md' } as const
const row = { alignItems: 'center', gap: 'sm', flexShrink: 0 } as const

function band($: EngineInterface, ui: Desktop, now: Exclude<Accounts, { kind: 'loading' }>, isWorking: boolean, isNarrow: boolean) {
  const { Box, Text, Link, Button } = ui
  if (now.kind !== 'ready') {
    return (
      <Box {...line}>
        <Text size="footnote" dimColor>{now.kind === 'old' ? words.old : words.missing}</Text>
        <Link href={words.link} label={now.kind === 'old' ? words.update : words.get} />
      </Box>
    )
  }
  switch (mode.kind) {
    case 'ask':
      return ask($, ui, mode.to, isWorking)
    case 'going':
      return <Text size="footnote" dimColor>{words.going(mode.to)}</Text>
    case 'note':
      return (
        <Box {...line}>
          <Text size="footnote" color="error">{mode.text}</Text>
          <Button key="dismiss" label={words.dismiss} dimColor onPress={() => become($, { kind: 'idle' })} />
        </Box>
      )
  }
  return figures($, ui, now.list, isNarrow)
}

function ask($: EngineInterface, ui: Desktop, to: string, isWorking: boolean) {
  const { Box, Text, Button } = ui
  const [before, after] = isWorking ? words.askWorking : words.ask
  return (
    <Box {...line}>
      <Text size="footnote">
        {before}
        <Text weight="semibold">{to}</Text>
        {after}
      </Text>
      <Box {...row}>
        <Button key="bring" label={`${bring ? '✓ ' : ''}${words.bring}`} dimColor={!bring} onPress={() => toggleBring($)} />
        <Button key="cancel" label={words.cancel} onPress={() => become($, { kind: 'idle' })} />
        <Button key="switch" variant="primary" label={words.switch} onPress={() => go($, to)} />
      </Box>
    </Box>
  )
}

function figures($: EngineInterface, ui: Desktop, list: Account[], isNarrow: boolean) {
  const { Box, Text, Select } = ui
  const current = list.find(one => one.current)
  return (
    <Box {...line}>
      <Box {...row} gap="md">
        {current && gauge(ui, current.limits, 'five_hour', words.now)}
        {current && !isNarrow && gauge(ui, current.limits, 'seven_day', words.week)}
      </Box>
      {list.some(one => !one.current) ? (
        <Box key={`picker-${picker}`} {...row}>
          <Select
            key="account"
            value={current?.name}
            options={list.map(one => ({ value: one.name, label: one.current ? one.name : label(one) }))}
            onSelect={name => name !== current?.name && pick($, name)}
          />
        </Box>
      ) : (
        <Text size="footnote" dimColor>{words.one}</Text>
      )}
    </Box>
  )
}

const label = (one: Account) => (one.left ? `${one.name} · ${one.left}` : one.name)

/** What is left of one limit: a ring and its percent. */
function gauge({ Box, Text, Svg }: Desktop, limits: readonly Limit[], kind: string, when: string) {
  const limit = limits.find(one => one.kind === kind)
  if (!limit) {
    return null
  }
  const left = Math.round(Math.min(100, Math.max(0, 100 - limit.used)))
  const figure = `${left}% ${when}`
  return (
    <Box key={kind} alignItems="center" gap="xs">
      <Svg source={ring(left)} alt={figure} width={16} height={16} />
      <Text size="footnote" tabular color={left < LOW ? 'error' : undefined}>{figure}</Text>
    </Box>
  )
}

// The same steps as in claude-switcher itself.
const LOW = 10
const SOME = 25

function ring(left: number) {
  const ink = left < LOW ? '#d9534f' : left < SOME ? '#d99a1b' : '#2a78d6'
  const circle = '<circle cx="8" cy="8" r="6" fill="none" stroke-width="3"'
  return (
    '<svg xmlns="http://www.w3.org/2000/svg" width="16" height="16" viewBox="0 0 16 16">' +
    `${circle} stroke="rgba(128,128,128,0.25)"/>` +
    (left > 0 ? `${circle} stroke="${ink}" stroke-linecap="round" pathLength="100" stroke-dasharray="${left} 100" transform="rotate(-90 8 8)"/>` : '') +
    '</svg>'
  )
}

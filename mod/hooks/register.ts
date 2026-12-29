import type { Register } from 'claude-code'

import { recordLimits } from './accounts'
import { drawBand, start, switchCommand } from './band'

// Switches the account of Claude Desktop from above the prompt. All the work is claude-switcher's,
// the program this mod comes with: the mod asks it for the accounts and tells it where to go.
// Outside Desktop it does nothing: Claude Code in a terminal has a sign-in of its own.

export const register: Register = on => {
  on('session.start', async ($, e, next) => {
    if ((await $.env.get('CLAUDE_CODE_ENTRYPOINT')) === 'claude-desktop') {
      void start($)
    }
    return next(e)
  })

  // Raised after each answer and whenever a limit moves.
  on('session.measure', async ($, e, next) => {
    if ((await $.env.get('CLAUDE_CODE_ENTRYPOINT')) === 'claude-desktop') {
      void recordLimits($, e.rateLimits)
    }
    return next(e)
  })

  on('ui.render', { component: 'AbovePrompt' }, ($, e, next) =>
    e.surface !== 'desktop' || e.props.hasSurvey ? next(e) : (drawBand($, e) ?? next(e)),
  )

  on('command.run', { command: 'switch' }, ($, e) => ({ text: switchCommand($, e.args) }))
}

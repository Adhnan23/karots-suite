import { screenVars } from '../screen/colours'
import { designFor } from '../screen/designs'
import type { Phase } from '../screen/state'
import type { Look } from '../screen/types'
import { SAMPLE_CASHIER, SAMPLE_PAID, SAMPLE_VIEW } from '../sample'

export type PreviewPhase = 'idle' | 'selling' | 'paid'

const phaseOf = (p: PreviewPhase): Phase =>
  p === 'selling' ? { kind: 'selling', view: SAMPLE_VIEW } : p === 'paid' ? { kind: 'paid', paid: SAMPLE_PAID, until: Infinity } : { kind: 'idle' }

/** The customer screen drawn small, as it really is (the same design components), with a sample sale. */
export function Preview({ look, phase, className }: { look: Look; phase: PreviewPhase; className?: string }) {
  const D = designFor(look.settings.design).Draw
  return (
    <div className={`@container relative aspect-video overflow-hidden rounded-[var(--radius-sm)] border border-border bg-[var(--cs-bg)] text-[var(--cs-text)] ${className ?? ''}`}
      style={screenVars(look.settings.colours)} aria-label={`Customer screen preview: ${phase}`}>
      <D look={look} phase={phaseOf(phase)} cashier={SAMPLE_CASHIER} />
    </div>
  )
}

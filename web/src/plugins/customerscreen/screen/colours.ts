/** The customer screen's colours: the admin's set (CSC-7) over the shop palette's tokens, as --cs-* variables
 *  the designs draw with. */
export const COLOUR_KEYS = ['bg', 'text', 'muted', 'panel', 'panelText', 'accent', 'accentText', 'save', 'highlight', 'strip', 'stripText'] as const
export type ColourKey = (typeof COLOUR_KEYS)[number]

export const PALETTE_DEFAULT: Record<ColourKey, string> = {
  bg: 'var(--background)', text: 'var(--foreground)', muted: 'var(--muted-foreground)',
  panel: 'var(--hero)', panelText: 'var(--hero-foreground)', accent: 'var(--brand)', accentText: 'var(--brand-foreground)', save: 'var(--success)',
  highlight: 'color-mix(in oklab, var(--brand) 18%, transparent)', strip: 'var(--hero)', stripText: 'var(--hero-foreground)',
}

export const COLOUR_LABELS: Record<ColourKey, string> = {
  bg: 'Background', text: 'Text', muted: 'Quiet text', panel: 'Panel', panelText: 'Panel text', accent: 'Accent', accentText: 'Text on accent',
  save: 'Savings', highlight: 'Item just added', strip: 'Advert strip', stripText: 'Advert strip text',
}

// The server's rule (api_admin.go colourValue): a hex or a colour function, nothing that loads or runs anything.
const COLOUR = /^(#[0-9a-fA-F]{3,8}|(rgb|rgba|hsl|hsla|oklch|oklab|lab|lch)\([0-9a-zA-Z.,%/ +-]{1,60}\))$/

export const isColour = (v: string) => COLOUR.test(v.trim())

export function screenVars(colours: Record<string, string>): Record<string, string> {
  const out: Record<string, string> = {}
  for (const k of COLOUR_KEYS) {
    const v = colours[k]?.trim()
    out[`--cs-${k}`] = v && isColour(v) ? v : PALETTE_DEFAULT[k]
  }
  return out
}

/** On a panel, text and quiet text follow the panel's own text colour (a dark panel in a light palette stays readable). */
export const ON_PANEL = '[--cs-text:var(--cs-panelText)] [--cs-muted:color-mix(in_oklab,var(--cs-panelText)_68%,transparent)]'

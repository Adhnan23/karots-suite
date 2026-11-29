import { slots } from '@/plugins/slots'
import { Fold } from './Fold'

/** Plugins' own Appearance sections (slots.appearanceSections), each in a fold. A section saves itself:
 * the page's Save sends only core's appearance. */
export function PluginSections() {
  return (
    <>
      {slots.appearanceSections.map(({ key, title, hint, Section }) => (
        <Fold key={key} title={title} hint={hint} remember={`appearance.x.${key}`}>
          <Section />
        </Fold>
      ))}
    </>
  )
}

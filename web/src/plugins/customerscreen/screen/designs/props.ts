import type { Phase } from '../state'
import type { Look } from '../types'

/** What every design draws from: the shop's look, what to show now and who is serving. */
export type DesignProps = { look: Look; phase: Phase; cashier: string }

import { createFileRoute } from '@tanstack/react-router'
import { WeighPage } from '@/features/weigh/WeighPage'

/** Weigh & print: full screen, outside the signed-in shells, its own sign-in (LBL-5). */
export const Route = createFileRoute('/weigh')({ component: WeighPage })

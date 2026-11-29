import { createFileRoute } from '@tanstack/react-router'
import { PrintingPage } from '@/features/settings/PrintingPage'

export const Route = createFileRoute('/_authed/admin/printing')({ component: PrintingPage })

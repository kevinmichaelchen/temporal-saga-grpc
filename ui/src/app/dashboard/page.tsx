import Link from 'next/link'
import { CreateWorkflowDialog } from '@/app/dashboard/create-workflow-dialog'

// `app/dashboard/page.tsx` is the UI for the `/dashboard` URL
export default function Page() {
  return (
    <div>
      <h1>Hello, Dashboard Page!</h1>
      <CreateWorkflowDialog />
      <div>
        <Link href="http://localhost:8233" target="_blank">
          Temporal UI
        </Link>
      </div>
    </div>
  )
}

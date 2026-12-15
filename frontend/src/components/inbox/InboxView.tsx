// Where the terminal agents waiting on the person are answered. A stub until agents are ported: nothing waits yet.
export function InboxView() {
  return (
    <div className="flex min-h-0 flex-1 flex-col px-6 pt-6 pb-6 text-xs text-fg">
      <p className="m-auto text-fg-faint">No terminal agent is waiting on you.</p>
    </div>
  )
}

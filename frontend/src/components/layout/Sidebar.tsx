const EXAMPLE_ITEMS = ['Overview', 'Notes', 'Settings']

export function Sidebar() {
  return (
    <nav className="w-60 rounded-sm bg-neutral-300 p-4 text-black">
      <h2 className="mb-4 font-display text-sm tracking-tight">brood</h2>
      <ul className="flex flex-col gap-2 text-sm">
        {EXAMPLE_ITEMS.map((item) => (
          <li key={item}>{item}</li>
        ))}
      </ul>
    </nav>
  )
}

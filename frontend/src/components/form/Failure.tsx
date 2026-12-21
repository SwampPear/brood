export function Failure({ message, className = '' }: { message: string | null; className?: string }) {
  return (
    message && (
      <p className={`m-0 text-danger ${className}`} role="alert">
        {message}
      </p>
    )
  )
}

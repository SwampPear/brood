// A passphrase from 16 random bytes, 128 bits, written as hex in groups of four so it can be read back.
export function passphraseOf(bytes: Uint8Array): string {
  const hex = Array.from(bytes, (byte) => byte.toString(16).padStart(2, '0')).join('')
  return hex.match(/.{1,4}/g)?.join('-') ?? ''
}

export const newPassphrase = () => passphraseOf(crypto.getRandomValues(new Uint8Array(16)))

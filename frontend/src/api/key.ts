/** A random name with 32 characters. Not crypto.randomUUID, which browsers only allow on localhost and with HTTPS. */
export function newKey(): string {
  return Array.from(crypto.getRandomValues(new Uint8Array(16)), (byte) => byte.toString(16).padStart(2, '0')).join('')
}

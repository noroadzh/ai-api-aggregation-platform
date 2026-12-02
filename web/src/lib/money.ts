/** Format API display_minor (fen/cent) or fall back to micro with half-up. */
export function formatMoney(
  currency: string,
  opts: { displayMinor?: number | null; amountMicro?: number | null },
): string {
  let minor = opts.displayMinor
  if (minor == null && opts.amountMicro != null) {
    const micro = opts.amountMicro
    minor = micro >= 0 ? Math.floor((micro + 5000) / 10000) : -Math.floor((-micro + 5000) / 10000)
  }
  if (minor == null) return `${currency} —`
  return `${currency} ${(minor / 100).toFixed(2)}`
}

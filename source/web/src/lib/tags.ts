/** Splits "AB12, CD34" into ["AB12", "CD34"] (trimmed, no empties). */
export function parseTags(v: string): string[] {
  return v
    .split(/[,;\s]+/)
    .map((t) => t.trim())
    .filter((t) => t !== '')
}

export function formatTags(tags: string[] | undefined): string {
  return (tags ?? []).join(', ')
}

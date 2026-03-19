export function normalizeUrl(url: string): string {
  try {
    let normalized = url.toLowerCase().trim();
    normalized = normalized.replace(/\/$/, '');
    normalized = normalized.replace(/^https?:\/\/(www\.)?/, '');
    return normalized;
  } catch (error) {
    return url.toLowerCase().trim();
  }
}

export function deduplicateContacts(contacts: Record<string, string>): Record<string, string> {
  const seen = new Set<string>();
  const deduplicated: Record<string, string> = {};
  
  for (const [key, value] of Object.entries(contacts)) {
    if (!value) continue;
    
    const normalized = normalizeUrl(value);
    
    if (!seen.has(normalized)) {
      seen.add(normalized);
      deduplicated[key] = value;
    }
  }
  
  return deduplicated;
}

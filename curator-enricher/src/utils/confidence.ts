function levenshteinDistance(str1: string, str2: string): number {
  const s1 = str1.toLowerCase();
  const s2 = str2.toLowerCase();
  
  const matrix: number[][] = [];
  
  for (let i = 0; i <= s2.length; i++) {
    matrix[i] = [i];
  }
  
  for (let j = 0; j <= s1.length; j++) {
    matrix[0][j] = j;
  }
  
  for (let i = 1; i <= s2.length; i++) {
    for (let j = 1; j <= s1.length; j++) {
      if (s2.charAt(i - 1) === s1.charAt(j - 1)) {
        matrix[i][j] = matrix[i - 1][j - 1];
      } else {
        matrix[i][j] = Math.min(
          matrix[i - 1][j - 1] + 1,
          matrix[i][j - 1] + 1,
          matrix[i - 1][j] + 1
        );
      }
    }
  }
  
  return matrix[s2.length][s1.length];
}

function similarityScore(str1: string, str2: string): number {
  const distance = levenshteinDistance(str1, str2);
  const maxLength = Math.max(str1.length, str2.length);
  return 1 - distance / maxLength;
}

export function calculateConfidence(
  curatorName: string,
  playlistName: string,
  foundText: string
): 'high' | 'medium' | 'low' {
  const nameLower = curatorName.toLowerCase();
  const textLower = foundText.toLowerCase();
  const playlistLower = playlistName.toLowerCase();
  
  if (textLower.includes(nameLower) && textLower.includes(playlistLower)) {
    return 'high';
  }
  
  if (textLower.includes(nameLower)) {
    return 'high';
  }
  
  const similarity = similarityScore(nameLower, textLower);
  if (similarity > 0.7) {
    return 'medium';
  }
  
  if (similarity > 0.4) {
    return 'low';
  }
  
  return 'low';
}

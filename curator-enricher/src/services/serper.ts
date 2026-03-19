import axios from 'axios';
import { config } from '../config.js';
import { SearchResult, SerperResponse } from '../types.js';
import { exponentialBackoff, sleep } from '../utils/delay.js';
import { PRIORITY_DOMAINS } from '../constants.js';

export async function searchWithSerper(query: string): Promise<SearchResult[]> {
  let attempt = 0;
  
  while (attempt < config.retryMax) {
    try {
      console.log(`🔍 Searching: "${query}"`);
      
      const response = await axios.post<SerperResponse>(
        'https://google.serper.dev/search',
        { q: query },
        {
          headers: {
            'X-API-KEY': config.serperApiKey,
            'Content-Type': 'application/json',
          },
          timeout: config.requestTimeoutMs,
        }
      );
      
      const results = response.data.organic || [];
      console.log(`   Found ${results.length} results`);
      
      return results;
    } catch (error: any) {
      attempt++;
      
      if (attempt >= config.retryMax) {
        console.error(`❌ Failed after ${config.retryMax} attempts:`, error.message);
        return [];
      }
      
      const delay = exponentialBackoff(attempt);
      console.log(`⚠️  Retry ${attempt}/${config.retryMax} after ${delay}ms...`);
      await sleep(delay);
    }
  }
  
  return [];
}

export function filterPriorityLinks(results: SearchResult[]): string[] {
  const priorityLinks: string[] = [];
  const otherLinks: string[] = [];
  
  for (const result of results) {
    const isPriority = PRIORITY_DOMAINS.some(domain => 
      result.link.toLowerCase().includes(domain)
    );
    
    if (isPriority) {
      priorityLinks.push(result.link);
    } else {
      otherLinks.push(result.link);
    }
  }
  
  return [...priorityLinks, ...otherLinks.slice(0, 3)];
}

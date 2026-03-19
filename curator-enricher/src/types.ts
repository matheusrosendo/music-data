export interface Curator {
  id: string;
  displayName: string;
  profileUrl: string;
  contactHints?: string[];
  instagram?: string;
  email?: string;
  twitter?: string;
  youtube?: string;
  linktree?: string;
  whatsapp?: string;
  website?: string;
  tiktok?: string;
}

export interface Playlist {
  id: string;
  name: string;
  description?: string;
  followerCount: number;
  trackCount?: number;
  lastUpdated?: string;
  spotifyUrl: string;
  curator: Curator;
  sampleTracks?: any[];
  enrichedWith?: string[];
}

export interface InputData {
  searchDate?: string;
  totalPlaylists: number;
  playlists: Playlist[];
}

export interface OutputData {
  searchDate?: string;
  totalPlaylists: number;
  playlists: Playlist[];
}

export interface EnrichmentResult {
  curatorId: string;
  contacts: Partial<Curator>;
  contactTypes: string[];
  confidence: 'high' | 'medium' | 'low';
  sources: string[];
}

export interface SearchResult {
  title: string;
  link: string;
  snippet?: string;
  position?: number;
}

export interface SerperResponse {
  organic?: SearchResult[];
  searchParameters?: any;
}

export interface ScraperResult {
  url: string;
  emails: string[];
  socialLinks: {
    instagram?: string;
    twitter?: string;
    youtube?: string;
    tiktok?: string;
    linktree?: string;
    whatsapp?: string;
  };
  text?: string;
}

export interface CacheEntry {
  query: string;
  timestamp: number;
  results: SearchResult[];
}

export interface CheckpointData {
  processedCurators: string[];
  enrichments: Record<string, EnrichmentResult>;
  timestamp: number;
}

export interface Config {
  serperApiKey: string;
  maxConcurrency: number;
  minDelayMs: number;
  maxDelayMs: number;
  requestTimeoutMs: number;
  retryMax: number;
  retryBaseDelayMs: number;
}

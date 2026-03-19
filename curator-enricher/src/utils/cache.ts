import fs from 'fs/promises';
import path from 'path';
import { CacheEntry, CheckpointData, EnrichmentResult } from '../types.js';

const CACHE_DIR = '.cache';
const QUERIES_CACHE_FILE = path.join(CACHE_DIR, 'queries.json');
const CHECKPOINT_FILE = path.join(CACHE_DIR, 'checkpoint.json');

async function ensureCacheDir(): Promise<void> {
  try {
    await fs.mkdir(CACHE_DIR, { recursive: true });
  } catch (error) {
    // Directory already exists
  }
}

export async function saveQueryCache(entries: CacheEntry[]): Promise<void> {
  await ensureCacheDir();
  await fs.writeFile(QUERIES_CACHE_FILE, JSON.stringify(entries, null, 2));
}

export async function loadQueryCache(): Promise<CacheEntry[]> {
  try {
    const content = await fs.readFile(QUERIES_CACHE_FILE, 'utf-8');
    return JSON.parse(content);
  } catch (error) {
    return [];
  }
}

export async function saveCheckpoint(data: CheckpointData): Promise<void> {
  await ensureCacheDir();
  await fs.writeFile(CHECKPOINT_FILE, JSON.stringify(data, null, 2));
  console.log(`💾 Checkpoint saved: ${data.processedCurators.length} curators processed`);
}

export async function loadCheckpoint(): Promise<CheckpointData | null> {
  try {
    const content = await fs.readFile(CHECKPOINT_FILE, 'utf-8');
    return JSON.parse(content);
  } catch (error) {
    return null;
  }
}

export async function getEnrichmentFromCheckpoint(curatorId: string): Promise<EnrichmentResult | null> {
  const checkpoint = await loadCheckpoint();
  if (!checkpoint) return null;
  return checkpoint.enrichments[curatorId] || null;
}

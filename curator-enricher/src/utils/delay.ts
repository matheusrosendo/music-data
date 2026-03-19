import { config } from '../config.js';

export function randomDelay(): Promise<void> {
  const delay = Math.floor(
    Math.random() * (config.maxDelayMs - config.minDelayMs) + config.minDelayMs
  );
  console.log(`⏳ Waiting ${(delay / 1000).toFixed(1)}s...`);
  return new Promise(resolve => setTimeout(resolve, delay));
}

export function exponentialBackoff(attempt: number): number {
  return config.retryBaseDelayMs * Math.pow(2, attempt);
}

export async function sleep(ms: number): Promise<void> {
  return new Promise(resolve => setTimeout(resolve, ms));
}

import dotenv from 'dotenv';
import { Config } from './types.js';

dotenv.config();

export function loadConfig(): Config {
  const serperApiKey = process.env.SERPER_API_KEY;
  
  if (!serperApiKey) {
    throw new Error('SERPER_API_KEY is required in .env file');
  }

  return {
    serperApiKey,
    maxConcurrency: parseInt(process.env.MAX_CONCURRENCY || '1', 10),
    minDelayMs: parseInt(process.env.MIN_DELAY_MS || '5000', 10),
    maxDelayMs: parseInt(process.env.MAX_DELAY_MS || '20000', 10),
    requestTimeoutMs: parseInt(process.env.REQUEST_TIMEOUT_MS || '30000', 10),
    retryMax: parseInt(process.env.RETRY_MAX || '5', 10),
    retryBaseDelayMs: parseInt(process.env.RETRY_BASE_DELAY_MS || '5000', 10),
  };
}

export const config = loadConfig();

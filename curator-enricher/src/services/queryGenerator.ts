import { Playlist } from '../types.js';

export function generateQueries(curator: { displayName: string }, playlistName: string): string[] {
  const queries: string[] = [];
  const name = curator.displayName;
  
  queries.push(`"${name}" spotify`);
  queries.push(`"${name}" playlist spotify`);
  queries.push(`"${name}" instagram`);
  queries.push(`"${name}" music`);
  queries.push(`"${playlistName}" spotify`);
  
  return queries;
}

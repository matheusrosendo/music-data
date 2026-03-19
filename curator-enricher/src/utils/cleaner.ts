import { Playlist, OutputData } from '../types.js';

function cleanObject(obj: any): any {
  if (Array.isArray(obj)) {
    return obj.map(cleanObject).filter(item => item !== null && item !== undefined);
  }
  
  if (obj !== null && typeof obj === 'object') {
    const cleaned: any = {};
    
    for (const [key, value] of Object.entries(obj)) {
      if (key === 'enrichedWith') {
        cleaned[key] = value;
        continue;
      }
      
      if (value === null || value === undefined) {
        continue;
      }
      
      if (value === '' || value === 0) {
        continue;
      }
      
      if (Array.isArray(value) && value.length === 0) {
        continue;
      }
      
      if (typeof value === 'object') {
        const cleanedValue = cleanObject(value);
        if (Object.keys(cleanedValue).length > 0 || Array.isArray(cleanedValue)) {
          cleaned[key] = cleanedValue;
        }
      } else {
        cleaned[key] = value;
      }
    }
    
    return cleaned;
  }
  
  return obj;
}

export function cleanOutputData(data: OutputData): OutputData {
  return cleanObject(data) as OutputData;
}

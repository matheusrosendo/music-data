#!/usr/bin/env node

import fs from "fs/promises";
import path from "path";
import { Command } from "commander";
import { InputData, OutputData } from "./types.js";
import { enrichPlaylists } from "./enricher.js";
import { cleanOutputData } from "./utils/cleaner.js";

const program = new Command();

program
  .name("curator-enricher")
  .description("Enrich Spotify playlist curators with contact information")
  .argument("<input-file>", "Input JSON file path")
  .action(async (inputFile: string) => {
    try {
      console.log("🎵 Curator Enricher\n");

      const inputPath = path.resolve(inputFile);
      console.log(`📂 Reading: ${inputPath}`);

      const inputContent = await fs.readFile(inputPath, "utf-8");
      const inputData: InputData = JSON.parse(inputContent);

      console.log(`   Total playlists: ${inputData.totalPlaylists}`);

      const enrichedData = await enrichPlaylists(inputData);

      const cleanedData = cleanOutputData(enrichedData as OutputData);

      const inputDir = path.dirname(inputPath);
      const inputBasename = path.basename(inputPath, ".json");
      const outputPath = path.join(inputDir, `${inputBasename}_output.json`);
      await fs.writeFile(outputPath, JSON.stringify(cleanedData, null, 2));

      console.log(`\n💾 Output saved: ${outputPath}`);

      const enrichedCount = cleanedData.playlists.filter(
        (p) => p.enrichedWith && p.enrichedWith.length > 0,
      ).length;

      console.log(`\n📊 Summary:`);
      console.log(`   Total playlists: ${cleanedData.playlists.length}`);
      console.log(`   Enriched: ${enrichedCount}`);
      console.log(
        `   Not enriched: ${cleanedData.playlists.length - enrichedCount}`,
      );

      const contactTypeCounts: Record<string, number> = {};
      for (const playlist of cleanedData.playlists) {
        if (playlist.enrichedWith) {
          for (const contactType of playlist.enrichedWith) {
            contactTypeCounts[contactType] =
              (contactTypeCounts[contactType] || 0) + 1;
          }
        }
      }

      if (Object.keys(contactTypeCounts).length > 0) {
        console.log(`\n📇 Contact types found:`);
        for (const [type, count] of Object.entries(contactTypeCounts).sort(
          (a, b) => b[1] - a[1],
        )) {
          console.log(`   ${type}: ${count}`);
        }
      }

      console.log("\n✨ Done!\n");
    } catch (error: any) {
      console.error("\n❌ Error:", error.message);
      process.exit(1);
    }
  });

program.parse();

import { mkdir, copyFile, readFile, writeFile } from "node:fs/promises";
await mkdir("dist", { recursive: true });
await copyFile("src/index.html", "dist/index.html");
await copyFile("src/main.ts", "dist/main.js");
await copyFile("src/styles.css", "dist/styles.css");
const html = await readFile("dist/index.html", "utf8");
await writeFile("dist/index.html", html.replace("src/main.ts", "main.js"));
console.log("astro planner frontend built");

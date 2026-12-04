import fs from "node:fs";

function median(nums) {
  if (!Array.isArray(nums) || nums.length === 0) {
    throw new Error("数値が入力されていません");
  }

  for (const v of nums) {
    if (typeof v !== "number" || !Number.isFinite(v)) {
      throw new Error(`不正な数値（NaNまたは無限大）が含まれています: ${v}`);
    }
  }

  const sorted = [...nums].sort((a, b) => a - b);
  const mid = Math.floor(sorted.length / 2);

  if (sorted.length % 2 === 1) {
    return sorted[mid];
  }
  return (sorted[mid - 1] + sorted[mid]) / 2;
}

function parseNumbers(chunks) {
  const tokens = chunks
    .join(" ")
    .split(/[\s,]+/)
    .map((s) => s.trim())
    .filter(Boolean);

  return tokens.map((tok) => {
    const val = Number(tok);
    if (!Number.isFinite(val)) {
      throw new Error(`無効な数値です: ${tok}`);
    }
    return val;
  });
}

function main() {
  try {
    const cliArgs = process.argv.slice(2);
    const rawChunks =
      cliArgs.length > 0 ? cliArgs : [fs.readFileSync(0, "utf8")];

    const nums = parseNumbers(rawChunks);
    const med = median(nums);
    console.log(med);
  } catch (err) {
    console.error(err instanceof Error ? err.message : String(err));
    process.exit(1);
  }
}

main();

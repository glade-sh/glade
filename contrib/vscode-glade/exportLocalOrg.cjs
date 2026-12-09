const fs = require("node:fs");

const [stage, target] = JSON.parse(Buffer.from(process.argv[2], "base64").toString());
try {
  if (process.argv[3] === "0") fs.copyFileSync(stage, target, fs.constants.COPYFILE_EXCL);
  else process.exitCode = Number(process.argv[3]) || 1;
} catch (error) {
  console.error(error.code === "EEXIST" ? "The export destination already exists. Choose a new file name." : error.message);
  process.exitCode = 1;
} finally {
  fs.rmSync(stage, { force: true });
}

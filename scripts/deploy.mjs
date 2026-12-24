// Publishes the zip of `make dist` as a GitHub release. The contract, from the
// releases already published: tag and title are APP_VERSION from .env with no
// prefix (1.3, 1.3.1), and the one asset is the versioned zip, whose spaces
// GitHub turns into dots. The app has no self-update.
import { mkdtemp, readFile, readdir, rm } from "node:fs/promises";
import { tmpdir } from "node:os";
import { join } from "node:path";
import { fileURLToPath } from "node:url";
import { parseArgs } from "node:util";
import { deploy, reportFailure, run } from "./github-release.mjs";

const EXECUTABLE = "Zone Builder.exe";
const DLLS = ["libEGL.dll", "libGLESv2.dll"];

// verifyPackage opens the zip itself, not bin/: it must hold exactly the app's
// files, ANGLE's DLLs as in third_party, and an executable linked with version.
// Outside a preview the executable must also come from commit, unmodified.
async function verifyPackage(zip, { version, commit, dryRun }) {
	const dir = await mkdtemp(join(tmpdir(), "zonebuilder-deploy-"));
	try {
		// Windows' own bsdtar: the tar on PATH may be GNU tar, which reads no zip.
		await run(join(process.env.SystemRoot, "System32", "tar.exe"), ["-xf", zip, "-C", dir]);
		const expected = [EXECUTABLE, ...DLLS].sort();
		const found = (await readdir(dir)).sort();
		if (found.join("|") !== expected.join("|")) {
			throw new Error(`O zip deveria conter só ${expected.join(", ")}; contém ${found.join(", ") || "nada"}.`);
		}
		for (const dll of DLLS) {
			const [packed, source] = await Promise.all([readFile(join(dir, dll)), readFile(join("third_party", "angle", dll))]);
			if (!packed.equals(source)) throw new Error(`${dll} no zip difere de third_party/angle.`);
		}
		const info = await run("go", ["version", "-m", join(dir, EXECUTABLE)]);
		const linked = /^\s*build\s+-ldflags=.*-X main\.version=([^\s"]+)/m.exec(info)?.[1];
		if (linked !== version) {
			throw new Error(`O executável do zip é da versão ${linked ?? "desconhecida"}, não ${version}.`);
		}
		if (!dryRun) {
			const revision = /^\s*build\s+vcs\.revision=(\S+)/m.exec(info)?.[1];
			if (revision !== commit || !/^\s*build\s+vcs\.modified=false\s*$/m.test(info)) {
				throw new Error(`O executável do zip não foi compilado do commit ${commit.slice(0, 7)} sem alterações.`);
			}
		}
	} finally {
		await rm(dir, { recursive: true, force: true });
	}
}

try {
	const { values } = parseArgs({ options: { "dry-run": { type: "boolean" } } });
	process.chdir(fileURLToPath(new URL("../", import.meta.url)));
	// The same reader build.ps1 and dist.ps1 use.
	const version = await run("pwsh", ["-NoProfile", "-ExecutionPolicy", "Bypass", "-Command",
		"$ErrorActionPreference = 'Stop'; . ./scripts/appversion.ps1; Get-AppVersion $PWD.Path"]);
	await deploy({
		appName: "Zone Builder By Mk",
		repository: "majestic-world/Zone-Builder",
		branch: "main",
		version,
		asset: `dist/Zone Builder By Mk v${version}.zip`,
		build: ["make", "-s", "--no-print-directory", "dist"],
		verifyPackage,
		dryRun: values["dry-run"],
	});
} catch (error) {
	reportFailure(error);
}

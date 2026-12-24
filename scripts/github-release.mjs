import { execFile } from "node:child_process";
import { createHash } from "node:crypto";
import { createReadStream } from "node:fs";
import { stat } from "node:fs/promises";
import { basename } from "node:path";
import { promisify } from "node:util";

// SemVer whose patch may be left out (1.4 counts as 1.4.0), without build metadata.
const VERSION = /^(0|[1-9]\d*)\.(0|[1-9]\d*)(?:\.(0|[1-9]\d*))?(?:-([0-9A-Za-z-]+(?:\.[0-9A-Za-z-]+)*))?$/;
const GITHUB_ORIGIN = /^(?:https:\/\/github\.com\/|git@github\.com:|ssh:\/\/git@github\.com\/)([\w.-]+\/[\w.-]+?)(?:\.git)?\/?$/i;
const RELEASE_FIELDS = "tagName,targetCommitish,isDraft,isPrerelease,assets,url,databaseId";
const execFileAsync = promisify(execFile);

const interactive = Boolean(process.stdout.isTTY) && !process.env.CI && !process.env.NO_COLOR &&
	process.env.TERM !== "dumb" && process.stdout.columns >= 56;
const ansi = (code) => interactive ? `\x1b[${code}m` : "";
const gold = ansi("38;2;248;204;122");
const muted = ansi("38;2;147;153;172");
const green = ansi("38;2;114;214;173");
const red = ansi("38;2;255;128;125");
const bold = ansi(1);
const reset = ansi(0);
const SPINNER = "⠋⠙⠹⠸⠼⠴⠦⠧⠇⠏";
const decimals = (digits) => new Intl.NumberFormat("pt-BR", { minimumFractionDigits: digits, maximumFractionDigits: digits });
const oneDecimal = decimals(1);
const twoDecimals = decimals(2);

// Asynchronous so the spinner keeps animating; output is captured and only shown on failure.
export async function run(program, args) {
	const pending = execFileAsync(program, args, { windowsHide: true, maxBuffer: 64 * 1024 * 1024 });
	pending.child.stdin?.end();
	try {
		return (await pending).stdout.trim();
	} catch (error) {
		// A string code means the process could not run or its output overflowed.
		if (typeof error.code === "string") throw error;
		const details = [error.stderr?.trim(), error.stdout?.trim()].filter(Boolean).join("\n");
		throw new Error(`${program}: ${error.signal ?? `exit ${error.code}`}${details ? `\n${details}` : ""}`);
	}
}

export function reportFailure(error) {
	console.error(`\n  ${red}Falha:${reset} ${error.message}`);
	process.exitCode = 1;
}

function parseVersion(text) {
	const match = VERSION.exec(text);
	if (!match || match[4]?.split(".").some((part) => /^0\d+$/.test(part))) {
		throw new Error(`Versão inválida: ${text}. Use X.Y ou X.Y.Z, com sufixo opcional de pré-release.`);
	}
	return { core: match.slice(1, 4).map((part) => BigInt(part ?? 0)), prerelease: Boolean(match[4]) };
}

function supersedes(candidate, latestTag) {
	const latest = parseVersion(latestTag);
	for (let i = 0; i < candidate.core.length; i++) {
		if (candidate.core[i] !== latest.core[i]) return candidate.core[i] > latest.core[i];
	}
	return latest.prerelease; // The caller only compares stable candidates.
}

async function measure(asset) {
	const file = await stat(asset);
	if (!file.isFile() || !file.size) throw new Error(`Pacote inválido: ${asset}.`);
	const hash = createHash("sha256");
	for await (const chunk of createReadStream(asset)) hash.update(chunk);
	return { size: file.size, digest: `sha256:${hash.digest("hex")}` };
}

// The tag and the release title are the version itself. verifyPackage(asset,
// { version, commit, dryRun }) throws when the built asset is not that release.
export async function deploy({ appName, repository, branch = "main", version, asset, build, verifyPackage, dryRun = false }) {
	const started = performance.now();
	const git = (...args) => run("git", args);
	const gh = (...args) => run("gh", args);
	const commit = await git("rev-parse", "HEAD");
	const semver = parseVersion(version);
	const { prerelease } = semver;
	const tag = version;
	// GitHub stores an asset's spaces as dots.
	const name = basename(asset).replaceAll(" ", ".");
	if (!/^[A-Za-z0-9_-][A-Za-z0-9._-]*$/.test(name)) {
		throw new Error(`O GitHub mudaria o nome do anexo ${name}. Use só letras, números, espaço, ponto, hífen e sublinhado.`);
	}
	const branchRef = `refs/heads/${branch}`;
	const tagRef = `refs/tags/${tag}`;
	const repo = `github.com/${repository}`;
	const download = `https://${repo}/releases/download/${tag}/${name}`;
	const channel = prerelease ? "pré-release" : "Latest";
	const create = ["release", "create", tag, asset, "--repo", repo,
		"--target", commit, "--title", tag, "--generate-notes", "--draft"];
	if (prerelease) create.push("--prerelease");

	async function assertReleaseCommit() {
		if (await git("branch", "--show-current") !== branch || await git("rev-parse", "HEAD") !== commit) {
			throw new Error(`Publique a partir da ${branch}, sem trocar de commit durante o build.`);
		}
		if (await git("status", "--porcelain", "--untracked-files=all")) {
			throw new Error("Há alterações locais. Faça commit antes de publicar ou use make deploy-preview.");
		}
	}

	async function assertRemote() {
		const refs = (await git("ls-remote", "--refs", "origin", branchRef, tagRef)).split(/\r?\n/);
		if (!refs.includes(`${commit}\t${branchRef}`)) {
			throw new Error(`A ${branch} local difere de origin/${branch}. Sincronize os commits antes de publicar.`);
		}
		if (await git("tag", "--list", tag) || refs.some((ref) => ref.endsWith(`\t${tagRef}`))) {
			throw new Error(`A tag ${tag} já existe. Use uma nova versão.`);
		}
		// Resolve redirects after a rename, but never publish to a fork.
		const origin = GITHUB_ORIGIN.exec(await git("remote", "get-url", "origin"));
		if (!origin) throw new Error("O remoto origin precisa apontar para um repositório do github.com.");
		const info = JSON.parse(await gh("repo", "view", `github.com/${origin[1]}`, "--json", "nameWithOwner,latestRelease,viewerPermission"));
		if (info.nameWithOwner !== repository || !["WRITE", "MAINTAIN", "ADMIN"].includes(info.viewerPermission)) {
			throw new Error(`Confira o destino de origin e a permissão de escrita em ${repository}.`);
		}
		const latest = info.latestRelease?.tagName;
		if (!prerelease && latest && !supersedes(semver, latest)) {
			throw new Error(`A versão ${version} precisa superar a release estável ${latest}.`);
		}
	}

	async function verifyRelease(draft, local) {
		// Read Latest itself after promoting a stable release.
		const query = ["release", "view", "--repo", repo, "--json", RELEASE_FIELDS];
		if (draft || prerelease) query.push(tag);
		const release = JSON.parse(await gh(...query));
		if (release.tagName !== tag || release.targetCommitish !== commit ||
			release.isDraft !== draft || release.isPrerelease !== prerelease) {
			throw new Error(`A release ${tag} não corresponde ao commit ou canal esperado.`);
		}
		const files = release.assets.filter((file) => file.name === name);
		if (files.length !== 1 || files[0].state !== "uploaded" ||
			files[0].size !== local.size || files[0].digest !== local.digest) {
			throw new Error(`O anexo ${name} no GitHub não corresponde ao zip local. Confira também a versão do gh.`);
		}
		if (!draft && files[0].url !== download) throw new Error(`A URL do anexo publicado difere de ${download}.`);
		return release;
	}

	let step = 0;
	async function perform(label, action) {
		const time = performance.now();
		const line = `${muted}${++step}/${dryRun ? 2 : 8}${reset}  ${label}`;
		let spinner;
		let ok = false;
		if (interactive) {
			let frame = 0;
			process.stdout.write(`  ${gold}${SPINNER[0]}${reset}  ${line}`);
			spinner = setInterval(() => {
				frame = (frame + 1) % SPINNER.length;
				process.stdout.write(`\r  ${gold}${SPINNER[frame]}${reset}`);
			}, 85);
		} else {
			process.stdout.write(`  ${line}`);
		}
		try {
			const result = await action();
			ok = true;
			return result;
		} finally {
			clearInterval(spinner);
			const milliseconds = performance.now() - time;
			const elapsed = milliseconds < 1000 ? `${Math.floor(milliseconds)} ms` : `${oneDecimal.format(milliseconds / 1000)} s`;
			if (interactive) {
				const mark = ok ? `${green}✓` : `${red}×`;
				const padding = " ".repeat(Math.max(2, 32 - label.length));
				process.stdout.write(`\r  ${mark}${reset}  ${line}${padding}${muted}${elapsed}${reset}\n`);
			} else {
				process.stdout.write(` - ${ok ? "OK" : "FALHA"} (${elapsed})\n`);
			}
		}
	}

	console.log(`\n  ${gold}╭─  ─╮  ${bold}${appName}${reset}  ${muted}/  ${dryRun ? "Prévia" : "Deploy"} · ${channel}${reset}`);
	console.log(`  ${gold}  ✦     ${reset}${repository}`);
	console.log(`  ${gold}╰─  ─╯  ${tag}  ${muted}·  ${commit.slice(0, 7)}${reset}\n`);
	if (!dryRun) {
		await perform("Verificar acesso e destino", async () => {
			await assertReleaseCommit();
			await gh("auth", "status", "--hostname", "github.com", "--active");
			await assertRemote();
		});
	}
	await perform("Compilar e gerar zip", () => run(build[0], build.slice(1)));
	const local = await perform("Conferir conteúdo do zip", async () => {
		const measured = await measure(asset);
		await verifyPackage(asset, { version, commit, dryRun });
		return measured;
	});
	console.log(`       ${muted}${asset}  ·  ${twoDecimals.format(local.size / 1024 ** 2)} MiB\n       ${local.digest}${reset}`);

	let summary;
	if (dryRun) {
		const args = create.map((arg) => /\s/.test(arg) ? JSON.stringify(arg) : arg);
		console.log(`\n  ${muted}gh ${args.join(" ")}\n  ${download}${reset}`);
		summary = "Prévia concluída. Nada foi publicado.";
	} else {
		await perform(`Conferir ${branch} e tag`, async () => {
			await assertReleaseCommit();
			await assertRemote();
		});
		const url = await perform("Enviar rascunho ao GitHub", () => gh(...create));
		console.log(`       ${gold}${url}${reset}`);
		const draft = await perform("Verificar anexo no GitHub", async () => {
			const release = await verifyRelease(true, local);
			if (release.url !== url) throw new Error("O rascunho encontrado não é o que acabou de ser criado.");
			return release;
		});
		await perform(`Publicar e verificar ${channel}`, async () => {
			// Uploads can outlast another release. Recheck before making this draft visible.
			await assertRemote();
			await gh("api", "--hostname", "github.com", "--method", "PATCH",
				`repos/${repository}/releases/${draft.databaseId}`, "-F", "draft=false",
				"-f", `make_latest=${!prerelease}`, "--silent");
			await verifyRelease(false, local);
		});
		console.log(`       ${gold}${download}${reset}`);
		await perform("Sincronizar tag local", async () => {
			await git("fetch", "--no-tags", "origin", `${tagRef}:${tagRef}`);
			if (await git("rev-parse", `${tagRef}^{commit}`) !== commit) {
				throw new Error(`A tag ${tag} não aponta para o commit publicado.`);
			}
		});
		summary = `Release ${tag} publicada.`;
	}
	const duration = oneDecimal.format((performance.now() - started) / 1000);
	console.log(`\n  ${green}${bold}${summary}${reset}  ${muted}${duration} s${reset}\n`);
}

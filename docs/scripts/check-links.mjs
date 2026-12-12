// Fails when a link in the built site points at a page or file that does not
// exist. Run after `astro build`.
import { readdir, readFile, stat } from 'node:fs/promises';
import { existsSync } from 'node:fs';
import path from 'node:path';
import { fileURLToPath } from 'node:url';

const root = path.resolve(fileURLToPath(import.meta.url), '../..');
const dist = path.join(root, 'dist');

const config = await readFile(path.join(root, 'astro.config.mjs'), 'utf8');
const base = /const\s+SITE_BASE\s*=\s*'([^']*)'/.exec(config)?.[1] ?? '';

async function htmlFiles(dir) {
	const entries = await readdir(dir, { withFileTypes: true });
	const files = [];
	for (const entry of entries) {
		const full = path.join(dir, entry.name);
		if (entry.isDirectory()) files.push(...(await htmlFiles(full)));
		else if (entry.name.endsWith('.html')) files.push(full);
	}
	return files;
}

// Maps a built HTML file to the URL path it is served at.
function pageUrl(file) {
	const rel = path.relative(dist, file).split(path.sep).join('/');
	const dir = rel.replace(/index\.html$/, '').replace(/[^/]*\.html$/, '');
	return `${base}/${dir}`.replace(/\/{2,}/g, '/');
}

const problems = [];
for (const file of await htmlFiles(dist)) {
	const html = await readFile(file, 'utf8');
	const from = pageUrl(file);
	for (const [, href] of html.matchAll(/(?:href|src)="([^"]+)"/g)) {
		if (/^(?:[a-z][a-z0-9+.-]*:|\/\/|#)/i.test(href)) continue;
		let target;
		try {
			target = new URL(href, `https://site.invalid${from}`).pathname;
		} catch {
			continue;
		}
		if (!target.startsWith(base || '/')) continue;
		let rel = target.slice(base.length) || '/';
		rel = rel.endsWith('/') ? `${rel}index.html` : rel;
		const onDisk = path.join(dist, decodeURIComponent(rel));
		if (!existsSync(onDisk) || !(await stat(onDisk)).isFile()) {
			problems.push(`${from} -> ${href}`);
		}
	}
}

if (problems.length > 0) {
	console.error(`broken links (${problems.length}):`);
	for (const problem of [...new Set(problems)].sort()) console.error(`  ${problem}`);
	process.exit(1);
}
console.log('links ok');

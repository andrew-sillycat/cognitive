import assert from "node:assert/strict";
import { execFileSync, spawn } from "node:child_process";
import { createHash } from "node:crypto";
import { once } from "node:events";
import { mkdtempSync, readFileSync, rmSync } from "node:fs";
// Run from core. Mount the real Vue view and apply verified SDK previews through its public page binding.
import { createRequire } from "node:module";
import { createServer } from "node:net";
import { tmpdir } from "node:os";
import { join, resolve } from "node:path";
import { setTimeout as wait } from "node:timers/promises";
const root = resolve("web");
const require = createRequire(join(root, "package.json"));
const { chromium } = require(process.env.PLAYWRIGHT_MODULE || "playwright");
const { createServer: createVite } = await import(
	join(root, "node_modules/vite/dist/node/index.js")
);
const [folder, run, bin] = process.argv.slice(2);
const traces = readFileSync(run, "utf8")
	.trim()
	.split("\n")
	.map((line) => JSON.parse(line));
function preview(task) {
	const row = traces.find((r) => r.task === task);
	assert.equal(row.scope, "all");
	const call = row.calls[0];
	assert.equal(call.sameAsGraphQuery, true);
	assert.match(call.previewHash, /^[a-f0-9]{64}$/);
	const raw = readFileSync(join(folder, `${call.previewHash}.json`));
	assert.equal(
		createHash("sha256").update(raw).digest("hex"),
		call.previewHash,
	);
	return JSON.parse(raw);
}
const work = mkdtempSync(join(tmpdir(), "dsh-canvas-"));
let browser;
let server;
let vite;
try {
	const seed = execFileSync("go", ["run", "./scripts/testdata/credit"], {
		env: { ...process.env, TMPDIR: work },
		encoding: "utf8",
	}).trim();
	const tcp = createServer().listen(0, "127.0.0.1");
	await once(tcp, "listening");
	const port = tcp.address().port;
	tcp.close();
	await once(tcp, "close");
	const origin = `http://127.0.0.1:${port}`;
	server = spawn(
		bin,
		[
			`-addr=127.0.0.1:${port}`,
			"-store=sqlite",
			`-sqlite-dsn=${join(seed, "demo.sqlite")}`,
			`-pipeline-artifacts=${join(seed, "pipeline")}`,
			"-document-extractor=disabled",
			`-llm-config=${join(seed, "absent.yml")}`,
			`-model-pack=${join(seed, "ontology.yaml")}`,
			"-osdk-demo-tenant=synthetic-credit",
		],
		{
			env: { ...process.env, COGNITIVE_AUTH_MODE: "disabled" },
			stdio: "ignore",
		},
	);
	for (let i = 0; i < 100; i++) {
		if (
			await fetch(`${origin}/api/cognitive/graph-reasoning/overview`)
				.then((r) => r.ok)
				.catch(() => false)
		)
			break;
		await wait(100);
	}
	process.env.COGNITIVE_LOCAL_SERVICE = origin;
	const entry = [
		"import {createApp, h} from 'vue'",
		"import {createRouter,createMemoryHistory,RouterView} from 'vue-router'",
		"import {createPinia} from 'pinia'",
		"import Graph from '/src/fde/views/GraphReasoningView.vue'",
		"import {provideGraphCopilot,useGraphCopilot} from '/src/fde/composables/graphCopilot.ts'",
		"import '@dintal/design-system/styles/global.css'",
		"const routes=['CognitiveGraph','CognitiveObjectSets','CognitiveObjectExplorer','CognitiveSceneViewPublished'].map((name,i)=>({name,path:i?'/'+name:'/',component:Graph}))",
		"const router=createRouter({history:createMemoryHistory(),routes})",
		"const Inspect={setup(){const page=useGraphCopilot();window.present=(p,i)=>{if(!page.value||page.value.blocked)throw Error('Page unavailable');page.value.show(p,i)};return ()=>h(RouterView)}}",
		"const app=createApp({setup(){provideGraphCopilot();return ()=>h(Inspect)}})",
		"app.use(createPinia()).use(router);router.isReady().then(()=>app.mount('#app'))",
	].join("\n");
	vite = await createVite({
		root,
		mode: "dev",
		configFile: join(root, "vite.config.ts"),
		cacheDir: join(work, "cache"),
		server: { host: "127.0.0.1", port: 0, open: false, hmr: false },
		plugins: [
			{
				name: "cognitive-integration-mount",
				enforce: "pre",
				resolveId(id) {
					if (id === "/test-graph.js") return join(root, "test-graph.js");
				},
				load(id) {
					if (id === join(root, "test-graph.js")) return entry;
				},
				configureServer(s) {
					s.middlewares.use((req, res, next) => {
						if (req.url !== "/dsh-check") {
							next();
							return;
						}
						res.setHeader("content-type", "text/html; charset=utf-8");
						res.end(
							'<main id="app" style="height:100vh"></main><script type="module" src="/test-graph.js"></script>',
						);
					});
				},
			},
		],
	});
	await vite.listen();
	const url = `http://127.0.0.1:${vite.httpServer.address().port}`;
	browser = await chromium.launch({
		executablePath: process.env.CHROMIUM_PATH,
	});
	const page = await browser.newPage({
		viewport: { width: 1600, height: 940 },
		locale: "zh-CN",
	});
	page.setDefaultTimeout(15000);
	let queryCount = 0;
	const errors = [];
	page.on("pageerror", (e) => {
		console.error(e.message);
		errors.push(e.message);
	});
	page.on("response", (r) => {
		if (r.status() >= 400) console.error(r.status(), r.url().slice(0, 125));
	});
	page.on("request", (r) => {
		if (r.url().includes("graph-reasoning/query")) queryCount++;
	});
	await page.goto(`${url}/dsh-check`);
	await page.locator(".gr-svg .gr-node-card").first().waitFor();
	const initial = queryCount;
	const apply = async (task, i = 0) =>
		page.evaluate(([p, n]) => window.present(p, n), [preview(task), i]);
	await apply("paths", 2);
	await page
		.locator(".gr-result-card.active", { hasText: "路径 #3" })
		.waitFor();
	assert.equal(await page.locator(".gr-result-card").count(), 17);
	const edges = await page
		.locator(".gr-edge-group.tone-path")
		.allTextContents();
	assert.equal(edges.length, 2);
	assert.match(edges.join(" "), /实际控制/);
	assert.match(edges.join(" "), /押品物权归属/);
	console.log("paths", edges);
	await apply("expand");
	await page
		.getByText(/助手展开预览.*4 个对象.*5 条关系/)
		.first()
		.waitFor();
	await page.getByRole("button", { name: "取消预览" }).click();
	console.log("expand preview 4/5");
	await apply("equity");
	await page
		.locator(".gr-results-body tr", { hasText: "林甲" })
		.filter({ hasText: "73.00%" })
		.waitFor();
	console.log("penetrate 73%");
	await apply("cycles");
	await page
		.locator(".gr-result-card.active", { hasText: "闭环 #1" })
		.waitFor();
	assert.equal(await page.locator(".gr-result-card").count(), 1);
	assert.equal(queryCount, initial);
	assert.deepEqual(errors, []);
	console.log("cycles 1; no repeat graph query");
} finally {
	await browser?.close();
	await vite?.close();
	if (server && server.exitCode === null) {
		const end = once(server, "exit");
		server.kill("SIGTERM");
		await end;
	}
	rmSync(work, { recursive: true, force: true });
}

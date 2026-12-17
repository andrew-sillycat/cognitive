import { execFileSync } from "node:child_process";
import { appendFileSync } from "node:fs";
// Test composition over official DSH sources. Only four native, read-only tools.
// No tools for shell, credentials, files, web browsing or writing business data.
import { Context } from "@deepseek-ai/cordis";
import AgentRegistry from "@deepseek-ai/dsh-agent";
import AgentLoop from "@deepseek-ai/dsh-agent-loop";
import LlmRuntime from "@deepseek-ai/dsh-llm";
import * as PiAI from "@deepseek-ai/dsh-llm-pi-ai";
import * as Server from "@deepseek-ai/dsh-sdk-jsonrpc-server";
import SessionData from "@deepseek-ai/dsh-session-data-persisted";
import Projection from "@deepseek-ai/dsh-session-projection";
import SessionStore from "@deepseek-ai/dsh-session-store";
import SystemPrompt from "@deepseek-ai/dsh-system-prompt";
import * as NativeRegistry from "@deepseek-ai/dsh-tool-registry-native";
import ToolRuntime, { defineTool } from "@deepseek-ai/dsh-tools";

const env = process.env;
function required(key: string) {
	const v = env[key];
	if (!v) throw Error(`Missing environment value ${key}`);
	return v;
}
function trace(data: object) {
	appendFileSync(required("TRACE"), `${JSON.stringify(data)}\n`, {
		mode: 0o600,
	});
}
function query(request: object) {
	return JSON.parse(
		execFileSync(required("BRIDGE"), [], {
			input: JSON.stringify(request),
			encoding: "utf8",
			timeout: 10000,
			env: {
				PAGE_SCOPE: required("PAGE_SCOPE"),
				SYNTHETIC_LEDGER: required("SYNTHETIC_LEDGER"),
				PREVIEW_DIR: required("PREVIEW_DIR"),
			},
		}),
	);
}
const labels = {
	"graph.find_paths": ["起点", "终点"],
	"graph.expand": ["要查一跳邻居的对象"],
	"graph.penetrate": ["要穿透上游股权的目标企业，不填股东名"],
	"graph.cycles": ["要核查互保闭环的参与主体"],
};
const model = required("MODEL");
const ctx = new Context();
await ctx.plugin(LlmRuntime);
await ctx.plugin(PiAI, {
	providers: {
		cognitive: {
			apiKeyEnv: "LOCAL_ROUTE_TOKEN",
			api: "openai-completions",
			baseURL: required("API_BASE"),
			retryPolicy: { mode: "normal", maxRetries: 0 },
			models: [{ id: model, name: model, contextWindow: 32768 }],
		},
	},
});
await ctx.plugin(SessionStore);
if (env.DURABLE === "1") {
	const persistence = await import(
		"@deepseek-ai/dsh-session-persistence-jsonl"
	);
	await ctx.plugin(persistence, {
		root: required("SESSION_DIR"),
		compression: "none",
	});
}
await ctx.plugin(SessionData);
await ctx.plugin(Projection);
await ctx.plugin(SystemPrompt, {
	includeHarnessIdentity: false,
	includeRuntimeContext: false,
	personaPrefix:
		"你是关系探索只读助手。使用可用工具核实本轮用户所问的事实。工具参数填对象中文原名。指代按当前对话解析，资料不全就追问。回答简洁，引用工具给出的数据。明确限定查询范围。工具未返回的结果不可编造，不把控制公司解释为个人拥有公司财产。",
});
await ctx.plugin(ToolRuntime);
await ctx.plugin(NativeRegistry);
await ctx.plugin(AgentRegistry);
await ctx.plugin(AgentLoop, {});
const catalog = query({});
if (catalog.length !== 4) throw Error("Expected four published skills");
// These switches are controlled by the client test scenario, never the model.
const grant = env.SKILL_GRANT;
const budgets = new WeakMap();
ctx.tools.guard((exec) => {
	if (grant && exec.name !== grant.replace(".", "_"))
		return "超出用户选择的技能";
	if (!exec.agent) return "缺少运行身份";
	const remaining = budgets.get(exec.agent) ?? (grant ? 1 : 12);
	if (remaining <= 0) return "已达到本次只读查询次数上限，不再调用工具。";
	budgets.set(exec.agent, remaining - 1);
	return undefined;
});
ctx.on("agent/pre-step", async ({ step }, next) =>
	step > 8 ? { kind: "reject" } : next(),
);
for (const item of catalog) {
	if (grant && item.id !== grant) continue;
	const id = item.id as keyof typeof labels;
	const fields = labels[id];
	if (!fields) throw Error("Unknown skill");
	const names = fields.length === 2 ? ["source", "target"] : ["object"];
	const name = id.replace(".", "_");
	ctx.tools.register(
		defineTool({
			name,
			description: `${item.label}。${item.hint}`,
			parameters: Object.fromEntries(
				names.map((n, i) => [
					n,
					{ type: "string", required: true, description: fields[i] },
				]),
			),
			output: {
				schema: { type: "string" },
				render: (_, v) => [{ type: "text", text: v }],
			},
			async execute(args, exec) {
				exec.signal.throwIfAborted();
				const objects = names.map((n) => args[n]);
				const res = query({ skill: id, objects });
				trace({ id, objects, ...res });
				if (res.code !== 200)
					return JSON.stringify({
						error: "权限或页面已失效，停止查询",
						code: res.code,
					});
				return JSON.stringify({
					summary: res.answer,
					conditions: res.receipt.conditions,
					status: res.receipt.status,
					truncated: !!res.receipt.truncated,
					evidence: res.receipt.evidence,
				});
			},
		}),
	);
}
await ctx.plugin(Server, {});

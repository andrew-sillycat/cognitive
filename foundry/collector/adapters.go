package collector

import (
	"context"
	"fmt"

	"dintal.io/harvest/foundry/glossary"
)

// 装配适配器：把采集器的注入端口接到 harvest 既有能力。
//
// 现状（2026-06-30 核实）：
//   - TaxonomyProvider / LLMProfiler 能接真实现（GetTaxonomy / chatClient），见下。
//   - FileLister / StructuredParser 的内容来源依赖 OBS 列桶 + blob 取文件——
//     harvest 当前无 OBS/blob store。故这两者做成「注入数据源/取数函数」，
//     OBS connector 到位后一行接上，不臆造 OBS SDK。

// --- ② TaxonomyProvider → 真接 GetTaxonomy（地基②，进程内） ---

type glossaryTaxonomyAdapter struct {
	svc *glossary.SourceGlossaryService
}

// NewGlossaryTaxonomy 把术语库 GetTaxonomy 适配成采集器 TaxonomyProvider。
func NewGlossaryTaxonomy(svc *glossary.SourceGlossaryService) TaxonomyProvider {
	return glossaryTaxonomyAdapter{svc: svc}
}

func (a glossaryTaxonomyAdapter) Tree(ctx context.Context, kind string) (TaxonomyNode, error) {
	resp, err := a.svc.GetTaxonomy(ctx, kind)
	if err != nil {
		return TaxonomyNode{}, err
	}
	// GetTaxonomy 返回某 kind 的根列表；采集器要单棵根（kind 容器）。
	root := TaxonomyNode{ID: kind, Kind: kind}
	for _, n := range resp.Nodes {
		root.Children = append(root.Children, convertTaxNode(n))
	}
	return root, nil
}

func convertTaxNode(n glossary.TaxonomyNode) TaxonomyNode {
	out := TaxonomyNode{ID: n.ID, Name: n.Name, Kind: n.Kind, ParentID: n.ParentID, Aliases: n.Aliases}
	for _, c := range n.Children {
		out.Children = append(out.Children, convertTaxNode(c))
	}
	return out
}

// --- E/① LLMProfiler → 真接 chatClient（不引 LLM SDK，经框架注入） ---

// ChatClient 是采集器对 LLM 的最小依赖（与 reasoning.ChatClient 同形）。
type ChatClient interface {
	Chat(ctx context.Context, query string) (string, error)
}

type chatLLMProfiler struct {
	chat ChatClient
}

// NewChatLLMProfiler 把框架 chatClient 适配成 LLMProfiler。
// chat 为 nil 时返回的 profiler 会报错（fail-closed，不静默假装画像成功）。
func NewChatLLMProfiler(chat ChatClient) LLMProfiler {
	return chatLLMProfiler{chat: chat}
}

func (p chatLLMProfiler) Profile(ctx context.Context, f RawFile, conf LlmProfileConf) (ProfileResult, error) {
	if p.chat == nil {
		return ProfileResult{}, fmt.Errorf("llm profiler: chatClient 未配置")
	}
	prompt := conf.Prompt
	if prompt == "" {
		prompt = "分析这个政务文件的用途与主题"
	}
	// 仅文件名画像（ProcessContent=false 的最小实现）；正文画像需 blob 取文件，OBS 到位后扩。
	q := fmt.Sprintf("%s\n文件名：%s", prompt, f.Name)
	_, err := p.chat.Chat(ctx, q)
	if err != nil {
		return ProfileResult{}, fmt.Errorf("llm profile %s: %w", f.Name, err)
	}
	// TODO(obs): 接 blob 取正文后做 ProcessContent；当前仅文件名级画像，置信保守给 0.7。
	// 用途标签留空 → 由 service 落到硬规则或后续人工。
	return ProfileResult{Confidence: 0.7}, nil
}

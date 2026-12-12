package runtime

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"html/template"
	"strings"

	factory "dintal.io/harvest/fde/factory"
)

// FactoryRuntimeReportHTML renders the read-only report projection for one
// completed Factory run. It deliberately consumes the run ledger only, so the
// report is replayable from the same Release, evidence and proposals shown in
// the runtime center.
func (s *FactoryRuntimeRunService) FactoryRuntimeReportHTML(ctx context.Context, workspaceID, runID string) (string, error) {
	record, err := s.Get(ctx, workspaceID, runID)
	if err != nil {
		return "", err
	}
	return renderFactoryRuntimeReportHTML(record)
}

func renderFactoryRuntimeReportHTML(record *FactoryRuntimeRunRecord) (string, error) {
	if record == nil {
		return "", fmt.Errorf("runtime run is required")
	}
	const reportTemplate = `<!doctype html>
<html lang="zh-CN"><head><meta charset="utf-8"><meta name="viewport" content="width=device-width,initial-scale=1">
<title>{{.WorkspaceName}} · 运行报告</title>
<style>
:root{color-scheme:light}body{margin:0;background:#f5f1eb;color:#302b27;font:14px/1.6 -apple-system,BlinkMacSystemFont,"Segoe UI","PingFang SC",sans-serif}main{max-width:960px;margin:0 auto;padding:42px 24px 64px}header{padding:26px 28px;border:1px solid #e1d8cf;border-radius:12px;background:#fffdfa}h1{margin:7px 0 10px;font:700 28px Georgia,"Songti SC",serif}h2{margin:26px 0 10px;font:700 18px Georgia,"Songti SC",serif}.eyebrow{color:#ad7448;font-size:10px;font-weight:900;letter-spacing:.14em}.meta{display:flex;flex-wrap:wrap;gap:8px;margin-top:16px}.meta span{padding:5px 8px;border-radius:5px;background:#f2ece6;color:#716a63;font-size:11px}.card{margin-top:12px;padding:16px 18px;border:1px solid #e1d8cf;border-radius:9px;background:#fff}.row{display:flex;gap:14px;padding:10px 0;border-bottom:1px solid #eee8e1}.row:last-child{border-bottom:0}.row b{min-width:170px}.row small{color:#716a63}.ok{color:#557260}.warn{color:#9a6a32}.empty{color:#999087}.foot{margin-top:28px;color:#999087;font-size:11px}
</style></head><body><main><header><span class="eyebrow">COGNITIVE FACTORY / RUNTIME REPORT</span><h1>{{.WorkspaceName}}</h1><div>{{.JourneyStage}} · {{.Status}}</div><div class="meta"><span>Run {{.RunID}}</span><span>Release {{.ReleaseID}}</span><span>环境 {{.Environment}}</span><span>输入 {{.Input}}</span><span>摘要 {{.ReleaseDigest}}</span></div></header>
<h2>运行事件</h2><section class="card">{{if .Events}}{{range .Events}}<div class="row"><b>{{.Type}}</b><span>{{.Summary}}<br><small>{{.CreatedAt}}{{if .EvidenceID}} · 证据 {{.EvidenceID}}{{end}}</small></span></div>{{end}}{{else}}<p class="empty">没有事件记录</p>{{end}}</section>
<h2>证据</h2><section class="card">{{if .Evidence}}{{range .Evidence}}<div class="row"><b class="{{if .Verified}}ok{{else}}warn{{end}}">{{if .Verified}}已验证{{else}}待核验{{end}}</b><span>{{.Summary}}<br><small>{{.SourceRef}} · {{.CreatedAt}}</small></span></div>{{end}}{{else}}<p class="empty">没有证据记录</p>{{end}}</section>
<h2>行动提案</h2><section class="card">{{if .ActionProposals}}{{range .ActionProposals}}<div class="row"><b>{{.Title}}</b><span>{{.Status}} · Guard {{.GuardStatus}} · 风险 {{.Risk}}<br><small>{{if .ExternalWrite}}外部写入：需要受控审批{{else}}只读行动{{end}}</small></span></div>{{end}}{{else}}<p class="empty">没有行动提案</p>{{end}}</section>
<h2>行动决策回执</h2><section class="card">{{if .ActionReceipts}}{{range .ActionReceipts}}<div class="row"><b>{{.ActionID}}</b><span>{{.Decision}} · {{.Status}} · {{.Actor}}<br><small>{{.CreatedAt}}{{if .Note}} · {{.Note}}{{end}}</small></span></div>{{end}}{{else}}<p class="empty">没有人工行动决策</p>{{end}}</section>
<h2>ResourceBinding 执行回执</h2><section class="card">{{if .ExecutionReceipts}}{{range .ExecutionReceipts}}<div class="row"><b>{{.ActionID}}</b><span>{{.Status}}{{if .ExternalRef}} · {{.ExternalRef}}{{end}}<br><small>{{.CreatedAt}}{{if .Error}} · {{.Error}}{{end}}</small></span></div>{{end}}{{else}}<p class="empty">没有外部执行回执</p>{{end}}</section>
<p class="foot">此报告由固定 Release 的运行记录生成，可从 Run、证据、行动提案和 ResourceBinding 回执回放；它不会改变生产定义。</p></main></body></html>`
	tmpl, err := template.New("runtime-report").Parse(reportTemplate)
	if err != nil {
		return "", err
	}
	var output strings.Builder
	if err := tmpl.Execute(&output, record); err != nil {
		return "", err
	}
	return output.String(), nil
}

func factoryRuntimeReportDigest(html string) string {
	sum := sha256.Sum256([]byte(html))
	return "sha256:" + hex.EncodeToString(sum[:])
}

func (s *FactoryRuntimeRunService) registerRuntimeHTMLReport(ctx context.Context, record *FactoryRuntimeRunRecord, html string) error {
	if s == nil || s.workspace == nil || record == nil {
		return fmt.Errorf("runtime report service not configured")
	}
	artifact := factory.FactoryArtifactRecord{
		ArtifactID:  "artifact:" + record.RunID + ":html",
		WorkspaceID: record.WorkspaceID,
		ReleaseID:   record.ReleaseID,
		Title:       record.WorkspaceName + " · 运行报告",
		Format:      "html",
		URI:         "/api/workspace/" + record.WorkspaceID + "/runs/" + record.RunID + "/report.html",
		Digest:      factoryRuntimeReportDigest(html),
		CreatedAt:   record.CompletedAt,
	}
	encoded, err := json.Marshal(artifact)
	if err != nil {
		return err
	}
	return s.workspace.PutCognition(ctx, record.WorkspaceID, "runtime", artifact.ArtifactID, "artifact_record", string(encoded))
}

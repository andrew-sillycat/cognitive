package collector

import (
	"context"

	"dintal.io/harvest/platform/jobcenter"
)

// RegisterAsJob 把采集器注册为作业中心的 metadata_harvest job_type（地基③）。
// 夜间调度/重试/触发链全归作业中心——采集器不自建 scheduler（守接缝决定）。
// params 里带 collector_id，executor 据此 Profile。
//
// collectors 提供按 id 取 Collector 的回调（装配层接仓储）。
func RegisterAsJob(jc *jobcenter.Center, svc *Service, getCollector func(ctx context.Context, id string) (Collector, error)) error {
	desc := jobcenter.JobTypeDescriptor{
		JobType:       "metadata_harvest",
		DisplayName:   "文件目录采集",
		OwnerModule:   "collector",
		Icon:          "📂",
		ScheduleModes: []jobcenter.ScheduleMode{jobcenter.ModeCron, jobcenter.ModeTriggered, jobcenter.ModeOnce},
		Metrics:       []string{"files_total", "done", "failed", "pending"},
		DetailView:    jobcenter.DetailView{Mode: "deep_link", URL: "file-directory-collector.html?collector={run_id}"},
	}
	exec := func(ctx context.Context, params map[string]any) (jobcenter.ExecResult, error) {
		cid, _ := params["collector_id"].(string)
		col, err := getCollector(ctx, cid)
		if err != nil {
			return jobcenter.ExecResult{}, err
		}
		items, err := svc.Profile(ctx, col)
		if err != nil {
			return jobcenter.ExecResult{}, err
		}
		// 汇总成统一信封的 metrics 摘要
		m := map[string]any{"files_total": len(items)}
		counts := map[FileStatus]int{}
		for _, it := range items {
			counts[it.Status]++
		}
		m["done"] = counts[FileDone]
		m["failed"] = counts[FileFailed]
		m["pending"] = counts[FilePending]
		return jobcenter.ExecResult{Metrics: m, ProvenanceRef: "collector:" + cid}, nil
	}
	return jc.RegisterType(desc, exec)
}

// Package harvestapp embeds the cognitive center web frontend (built from apps/web-pc)
// for serving from the dintal-harvest Go backend.
//
// 构建前置：先执行 `pnpm build:prod:web-pc` 产出 apps/web-pc/dist，
// 再将 apps/web-pc/dist 拷贝或软链到本仓根的 dist/ 目录，
// 方可被 //go:embed dist/* 嵌入。
package harvestapp

import (
	"embed"
	"io/fs"
	"net/http"
)

//go:embed dist/*
var distFS embed.FS

// Handler returns an http.Handler serving the embedded frontend static assets.
// Vite base is relative ('./'), and the SPA uses hash history, so no
// catch-all fallback is needed — all routes resolve client-side.
func Handler() http.Handler {
	sub, err := fs.Sub(distFS, "dist")
	if err != nil {
		panic(err)
	}
	return http.FileServer(http.FS(sub))
}

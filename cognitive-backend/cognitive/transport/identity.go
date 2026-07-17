package transport

import (
	"context"
	"net/http"
)

// 身份透传:harvest 自身不做鉴权,只信任上游(DinTalClaw nexus bridge)在每个请求
// 上注入的身份 header。bridge 从已鉴权的会话取当前用户,服务端注入,前端不经手,
// 因此这里读到的身份不可被前端伪造。
const (
	headerUserID = "X-User-Id"
	headerOrgID  = "X-Org-Id"
)

type identityCtxKey int

const (
	ctxKeyUserID identityCtxKey = iota
	ctxKeyOrgID
)

// withIdentity 从请求 header 提取当前用户/组织身份并放入 context,供下游 handler 读取。
// 缺失时放空字符串,不拒绝请求——是否要求身份由具体 handler 自行判断。
func withIdentity(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		ctx := r.Context()
		ctx = context.WithValue(ctx, ctxKeyUserID, r.Header.Get(headerUserID))
		ctx = context.WithValue(ctx, ctxKeyOrgID, r.Header.Get(headerOrgID))
		next.ServeHTTP(w, r.WithContext(ctx))
	})
}

// UserID 返回当前请求的用户 id;上游未注入时返回空字符串。
func UserID(ctx context.Context) string {
	v, _ := ctx.Value(ctxKeyUserID).(string)
	return v
}

// OrgID 返回当前请求的组织 id;上游未注入时返回空字符串。
func OrgID(ctx context.Context) string {
	v, _ := ctx.Value(ctxKeyOrgID).(string)
	return v
}

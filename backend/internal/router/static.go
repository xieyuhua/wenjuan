package router

import (
	"os"
	"path/filepath"
	"strings"

	"github.com/gin-gonic/gin"

	"formcenter/internal/pkg/apperr"
	"formcenter/internal/pkg/response"
)

// mountWeb 托管前端静态文件（存在 ./web 即生效，单端口即可访问前后端）
func mountWeb(r *gin.Engine, base string) {
	dir := "./web"
	if !dirExists(dir) {
		// 没有前端产物时给出可定位的提示，而不是干巴巴的 404
		r.NoRoute(func(c *gin.Context) {
			path := c.Request.URL.Path
			if strings.HasPrefix(path, base) || strings.HasPrefix(path, "/uploads") {
				response.Fail(c, apperr.NotFound("接口不存在"))
				return
			}
			c.Data(200, "text/html; charset=utf-8", []byte(frontendMissingPage))
		})
		return
	}

	r.Static("/assets", filepath.Join(dir, "assets"))
	r.StaticFile("/favicon.ico", filepath.Join(dir, "favicon.ico"))
	r.NoRoute(func(c *gin.Context) {
		path := c.Request.URL.Path
		if strings.HasPrefix(path, base) || strings.HasPrefix(path, "/uploads") {
			response.Fail(c, apperr.NotFound("接口不存在"))
			return
		}
		// 静态资源缺失必须返回 404：否则浏览器把 index.html(html) 当成 js/css 解析，
		// 发版后仍开着旧页面的客户端会「页面空白/内容区为空」且没有任何提示
		if strings.HasPrefix(path, "/assets/") {
			c.String(404, "asset not found")
			return
		}
		c.File(filepath.Join(dir, "index.html"))
	})
}

func dirExists(p string) bool {
	st, err := os.Stat(p)
	return err == nil && st.IsDir()
}

const frontendMissingPage = `<!doctype html>
<html lang="zh-CN"><head><meta charset="utf-8"><title>前端未部署 - 企业内部表单中心</title>
<style>body{font-family:system-ui,-apple-system,"Segoe UI",sans-serif;background:#f4f6fb;margin:0;padding:48px;color:#1f2937}
.card{max-width:720px;margin:0 auto;background:#fff;border-radius:14px;padding:28px 32px;box-shadow:0 10px 30px rgba(20,60,130,.1)}
h1{font-size:20px;margin:0 0 12px;color:#2563eb}code{background:#f1f5f9;padding:2px 6px;border-radius:5px;font-size:13px}
li{margin:6px 0;line-height:1.7}</style></head>
<body><div class="card"><h1>后端已启动，但没有找到前端静态文件</h1>
<p>当前 Go 服务的工作目录下没有 <code>web/</code> 目录，所以页面无法加载（这就是刚才看到的 404）。</p>
<ol><li>构建前端：<code>cd frontend &amp;&amp; pnpm install &amp;&amp; pnpm build</code></li>
<li>把产物复制到后端工作目录：<code>cp -r frontend/dist/* backend/web/</code>（Windows：<code>Copy-Item dist\* ..\backend\web -Recurse -Force</code>）</li>
<li>确认服务工作目录就是包含 <code>web/</code> 的那一层（systemd 的 <code>WorkingDirectory</code>），然后重启服务</li>
<li>或者改用 Nginx 托管 <code>dist</code> 并反代 <code>/api</code>（见 docs/部署运维.md 方案 B）</li></ol>
<p>自检接口：<code>/healthz</code> 或 <code>/api/healthz</code> 返回里的 <code>web</code> 字段应为 <code>true</code>。</p>
</div></body></html>`

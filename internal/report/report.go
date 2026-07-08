package report

import (
    "encoding/json"
    "fmt"
    "html/template"
    "os"
    "path/filepath"
    "time"

    "github.com/solucao21/s21-linux-doctor/internal/core"
)

type Paths struct { Markdown, HTML, JSON string }

func WriteReports(r core.Result, outDir string) (Paths, error) {
    ts := time.Now().Format("20060102-150405")
    p := Paths{Markdown: filepath.Join(outDir, ts+"-s21-linux-doctor-go.md"), HTML: filepath.Join(outDir, ts+"-s21-linux-doctor-go.html"), JSON: filepath.Join(outDir, ts+"-s21-linux-doctor-go.json")}
    b,_ := json.MarshalIndent(r,"","  "); if err:=os.WriteFile(p.JSON,b,0644); err!=nil { return p,err }
    if err:=os.WriteFile(p.Markdown, []byte(markdown(r)),0644); err!=nil { return p,err }
    f,err:=os.Create(p.HTML); if err!=nil { return p,err }; defer f.Close(); return p, htmlTpl.Execute(f,r)
}

func PrintJSON(r core.Result) { b,_:=json.MarshalIndent(r,"","  "); fmt.Println(string(b)) }

func markdown(r core.Result) string { s:=fmt.Sprintf("# S21 Linux Doctor Go\n\n- Version: %s\n- Profile: %s\n- Score: %d/100\n- Started: %s\n- Finished: %s\n\n## Findings\n\n| Doctor | Severity | Message | Fix |\n|---|---:|---|---|\n", r.Version,r.Profile,r.Score,r.StartedAt.Format(time.RFC3339),r.FinishedAt.Format(time.RFC3339)); for _,f:=range r.Findings { s+=fmt.Sprintf("| %s | %s | %s | %s |\n", esc(f.Doctor), f.Severity, esc(f.Message), esc(f.Fix)) }; return s }
func esc(s string) string { if s=="" { return "" }; return template.HTMLEscapeString(s) }

var htmlTpl = template.Must(template.New("r").Parse(`<!doctype html><html><head><meta charset="utf-8"><title>S21 Linux Doctor</title><style>body{font-family:system-ui;margin:40px}table{border-collapse:collapse;width:100%}td,th{border:1px solid #ddd;padding:8px}.OK{color:green}.WARN{color:#9a6700}.ERROR{color:#b00020}.INFO{color:#555}</style></head><body><h1>S21 Linux Doctor Go</h1><p><b>Score:</b> {{.Score}}/100<br><b>Profile:</b> {{.Profile}}<br><b>Version:</b> {{.Version}}</p><table><tr><th>Doctor</th><th>Severity</th><th>Message</th><th>Fix</th></tr>{{range .Findings}}<tr><td>{{.Doctor}}</td><td class="{{.Severity}}">{{.Severity}}</td><td>{{.Message}}</td><td>{{.Fix}}</td></tr>{{end}}</table></body></html>`))

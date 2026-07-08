package doctors

import (
    "context"
    "fmt"
    "os"
    "path/filepath"
    "regexp"
    "strings"

    "github.com/solucao21/s21-linux-doctor/internal/core"
)

func ok(d,m string) core.Finding { return core.Finding{Doctor:d,Severity:core.OK,Message:m} }
func warn(d,m,fix string) core.Finding { return core.Finding{Doctor:d,Severity:core.Warn,Message:m,Fix:fix} }
func errf(d,m,fix string) core.Finding { return core.Finding{Doctor:d,Severity:core.Error,Message:m,Fix:fix} }

type SystemDoctor struct{}
func (SystemDoctor) Name() string { return "System" }
func (SystemDoctor) Run(ctx context.Context, cfg core.Config) []core.Finding {
    d := "System"; var fs []core.Finding
    if b, e := os.ReadFile("/etc/os-release"); e == nil { fs = append(fs, ok(d, firstPrettyLine(string(b)))) } else { fs = append(fs, errf(d,"/etc/os-release não encontrado","verifique a instalação do sistema")) }
    if out, e := core.Command(ctx,"uname","-r"); e==nil { fs=append(fs, ok(d,"Kernel: "+out)) }
    if out, e := core.Command(ctx,"dpkg","--print-architecture"); e==nil { fs=append(fs, ok(d,"Arquitetura principal: "+out)) }
    if out, e := core.Command(ctx,"dpkg","--print-foreign-architectures"); e==nil && strings.TrimSpace(out)!="" { fs=append(fs,warn(d,"Arquiteturas estrangeiras habilitadas: "+out,"mantenha i386 se usa Wine/Steam; caso contrário remova com dpkg --remove-architecture i386")) }
    return fs
}
func firstPrettyLine(s string) string { for _, line := range strings.Split(s,"\n") { if strings.HasPrefix(line,"PRETTY_NAME=") { return "Sistema: "+strings.Trim(strings.TrimPrefix(line,"PRETTY_NAME="),"\"") } }; return "Sistema detectado" }

type APTDoctor struct{}
func (APTDoctor) Name() string { return "APT" }
func (APTDoctor) Run(ctx context.Context, cfg core.Config) []core.Finding {
    d := "APT"; var fs []core.Finding
    missing := scanListFiles()
    if len(missing)==0 { fs=append(fs, ok(d,"Todos os repositórios externos .list ativos possuem Signed-By")) } else { for _, m := range missing { fs=append(fs,warn(d,"Repositório sem Signed-By: "+m,"migre a chave para /etc/apt/keyrings e adicione signed-by=...")) } }
    if out, e := core.Command(ctx,"apt","update"); e==nil { if n:=upgradableCount(out); n>0 { fs=append(fs,warn(d,fmt.Sprintf("%d pacotes podem ser atualizados",n),"execute sudo apt upgrade")) } else { fs=append(fs, ok(d,"apt update sem pacotes pendentes")) } } else { fs=append(fs,errf(d,"apt update falhou",out)) }
    if out, e := core.Command(ctx,"dpkg","--audit"); e==nil && strings.TrimSpace(out)=="" { fs=append(fs, ok(d,"dpkg --audit sem pendências")) } else if strings.TrimSpace(out)!="" { fs=append(fs,errf(d,"dpkg tem pendências",out)) }
    return fs
}
func scanListFiles() []string { var out []string; files,_:=filepath.Glob("/etc/apt/sources.list.d/*.list"); re:=regexp.MustCompile(`(?i)^\s*deb\s+(\[[^]]*\]\s+)?https?://`); for _, f:= range files { b,e:=os.ReadFile(f); if e!=nil {continue}; for _, line := range strings.Split(string(b),"\n") { t:=strings.TrimSpace(line); if t==""||strings.HasPrefix(t,"#"){continue}; if re.MatchString(t)&&!strings.Contains(strings.ToLower(t),"signed-by="){ out=append(out,f+": "+t) } } }; return out }
func upgradableCount(s string) int { re:=regexp.MustCompile(`(?m)(\d+) pacotes podem ser atualizados|([0-9]+) packages can be upgraded`); m:=re.FindStringSubmatch(s); for _, x:=range m[1:] { if x!="" { var n int; fmt.Sscanf(x,"%d",&n); return n } }; return 0 }

type DockerDoctor struct{}
func (DockerDoctor) Name() string { return "Docker" }
func (DockerDoctor) Run(ctx context.Context, cfg core.Config) []core.Finding { d:="Docker"; var fs []core.Finding; if !core.Exists(ctx,"docker") { return []core.Finding{warn(d,"Docker não encontrado","instale docker se este host for usado para containers")} }; fs=append(fs,ok(d,"docker: "+core.Which(ctx,"docker"))); if _,e:=core.Command(ctx,"systemctl","is-active","--quiet","docker"); e==nil { fs=append(fs,ok(d,"serviço docker ativo")) } else { fs=append(fs,warn(d,"serviço docker inativo","sudo systemctl enable --now docker")) }; return fs }

type PHPDoctor struct{}
func (PHPDoctor) Name() string { return "PHP" }
func (PHPDoctor) Run(ctx context.Context, cfg core.Config) []core.Finding { d:="PHP"; if !core.Exists(ctx,"php") { return []core.Finding{warn(d,"PHP não encontrado","instale PHP se este host desenvolve Laravel/PHP")} }; var fs []core.Finding; v,_:=core.Command(ctx,"php","-v"); fs=append(fs,ok(d,strings.Split(v,"\n")[0])); mods,_:=core.Command(ctx,"php","-m"); ml:=strings.ToLower(mods); need:=[]string{"bcmath","curl","gd","intl","mbstring","opcache","pdo","pdo_mysql","sqlite3","xml","zip"}; for _, n:= range need { if strings.Contains(ml,strings.ToLower(n)) { fs=append(fs,ok(d,"PHP ext "+n+" ativa")) } else { fs=append(fs,warn(d,"PHP ext "+n+" ausente","instale/habilite php8.4-"+n)) } }; if core.Exists(ctx,"composer") { c,_:=core.Command(ctx,"composer","--version"); fs=append(fs,ok(d,c)) } else { fs=append(fs,warn(d,"Composer ausente","instale composer")) }; return fs }

type NodeDoctor struct{}
func (NodeDoctor) Name() string { return "Node" }
func (NodeDoctor) Run(ctx context.Context, cfg core.Config) []core.Finding { d:="Node"; var fs []core.Finding; for _, b:=range []string{"node","npm","pnpm","corepack"} { if core.Exists(ctx,b) { v,_:=core.Command(ctx,b,"--version"); fs=append(fs,ok(d,b+": "+v+" em "+core.Which(ctx,b))) } else { sev := core.Warn; if b=="pnpm" && cfg.Profile!="desktop-dev" { sev=core.Info }; fs=append(fs,core.Finding{Doctor:d,Severity:sev,Message:b+" não encontrado",Fix:"instale "+b+" se for necessário"}) } }; return fs }

type GitDoctor struct{}
func (GitDoctor) Name() string { return "Git" }
func (GitDoctor) Run(ctx context.Context, cfg core.Config) []core.Finding { d:="Git"; var fs []core.Finding; if !core.Exists(ctx,"git") { return []core.Finding{errf(d,"git não encontrado","sudo apt install git")} }; v,_:=core.Command(ctx,"git","--version"); fs=append(fs,ok(d,v)); for _, k:=range []string{"user.name","user.email"} { if out,_:=core.Command(ctx,"git","config","--global",k); out!="" { fs=append(fs,ok(d,"git "+k+" configurado")) } else { fs=append(fs,warn(d,"git "+k+" ausente","git config --global "+k+" ...")) } }; home,_:=os.UserHomeDir(); if _,e:=os.Stat(filepath.Join(home,".ssh")); e==nil { fs=append(fs,ok(d,"~/.ssh existe")) } else { fs=append(fs,warn(d,"~/.ssh ausente","crie chaves SSH se usa Git via SSH")) }; return fs }

type SecurityDoctor struct{}
func (SecurityDoctor) Name() string { return "Security" }
func (SecurityDoctor) Run(ctx context.Context, cfg core.Config) []core.Finding { d:="Security"; var fs []core.Finding; if core.Exists(ctx,"ufw") { out,_:=core.Command(ctx,"sh","-c","sudo -n ufw status 2>/dev/null || ufw status 2>/dev/null || true"); if strings.Contains(strings.ToLower(out),"active") || strings.Contains(strings.ToLower(out),"ativo") { fs=append(fs,ok(d,"UFW ativo")) } else { sev:=core.Warn; if cfg.Profile=="desktop-dev" { sev=core.Info }; fs=append(fs,core.Finding{Doctor:d,Severity:sev,Message:"UFW inativo",Fix:"em servidor/VPS considere sudo ufw enable"}) } } ; if _,e:=os.Stat("/etc/ssh/sshd_config"); e==nil { fs=append(fs,ok(d,"sshd_config encontrado")) } else { fs=append(fs,core.Finding{Doctor:d,Severity:core.Info,Message:"sshd_config não encontrado",Detail:"normal em desktop sem servidor SSH"}) }; return fs }

type PerformanceDoctor struct{}
func (PerformanceDoctor) Name() string { return "Performance" }
func (PerformanceDoctor) Run(ctx context.Context, cfg core.Config) []core.Finding { d:="Performance"; var fs []core.Finding; if out,e:=core.Command(ctx,"uptime"); e==nil { fs=append(fs,ok(d,"Carga: "+out)) }; if out,e:=core.Command(ctx,"free","-h"); e==nil { lines:=strings.Split(out,"\n"); if len(lines)>1 { fs=append(fs,ok(d,"Memória: "+strings.Join(strings.Fields(lines[1])," "))) } }; if out,e:=core.Command(ctx,"df","-h","/"); e==nil { lines:=strings.Split(out,"\n"); if len(lines)>1 { fs=append(fs,ok(d,"Disco raiz: "+strings.Join(strings.Fields(lines[1])," "))) } }; return fs }

type ToolsDoctor struct{}
func (ToolsDoctor) Name() string { return "Tools" }
func (ToolsDoctor) Run(ctx context.Context, cfg core.Config) []core.Finding { d:="Tools"; var fs []core.Finding; for _, b:=range []string{"google-chrome","brave-browser","vivaldi","opera","microsoft-edge","code","cursor","antigravity","docker","git","php","composer","node","npm","nginx"} { if core.Exists(ctx,b) { fs=append(fs,ok(d,b+": "+core.Which(ctx,b))) } }; return fs }

package core

import (
    "context"
    "os/exec"
    "sort"
    "strings"
    "time"
)

type Severity string

const (
    OK Severity = "OK"
    Info Severity = "INFO"
    Warn Severity = "WARN"
    Error Severity = "ERROR"
)

type Config struct {
    Profile string
    Fix bool
    AssumeYes bool
    OutDir string
    Version string
}

type Finding struct {
    Doctor string `json:"doctor"`
    Severity Severity `json:"severity"`
    Message string `json:"message"`
    Detail string `json:"detail,omitempty"`
    Fix string `json:"fix,omitempty"`
}

type Doctor interface {
    Name() string
    Run(context.Context, Config) []Finding
}

type Result struct {
    Version string `json:"version"`
    Profile string `json:"profile"`
    StartedAt time.Time `json:"started_at"`
    FinishedAt time.Time `json:"finished_at"`
    Score int `json:"score"`
    Findings []Finding `json:"findings"`
}

type Suite struct { cfg Config; doctors []Doctor }

func NewSuite(cfg Config) *Suite { return &Suite{cfg: cfg} }
func (s *Suite) Add(d Doctor) { s.doctors = append(s.doctors, d) }
func (s *Suite) Run(ctx context.Context) Result {
    r := Result{Version: s.cfg.Version, Profile: s.cfg.Profile, StartedAt: time.Now()}
    for _, d := range s.doctors { r.Findings = append(r.Findings, d.Run(ctx, s.cfg)...)}
    r.FinishedAt = time.Now(); r.Score = Score(r.Findings, s.cfg.Profile); return r
}

func (r Result) HasWarningsOrErrors() bool { for _, f := range r.Findings { if f.Severity==Warn || f.Severity==Error { return true } }; return false }
func (r Result) TopFindings(n int) []Finding {
    fs := append([]Finding(nil), r.Findings...)
    weight := map[Severity]int{Error:0, Warn:1, Info:2, OK:3}
    sort.SliceStable(fs, func(i,j int) bool { return weight[fs[i].Severity] < weight[fs[j].Severity] })
    var out []Finding
    for _, f := range fs { if f.Severity != OK { out = append(out, f); if len(out)>=n { break } } }
    return out
}

func Score(fs []Finding, profile string) int {
    score := 100
    for _, f := range fs {
        if f.Severity == Error { score -= 8 }
        if f.Severity == Warn { score -= 3 }
    }
    if score < 0 { return 0 }; return score
}

func Command(ctx context.Context, name string, args ...string) (string, error) {
    c := exec.CommandContext(ctx, name, args...)
    b, err := c.CombinedOutput()
    return strings.TrimSpace(string(b)), err
}

func Exists(ctx context.Context, bin string) bool { _, err := exec.LookPath(bin); return err == nil }
func Which(ctx context.Context, bin string) string { p, _ := exec.LookPath(bin); return p }

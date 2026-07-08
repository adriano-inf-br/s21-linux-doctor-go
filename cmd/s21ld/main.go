package main

import (
    "context"
    "flag"
    "fmt"
    "os"
    "path/filepath"
    "time"

    "github.com/solucao21/s21-linux-doctor/internal/core"
    "github.com/solucao21/s21-linux-doctor/internal/doctors"
    "github.com/solucao21/s21-linux-doctor/internal/report"
)

var version = "0.1.0-alpha"

func main() {
    var profile string
    var outDir string
    var fix bool
    var yes bool
    var jsonOut bool
    flag.StringVar(&profile, "profile", "desktop-dev", "profile: desktop-dev, vps, docker-host, server")
    flag.StringVar(&outDir, "out", "", "output directory for reports")
    flag.BoolVar(&fix, "fix", false, "enable safe fixes")
    flag.BoolVar(&yes, "yes", false, "assume yes for safe fixes")
    flag.BoolVar(&jsonOut, "json", false, "print JSON summary to stdout")
    flag.Parse()

    if outDir == "" {
        home, _ := os.UserHomeDir()
        outDir = filepath.Join(home, "s21-linux-doctor-reports")
    }
    _ = os.MkdirAll(outDir, 0755)

    ctx, cancel := context.WithTimeout(context.Background(), 5*time.Minute)
    defer cancel()

    cfg := core.Config{Profile: profile, Fix: fix, AssumeYes: yes, OutDir: outDir, Version: version}
    suite := core.NewSuite(cfg)
    suite.Add(doctors.SystemDoctor{})
    suite.Add(doctors.APTDoctor{})
    suite.Add(doctors.DockerDoctor{})
    suite.Add(doctors.PHPDoctor{})
    suite.Add(doctors.NodeDoctor{})
    suite.Add(doctors.GitDoctor{})
    suite.Add(doctors.SecurityDoctor{})
    suite.Add(doctors.PerformanceDoctor{})
    suite.Add(doctors.ToolsDoctor{})

    result := suite.Run(ctx)
    paths, err := report.WriteReports(result, outDir)
    if err != nil {
        fmt.Fprintf(os.Stderr, "report error: %v\n", err)
        os.Exit(2)
    }

    if jsonOut {
        report.PrintJSON(result)
        return
    }

    fmt.Printf("S21 Linux Doctor Go %s\n", version)
    fmt.Printf("Profile: %s\n", profile)
    fmt.Printf("Score: %d/100\n", result.Score)
    fmt.Printf("Markdown: %s\n", paths.Markdown)
    fmt.Printf("HTML:     %s\n", paths.HTML)
    fmt.Printf("JSON:     %s\n", paths.JSON)
    if result.HasWarningsOrErrors() {
        fmt.Println("\nTop findings:")
        for _, f := range result.TopFindings(10) {
            fmt.Printf("- [%s] %s: %s\n", f.Severity, f.Doctor, f.Message)
        }
    }
}

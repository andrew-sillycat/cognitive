// ontologyctl 是 OSDK Core 的命令行工具，承担本体包的导入、检视、列表等操作。
//
// 子命令：
//
//	ontologyctl pack validate <path>            校验包的合规性，不连库
//	ontologyctl pack install  <path> [--dry-run] [--dsn ...]
//	ontologyctl pack list     [--dsn ...]
//
// 全局参数：
//
//	--dsn   MySQL DSN，默认 ontology:ontology@tcp(127.0.0.1:3306)/dintal-ontology?parseTime=true
//	--json  以 JSON 输出（脚本管道用）
package main

import (
	"context"
	"database/sql"
	"encoding/json"
	"flag"
	"fmt"
	"os"
	"strings"
	"time"

	_ "github.com/jackc/pgx/v5/stdlib"

	"dintal.io/ontology/loader"
	"dintal.io/ontology/modelpack"
	"dintal.io/ontology/store/postgres"
)

const defaultDSN = "postgres://ontology:ontology@127.0.0.1:5432/dintal_ontology?sslmode=disable"

func main() {
	if len(os.Args) < 2 {
		usage()
		os.Exit(2)
	}
	switch os.Args[1] {
	case "pack":
		runPack(os.Args[2:])
	case "instance":
		runInstance(os.Args[2:])
	case "-h", "--help", "help":
		usage()
	default:
		fmt.Fprintf(os.Stderr, "unknown command: %s\n\n", os.Args[1])
		usage()
		os.Exit(2)
	}
}

func usage() {
	fmt.Fprintf(os.Stderr, `ontologyctl — OSDK Core CLI

Usage:
  ontologyctl pack validate <path>
  ontologyctl pack install  <path> [--dry-run] [--dsn <dsn>] [--migrate] [--json]
  ontologyctl pack seed     <path> [--dry-run] [--dsn <dsn>] [--json]
  ontologyctl pack list                     [--dsn <dsn>] [--json]
  ontologyctl instance init --instance <name> --admin-dsn <dsn> --app-user <user> --app-password <password> --model-pack <path> [--install] [--seed] [--json]

Examples:
  ontologyctl pack validate arch/model-packs/enterprise-ba-process-knowledge-v0.1
  ontologyctl pack install  arch/model-packs/enterprise-ba-process-knowledge-v0.1 --migrate
  ontologyctl pack seed     arch/model-packs/enterprise-ba-process-knowledge-v0.1
  ontologyctl pack list
  ontologyctl instance init --instance dintal-car-ontology --admin-dsn "root:harvest_root@tcp(127.0.0.1:13306)/?parseTime=true" --app-user harvest --app-password harvest_pass --model-pack /Users/tianxufeng/Workspace/arch/model-packs/sales-car-v0.1 --install --seed

Default DSN: %s
`, defaultDSN)
}

func runPack(args []string) {
	if len(args) < 1 {
		fmt.Fprintln(os.Stderr, "pack: missing subcommand (validate | install | list)")
		os.Exit(2)
	}
	switch args[0] {
	case "validate":
		cmdValidate(args[1:])
	case "install":
		cmdInstall(args[1:])
	case "seed":
		cmdSeed(args[1:])
	case "list":
		cmdList(args[1:])
	default:
		fmt.Fprintf(os.Stderr, "unknown pack subcommand: %s\n", args[0])
		os.Exit(2)
	}
}

func runInstance(args []string) {
	if len(args) < 1 {
		fmt.Fprintln(os.Stderr, "instance: missing subcommand (init)")
		os.Exit(2)
	}
	switch args[0] {
	case "init":
		cmdInstanceInit(args[1:])
	default:
		fmt.Fprintf(os.Stderr, "unknown instance subcommand: %s\n", args[0])
		os.Exit(2)
	}
}

// === instance init ===

func cmdInstanceInit(args []string) {
	fs := flag.NewFlagSet("instance init", flag.ExitOnError)
	instance := fs.String("instance", "", "Ontology instance database name")
	adminDSN := fs.String("admin-dsn", "", "Admin MySQL DSN without target database")
	appUser := fs.String("app-user", "", "Application MySQL user")
	appPassword := fs.String("app-password", "", "Application MySQL password")
	appHost := fs.String("app-host", "%", "Application MySQL host for grants; empty skips grants")
	modelPackPath := fs.String("model-pack", "", "Model pack path")
	install := fs.Bool("install", false, "Install model pack definitions")
	seed := fs.Bool("seed", false, "Load model pack seed data")
	jsonOut := fs.Bool("json", false, "JSON output")
	fs.Parse(args)
	if *instance == "" || *adminDSN == "" || *appUser == "" || *modelPackPath == "" {
		fmt.Fprintln(os.Stderr, "instance init: usage: ontologyctl instance init --instance <name> --admin-dsn <dsn> --app-user <user> --app-password <password> --model-pack <path> [--install] [--seed] [--json]")
		os.Exit(2)
	}

	ctx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
	defer cancel()

	adminDB, err := sql.Open(postgres.DriverName, *adminDSN)
	if err != nil {
		emitErr(*jsonOut, "instance:open-admin", err)
		os.Exit(1)
	}
	defer adminDB.Close()
	if err := adminDB.PingContext(ctx); err != nil {
		emitErr(*jsonOut, "instance:ping-admin", fmt.Errorf("%w (DSN=%s)", err, *adminDSN))
		os.Exit(1)
	}

	instanceReport, err := postgres.EnsureInstance(ctx, adminDB, postgres.InstanceConfig{
		Name:        *instance,
		AdminDSN:    *adminDSN,
		AppUser:     *appUser,
		AppPassword: *appPassword,
		AppHost:     *appHost,
	})
	if err != nil {
		emitErr(*jsonOut, "instance:create", err)
		os.Exit(1)
	}

	db, err := sql.Open(postgres.DriverName, instanceReport.AppDSN)
	if err != nil {
		emitErr(*jsonOut, "instance:open-app", err)
		os.Exit(1)
	}
	defer db.Close()
	if err := db.PingContext(ctx); err != nil {
		emitErr(*jsonOut, "instance:ping-app", fmt.Errorf("%w (DSN=%s)", err, instanceReport.AppDSN))
		os.Exit(1)
	}
	if err := postgres.Migrate(ctx, db); err != nil {
		emitErr(*jsonOut, "instance:migrate", err)
		os.Exit(1)
	}

	pack, err := loader.LoadPack(*modelPackPath)
	if err != nil {
		emitErr(*jsonOut, "instance:load-pack", err)
		os.Exit(1)
	}

	report := map[string]any{
		"status":   "ok",
		"instance": instanceReport,
		"model_pack": map[string]any{
			"name":    pack.Manifest.Name,
			"version": pack.Manifest.Version,
		},
	}
	if *install {
		installReport, err := modelpack.Install(ctx, db, &modelpack.InstallInput{Manifest: pack.Manifest, Model: pack.Model, ContentHash: pack.ContentHash}, false)
		if err != nil {
			emitErr(*jsonOut, "instance:install", err)
			os.Exit(1)
		}
		report["install"] = installReport
	}
	if *seed {
		seeds, files, err := modelpack.LoadSeedFiles(pack.RootPath, pack.Manifest)
		if err != nil {
			emitErr(*jsonOut, "instance:seed-read", err)
			os.Exit(1)
		}
		seedReport, err := modelpack.Seed(ctx, db, pack.Manifest, seeds, false)
		if err != nil {
			emitErr(*jsonOut, "instance:seed", err)
			os.Exit(1)
		}
		seedReport.Files = files
		report["seed"] = seedReport
	}

	if *jsonOut {
		emitJSON(report)
		return
	}
	fmt.Printf("✓ ontology instance %s initialized\n", instanceReport.Name)
	fmt.Printf("  app_dsn: %s\n", instanceReport.AppDSN)
	fmt.Printf("  model_pack: %s@%s\n", pack.Manifest.Name, pack.Manifest.Version)
}

// === pack validate ===

func cmdValidate(args []string) {
	fs := flag.NewFlagSet("validate", flag.ExitOnError)
	jsonOut := fs.Bool("json", false, "JSON output")
	fs.Parse(args)
	if fs.NArg() != 1 {
		fmt.Fprintln(os.Stderr, "validate: usage: ontologyctl pack validate <path>")
		os.Exit(2)
	}
	path := fs.Arg(0)

	pack, err := loader.LoadPack(path)
	if err != nil {
		emitErr(*jsonOut, "validate", err)
		os.Exit(1)
	}

	report := map[string]any{
		"status":            "ok",
		"path":              pack.RootPath,
		"name":              pack.Manifest.Name,
		"version":           pack.Manifest.Version,
		"model_pack_type":   pack.Manifest.ModelPackType,
		"industry":          pack.Manifest.Industry,
		"cognitive_domains": pack.Manifest.CognitiveDomains,
		"content_hash":      pack.ContentHash,
		"file_count":        len(pack.Files),
		"entity_count":      len(pack.Model.EntityTypes),
		"relation_count":    len(pack.Model.Relations),
		"rule_count":        len(pack.Model.Logic),
		"action_count":      len(pack.Model.Actions),
	}
	if *jsonOut {
		emitJSON(report)
		return
	}
	fmt.Printf("✓ pack %s@%s validated\n", pack.Manifest.Name, pack.Manifest.Version)
	fmt.Printf("  path:           %s\n", pack.RootPath)
	fmt.Printf("  type:           %s\n", pack.Manifest.ModelPackType)
	fmt.Printf("  industry:       %s\n", pack.Manifest.Industry)
	fmt.Printf("  cog domains:    %s\n", cogDomainKeys(pack.Manifest.CognitiveDomains))
	fmt.Printf("  content_hash:   %s\n", pack.ContentHash)
	fmt.Printf("  files:          %d\n", len(pack.Files))
	fmt.Printf("  entities:       %d\n", len(pack.Model.EntityTypes))
	fmt.Printf("  relations:      %d\n", len(pack.Model.Relations))
	fmt.Printf("  rules:          %d\n", len(pack.Model.Logic))
	fmt.Printf("  actions:        %d\n", len(pack.Model.Actions))
}

// === pack install ===

func cmdInstall(args []string) {
	fs := flag.NewFlagSet("install", flag.ExitOnError)
	dsn := fs.String("dsn", defaultDSN, "MySQL DSN")
	dryRun := fs.Bool("dry-run", false, "validate + show what would be written, no DB write")
	migrate := fs.Bool("migrate", false, "run schema migration before install")
	jsonOut := fs.Bool("json", false, "JSON output")
	fs.Parse(args)
	if fs.NArg() != 1 {
		fmt.Fprintln(os.Stderr, "install: usage: ontologyctl pack install <path> [flags]")
		os.Exit(2)
	}
	path := fs.Arg(0)

	pack, err := loader.LoadPack(path)
	if err != nil {
		emitErr(*jsonOut, "install:load", err)
		os.Exit(1)
	}

	ctx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
	defer cancel()

	db, err := sql.Open(postgres.DriverName, *dsn)
	if err != nil {
		emitErr(*jsonOut, "install:open", err)
		os.Exit(1)
	}
	defer db.Close()
	if err := db.PingContext(ctx); err != nil {
		emitErr(*jsonOut, "install:ping", fmt.Errorf("%w (DSN=%s)", err, *dsn))
		os.Exit(1)
	}
	if *migrate {
		if err := postgres.Migrate(ctx, db); err != nil {
			emitErr(*jsonOut, "install:migrate", err)
			os.Exit(1)
		}
	}

	report, err := modelpack.Install(ctx, db, &modelpack.InstallInput{
		Manifest:    pack.Manifest,
		Model:       pack.Model,
		ContentHash: pack.ContentHash,
	}, *dryRun)
	if err != nil {
		emitErr(*jsonOut, "install:write", err)
		os.Exit(1)
	}

	if *jsonOut {
		emitJSON(report)
		return
	}
	verb := "installed"
	if report.DryRun {
		verb = "(dry-run) would install"
	}
	if report.AlreadyInstalled {
		verb = "already installed (same content_hash, no-op)"
	}
	fmt.Printf("✓ %s %s@%s\n", verb, report.Name, report.Version)
	fmt.Printf("  pack_id:        %s\n", report.PackID)
	fmt.Printf("  content_hash:   %s\n", report.ContentHash)
	fmt.Printf("  entities:       %d\n", report.EntityCount)
	fmt.Printf("  relations:      %d\n", report.RelationCount)
	fmt.Printf("  rules:          %d\n", report.RuleCount)
	fmt.Printf("  actions:        %d\n", report.ActionCount)
}

// === pack seed ===

func cmdSeed(args []string) {
	fs := flag.NewFlagSet("seed", flag.ExitOnError)
	dsn := fs.String("dsn", defaultDSN, "MySQL DSN")
	dryRun := fs.Bool("dry-run", false, "show what would be loaded, no DB write")
	jsonOut := fs.Bool("json", false, "JSON output")
	fs.Parse(args)
	if fs.NArg() != 1 {
		fmt.Fprintln(os.Stderr, "seed: usage: ontologyctl pack seed <path> [flags]")
		os.Exit(2)
	}
	path := fs.Arg(0)

	pack, err := loader.LoadPack(path)
	if err != nil {
		emitErr(*jsonOut, "seed:load", err)
		os.Exit(1)
	}
	if len(pack.Manifest.SeedData) == 0 {
		emitErr(*jsonOut, "seed:empty", fmt.Errorf("manifest has no seed_data files"))
		os.Exit(1)
	}

	seeds, files, err := modelpack.LoadSeedFiles(pack.RootPath, pack.Manifest)
	if err != nil {
		emitErr(*jsonOut, "seed:read", err)
		os.Exit(1)
	}

	ctx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
	defer cancel()

	db, err := sql.Open(postgres.DriverName, *dsn)
	if err != nil {
		emitErr(*jsonOut, "seed:open", err)
		os.Exit(1)
	}
	defer db.Close()
	if err := db.PingContext(ctx); err != nil {
		emitErr(*jsonOut, "seed:ping", fmt.Errorf("%w (DSN=%s)", err, *dsn))
		os.Exit(1)
	}

	report, err := modelpack.Seed(ctx, db, pack.Manifest, seeds, *dryRun)
	if err != nil {
		emitErr(*jsonOut, "seed:write", err)
		os.Exit(1)
	}
	report.Files = files

	if *jsonOut {
		emitJSON(report)
		return
	}
	verb := "loaded"
	if report.DryRun {
		verb = "(dry-run) would load"
	}
	fmt.Printf("✓ %s seed data for %s@%s\n", verb, pack.Manifest.Name, pack.Manifest.Version)
	fmt.Printf("  files:          %s\n", strings.Join(report.Files, ", "))
	fmt.Printf("  entities:       %d\n", report.EntitiesLoaded)
	fmt.Printf("  relations:      %d\n", report.RelationsLoaded)
}

// === pack list ===

func cmdList(args []string) {
	fs := flag.NewFlagSet("list", flag.ExitOnError)
	dsn := fs.String("dsn", defaultDSN, "MySQL DSN")
	jsonOut := fs.Bool("json", false, "JSON output")
	fs.Parse(args)

	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	db, err := sql.Open(postgres.DriverName, *dsn)
	if err != nil {
		emitErr(*jsonOut, "list:open", err)
		os.Exit(1)
	}
	defer db.Close()
	if err := db.PingContext(ctx); err != nil {
		emitErr(*jsonOut, "list:ping", fmt.Errorf("%w (DSN=%s)", err, *dsn))
		os.Exit(1)
	}

	packs, err := modelpack.ListInstalled(ctx, db)
	if err != nil {
		emitErr(*jsonOut, "list:query", err)
		os.Exit(1)
	}
	if *jsonOut {
		emitJSON(packs)
		return
	}
	if len(packs) == 0 {
		fmt.Println("(no packs installed)")
		return
	}
	fmt.Printf("%-50s %-10s %-10s %-15s %-6s %-5s %-5s %-5s\n",
		"NAME", "VERSION", "STATUS", "TYPE", "ENT", "REL", "RUL", "ACT")
	for _, p := range packs {
		fmt.Printf("%-50s %-10s %-10s %-15s %-6d %-5d %-5d %-5d\n",
			truncate(p.Name, 50), p.Version, p.Status,
			shortType(p.ModelPackType),
			p.EntityCount, p.RelationCount, p.RuleCount, p.ActionCount)
	}
}

// === output helpers ===

func emitJSON(v any) {
	enc := json.NewEncoder(os.Stdout)
	enc.SetIndent("", "  ")
	enc.Encode(v)
}

func emitErr(jsonOut bool, stage string, err error) {
	if jsonOut {
		_ = json.NewEncoder(os.Stderr).Encode(map[string]string{
			"status": "error",
			"stage":  stage,
			"error":  err.Error(),
		})
		return
	}
	fmt.Fprintf(os.Stderr, "✗ %s: %s\n", stage, err)
}

func truncate(s string, n int) string {
	if len(s) <= n {
		return s
	}
	return s[:n-1] + "…"
}

func shortType(t string) string {
	switch t {
	case "l0_metamodel_pack":
		return "L0 metamodel"
	case "l1_solution_package":
		return "L1 solution"
	case "l2_tenant_increment":
		return "L2 tenant"
	}
	return t
}

func cogDomainKeys(defs []modelpack.CognitiveDomainDef) string {
	if len(defs) == 0 {
		return "(none)"
	}
	keys := make([]string, len(defs))
	for i, d := range defs {
		keys[i] = d.Key
	}
	return strings.Join(keys, ", ")
}

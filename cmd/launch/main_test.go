package main

import (
	"strings"
	"testing"

	"git.in.zhihu.com/ad-engine/tower/internal/service"
)

func TestFilterEnabledGraphs(t *testing.T) {
	config := &service.Option{
		Graphs: []service.Graph{
			{Scene: "base"},
			{Scene: "preview"},
			{Scene: "prefetch"},
		},
	}

	if err := filterEnabledGraphs(config, "preview, base"); err != nil {
		t.Fatal(err)
	}

	if len(config.Graphs) != 2 {
		t.Fatalf("graphs len = %d, want 2", len(config.Graphs))
	}
	if config.Graphs[0].Scene != "base" || config.Graphs[1].Scene != "preview" {
		t.Fatalf("graphs = %+v, want base and preview in original order", config.Graphs)
	}
}

func TestFilterEnabledGraphsUndefinedScene(t *testing.T) {
	config := &service.Option{
		Graphs: []service.Graph{{Scene: "base"}},
	}

	err := filterEnabledGraphs(config, "unknown")
	if err == nil || !strings.Contains(err.Error(), "undefined graph scenes: unknown") {
		t.Fatalf("err = %v, want undefined graph scene", err)
	}
}

func TestParseLaunchArgsMixedNamedAndPositionals(t *testing.T) {
	args, err := parseLaunchArgs([]string{
		"-graph", "base,preview",
		"config.yaml",
		"8080",
		"8081",
	})
	if err != nil {
		t.Fatal(err)
	}

	if args.EnabledGraphs != "base,preview" {
		t.Fatalf("EnabledGraphs = %q, want base,preview", args.EnabledGraphs)
	}
	wantPositionals := []string{"config.yaml", "8080", "8081"}
	if strings.Join(args.Positionals, ",") != strings.Join(wantPositionals, ",") {
		t.Fatalf("Positionals = %+v, want %+v", args.Positionals, wantPositionals)
	}
}

func TestParseLaunchArgsGraphEquals(t *testing.T) {
	args, err := parseLaunchArgs([]string{
		"config.yaml",
		"--graph=base",
		"8080",
		"8081",
	})
	if err != nil {
		t.Fatal(err)
	}

	if args.EnabledGraphs != "base" {
		t.Fatalf("EnabledGraphs = %q, want base", args.EnabledGraphs)
	}
	wantPositionals := []string{"config.yaml", "8080", "8081"}
	if strings.Join(args.Positionals, ",") != strings.Join(wantPositionals, ",") {
		t.Fatalf("Positionals = %+v, want %+v", args.Positionals, wantPositionals)
	}
}

func TestParseLaunchArgsUnknownOption(t *testing.T) {
	_, err := parseLaunchArgs([]string{"config.yaml", "-unknown"})
	if err == nil || !strings.Contains(err.Error(), "unknown launch option: -unknown") {
		t.Fatalf("err = %v, want unknown launch option", err)
	}
}

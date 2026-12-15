package domain_test

import (
	"errors"
	"testing"

	"github.com/rizkyalviandra/monoforge/internal/domain"
)

func validConfig() domain.Config {
	return domain.Config{Name: "my-app", API: domain.APIGo, Web: domain.WebReact, Mobile: domain.MobileFlutter}
}

func TestValidateName(t *testing.T) {
	tests := []struct {
		name    string
		input   string
		wantErr bool
	}{
		{"simple", "app", false},
		{"kebab", "my-app-2", false},
		{"single letter", "a", false},
		{"max length 64", "a" + repeat("b", 63), false},
		{"too long 65", "a" + repeat("b", 64), true},
		{"empty", "", true},
		{"uppercase", "MyApp", true},
		{"leading digit", "1app", true},
		{"leading dash", "-app", true},
		{"underscore", "my_app", true},
		{"space", "my app", true},
		{"slash", "my/app", true},
		{"backslash", `my\app`, true},
		{"colon", "my:app", true},
		{"trailing dash", "app-", true},
		{"double dash", "my--app", true},
		{"windows reserved con", "con", true},
		{"windows reserved nul", "nul", true},
		{"windows reserved com1", "com1", true},
		{"windows reserved lpt9", "lpt9", true},
		{"reserved prefix ok", "console", false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := domain.ValidateName(tt.input)
			if (err != nil) != tt.wantErr {
				t.Fatalf("ValidateName(%q) err = %v, wantErr %v", tt.input, err, tt.wantErr)
			}
			if err != nil && !errors.Is(err, domain.ErrInvalidName) {
				t.Fatalf("expected ErrInvalidName, got %v", err)
			}
		})
	}
}

func TestValidateModule(t *testing.T) {
	tests := []struct {
		name    string
		input   string
		wantErr bool
	}{
		{"default style", "my-app/apps/api", false},
		{"github", "github.com/acme/my-app", false},
		{"with dots tilde", "example.com/a.b/c~d_e", false},
		{"versioned", "github.com/acme/app/v2", false},
		{"empty", "", true},
		{"leading slash", "/acme/app", true},
		{"trailing slash", "acme/app/", true},
		{"double slash", "acme//app", true},
		{"dot element", "acme/./app", true},
		{"dotdot element", "acme/../app", true},
		{"space", "acme/my app", true},
		{"backslash", `acme\app`, true},
		{"element starts with dot", "acme/.hidden", true},
		{"element ends with dot", "acme/app.", true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := domain.ValidateModule(tt.input)
			if (err != nil) != tt.wantErr {
				t.Fatalf("ValidateModule(%q) err = %v, wantErr %v", tt.input, err, tt.wantErr)
			}
			if err != nil && !errors.Is(err, domain.ErrInvalidModule) {
				t.Fatalf("expected ErrInvalidModule, got %v", err)
			}
		})
	}
}

func TestConfigValidate(t *testing.T) {
	tests := []struct {
		name    string
		mutate  func(*domain.Config)
		wantErr error
	}{
		{"all slots", func(*domain.Config) {}, nil},
		{"only api", func(c *domain.Config) { c.Web, c.Mobile = domain.WebNone, domain.MobileNone }, nil},
		{"only web", func(c *domain.Config) { c.API, c.Mobile = domain.APINone, domain.MobileNone }, nil},
		{"only mobile", func(c *domain.Config) { c.API, c.Web = domain.APINone, domain.WebNone }, nil},
		{"empty slot means none", func(c *domain.Config) { c.Web, c.Mobile = "", "" }, nil},
		{"all none", func(c *domain.Config) { c.API, c.Web, c.Mobile = domain.APINone, domain.WebNone, domain.MobileNone }, domain.ErrNoActiveSlot},
		{"all empty", func(c *domain.Config) { c.API, c.Web, c.Mobile = "", "", "" }, domain.ErrNoActiveSlot},
		{"bad name", func(c *domain.Config) { c.Name = "Bad" }, domain.ErrInvalidName},
		{"bad api", func(c *domain.Config) { c.API = "php" }, domain.ErrInvalidSlot},
		{"bad web", func(c *domain.Config) { c.Web = "angular" }, domain.ErrInvalidSlot},
		{"bad mobile", func(c *domain.Config) { c.Mobile = "ionic" }, domain.ErrInvalidSlot},
		{"api value in web layer", func(c *domain.Config) { c.Web = domain.Stack("go") }, domain.ErrInvalidSlot},
		{"bad module", func(c *domain.Config) { c.Module = "a//b" }, domain.ErrInvalidModule},
		{"good module", func(c *domain.Config) { c.Module = "github.com/acme/x" }, nil},
		{"cloud aws", func(c *domain.Config) { c.Cloud = domain.CloudAWS }, nil},
		{"cloud digitalocean", func(c *domain.Config) { c.Cloud = domain.CloudDigitalOcean }, nil},
		{"cloud gcp", func(c *domain.Config) { c.Cloud = domain.CloudGCP }, nil},
		{"cloud azure", func(c *domain.Config) { c.Cloud = domain.CloudAzure }, nil},
		{"cloud none", func(c *domain.Config) { c.Cloud = domain.CloudNone }, nil},
		{"cloud empty", func(c *domain.Config) { c.Cloud = "" }, nil},
		{"bad cloud", func(c *domain.Config) { c.Cloud = "heroku" }, domain.ErrInvalidCloud},
		{"cloud is case sensitive", func(c *domain.Config) { c.Cloud = "AWS" }, domain.ErrInvalidCloud},
		{"cloud with no-infra", func(c *domain.Config) { c.Cloud, c.NoInfra = domain.CloudAWS, true }, domain.ErrCloudWithoutInfra},
		{"cloud none with no-infra", func(c *domain.Config) { c.Cloud, c.NoInfra = domain.CloudNone, true }, nil},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			c := validConfig()
			tt.mutate(&c)
			err := c.Validate()
			if tt.wantErr == nil {
				if err != nil {
					t.Fatalf("unexpected error: %v", err)
				}
				return
			}
			if !errors.Is(err, tt.wantErr) {
				t.Fatalf("err = %v, want %v", err, tt.wantErr)
			}
		})
	}
}

func TestWithDefaults(t *testing.T) {
	tests := []struct {
		name string
		in   domain.Config
		want domain.Config
	}{
		{
			name: "fills empty fields",
			in:   domain.Config{Name: "shop"},
			want: domain.Config{Name: "shop", Dir: "shop", Module: "example.com/shop/apps/api", API: domain.APINone, Web: domain.WebNone, Mobile: domain.MobileNone, Cloud: domain.CloudNone},
		},
		{
			name: "keeps explicit fields",
			in:   domain.Config{Name: "shop", Dir: "x/y", Module: "github.com/a/b", API: domain.APIRust, Web: domain.WebNuxt, Mobile: domain.MobileReactNative, Cloud: domain.CloudAWS},
			want: domain.Config{Name: "shop", Dir: "x/y", Module: "github.com/a/b", API: domain.APIRust, Web: domain.WebNuxt, Mobile: domain.MobileReactNative, Cloud: domain.CloudAWS},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := tt.in.WithDefaults(); got != tt.want {
				t.Fatalf("WithDefaults() = %+v, want %+v", got, tt.want)
			}
		})
	}
}

func TestActiveSlots(t *testing.T) {
	c := domain.Config{API: domain.APIGo, Web: domain.WebNone, Mobile: domain.MobileFlutter}
	got := c.ActiveSlots()
	want := []domain.Slot{
		{Layer: domain.LayerAPI, Stack: domain.APIGo},
		{Layer: domain.LayerMobile, Stack: domain.MobileFlutter},
	}
	if len(got) != len(want) {
		t.Fatalf("got %v, want %v", got, want)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Fatalf("slot %d = %v, want %v", i, got[i], want[i])
		}
	}
	for _, s := range got {
		if s.TemplateDir() != string(s.Layer)+"/"+string(s.Stack) {
			t.Fatalf("TemplateDir() = %q", s.TemplateDir())
		}
	}
	if got[0].OutputDir() != "apps/api" || got[1].OutputDir() != "apps/mobile" {
		t.Fatalf("OutputDir mismatch: %q %q", got[0].OutputDir(), got[1].OutputDir())
	}
}

func TestHas(t *testing.T) {
	c := domain.Config{API: domain.APITS, Web: "", Mobile: domain.MobileNone}
	tests := []struct {
		layer domain.Layer
		want  bool
	}{
		{domain.LayerAPI, true},
		{domain.LayerWeb, false},
		{domain.LayerMobile, false},
		{domain.Layer("desktop"), false},
	}
	for _, tt := range tests {
		if got := c.Has(tt.layer); got != tt.want {
			t.Errorf("Has(%s) = %v, want %v", tt.layer, got, tt.want)
		}
	}
}

func TestStacksAndCombinations(t *testing.T) {
	counts := map[domain.Layer]int{domain.LayerMobile: 3, domain.LayerAPI: 6, domain.LayerWeb: 7}
	for layer, want := range counts {
		if got := len(domain.Stacks(layer)); got != want {
			t.Errorf("Stacks(%s) = %d, want %d", layer, got, want)
		}
	}
	if got := domain.Stacks("desktop"); got != nil {
		t.Errorf("unknown layer should return nil, got %v", got)
	}

	combos := domain.AllCombinations("app")
	if len(combos) != 125 {
		t.Fatalf("AllCombinations = %d, want 125", len(combos))
	}
	seen := map[[3]domain.Stack]bool{}
	for _, c := range combos {
		if err := c.Validate(); err != nil {
			t.Fatalf("combination %+v invalid: %v", c, err)
		}
		key := [3]domain.Stack{c.API, c.Web, c.Mobile}
		if seen[key] {
			t.Fatalf("duplicate combination %v", key)
		}
		seen[key] = true
	}
}

func TestLayers(t *testing.T) {
	got := domain.Layers()
	want := []domain.Layer{domain.LayerAPI, domain.LayerWeb, domain.LayerMobile}
	if len(got) != len(want) {
		t.Fatalf("Layers() = %v", got)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Fatalf("Layers()[%d] = %v, want %v", i, got[i], want[i])
		}
	}
}

func repeat(s string, n int) string {
	out := ""
	for range n {
		out += s
	}
	return out
}

func TestClouds(t *testing.T) {
	got := domain.Clouds()
	want := []domain.Cloud{domain.CloudAWS, domain.CloudAzure, domain.CloudDigitalOcean, domain.CloudGCP, domain.CloudNone}
	if len(got) != len(want) {
		t.Fatalf("Clouds() = %v, want %v", got, want)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Fatalf("Clouds()[%d] = %q, want %q", i, got[i], want[i])
		}
	}
	got[0] = "mutated"
	if domain.Clouds()[0] != domain.CloudAWS {
		t.Fatal("Clouds() must return a copy")
	}
}

func TestHasCloud(t *testing.T) {
	tests := []struct {
		cloud domain.Cloud
		want  bool
	}{
		{domain.CloudAWS, true},
		{domain.CloudDigitalOcean, true},
		{domain.CloudGCP, true},
		{domain.CloudAzure, true},
		{domain.CloudNone, false},
		{"", false},
	}
	for _, tt := range tests {
		if got := (domain.Config{Cloud: tt.cloud}).HasCloud(); got != tt.want {
			t.Errorf("HasCloud(%q) = %v, want %v", tt.cloud, got, tt.want)
		}
	}
}

func TestCloudTemplateDir(t *testing.T) {
	tests := []struct {
		cloud domain.Cloud
		want  string
	}{
		{domain.CloudAWS, "terraform/aws"},
		{domain.CloudDigitalOcean, "terraform/digitalocean"},
		{domain.CloudGCP, "terraform/gcp"},
		{domain.CloudAzure, "terraform/azure"},
	}
	for _, tt := range tests {
		if got := tt.cloud.TemplateDir(); got != tt.want {
			t.Errorf("%q.TemplateDir() = %q, want %q", tt.cloud, got, tt.want)
		}
	}
}

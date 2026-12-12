package carve_test

import (
	"bytes"
	"context"
	"errors"
	"html/template"
	"strings"
	"testing"

	laravel "go.laravel.com"
	"go.laravel.com/laraveltest"

	"github.com/jeffersongoncalves/laravel-go-carve"
)

func TestRenderProfiles(t *testing.T) {
	client := laraveltest.New(t, laravel.Options{Packages: []laravel.Package{carve.New(func(cfg *carve.Config) {
		cfg.Profiles["plain-headings"] = carve.Profile{HeadingIDs: "off"}
	})}})
	ctx := client.Context()
	c := carve.From(ctx)
	raw := "```=html\n<b>raw</b>\n```"

	for profile, want := range map[string]string{"": "&lt;b&gt;", "trusted": "<b>raw</b>"} {
		html, err := c.Render(ctx, raw, profile)
		if err != nil || !strings.Contains(string(html), want) {
			t.Fatalf("%q: %q, %v", profile, html, err)
		}
	}
	if html, _ := c.Render(ctx, "Hi *there*", ""); html != "<p>Hi <strong>there</strong></p>" {
		t.Fatalf("html = %q", html)
	}
	if _, err := c.Render(ctx, "x", "missing"); err == nil {
		t.Fatal("unknown profile accepted")
	}
	if text, _ := c.PlainText(ctx, "# Title\n\nHi *there*"); text != "Title\n\nHi there" {
		t.Fatalf("plain = %q", text)
	}
}

func TestValidate(t *testing.T) {
	c := carve.WithConfig(carve.DefaultConfig())
	ctx := context.Background()
	var invalid *carve.InvalidError
	cases := []struct {
		source string
		rule   carve.Rule
		ok     bool
	}{
		{"", carve.Rule{Lint: true}, true},
		{"# Title", carve.Rule{}, true},
		{"# Title", carve.Rule{Preset: "comment"}, false},
		{"Hi *there*", carve.Rule{Preset: "comment"}, true},
		{"**bold**", carve.Rule{}, true},
		{"**bold**", carve.Rule{Lint: true}, false},
		{"héllo", carve.Rule{MaxLength: 5}, true},
		{"héllo!", carve.Rule{MaxLength: 5}, false},
	}
	for _, tc := range cases {
		err := c.Validate(ctx, tc.source, tc.rule)
		if tc.ok && err != nil || !tc.ok && !errors.As(err, &invalid) {
			t.Errorf("%q %+v: %v", tc.source, tc.rule, err)
		}
	}
}

func TestTemplateFuncs(t *testing.T) {
	c := carve.WithConfig(carve.DefaultConfig())
	tpl := template.Must(template.New("x").Funcs(c.Funcs(context.Background())).Parse(`{{ carve . }}|{{ carvePlain . }}`))
	var out bytes.Buffer
	if err := tpl.Execute(&out, "Hi *there*"); err != nil || out.String() != "<p>Hi <strong>there</strong></p>|Hi there" {
		t.Fatalf("%q, %v", out.String(), err)
	}
}

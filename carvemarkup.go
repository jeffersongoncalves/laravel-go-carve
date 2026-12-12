// Package carve renders and validates Carve markup (https://markup-engine.github.io/carve/)
// in Laravel for Go apps: named render profiles, a validation rule (preset, strict, lint, max
// length), a plain-text excerpt and a template function.
//
// A Go take on markup-carve/laravel-carve, built on markup-carve/carve-go.
package carve

import (
	"context"
	"fmt"
	"html/template"
	"strings"
	"unicode/utf8"

	engine "github.com/markup-carve/carve-go"
	laravel "go.laravel.com"
)

// Profile is a render profile: carve-go options under a name.
type Profile = engine.Options

// Config holds the profiles and the default one's name.
type Config struct {
	Default  string             // CARVE_DEFAULT_PROFILE, default "default"
	Profiles map[string]Profile // "default" (safe), "comment" (comment preset) and "trusted" (raw HTML) out of the box
}

// DefaultConfig mirrors laravel-carve's profiles.
func DefaultConfig() Config {
	return Config{Default: "default", Profiles: map[string]Profile{
		"default": {},
		"comment": {Profile: "comment"},
		"trusted": {RawHTML: true},
	}}
}

// Carve is the service.
type Carve struct {
	configure []func(cfg *Config)
	config    Config
}

// New returns the package; configure funcs run after the env is read.
func New(configure ...func(cfg *Config)) *Carve {
	return &Carve{configure: configure, config: DefaultConfig()}
}

// WithConfig returns a service outside the framework.
func WithConfig(cfg Config) *Carve { return &Carve{config: cfg} }

func (c *Carve) Register(app *laravel.Registrar) error {
	cfg := DefaultConfig()
	cfg.Default = app.Env().String("CARVE_DEFAULT_PROFILE", cfg.Default)
	for _, configure := range c.configure {
		configure(&cfg)
	}
	if _, ok := cfg.Profiles[cfg.Default]; !ok {
		return fmt.Errorf("carve: default profile %q is not defined", cfg.Default)
	}
	c.config = cfg
	app.Services(c)
	return nil
}

// From returns the service installed on ctx's application.
func From(ctx context.Context) *Carve { return laravel.ServicesOf[*Carve](ctx) }

// Config returns the settings in use.
func (c *Carve) Config() Config { return c.config }

func (c *Carve) profile(name string) (Profile, error) {
	if name == "" {
		name = c.config.Default
	}
	p, ok := c.config.Profiles[name]
	if !ok {
		return p, fmt.Errorf("carve: unknown profile %q", name)
	}
	return p, nil
}

// Render turns Carve source into HTML with a profile ("" = the default one).
func (c *Carve) Render(ctx context.Context, source, profile string) (template.HTML, error) {
	p, err := c.profile(profile)
	if err != nil {
		return "", err
	}
	html, err := engine.RenderContext(ctx, source, engine.OutputHTML, p)
	return template.HTML(html), err // the engine escapes unless the profile allows raw HTML
}

// PlainText is the source as plain text, for table cells and excerpts.
func (c *Carve) PlainText(ctx context.Context, source string) (string, error) {
	text, err := engine.Write(ctx, source, string(engine.OutputPlainText), engine.Options{})
	return strings.TrimSpace(text), err
}

// Lint returns the source's lint findings (such as Markdown's **bold**).
func (c *Carve) Lint(ctx context.Context, source string) ([]engine.Diagnostic, error) {
	return engine.Lint(ctx, source, engine.LintOptions{})
}

// Rule validates Carve source. The zero value only checks that it renders.
type Rule struct {
	Preset    string // fail on markup the preset does not allow (comment, ...)
	Strict    bool   // fail on parse and render warnings
	Lint      bool   // fail on lint findings
	MaxLength int    // characters, 0 = no limit
}

// InvalidError is source a Rule refused; its message is what to show next to the field.
type InvalidError struct{ Reason string }

func (e *InvalidError) Error() string { return "not valid Carve markup: " + e.Reason }

// Validate checks source against rule: nil when valid (or empty), an *InvalidError when refused,
// another error when the engine failed.
func (c *Carve) Validate(ctx context.Context, source string, rule Rule) error {
	if source == "" {
		return nil
	}
	if rule.MaxLength > 0 && utf8.RuneCountInString(source) > rule.MaxLength {
		return &InvalidError{fmt.Sprintf("must not exceed %d characters", rule.MaxLength)}
	}
	result, err := engine.RenderWithDiagnostics(ctx, source, engine.Options{Profile: rule.Preset})
	if err != nil {
		return err
	}
	for _, d := range result.Diagnostics {
		if strings.HasPrefix(d.Code, "profile-") {
			return &InvalidError{fmt.Sprintf("markup is not allowed by the %s preset", rule.Preset)}
		}
		if rule.Strict && (d.Severity == "warning" || d.Severity == "error") {
			return &InvalidError{d.Message}
		}
	}
	if rule.Lint {
		findings, err := c.Lint(ctx, source)
		if err != nil {
			return err
		}
		if len(findings) > 0 {
			return &InvalidError{findings[0].Message}
		}
	}
	return nil
}

// Funcs are template functions: {{ carve .Body }}, {{ carveWith "comment" .Body }} and
// {{ carvePlain .Body }}. A render error shows as an empty string.
func (c *Carve) Funcs(ctx context.Context) template.FuncMap {
	return template.FuncMap{
		"carve": func(source string) template.HTML {
			html, _ := c.Render(ctx, source, "")
			return html
		},
		"carveWith": func(profile, source string) template.HTML {
			html, _ := c.Render(ctx, source, profile)
			return html
		},
		"carvePlain": func(source string) string {
			text, _ := c.PlainText(ctx, source)
			return text
		},
	}
}

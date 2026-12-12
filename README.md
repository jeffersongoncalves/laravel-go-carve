# Laravel Go Carve

[![Release](https://img.shields.io/github/v/release/jeffersongoncalves/laravel-go-carve?style=flat-square)](https://github.com/jeffersongoncalves/laravel-go-carve/releases)
[![Tests](https://img.shields.io/github/actions/workflow/status/jeffersongoncalves/laravel-go-carve/tests.yml?branch=main&label=tests&style=flat-square)](https://github.com/jeffersongoncalves/laravel-go-carve/actions/workflows/tests.yml)
[![License](https://img.shields.io/github/license/jeffersongoncalves/laravel-go-carve?style=flat-square)](LICENSE.md)

[Carve](https://markup-carve.github.io/carve/) markup for [Laravel for Go](https://go.laravel.com): named render profiles, a validation rule (preset, strict, lint, max length), a plain-text excerpt and template functions.

Go take on [markup-carve/laravel-carve](https://github.com/markup-carve/laravel-carve), built on [markup-carve/carve-go](https://github.com/markup-carve/carve-go) (the engine runs as WebAssembly through wazero, no cgo).

> Laravel for Go is in beta (0.x). This module follows it and may break with it until 1.0.

## Installation

```bash
go get github.com/jeffersongoncalves/laravel-go-carve
```

```go
import "github.com/jeffersongoncalves/laravel-go-carve"

laravel.Options{Packages: []laravel.Package{carve.New()}}
```

## Configuration

| Env | Default | Meaning |
|---|---|---|
| `CARVE_DEFAULT_PROFILE` | `default` | Profile used when none is named |

Profiles are carve-go `Options` by name. Out of the box: `default` (raw HTML escaped), `comment` (the comment preset: headings, images and raw blocks degrade to text) and `trusted` (raw HTML allowed: only for content you trust).

```go
carve.New(func(cfg *carve.Config) {
	cfg.Profiles["docs"] = carve.Profile{Extensions: []string{"carve.toc", "carve.headingPermalinks"}}
})
```

## Usage

```go
c := carve.From(ctx)
html, err := c.Render(ctx, post.Body, "")        // template.HTML, default profile
html, err = c.Render(ctx, comment.Body, "comment")
text, err := c.PlainText(ctx, post.Body)          // for table cells and excerpts
findings, err := c.Lint(ctx, post.Body)           // such as Markdown's **bold**

err = c.Validate(ctx, input, carve.Rule{Preset: "comment", Strict: true, Lint: true, MaxLength: 5000})
var invalid *carve.InvalidError
if errors.As(err, &invalid) { /* show invalid.Reason next to the field */ }
```

`Validate` accepts empty source. `Preset` refuses markup the preset doesn't allow, `Strict` any parse or render warning, `Lint` any lint finding.

Templates:

```go
tpl := template.New("post").Funcs(c.Funcs(ctx))
// {{ carve .Body }}  {{ carveWith "comment" .Body }}  {{ carvePlain .Body }}
```

`carve.WithConfig(cfg)` gives the service outside the framework.

## Errors

Render, PlainText, Lint and Validate return an `error` when the engine fails or a profile is unknown; Validate returns an `*InvalidError` for refused source. The template functions render an empty string on error. Not ported: the render cache and the Eloquent cast.

## Testing

```bash
go test ./...
```

## License

MIT. See [LICENSE.md](LICENSE.md).

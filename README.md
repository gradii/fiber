# Fiber

[![Doc](https://pkg.go.dev/badge/github.com/gradii/fiber)](https://pkg.go.dev/github.com/gradii/fiber)
[![Go](https://img.shields.io/github/go-mod/go-version/gradii/fiber)](https://go.dev/)
[![Release](https://img.shields.io/github/release/gradii/fiber.svg)](https://github.com/gradii/fiber/releases)
[![Test](https://github.com/gradii/fiber/actions/workflows/test.yml/badge.svg)](https://github.com/gradii/fiber/actions)
[![Report Card](https://goreportcard.com/badge/github.com/gradii/fiber)](https://goreportcard.com/report/github.com/gradii/fiber)
[![Codecov](https://codecov.io/gh/gradii/fiber/branch/main/graph/badge.svg)](https://codecov.io/gh/gradii/fiber)
![License](https://img.shields.io/github/license/gradii/fiber)

Fiber HTTP driver for `github.com/gradii/framework`, a fork of
[goravel/fiber](https://github.com/goravel/fiber) published as `github.com/gradii/fiber`.

## Install

Run the command below in your project to install the package automatically:

```
./artisan package:install github.com/gradii/fiber
```

Or check [the setup file](./setup/setup.go) to install the package manually.

## Configuration

You can define the `template` configuration. If omitted, `DefaultTemplate()` is used automatically as a fallback, which loads views from `resources/views` and any registered package views.

You can provide a custom template configuration in two forms:

- **`func() (fiber.Views, error)`** — a callback that returns a custom template engine (e.g. to configure custom delimiters or a FuncMap).
- **`fiber.Views`** — a pre-built template engine instance.

**Custom example:**

```go
import (
    "html/template"

    "github.com/gofiber/fiber/v3"
    goravelfiber "github.com/gradii/fiber"
)

"template": func() (fiber.Views, error) {
    return goravelfiber.NewTemplate(goravelfiber.RenderOptions{
        Delims: &goravelfiber.Delims{Left: "{[", Right: "]}"},
        FuncMap: template.FuncMap{
            "upper": strings.ToUpper,
        },
    })
},
```

## Testing

Run command below to run test:

```
go test ./...
```

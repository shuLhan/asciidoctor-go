// SPDX-FileCopyrightText: 2020 M. Shulhan <ms@kilabit.info>
// SPDX-License-Identifier: GPL-3.0-or-later

// Package asciidoctor is the Go module to parse the [AsciiDoc markup].
// Its currently support converting the asciidoc to HTML5.
//
// [AsciiDoc markup]: https://asciidoctor.org/docs/what-is-asciidoc
package asciidoctor

import (
	_ "embed"

	"git.sr.ht/~shulhan/pakakeh.go/lib/math/big"
)

const (
	// Version of this module.
	Version = `0.7.2`

	_lf = "\n"
)

//go:embed default.css
var DefaultCSS string

func init() {
	big.DefaultDigitPrecision = 6
}

// SPDX-License-Identifier: GPL-3.0-only
// SPDX-FileCopyrightText: 2020 M. Shulhan <ms@kilabit.info>

package asciidoctor

// anchor contains label and counter for duplicate ID.
type anchor struct {
	label   string
	counter int
}

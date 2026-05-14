#!/bin/sh
## SPDX-License-Identifier: GPL-3.0-only
## SPDX-FileCopyrightText: 2022 M. Shulhan <ms@kilabit.info>

## Script to convert all adoc files to HTML without stylesheet.

asciidoctor -a stylesheet! -o header.exp.html header.adoc
asciidoctor -a stylesheet! -o preamble.exp.html preamble.adoc

<!-- SPDX-License-Identifier: GPL-3.0-only -->
<!-- SPDX-FileCopyrightText: 2020 M. Shulhan <ms@kilabit.info> -->

# asciidoctor-go

The asciidoctor-go is the Go module to parse the
[AsciiDoc markup](https://asciidoctor.org/docs/what-is-asciidoc)
and convert it into HTML5.

For the front-end tooling that use this library to build static website
see
[ciigo](https://sr.ht/~shulhan/ciigo).

## Documentation

See the
[Go module documentation](https://pkg.go.dev/kilabit.info/asciidoctor-go)
for the API and examples on how to use this library to parse and render
AsciiDoc file.

During reverse engineering the AsciiDoc markup, we write the syntax, rules,
and format in
[specification file](SPECS.html).

## Features

The following list are features that supported on current implementation.
Each supported features is listed based on items in the
[AsciiDoc Language Documentation](https://docs.asciidoctor.org/asciidoc/latest)
navigation items..

Unless otherwise mentioned, all of the list item here means supported
features, the other item prefixed with the following symbol has special
meanings:
⁉️ - partially implemented; ⛔ - Not implemented; 🔳 - TODO or maybe.

- Blocks
  - Delimited Blocks
  - Add a Title to a Block
  - Assign an ID
  - Block Masquerading
  - Troubleshooting Blocks.
    The opening and closing delimiters of a delimited block must be the same
    length.
- Document Attributes
  - Attribute Entries
  - Declare Built-In Attribute. See list of supported attributes below.
  - Declare Custom Attributes
  - Unset Attributes
  - Reference Document Attributes
  - ⛔ Counters.
    Rationale: Counters are a poorly defined feature in AsciiDoc and should
    be avoided if possible.
- Element Attributes
  - Positional and Named Attributes
  - ID Attribute
  - Role Attribute
  - 🔳 Options Attribute
- Document header
  - Document title. This including meta `doctitle`, `showtitle!`
    - Subtitle
  - Author Information
  - Revision Information
  - Document Metadata. See list of supported metadata below.
  - Document Header Reference. See list of supported attributes below.
- ⁉️ Document type. Only support `article` for now.
- Sections
  - Section Titles and Levels
    - Activate Section Title Links
  - Autogenerate Section IDs
    - Change the ID Prefix and Separator
  - Assign Custom IDs and Reference Text
  - Section Numbers
  - ⁉️ Section Styles for Articles and Books
- Paragraphs
  - Hard Line Breaks
    - Inline line break syntax
    - 🔳 hardbreaks option
    - 🔳 hardbreaks-option attribute
  - Preamble and Lead style
  - Paragraph Alignment
- Discrete Headings
- Breaks
  - Thematic breaks
    - Markdown-style thematic breaks
  - Page breaks
- Text Formatting and Punctuation
  - Bold
  - Italic
  - Monospace
  - Literal Monospace
  - 🔳 Text Span and Built-in Roles
  - 🔳 Highlight
  - Quotation Marks and Apostrophes
  - Subscript and Superscript
- Lists
  - Unordered Lists (see Notes below)
  - Ordered Lists
  - Checklists
  - Separating Lists
  - Compound List Items
- Description Lists
  - Horizontal Description List
  - Question and Answer Lists
  - ⛔ Description Lists With Marker.
    Rationale: Not yet an official part of the AsciiDoc language.
- Links
  - Autolinks
  - URL Macro
  - Link Macro
  - Link and URL Macro Attribute Parsing
    - Link text alongside named attributes
    - Target a separate window
  - Mailto Macro
    - Link text and named attributes
    - 🔳 Subject and body
- Cross References
  - Document to Document Cross References
  - ⛔ Cross Reference Text and Styles
  - ⛔ Validate Cross References
- Footnotes
- Images
- Audio and Video
  - Audio macro syntax
  - Video macro syntax
    - Vimeo and YouTube videos
  - Audio and video attributes and options
- 🔳 Icons
- 🔳 Keyboard Macro
- 🔳 Button and Menu UI Macros
- Admonition
- Sidebars
- Example Blocks
- Blockquotes
  - Quoted block
  - Quoted paragraph
  - Excerpt
  - ⛔ Markdown-style blockquotes
- Verses
  - verse style syntax
  - Delimited verse block syntax
- Verbatim and Sources Block
  - Source Code Blocks.
    - Using include directives in source blocks
    - ⛔ Source Highlighting.
    - ⛔ Highlight Select Lines
    - ⛔ Highlight PHP Source Code
  - Listing Blocks
  - Literal Blocks
  - ⛔ Callouts.
    Rationale: There are too many programming/scripting languages in this
    world with different syntax for comment.
    Covering one language needs another parser to check and parse the
    content based on comments.
- Tables
  - Build a Basic TAble
  - Add a Title
  - Add columns to a Table
  - Add Cells and Rows to a Table
  - Table Width
  - Table Borders
  - Table Striping
  - Table Orientation
  - Assign a Role to a Table
  - ⛔ Nesting Tables.
    Rationale: Nested table is not a good way to present information,
    never should it be.
  - Table Data Formats
    - Escaping the Cell Separator
- 🔳 Equations and Formulas (STEM)
- Open Blocks
- 🔳 Collapsible Blocks
- Comments
- Automatic Table of Contents
  - Customize the TOC Title
  - Adjust the TOC Depth
  - Position the TOC
  - TOC Attributes Reference
- ⛔ Docinfo Files
- Includes
  - Offset Section Levels
  - 🔳 Indent Included Content
  - Use an Include File Multiple Times
  - Include List Item Content
  - ⛔ Include Content by Tagged Regions.
    Rationale: the parser would need to know the language to be included and
    parse the whole source code to check for comments and tags.
  - ⛔ Include Content by Line Ranges
  - ⛔ Include Content by URI.
    Rationale: security and unreliable network connections.
- ⛔ Conditionals
  - `ifdef` and `ifndef` Directives
  - `ifeval` Directive
- Substitutions
  - Special Characters
  - Quotes
  - Attribute References
  - Character Replacements
  - ⛔ Macros
  - Post Replacements
  - Customize the Substitutions Applied to Blocks
  - Customize the Substitutions Applied to Text
  - Escape and Prevent Substitutions
- Passthroughs
  - Passthrough Blocks
  - Inline Passthroughs

Supported document metadata and attribute,

- `author(_x)`
- `authorinitials(_x)`
- `docdir`
- `doctitle`
- `email(_x)`
- `firstname(_x)`
- `idprefix`
- `idseparator`
- `lastname(_x)`
- `last-update-label`
- [`leveloffset`](https://docs.asciidoctor.org/asciidoc/latest/directives/include-with-leveloffset/).
  Only on document attributes, not on include directive.
- `middlename(_x)`
- `nofooter`
- `noheader`
- `revdate`
- `revnumber`
- `revremark`
- `sectids`
- `sectnumlevels`
- `sectnums`
- `showtitle`
- `stylesheet`
- `table-caption`
- `title-separator`
- `version-label`

Additional document attribute provides by this library,

- `author_names` - list of author full names separated by comma.

## Notes

### Generated HTML differences

In Asciidoctor, when `:sectanchors:` is set, the default anchor symbol
position is absolute on the left side of heading text with block display
option (the symbol located outside of box area of headers).
In special case, this cause an overflow when the generated HTML are
rendered inside flex with fixed height (the body is scrollable with empty
content on bottom).

This module changes the anchor symbol position to the right side of heading
text to prevent scroll on such layout, without absolute position and
normal inline layout.

### Unordered list item with hyphen

The unordered list item with hyphen ('-') cause too much confusion and
inconsistency.

Case one, given the following markup,

```
- Item 1
+
"A line
of quote"
-- Author
```

Is the "Author" the sub item in list or we are parsing author of quote
paragraph?

Case two, the writer want to write em dash (`&#8212;` in HTML Unicode) but
somehow the editor wrap it and start in new line.

As a reminder, the official documentation only recommend using hyphen for
simple list item

> You should reserve the hyphen for lists that only have a single level
> because the hyphen marker (-) doesn’t work for nested lists.
> -- <https://docs.asciidoctor.org/asciidoc/latest/lists/unordered/#basic-unordered-list>

### TODO

Future enhancements,

- Create tree that link Include directive.
  Once the included files changes, the parent should be re-converted too.

## Bugs

Unknown.
If you found one, please report it
[here](https://todo.sr.ht/~shulhan/asciidoctor-go).

## Development

[Changelog](https://kilabit.info/project/asciidoctor-go/CHANGELOG.html)::
List of each releases and their changes.

[Repository](https://git.kilabit.info/asciidoctor-go/)::
Link to the source code.

[Mailing list](https://lists.sr.ht/~shulhan/asciidoctor-go)::
Link to discussion or where to send the patches.

[Issues](https://todo.sr.ht/~shulhan/asciidoctor-go)::
Link to open an issue or request for new feature.

## License

Copyright 2021 M. Shulhan
[&lt;ms@kilabit.info&gt;](mailto:ms@kilabit.info).

This program is free software: you can redistribute it and/or modify it
under the terms of the GNU General Public License as published by the Free
Software Foundation, either version 3 of the License.

This program is distributed in the hope that it will be useful, but WITHOUT
ANY WARRANTY; without even the implied warranty of MERCHANTABILITY or
FITNESS FOR A PARTICULAR PURPOSE. See the GNU General Public License for
more details.

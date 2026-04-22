// SPDX-FileCopyrightText: 2020 M. Shulhan <ms@kilabit.info>
// SPDX-License-Identifier: GPL-3.0-or-later

package asciidoctor

// List of document attribute.
const (
	DocAttrAuthor      = `author`       // May contain the first author full name only.
	DocAttrAuthorNames = `author_names` // List of author full names, separated by comma.
	DocAttrDescription = `description`
	DocAttrGenerator   = `generator`
	DocAttrKeywords    = `keywords`

	// By default, the document contains ":stylesheet:" attribute, which
	// means using the default embedded CSS.
	// To disable it, unset the attribute using ":stylesheet!:".
	// To overwrite it, set the attribute to path of CSS file
	// ":stylesheet: my.css".
	DocAttrStylesheet = `stylesheet`

	docAttrAuthorInitials  = `authorinitials`
	docAttrDocdir          = `docdir`
	docAttrDocTitle        = `doctitle`
	docAttrEmail           = attrValueEmail
	docAttrFirstName       = `firstname`
	docAttrIDPrefix        = `idprefix`
	docAttrIDSeparator     = `idseparator`
	docAttrLastName        = `lastname`
	docAttrLastUpdateLabel = `last-update-label`
	docAttrLastUpdateValue = `last-update-value`
	docAttrLevelOffset     = `leveloffset`
	docAttrMiddleName      = `middlename`
	docAttrNoFooter        = `nofooter`
	docAttrNoHeader        = `noheader`
	docAttrNoHeaderFooter  = `no-header-footer`
	docAttrNoTitle         = `notitle`
	docAttrRevDate         = `revdate`
	docAttrRevNumber       = `revnumber`
	docAttrRevRemark       = `revremark`
	docAttrSectAnchors     = `sectanchors`
	docAttrSectIDs         = `sectids`
	docAttrSectLinks       = `sectlinks`
	docAttrSectNumLevel    = `sectnumlevels`
	docAttrSectNums        = `sectnums`
	docAttrShowTitle       = `showtitle`
	docAttrTOC             = `toc`
	docAttrTOCLevels       = `toclevels`
	docAttrTOCTitle        = `toc-title`
	docAttrTableCaption    = `table-caption`
	docAttrTitle           = attrNameTitle
	docAttrTitleSeparator  = `title-separator`
	docAttrVersionLabel    = `version-label`
)

// List of possible document attribute value.
const (
	docAttrValueAuto     = `auto`
	docAttrValueMacro    = `macro`
	docAttrValuePreamble = `preamble`
	docAttrValueLeft     = `left`
	docAttrValueRight    = `right`
)

// DocumentAttribute contains the mapping of global attribute keys in the
// headers with its value.
type DocumentAttribute struct {
	Entry       map[string]string
	LevelOffset int
}

func newDocumentAttribute() DocumentAttribute {
	return DocumentAttribute{
		Entry: map[string]string{
			DocAttrGenerator:       `asciidoctor-go ` + Version,
			docAttrLastUpdateLabel: `Last updated`,
			docAttrTOCTitle:        `Table of Contents`,
			docAttrLastUpdateValue: ``,
			docAttrSectIDs:         ``,
			docAttrShowTitle:       ``,
			DocAttrStylesheet:      ``, // Default to embedded CSS.
			docAttrTableCaption:    ``,
			docAttrVersionLabel:    ``,
		},
	}
}

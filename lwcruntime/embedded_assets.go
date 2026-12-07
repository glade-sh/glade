// Package lwcruntime embeds assets shared by the runtime and compiler.
package lwcruntime

import "embed"

const GraphQLDocumentPath = "src/lightning/graphql-document.mjs"

//go:embed src/lightning/graphql-document.mjs
var Assets embed.FS

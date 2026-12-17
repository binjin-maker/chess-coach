package assets

import "embed"

//go:embed openings.tsv
var Openings string

//go:embed Inter-Regular.ttf
var FontRegular []byte

//go:embed Inter-Medium.ttf
var FontMedium []byte

//go:embed Inter-SemiBold.ttf
var FontSemiBold []byte

//go:embed Inter-Bold.ttf
var FontBold []byte

//go:embed builtin_sets.json
var BuiltinSets []byte

//go:embed pieces/*.png
var Pieces embed.FS

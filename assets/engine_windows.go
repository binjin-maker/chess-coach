package assets

import _ "embed"

//go:embed stockfish.exe.gz
var EngineGz []byte

const EngineName = "stockfish-17.1-avx2.exe"

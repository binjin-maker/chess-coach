package main

import (
	"encoding/json"
	"fmt"
	"os"
	"strings"

	"kibitz/vision"
)

func main() {
	var out []vision.CompactSet
	for _, arg := range os.Args[2:] {
		parts := strings.SplitN(arg, "=", 2)
		f, err := vision.LoadImage(parts[1])
		if err != nil {
			panic(err)
		}
		fb := vision.FindBoards(f, f.Bounds())
		ss := vision.SampleBoard(f, fb[0].Board)
		ok, wb := vision.LooksLikeStart(ss)
		if !ok {
			panic("not start: " + parts[1])
		}
		ps, err := vision.Calibrate(ss, wb, parts[0])
		if err != nil {
			panic(err)
		}
		cs := ps.Compact()
		cs.Builtin = true
		out = append(out, cs)
	}
	data, _ := json.Marshal(out)
	os.WriteFile(os.Args[1], data, 0o644)
	fmt.Println("wrote", len(out), "sets,", len(data), "bytes")
}

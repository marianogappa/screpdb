package main

import (
	"encoding/json"
	"fmt"
	"os"

	"github.com/icza/screp/repparser"
)

func main() {
	out := map[string]map[string]string{}
	for _, p := range os.Args[1:] {
		r, err := repparser.ParseFileSections(p, false, false)
		if err != nil {
			continue
		}
		m := map[string]string{}
		for _, pl := range r.Header.Players {
			if pl.Race != nil {
				m[string(pl.Race.Letter)] = pl.Name
			}
		}
		out[p] = m
	}
	b, _ := json.Marshal(out)
	fmt.Println(string(b))
}

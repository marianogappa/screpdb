package main

import (
	"fmt"
	"log"
	"os"

	openbw "github.com/marianogappa/openbw-go"
	"github.com/marianogappa/openbw-go/bwgame"
	"github.com/marianogappa/screpdb/internal/engine"
	"github.com/marianogappa/screpsim"
)

func main() {
	data, err := engine.LoadData(os.Args[1])
	if err != nil {
		log.Fatal(err)
	}
	b, _ := os.ReadFile(os.Args[2])
	g, err := screpsim.Open(b, screpsim.Options{Engine: openbw.Options{Data: data, Kinds: openbw.KindTick, TickEvery: 480, Engine: &openbw.EngineOptions{}}})
	if err != nil {
		log.Fatal(err)
	}
	e := g.Engine()
	raw := e.Engine()
	for ev := range g.Events() {
		t, ok := ev.(*openbw.Tick)
		if !ok || t.Frame > 480*14 {
			continue
		}
		line := fmt.Sprintf("%5d", t.Frame/24)
		for u := range e.Units() {
			switch u.Type {
			case 131, 154, 106, 38, 135, 64, 41, 160, 142:
			default:
				continue
			}
			bu := raw.UnitByID(bwgame.NewUnitID(uint(u.ID.Index()), u.ID.Generation()))
			line += fmt.Sprintf(" %d/o%d:%x:h%v", u.Type, u.Owner, uint32(bu.Sprite.VisibilityFlags)&0xff, bu.Sprite.Flags&bwgame.SpriteFlagHidden != 0)
		}
		if len(line) > 600 {
			line = line[:600]
		}
		fmt.Println(line)
	}
}

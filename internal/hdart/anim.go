// Package hdart reads StarCraft: Remastered's HD2 unit art (HD2/anim/main_NNN.anim) from the local
// install. It keeps the textures in the DXT blocks they ship as, for a browser to upload to the GPU as is.
package hdart

import (
	"encoding/binary"
	"errors"
	"fmt"
	"strings"
)

const (
	animMagic      = "ANIM"
	animHeaderSize = 332
	animLayerSlots = 10
	ddsHeaderSize  = 128
)

// Frame is one frame of an anim. X, Y, W, H and the offsets are at HD scale (4 per map pixel); the HD2
// texture is half that.
type Frame struct {
	X, Y, W, H uint16
	XOff, YOff int16
}

// Texture is one layer: DXT blocks of a TexW x TexH image, both multiples of 4.
type Texture struct {
	Format string
	Blocks []byte
}

// Anim is an image's frames and its diffuse and team-colour layers. GrpW and GrpH are the classic grp's
// frame box at HD scale: a frame is drawn at its offset from that box's centre, which is the image's position.
type Anim struct {
	GrpW, GrpH uint16
	TexW, TexH uint16
	Frames     []Frame
	Diffuse    Texture
	TeamColor  *Texture
}

var errReference = errors.New("anim: entry refers to another image")

func parseAnim(raw []byte) (*Anim, error) {
	if len(raw) < animHeaderSize+12+animLayerSlots*12 || string(raw[:4]) != animMagic {
		return nil, errors.New("anim: bad header")
	}
	var names [animLayerSlots]string
	for i := range names {
		names[i] = strings.TrimRight(string(raw[12+i*32:12+(i+1)*32]), "\x00")
	}
	e := raw[animHeaderSize:]
	n := int(binary.LittleEndian.Uint16(e))
	if n == 0 {
		return nil, errReference
	}
	a := &Anim{GrpW: binary.LittleEndian.Uint16(e[4:]), GrpH: binary.LittleEndian.Uint16(e[6:])}
	framePtr := int(binary.LittleEndian.Uint32(e[8:]))
	if framePtr+n*16 > len(raw) {
		return nil, errors.New("anim: frames out of bounds")
	}
	a.Frames = make([]Frame, n)
	for i := range n {
		f := raw[framePtr+i*16:]
		a.Frames[i] = Frame{
			X: binary.LittleEndian.Uint16(f[0:]), Y: binary.LittleEndian.Uint16(f[2:]),
			XOff: int16(binary.LittleEndian.Uint16(f[4:])), YOff: int16(binary.LittleEndian.Uint16(f[6:])),
			W: binary.LittleEndian.Uint16(f[8:]), H: binary.LittleEndian.Uint16(f[10:]),
		}
	}
	for i, name := range names {
		if name != "diffuse" && name != "teamcolor" {
			continue
		}
		o := 12 + i*12
		ptr, size := int(binary.LittleEndian.Uint32(e[o:])), int(binary.LittleEndian.Uint32(e[o+4:]))
		if ptr == 0 || size == 0 {
			continue
		}
		if ptr+size > len(raw) {
			return nil, fmt.Errorf("anim: %s layer out of bounds", name)
		}
		tex, w, h, err := parseDDS(raw[ptr : ptr+size])
		if err != nil {
			return nil, fmt.Errorf("anim: %s: %w", name, err)
		}
		if name == "diffuse" {
			a.Diffuse, a.TexW, a.TexH = tex, w, h
		} else {
			t := tex
			a.TeamColor = &t
			if w != a.TexW || h != a.TexH {
				a.TeamColor = nil
			}
		}
	}
	if a.Diffuse.Blocks == nil {
		return nil, errors.New("anim: no diffuse layer")
	}
	return a, nil
}

func parseDDS(b []byte) (Texture, uint16, uint16, error) {
	if len(b) < ddsHeaderSize || string(b[:4]) != "DDS " {
		return Texture{}, 0, 0, errors.New("not DDS")
	}
	h := binary.LittleEndian.Uint32(b[12:])
	w := binary.LittleEndian.Uint32(b[16:])
	if w%4 != 0 || h%4 != 0 || w > 1<<14 || h > 1<<14 {
		return Texture{}, 0, 0, fmt.Errorf("unsupported size %dx%d", w, h)
	}
	format := string(b[84:88])
	blockSize := 0
	switch format {
	case "DXT1":
		blockSize = 8
	case "DXT5":
		blockSize = 16
	default:
		return Texture{}, 0, 0, fmt.Errorf("unsupported format %q", format)
	}
	size := int(w/4) * int(h/4) * blockSize
	if len(b) < ddsHeaderSize+size {
		return Texture{}, 0, 0, errors.New("truncated DDS")
	}
	return Texture{Format: format, Blocks: b[ddsHeaderSize : ddsHeaderSize+size]}, uint16(w), uint16(h), nil
}

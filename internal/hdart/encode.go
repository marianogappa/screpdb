package hdart

import "encoding/binary"

const wireMagic = "HDA1"

// Encode lays an anim out for the dashboard's clip player (hdAnim.js reads it):
//
//	"HDA1", u16 grpW, grpH, texW, texH, frameCount, u8 diffuse format, u8 team-colour format (0: none), u16 0
//	frameCount × {u16 x, y, w, h; i16 xOff, yOff}
//	u32 length, diffuse blocks; u32 length, team-colour blocks
//
// Little-endian; formats are 1 for DXT1 and 5 for DXT5.
func Encode(a *Anim) []byte {
	size := 4 + 14 + len(a.Frames)*12 + 4 + len(a.Diffuse.Blocks) + 4
	if a.TeamColor != nil {
		size += len(a.TeamColor.Blocks)
	}
	b := make([]byte, 0, size)
	b = append(b, wireMagic...)
	b = binary.LittleEndian.AppendUint16(b, a.GrpW)
	b = binary.LittleEndian.AppendUint16(b, a.GrpH)
	b = binary.LittleEndian.AppendUint16(b, a.TexW)
	b = binary.LittleEndian.AppendUint16(b, a.TexH)
	b = binary.LittleEndian.AppendUint16(b, uint16(len(a.Frames)))
	tc := byte(0)
	if a.TeamColor != nil {
		tc = formatCode(a.TeamColor.Format)
	}
	b = append(b, formatCode(a.Diffuse.Format), tc, 0, 0)
	for _, f := range a.Frames {
		b = binary.LittleEndian.AppendUint16(b, f.X)
		b = binary.LittleEndian.AppendUint16(b, f.Y)
		b = binary.LittleEndian.AppendUint16(b, f.W)
		b = binary.LittleEndian.AppendUint16(b, f.H)
		b = binary.LittleEndian.AppendUint16(b, uint16(f.XOff))
		b = binary.LittleEndian.AppendUint16(b, uint16(f.YOff))
	}
	b = binary.LittleEndian.AppendUint32(b, uint32(len(a.Diffuse.Blocks)))
	b = append(b, a.Diffuse.Blocks...)
	if a.TeamColor == nil {
		return binary.LittleEndian.AppendUint32(b, 0)
	}
	b = binary.LittleEndian.AppendUint32(b, uint32(len(a.TeamColor.Blocks)))
	return append(b, a.TeamColor.Blocks...)
}

func formatCode(f string) byte {
	if f == "DXT1" {
		return 1
	}
	return 5
}

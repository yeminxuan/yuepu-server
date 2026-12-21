package sf2

import (
	"bytes"
	"testing"
)

// 组装很小的 RIFF 文件，覆盖无 INAM、奇数字节填充和范围校验。
func fixture() []byte {
	chunk := func(tag string, parts ...[]byte) []byte {
		body := bytes.Join(parts, nil)
		b := make([]byte, 8+len(body)+len(body)%2)
		copy(b, tag)
		le.PutUint32(b[4:], uint32(len(body)))
		copy(b[8:], body)
		return b
	}
	phdr := make([]byte, 76)
	copy(phdr, "Guitar")
	le.PutUint16(phdr[20:], 25)
	le.PutUint16(phdr[38+24:], 1)
	inst := make([]byte, 44)
	le.PutUint16(inst[22+20:], 1)
	bag := []byte{0, 0, 0, 0, 1, 0, 0, 0}
	shdr := make([]byte, 92)
	le.PutUint32(shdr[24:], 8)
	le.PutUint32(shdr[36:], 44100)
	shdr[40] = 69
	le.PutUint16(shdr[44:], 1)
	return chunk("RIFF", []byte("sfbk"),
		chunk("LIST", []byte("INFO"), chunk("ICMT", []byte("x"))),
		chunk("LIST", []byte("sdta"), chunk("smpl", make([]byte, 16))),
		chunk("LIST", []byte("pdta"), chunk("phdr", phdr), chunk("pbag", bag), chunk("pgen", []byte{41, 0, 0, 0}),
			chunk("inst", inst), chunk("ibag", bag), chunk("igen", []byte{53, 0, 0, 0}), chunk("shdr", shdr)))
}

func TestParse(t *testing.T) {
	b := fixture()
	programs, err := Parse(bytes.NewReader(b), int64(len(b)))
	if err != nil || len(programs) != 1 || programs[0].Name != "Guitar" || programs[0].Preset.Preset != 25 {
		t.Fatalf("programs=%v err=%v", programs, err)
	}
	z := programs[0].Zones[0]
	if z.Start != int64(bytes.Index(b, []byte("smpl"))+8) || z.End-z.Start != 16 || z.Root != 69 || z.Scale != 100 {
		t.Fatalf("zone=%+v", z)
	}
}

func TestInvalidOffsets(t *testing.T) {
	for _, tag := range []string{"RIFF", "pbag", "pgen", "igen", "shdr", "smpl"} {
		b := fixture()
		offset := bytes.Index(b, []byte(tag)) + map[string]int{"RIFF": 4, "pbag": 12, "pgen": 10, "igen": 10, "shdr": 32, "smpl": 4}[tag]
		b[offset] = 255
		if _, err := Parse(bytes.NewReader(b), int64(len(b))); err == nil {
			t.Errorf("accepted invalid %s", tag)
		}
	}
}

func TestZoneRangesAndTuning(t *testing.T) {
	p := generators{keyRange: 35 | 80<<8, velRange: 1 | 92<<8, fineTune: -4}
	g := generators{keyRange: 55 | 100<<8, velRange: 75 | 110<<8, coarseTune: 1, rootKey: 60, sampleModes: 1}
	h := make([]byte, 46)
	le.PutUint32(h[24:], 120)
	le.PutUint32(h[28:], 20)
	le.PutUint32(h[32:], 110)
	le.PutUint32(h[36:], 44100)
	h[41] = 254
	z, ok := sampleZone(p, g, h, block{1000, 240})
	if !ok || z.Keys != [2]int{55, 80} || z.Velocity != [2]int{75, 92} || z.Tune != 94 || z.Root != 60 || z.Loop == nil || *z.Loop != [2]int{20, 110} {
		t.Fatalf("zone=%+v", z)
	}
}

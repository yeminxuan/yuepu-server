// Package sf2 为未压缩 SoundFont 2 文件建立播放索引。解析时只读结构表，不复制 PCM。
package sf2

import (
	"encoding/binary"
	"errors"
	"fmt"
	"io"
	"strings"
)

var invalid = errors.New("无效或不支持的 SF2 文件")
var le = binary.LittleEndian

type Preset struct {
	Bank   int    `json:"bank"`
	Preset int    `json:"preset"`
	Name   string `json:"name"`
}

// Start 和 End 是原始文件的字节偏移，End 不包含在采样内。
type Zone struct {
	Start    int64   `json:"start"`
	End      int64   `json:"end"`
	Rate     int     `json:"rate"`
	Keys     [2]int  `json:"keys"`
	Velocity [2]int  `json:"velocity"`
	Root     int     `json:"root"`
	Tune     int     `json:"tune"`
	Scale    int     `json:"scale"`
	Loop     *[2]int `json:"loop,omitempty"`
}

type Program struct {
	Preset
	Zones []Zone `json:"-"`
}

type block struct{ start, size int64 }

// RIFF 块按偶数字节对齐，子块不得越过所属 LIST。
func chunks(r io.ReaderAt, parent block, lists bool) (map[string]block, error) {
	result := make(map[string]block)
	end := parent.start + parent.size
	for pos, n := parent.start, 0; pos < end; n++ {
		var h [12]byte
		if n >= 4096 || end-pos < 8 {
			return nil, invalid
		}
		if _, err := r.ReadAt(h[:8], pos); err != nil {
			return nil, err
		}
		name := string(h[:4])
		length := int64(le.Uint32(h[4:]))
		data := block{pos + 8, length}
		pos += 8 + length + length%2
		if pos > end {
			return nil, invalid
		}
		if lists {
			if name != "LIST" {
				continue
			}
			if length < 4 {
				return nil, invalid
			}
			if _, err := r.ReadAt(h[8:], data.start); err != nil {
				return nil, err
			}
			name = string(h[8:])
			data.start += 4
			data.size -= 4
		}
		result[name] = data
	}
	return result, nil
}

type table [][]byte

func records(r io.ReaderAt, b block, width int64) (table, error) {
	if b.size < width || b.size%width != 0 || b.size/width > 65536 {
		return nil, invalid
	}
	buf := make([]byte, b.size)
	if _, err := r.ReadAt(buf, b.start); err != nil {
		return nil, err
	}
	rows := make(table, 0, b.size/width)
	for len(buf) > 0 {
		rows = append(rows, buf[:width])
		buf = buf[width:]
	}
	return rows, nil
}

func word(b []byte) int { return int(le.Uint16(b)) }

type generators map[int]int

// 文件中的生成器编号来自 SoundFont 2 规范。
const (
	startOffset     = 0
	endOffset       = 1
	loopStartOffset = 2
	loopEndOffset   = 3
	startCoarse     = 4
	endCoarse       = 12
	instrumentID    = 41
	keyRange        = 43
	velRange        = 44
	loopStartCoarse = 45
	loopEndCoarse   = 50
	coarseTune      = 51
	fineTune        = 52
	sampleID        = 53
	sampleModes     = 54
	scaleTuning     = 56
	rootKey         = 58
)

// 表末尾的终止记录给出了前一项的结束下标。首个无引用分区是全局默认值。
func zones(headers, bags, gens table, offset, reference int) ([][]generators, error) {
	result := make([][]generators, len(headers)-1)
	for i := range result {
		first, last := word(headers[i][offset:]), word(headers[i+1][offset:])
		if first > last || last >= len(bags) {
			return nil, invalid
		}
		global := generators{}
		for j := first; j < last; j++ {
			a, b := word(bags[j]), word(bags[j+1])
			if a > b || b > len(gens) {
				return nil, invalid
			}
			values := generators{}
			for k, v := range global {
				values[k] = v
			}
			for _, g := range gens[a:b] {
				op, value := word(g), word(g[2:])
				if op > 60 {
					continue
				}
				if op != reference && op != keyRange && op != velRange {
					value = int(int16(value))
				}
				values[op] = value
			}
			if _, ok := values[reference]; !ok {
				if j == first {
					global = values
				}
				continue
			}
			result[i] = append(result[i], values)
		}
	}
	return result, nil
}

func intersection(p, g generators, op int) [2]int {
	bounds := [2]int{0, 127}
	for _, zone := range []generators{p, g} {
		if v, ok := zone[op]; ok {
			bounds[0] = max(bounds[0], v&255)
			bounds[1] = min(bounds[1], v>>8)
		}
	}
	return bounds
}

func sampleZone(p, g generators, h []byte, pcm block) (Zone, bool) {
	// 地址以 16 位采样点为单位，粗调每步 32768 个采样点。
	position := func(index, offset, coarse int) int64 {
		return int64(le.Uint32(h[index:])) + int64(g[offset]) + 32768*int64(g[coarse])
	}
	start, end := position(20, startOffset, startCoarse), position(24, endOffset, endCoarse)
	rate := int(le.Uint32(h[36:]))
	if start < 0 || end <= start || end > pcm.size/2 || rate < 8000 || rate > 96000 || word(h[44:])&0x8000 != 0 {
		return Zone{}, false
	}
	z := Zone{Start: pcm.start + start*2, End: pcm.start + end*2, Rate: rate,
		Keys: intersection(p, g, keyRange), Velocity: intersection(p, g, velRange),
		Root: int(h[40]), Scale: 100,
		Tune: 100*(p[coarseTune]+g[coarseTune]) + p[fineTune] + g[fineTune] + int(int8(h[41]))}
	if z.Keys[0] > z.Keys[1] || z.Velocity[0] > z.Velocity[1] {
		return Zone{}, false
	}
	if v, ok := g[rootKey]; ok && v >= 0 && v <= 127 {
		z.Root = v
	}
	if z.Root > 127 && z.Root != 255 {
		z.Root = 60
	}
	if v, ok := g[scaleTuning]; ok {
		z.Scale = v
	}
	if g[sampleModes]&1 != 0 {
		a, b := position(28, loopStartOffset, loopStartCoarse), position(32, loopEndOffset, loopEndCoarse)
		if a >= start && b > a && b <= end {
			z.Loop = &[2]int{int(a - start), int(b - start)}
		}
	}
	return z, true
}

func Parse(r io.ReaderAt, size int64) ([]Program, error) {
	var head [12]byte
	if _, err := r.ReadAt(head[:], 0); err != nil || string(head[:4]) != "RIFF" || string(head[8:]) != "sfbk" || int64(le.Uint32(head[4:]))+8 != size {
		return nil, invalid
	}
	lists, err := chunks(r, block{12, size - 12}, true)
	if err != nil {
		return nil, err
	}
	sd, err := chunks(r, lists["sdta"], false)
	if err != nil {
		return nil, err
	}
	pcm := sd["smpl"]
	if pcm.size < 2 || pcm.size%2 != 0 {
		return nil, invalid
	}
	pd, err := chunks(r, lists["pdta"], false)
	if err != nil {
		return nil, err
	}
	tables := map[string]table{}
	for key, width := range map[string]int64{"phdr": 38, "pbag": 4, "pgen": 4, "inst": 22, "ibag": 4, "igen": 4, "shdr": 46} {
		rows, err := records(r, pd[key], width)
		if err != nil {
			return nil, fmt.Errorf("%s: %w", key, err)
		}
		tables[key] = rows
	}
	presets, err := zones(tables["phdr"], tables["pbag"], tables["pgen"], 24, instrumentID)
	if err != nil {
		return nil, err
	}
	instruments, err := zones(tables["inst"], tables["ibag"], tables["igen"], 20, sampleID)
	if err != nil {
		return nil, err
	}
	samples := tables["shdr"]
	var programs []Program
	// 防止重复引用同一乐器时，分区组合数随输入成倍膨胀。
	budget := 200000
	seen := map[[2]int]bool{}
	for i, parts := range presets {
		h := tables["phdr"][i]
		name, _, _ := strings.Cut(string(h[:20]), "\x00")
		program := Program{Preset: Preset{Bank: word(h[22:]), Preset: word(h[20:]), Name: strings.ToValidUTF8(strings.TrimSpace(name), "�")}}
		key := [2]int{program.Bank, program.Preset.Preset}
		if seen[key] || key[1] > 127 {
			continue
		}
		for _, p := range parts {
			index := p[instrumentID]
			if index >= len(instruments) {
				return nil, invalid
			}
			for _, g := range instruments[index] {
				budget--
				if budget < 0 || len(program.Zones) >= 8192 {
					return nil, invalid
				}
				sid := g[sampleID]
				if sid >= len(samples)-1 {
					return nil, invalid
				}
				if z, ok := sampleZone(p, g, samples[sid], pcm); ok {
					program.Zones = append(program.Zones, z)
				}
			}
		}
		if len(program.Zones) > 0 {
			seen[key] = true
			programs = append(programs, program)
		}
	}
	if len(programs) == 0 {
		return nil, invalid
	}
	return programs, nil
}

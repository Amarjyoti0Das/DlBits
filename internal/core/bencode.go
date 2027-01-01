package core

import (
	"bytes"
	"errors"
	"strconv"
)

const (
	maxBencodeDepth = 32
	maxBencodeNodes = 100000
)

func bencodeString(m map[string]any, key string) string {
	v, ok := m[key]
	if !ok {
		return ""
	}
	b, ok := v.([]byte)
	if !ok {
		return ""
	}
	return string(b)
}

func bencodeInt(m map[string]any, key string) int64 {
	v, ok := m[key]
	if !ok {
		return 0
	}
	n, ok := v.(int64)
	if !ok {
		return 0
	}
	return n
}

type bencodeDecoder struct {
	data  []byte
	pos   int
	nodes int
}

func (d *bencodeDecoder) decodeValue(depth int) (any, error) {
	if depth > maxBencodeDepth {
		return nil, errors.New("bencode nesting too deep")
	}
	d.nodes++
	if d.nodes > maxBencodeNodes {
		return nil, errors.New("bencode structure too large")
	}
	if d.pos >= len(d.data) {
		return nil, errors.New("unexpected end of bencode data")
	}
	switch d.data[d.pos] {
	case 'd':
		return d.decodeDict(depth + 1)
	case 'l':
		return d.decodeList(depth + 1)
	case 'i':
		return d.decodeInt()
	default:
		if d.data[d.pos] >= '0' && d.data[d.pos] <= '9' {
			return d.decodeBytes()
		}
		return nil, errors.New("invalid bencode token")
	}
}

func (d *bencodeDecoder) decodeDict(depth int) (map[string]any, error) {
	d.pos++
	out := make(map[string]any)
	for {
		if d.pos >= len(d.data) {
			return nil, errors.New("unterminated bencode dictionary")
		}
		if d.data[d.pos] == 'e' {
			d.pos++
			return out, nil
		}
		keyBytes, err := d.decodeBytes()
		if err != nil {
			return nil, err
		}
		val, err := d.decodeValue(depth)
		if err != nil {
			return nil, err
		}
		out[string(keyBytes)] = val
	}
}

func (d *bencodeDecoder) decodeList(depth int) ([]any, error) {
	d.pos++
	var out []any
	for {
		if d.pos >= len(d.data) {
			return nil, errors.New("unterminated bencode list")
		}
		if d.data[d.pos] == 'e' {
			d.pos++
			return out, nil
		}
		val, err := d.decodeValue(depth)
		if err != nil {
			return nil, err
		}
		out = append(out, val)
	}
}

func (d *bencodeDecoder) decodeInt() (int64, error) {
	d.pos++
	end := bytes.IndexByte(d.data[d.pos:], 'e')
	if end < 0 {
		return 0, errors.New("unterminated bencode integer")
	}
	raw := string(d.data[d.pos : d.pos+end])
	d.pos += end + 1
	n, err := strconv.ParseInt(raw, 10, 64)
	if err != nil {
		return 0, errors.New("invalid bencode integer")
	}
	return n, nil
}

func (d *bencodeDecoder) decodeBytes() ([]byte, error) {
	colon := bytes.IndexByte(d.data[d.pos:], ':')
	if colon < 0 {
		return nil, errors.New("invalid bencode string length")
	}
	lenStr := string(d.data[d.pos : d.pos+colon])
	n, err := strconv.Atoi(lenStr)
	if err != nil || n < 0 {
		return nil, errors.New("invalid bencode string length")
	}
	start := d.pos + colon + 1
	if n > len(d.data)-start {
		return nil, errors.New("truncated bencode string")
	}
	out := d.data[start : start+n]
	d.pos = start + n
	return out, nil
}

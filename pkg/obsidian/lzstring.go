package obsidian

import (
	"errors"
	"fmt"
	"strings"
	"unicode/utf16"
)

const lzBase64Alphabet = "ABCDEFGHIJKLMNOPQRSTUVWXYZabcdefghijklmnopqrstuvwxyz0123456789+/="

var lzBase64Values = func() map[byte]int {
	values := make(map[byte]int, len(lzBase64Alphabet))
	for i := 0; i < len(lzBase64Alphabet); i++ {
		values[lzBase64Alphabet[i]] = i
	}
	return values
}()

type lzData struct {
	input    string
	val      int
	position int
	index    int
}

func decompressLZStringBase64(input string) (string, error) {
	input = strings.ReplaceAll(input, "\n", "")
	input = strings.ReplaceAll(input, "\r", "")
	if input == "" {
		return "", errors.New("empty compressed payload")
	}
	first, err := lzBase64Value(input[0])
	if err != nil {
		return "", err
	}
	data := lzData{input: input, val: first, position: 32, index: 1}
	nextBits := func(count int) (int, error) {
		bits := 0
		power := 1
		for i := 0; i < count; i++ {
			resb := data.val & data.position
			data.position >>= 1
			if data.position == 0 {
				data.position = 32
				if data.index >= len(data.input) {
					return 0, errors.New("unexpected end of compressed payload")
				}
				value, err := lzBase64Value(data.input[data.index])
				if err != nil {
					return 0, err
				}
				data.val = value
				data.index++
			}
			if resb > 0 {
				bits |= power
			}
			power <<= 1
		}
		return bits, nil
	}

	next, err := nextBits(2)
	if err != nil {
		return "", err
	}
	var firstEntry []uint16
	switch next {
	case 0:
		bits, err := nextBits(8)
		if err != nil {
			return "", err
		}
		firstEntry = []uint16{uint16(bits)}
	case 1:
		bits, err := nextBits(16)
		if err != nil {
			return "", err
		}
		firstEntry = []uint16{uint16(bits)}
	case 2:
		return "", nil
	default:
		return "", fmt.Errorf("invalid initial compressed token %d", next)
	}

	dictionary := map[int][]uint16{
		0: {0},
		1: {1},
		2: {2},
		3: firstEntry,
	}
	w := cloneCodeUnits(firstEntry)
	result := cloneCodeUnits(firstEntry)
	enlargeIn := 4
	dictSize := 4
	numBits := 3

	for {
		if data.index > len(data.input) {
			return "", errors.New("unexpected end of compressed payload")
		}
		c, err := nextBits(numBits)
		if err != nil {
			return "", err
		}
		switch c {
		case 0:
			bits, err := nextBits(8)
			if err != nil {
				return "", err
			}
			dictionary[dictSize] = []uint16{uint16(bits)}
			dictSize++
			c = dictSize - 1
			enlargeIn--
		case 1:
			bits, err := nextBits(16)
			if err != nil {
				return "", err
			}
			dictionary[dictSize] = []uint16{uint16(bits)}
			dictSize++
			c = dictSize - 1
			enlargeIn--
		case 2:
			return string(utf16.Decode(result)), nil
		}
		if enlargeIn == 0 {
			enlargeIn = 1 << numBits
			numBits++
		}

		entry, ok := dictionary[c]
		if !ok {
			if c != dictSize {
				return "", fmt.Errorf("bad compressed token %d", c)
			}
			entry = append(cloneCodeUnits(w), w[0])
		}
		result = append(result, entry...)
		dictionary[dictSize] = append(cloneCodeUnits(w), entry[0])
		dictSize++
		enlargeIn--
		w = cloneCodeUnits(entry)
		if enlargeIn == 0 {
			enlargeIn = 1 << numBits
			numBits++
		}
	}
}

func lzBase64Value(char byte) (int, error) {
	value, ok := lzBase64Values[char]
	if !ok {
		return 0, fmt.Errorf("invalid compressed payload character %q", char)
	}
	return value, nil
}

func cloneCodeUnits(units []uint16) []uint16 {
	return append([]uint16(nil), units...)
}

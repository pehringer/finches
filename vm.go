package main

const (
	secondShift = 0
	secondMask  = 0x000F

	firstShift  = 4
	firstMask   = 0x000F

	weightShift = 8
	weightMask  = 0x000F

	resultShift = 12
	resultMask  = 0x000F

	opcodeMask = 0x30000
	opcodeADD  = 0x00000
	opcodeSUB  = 0x10000
	opcodeMUL  = 0x20000
	opcodeDIV  = 0x30000
)

type registers [16]float64

func setup(constants []float64) *registers {
	state := registers{}
	copy(state[:], constants)
	return &state
}

func WMOV(dst, w, src float64) float64 {
	if w <= 0.0 {
		return dst
	}
	if w >= 1.0 {
		return src
	}
	return (1.0 - w) * dst + w * src
}

func (r *registers) execute(instruction int) {
	second := instruction >> secondShift & secondMask
	first := instruction >> firstShift & firstMask
	weight := instruction >> weightShift & weightMask
	result := instruction >> resultShift & resultMask
	opcode := instruction & opcodeMask
	switch opcode {
	case opcodeADD:
		r[result] = WMOV(r[result], r[weight], r[first] + r[second])
	case opcodeSUB:
		r[result] = WMOV(r[result], r[weight], r[first] - r[second])
	case opcodeMUL:
		r[result] = WMOV(r[result], r[weight], r[first] * r[second])
	case opcodeDIV:
		r[result] = WMOV(r[result], r[weight], r[first] / r[second])
	}
}

func (r *registers) process(inputs []float64, instructions []int) {
	copy(r[:], inputs)
	for i := range instructions {
		r.execute(instructions[i])
	}
}

func (r *registers) reset(constants []float64) float64 {
	output := r[15]
	copy(r[:], constants)
	return output
}

package main

import (
	"math/rand"
)

func (cpu *CPU) Execute(opcode uint16) {
	x := (opcode & 0x0F00) >> 8
	y := (opcode & 0x00F0) >> 4
	nnn := opcode & 0x0FFF
	nn := byte(opcode & 0x00FF)
	n := byte(opcode & 0x000F)

	switch opcode & 0xF000 {
	case 0x0000:
		switch opcode {
		case 0x00E0:
			cpu.Display = [64 * 32]byte{}
		case 0x00EE:
			cpu.SP--
			cpu.PC = cpu.Stack[cpu.SP]
		}

	case 0x1000:
		cpu.PC = nnn

	case 0x2000:
		cpu.Stack[cpu.SP] = cpu.PC
		cpu.SP++
		cpu.PC = nnn

	case 0x3000:
		if cpu.V[x] == nn {
			cpu.PC += 2
		}

	case 0x4000:
		if cpu.V[x] != nn {
			cpu.PC += 2
		}

	case 0x5000:
		if cpu.V[x] == cpu.V[y] {
			cpu.PC += 2
		}

	case 0x6000:
		cpu.V[x] = nn

	case 0x7000:
		cpu.V[x] += nn

	case 0x8000:
		switch opcode & 0x000F {
		case 0x0:
			cpu.V[x] = cpu.V[y]
		case 0x1:
			cpu.V[x] |= cpu.V[y]
		case 0x2:
			cpu.V[x] &= cpu.V[y]
		case 0x3:
			cpu.V[x] ^= cpu.V[y]
		case 0x4:
			sum := uint16(cpu.V[x]) + uint16(cpu.V[y])
			cpu.V[0xF] = 0
			if sum > 0xFF {
				cpu.V[0xF] = 1
			}
			cpu.V[x] = byte(sum & 0xFF)
		case 0x5:
			cpu.V[0xF] = 0
			if cpu.V[x] >= cpu.V[y] {
				cpu.V[0xF] = 1
			}
			cpu.V[x] -= cpu.V[y]
		case 0x6:
			cpu.V[0xF] = cpu.V[x] & 0x1
			cpu.V[x] >>= 1
		case 0x7:
			cpu.V[0xF] = 0
			if cpu.V[y] >= cpu.V[x] {
				cpu.V[0xF] = 1
			}
			cpu.V[x] = cpu.V[y] - cpu.V[x]
		case 0xE:
			cpu.V[0xF] = (cpu.V[x] & 0x80) >> 7
			cpu.V[x] <<= 1
		}

	case 0x9000:
		if cpu.V[x] != cpu.V[y] {
			cpu.PC += 2
		}

	case 0xA000:
		cpu.I = nnn

	case 0xB000:
		cpu.PC = nnn + uint16(cpu.V[0])

	case 0xC000:
		cpu.V[x] = byte(rand.Intn(256)) & nn

	case 0xD000:
		posX := uint16(cpu.V[x]) % 64
		posY := uint16(cpu.V[y]) % 32
		cpu.V[0xF] = 0

		for row := uint16(0); row < uint16(n); row++ {
			if posY+row >= 32 {
				break
			}
			spriteByte := cpu.Memory[cpu.I+row]

			for col := uint16(0); col < 8; col++ {
				if posX+col >= 64 {
					break
				}

				if (spriteByte & (0x80 >> col)) != 0 {
					index := (posX + col) + (posY+row)*64
					if cpu.Display[index] == 1 {
						cpu.V[0xF] = 1
					}
					cpu.Display[index] ^= 1
				}
			}
		}

	case 0xE000:
		switch opcode & 0x00FF {
		case 0x9E:
			if cpu.Keypad[cpu.V[x]] == 1 {
				cpu.PC += 2
			}
		case 0xA1:
			if cpu.Keypad[cpu.V[x]] == 0 {
				cpu.PC += 2
			}
		}

	case 0xF000:
		switch opcode & 0x00FF {
		case 0x07:
			cpu.V[x] = cpu.DelayTimer
		case 0x0A:
			keyPressed := false
			for i, key := range cpu.Keypad {
				if key == 1 {
					cpu.V[x] = byte(i)
					keyPressed = true
					break
				}
			}
			if !keyPressed {
				cpu.PC -= 2
			}
		case 0x15:
			cpu.DelayTimer = cpu.V[x]
		case 0x18:
			cpu.SoundTimer = cpu.V[x]
		case 0x1E:
			cpu.I += uint16(cpu.V[x])
		case 0x29:
			cpu.I = uint16(cpu.V[x]) * 5
		case 0x33:
			cpu.Memory[cpu.I] = cpu.V[x] / 100
			cpu.Memory[cpu.I+1] = (cpu.V[x] / 10) % 10
			cpu.Memory[cpu.I+2] = cpu.V[x] % 10
		case 0x55:
			for i := uint16(0); i <= x; i++ {
				cpu.Memory[cpu.I+i] = cpu.V[i]
			}
		case 0x65:
			for i := uint16(0); i <= x; i++ {
				cpu.V[i] = cpu.Memory[cpu.I+i]
			}
		}
	}
}

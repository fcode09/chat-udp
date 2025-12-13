package main

import (
	"encoding/binary"
	"errors"
	"fmt"
)

const (
	// MagicNumber identifica el protocolo personalizado
	MagicNumber uint16 = 0xABCD

	// BufferSize define el tamaño del buffer UDP en bytes
	BufferSize int = 1024
)

func EncodePacket(data []byte) []byte {
	packet := make([]byte, 4+len(data))
	// Magic Number
	binary.BigEndian.PutUint16(packet[0:2], MagicNumber)
	// Length del payload
	binary.BigEndian.PutUint16(packet[2:4], uint16(len(data)))
	// Payload
	copy(packet[4:], data)
	return packet
}

func DecodePacket(packet []byte) ([]byte, error) {
	// Validar el tamaño minimo (header = 4 bytes)
	if len(packet) < 4 {
		return nil, errors.New("paquete invalido: tamaño minimo requerido")
	}

	// Validar magic number
	magic := binary.BigEndian.Uint16(packet[0:2])
	if magic != MagicNumber {
		return nil, fmt.Errorf("magic number invalido")
	}

	// Leer tamaño declarado del payload
	declaredLength := binary.BigEndian.Uint16(packet[2:4])
	actualLength := len(packet[4:])

	if int(declaredLength) != actualLength {
		return nil, fmt.Errorf("tamaño declarado del payload no coincide con el tamaño real")
	}

	// Extraer payload
	payload := packet[4:]
	return payload, nil
}

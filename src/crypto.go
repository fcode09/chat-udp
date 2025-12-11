package main

func XORCipher(data []byte, key string) []byte {
	if key == "" {
		return data // Sin clave, devuelve sin cifrar
	}

	keyBytes := []byte(key)
	KeyLen := len(keyBytes)
	result := make([]byte, len(data))

	for i := range data {
		result[i] = data[i] ^ keyBytes[i%KeyLen]
	}

	return result
}

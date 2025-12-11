package main

import (
	"bufio"
	"fmt"
	"net"
	"os"
	"strconv"
	"strings"
)

// Config alamacena la configuración del cliente o servidor
type Config struct {
	Mode string
	Port int
	Key  string
	IP   string // Solo para cliente
}

func main() {
	config, err := readConfig()
	if err != nil {
		fmt.Printf("Error: %v\n", err)
		return
	}
	displayConfig(config)

	switch config.Mode {
	case "server":
		StartServer(fmt.Sprintf(":%d", config.Port), config.Key)
	case "client":
		StartClient(fmt.Sprintf("localhost:%d",config.Port), config.Key)
	default:
		fmt.Println("Modo invalido, Utilice 'server' o 'client'")
		return
	}
}

// readConfig lee y valida la configuración del usuario
func readConfig() (*Config, error) {
	reader := bufio.NewReader(os.Stdin)
	config := &Config{}

	// Leer el modo (Servidor o Cliente)
	mode, err := readInput(reader, "Ingrese el modo (server/client): ")
	if err != nil {
		return nil, fmt.Errorf("error al leer el modo: %v", err)
	}
	mode = strings.TrimSpace(mode)
	if mode != "server" && mode != "client" {
		return nil, fmt.Errorf("modo invalido: debe ser 'server' o 'client'")
	}
	config.Mode = mode

	// Leer el puerto
	portStr, err := readInput(reader, "Ingrese el puerto (ej: 8080): ")
	if err != nil {
		return nil, fmt.Errorf("error al leer el puerto: %v", err)
	}
	port, err := strconv.Atoi(strings.TrimSpace(portStr))
	if err != nil {
		return nil, fmt.Errorf("error al convertir el puerto: %v", err)
	}
	if port < 1024 || port > 65535 {
		return nil, fmt.Errorf("puerto invalido: debe estar entre 1024 y 65535")
	}
	config.Port = port

	// Leer la clave
	key, err := readInput(reader, "Ingrese la clave (ej: secreto123): ")
	if err != nil {
		return nil, fmt.Errorf("error al leer la clave: %v", err)
	}
	if key == "" {
		return nil, fmt.Errorf("clave invalida: no puede estar vacia")
	}
	config.Key = strings.TrimSpace(key)

	// Si es cliente, leer la IP
	if config.Mode == "client" {
		ip, err := readInput(reader, "Ingrese la IP del servidor (ej: 127.0.0.1): ")
		if err != nil {
			return nil, fmt.Errorf("error al leer la IP: %v", err)
		}
		if net.ParseIP(strings.TrimSpace(ip)) == nil {
			return nil, fmt.Errorf("IP invalida: debe ser una IP valida")
		}
		config.IP = ip
	}

	return config, nil
}

// readInput lee una entrada del usuario y la limpia
func readInput(reader *bufio.Reader, prompt string) (string, error) {
	fmt.Println(prompt)
	input, err := reader.ReadString('\n')
	if err != nil {
		return "", err
	}
	return input, nil
}

func displayConfig(config *Config) {
	if config.Mode == "client" {
		fmt.Println("Modo: Cliente")
		fmt.Println("Puerto: ", config.Port)
		fmt.Println("Clave: ", config.Key)
		fmt.Println("IP del servidor: ", config.IP)
	} else {
		fmt.Println("Modo: Servidor")
		fmt.Println("Puerto: ", config.Port)
		fmt.Println("Clave: ", config.Key)
	}
}

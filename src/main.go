package main

import (
	"bufio"
	"fmt"
	"net"
	"os"
	"strconv"
	"strings"
)

// Config almacena la configuración del cliente o servidor
type Config struct {
	Mode string
	Port int
	Key  string
	IP   string // Solo para cliente
}

func main() {
	// Banner de bienvenida
	printWelcomeBanner()

	// Leer configuración
	config, err := readConfig()
	if err != nil {
		fmt.Printf("\nError: %v\n", err)
		fmt.Println("\nPresiona Enter para salir...")
		bufio.NewReader(os.Stdin).ReadString('\n')
		return
	}

	// Mostrar configuración
	displayConfig(config)

	// Iniciar servidor o cliente según configuración
	switch config.Mode {
	case "server":
		StartServer(fmt.Sprintf(":%d", config.Port), config.Key)
	case "client":
		address := fmt.Sprintf("%s:%d", config.IP, config.Port)
		StartClient(address, config.Key)
	default:
		fmt.Println("\nModo inválido. Use 'server' o 'client'")
		return
	}
}

// printWelcomeBanner muestra el banner de bienvenida
func printWelcomeBanner() {
	fmt.Println("\n╔════════════════════════════════════════╗")
	fmt.Println("║       UDP ENCRYPTED CHAT - v1.0        ║")
	fmt.Println("║     Protocol: Binary + XOR Cipher      ║")
	fmt.Printf("╚════════════════════════════════════════╝\n")
}

// readConfig lee y valida la configuración del usuario
func readConfig() (*Config, error) {
	reader := bufio.NewReader(os.Stdin)
	config := &Config{}

	// Leer el modo (Servidor o Cliente)
	fmt.Println("━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━")
	fmt.Println("  CONFIGURACIÓN")
	fmt.Printf("━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━\n")

	mode, err := readInput(reader, "Modo [server/client]")
	if err != nil {
		return nil, fmt.Errorf("error al leer el modo: %w", err)
	}
	mode = strings.ToLower(strings.TrimSpace(mode))
	if mode != "server" && mode != "client" {
		return nil, fmt.Errorf("modo inválido: debe ser 'server' o 'client'")
	}
	config.Mode = mode

	// Leer el puerto
	portStr, err := readInput(reader, "Puerto [1024-65535]")
	if err != nil {
		return nil, fmt.Errorf("error al leer el puerto: %w", err)
	}
	port, err := strconv.Atoi(strings.TrimSpace(portStr))
	if err != nil {
		return nil, fmt.Errorf("puerto inválido: debe ser un número")
	}
	if port < 1024 || port > 65535 {
		return nil, fmt.Errorf("puerto fuera de rango: debe estar entre 1024-65535")
	}
	config.Port = port

	// Leer la clave
	key, err := readInput(reader, "Clave de cifrado")
	if err != nil {
		return nil, fmt.Errorf("error al leer la clave: %w", err)
	}
	key = strings.TrimSpace(key)
	if key == "" {
		return nil, fmt.Errorf("la clave no puede estar vacía")
	}
	if len(key) < 4 {
		return nil, fmt.Errorf("la clave debe tener al menos 4 caracteres")
	}
	config.Key = key

	// Si es cliente, leer la IP del servidor
	if config.Mode == "client" {
		ip, err := readInput(reader, "IP del servidor")
		if err != nil {
			return nil, fmt.Errorf("error al leer la IP: %w", err)
		}
		ip = strings.TrimSpace(ip)
		
		// Aceptar "localhost" como válido
		if ip == "localhost" {
			ip = "127.0.0.1"
		}
		
		if net.ParseIP(ip) == nil {
			return nil, fmt.Errorf("IP inválida: %s", ip)
		}
		config.IP = ip
	}

	return config, nil
}

// readInput lee una entrada del usuario con prompt formateado
func readInput(reader *bufio.Reader, prompt string) (string, error) {
	fmt.Printf("%s: ", prompt)
	input, err := reader.ReadString('\n')
	if err != nil {
		return "", err
	}
	return strings.TrimSpace(input), nil
}

// displayConfig muestra la configuración de forma clara y organizada
func displayConfig(config *Config) {
	fmt.Println("\n━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━")
	fmt.Println("  CONFIGURACIÓN ACTUAL")
	fmt.Printf("━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━\n")

	if config.Mode == "client" {
		fmt.Println("  Modo:           Cliente")
		fmt.Printf("  Servidor:       %s:%d\n", config.IP, config.Port)
		fmt.Printf("  Clave:          %s\n", maskKey(config.Key))
	} else {
		fmt.Println("  Modo:           Servidor")
		fmt.Printf("  Puerto:         %d\n", config.Port)
		fmt.Printf("  Clave:          %s\n", maskKey(config.Key))
	}

	fmt.Printf("\n━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━\n")
}

// maskKey enmascara parcialmente la clave para mayor seguridad visual
func maskKey(key string) string {
	if len(key) <= 4 {
		return strings.Repeat("*", len(key))
	}
	// Mostrar primeros 2 y últimos 2 caracteres
	return key[:2] + strings.Repeat("*", len(key)-4) + key[len(key)-2:]
}
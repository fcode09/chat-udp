package main

import (
	"bufio"
	"fmt"
	"net"
	"os"
	"os/signal"
	"strings"
	"sync"
	"syscall"
)

// Servidor UDP con Go routines
func StartServer(address, key string) {
	// Iniciar servidor UDP
	conn, err := net.ListenPacket("udp", address)
	if err != nil {
		fmt.Println("Error al iniciar el servidor: ", err)
		return
	}
	defer conn.Close()

	fmt.Println("╔════════════════════════════════════════╗")
	fmt.Println("║        UDP CHAT SERVER STARTED         ║")
	fmt.Println("╚════════════════════════════════════════╝")
	fmt.Printf("  Listening on: %s\n", address)
	fmt.Println("  Protocol: Binary (Magic=0xABCD)")
	fmt.Println("  Encryption: XOR Cipher")
	fmt.Println("  Waiting for clients...")
	fmt.Println("\nEscribe tus mensajes abajo (o 'exit' para salir)")
	fmt.Printf("─────────────────────────────────────────\n")

	var clientAddr net.Addr
	var mu sync.Mutex

	// Canal para cierre
	done := make(chan struct{})

	sigChan := make(chan os.Signal, 1)
	signal.Notify(sigChan, os.Interrupt, syscall.SIGTERM)
	go func() {
		<-sigChan
		fmt.Println("\n\n[Cerrando el Servidor...]")
		close(done)
		conn.Close()
		os.Exit(0)
	}()

	// Goroutine para escuchar mensajes entrantes
	go func() {
		for {
			buffer := make([]byte, BufferSize) // Buffer nuevo en cada iteracion
			n, addr, err := conn.ReadFrom(buffer)
			if err != nil {
				select {
				case <-done:
					return // Salir si el servidor esta cerrando
				default:
					fmt.Println("Error al recibir datos: ", err)
					continue
				}
			}

			// Guardar direccion del cliente
			mu.Lock()
			clientAddr = addr
			mu.Unlock()

			// Mostrar tamaño del paquete
			fmt.Printf("\n[RECV] %d bytes from %s\n", n, addr)

			// Decodificar paquete binario
			payload, err := DecodePacket(buffer[:n])
			if err != nil {
				fmt.Printf("\nPaquete invalido de %s: %v\n", addr, err)
				fmt.Print("\nYou: ")
				continue
			}

			// Descifrar Mensaje
			decoded := XORCipher(payload, key)
			message := strings.TrimSpace(string(decoded))
			fmt.Printf("Them: %s\n", message)
			fmt.Print("\nYou: ")

			// Respuesta automatica
			messageAuto := "Mensaje Recibido"
			response := XORCipher([]byte(messageAuto), key)
			packet := EncodePacket(response)

			fmt.Printf("%s", messageAuto)
			fmt.Printf("\n[SENT] %d bytes to %s", len(packet), addr)
			fmt.Print("\n\nYou: ")

			_, err = conn.WriteTo(packet, clientAddr)
			if err != nil {
				fmt.Println("Error al enviar datos: ", err)
				continue
			}
		}
	}()

	// Goroutine para leer de consola y enviar mensajes
	reader := bufio.NewReader(os.Stdin)
	for {
		fmt.Print("You: ")
		text, err := reader.ReadString('\n')
		if err != nil {
			fmt.Println("Error al leer el mensaje: ", err)
			break
		}

		text = strings.TrimSpace(text)

		if text == "exit" || text == "quit" {
			fmt.Println("\n\n[Desconectando...]")
			close(done)
			break
		}

		if text == "" {
			continue
		}

		mu.Lock()
		addr := clientAddr
		mu.Unlock()

		if addr == nil {
			fmt.Println("[Cliente no conectado, Esperando a que se conecte...]")
			continue
		}

		// Cifrar y empaquetar el mensaje
		encrypted := XORCipher([]byte(text), key)
		packet := EncodePacket(encrypted)

		_, err = conn.WriteTo(packet, addr)
		if err != nil {
			fmt.Println("Error al enviar el mensaje: ", err)
			continue
		} else {
			fmt.Printf("[SENT] %d bytes\n\n", len(packet))
		}
	}

	/*for {
		// Esperar a recibir datos
		n, addr, err := conn.ReadFrom(buffer)
		if err != nil {
			fmt.Println("Error al recibir datos: ", err)
			continue
		}

		// Mostrar mensaje recibido
		fmt.Printf("Cliente: %s\n%s\n", addr, string(buffer[:n]))

		// Enviar respuesta al cliente
		_, err = conn.WriteTo([]byte("Mensaje recibido"), addr)
		if err != nil {
			fmt.Println("Error al enviar datos: ", err)
			continue
		}
	}*/
}

func StartClient(address, key string) {
	// Conectarse al servidor UDP
	conn, err := net.Dial("udp", address)
	if err != nil {
		fmt.Println("Error al iniciar el Servidor")
		return
	}
	defer conn.Close()

	fmt.Println("╔════════════════════════════════════════╗")
	fmt.Println("║        UDP CHAT CLIENT STARTED         ║")
	fmt.Println("╚════════════════════════════════════════╝")
	fmt.Printf("  Connected to: %s\n", address)
	fmt.Println("  Protocol: Binary (Magic=0xABCD)")
	fmt.Println("  Encryption: XOR Cipher")
	fmt.Println("\nEscribe tus mensajes abajo (o 'exit' para salir)")
	fmt.Printf("─────────────────────────────────────────\n")

	// Canal para señalar cierre
	done := make(chan struct{})

	// Manejo de cierre seguro (Ctrl + C)
	sigChan := make(chan os.Signal, 1)
	signal.Notify(sigChan, os.Interrupt, syscall.SIGTERM)
	go func() {
		<-sigChan
		fmt.Println("\n\n[Desconectando...]")
		close(done)
		conn.Close()
		os.Exit(0)
	}()

	// Goroutine para escuhar mensajes del servidor
	go func() {
		for {
			buffer := make([]byte, BufferSize)
			n, err := conn.Read(buffer)
			if err != nil {
				select {
				case <-done:
					return
				default:
					fmt.Println("Error al recibir datos: ", err)
					return
				}
			}

			// Mostrar tamaño del paquete recibido
			fmt.Printf("\n[RECV] %d bytes\n", n)

			// Decodificar paquete binario
			payload, err := DecodePacket(buffer[:n])
			if err != nil {
				fmt.Printf("\nPaquete Invalido: %v\n", err)
				fmt.Print("\nYou: ")
				continue
			}

			// Descifrar el mensaje
			decoded := XORCipher(payload, key)
			message := strings.TrimSpace(string(decoded))
			fmt.Printf("Them: %s\n", message)
			fmt.Print("\nYou: ")
		}
	}()

	// Goroutine para enviar mensajes al servidor
	reader := bufio.NewReader(os.Stdin)
	for {
		fmt.Print("You: ")
		text, err := reader.ReadString('\n')
		if err != nil {
			fmt.Println("Error al leer el mensaje: ", err)
			break
		}

		text = strings.TrimSpace(text)

		if text == "exit" || text == "quit" {
			fmt.Println("\n\n[Desconectando...]")
			close(done)
			break
		}

		if text == "" {
			continue
		}

		// Cifrar y empaquetar el mensaje
		encrypted := XORCipher([]byte(text), key)
		packet := EncodePacket(encrypted)

		_, err = conn.Write(packet)
		if err != nil {
			fmt.Println("Error al enviar el mensaje: ", err)
		} else {
			fmt.Printf("[SENT] %d bytes\n", len(packet))
		}
	}

	/*
		reader := bufio.NewReader(os.Stdin)
		for {
			fmt.Print("Cliente: ")
			text, err := reader.ReadString('\n')
			if err != nil {
				fmt.Println("Error al leer el mensaje: ", err)
				continue
			}

			_, err = conn.Write([]byte(text))
			if err != nil {
				fmt.Println("Error al enviar el mensaje: ", err)
				continue
			}

			// Recepcion de respuesta del servidor
			buffer := make([]byte, BufferSize)
			n, err := conn.Read(buffer)
			if err != nil {
				fmt.Println("Error al recibir el mensaje: ", err)
				continue
			}

			fmt.Println("Server: ", string(buffer[:n]))
		}*/
}
